package checkout

import (
	"context"
	"errors"
	"fmt"

	"github.com/EdvinasTo/marketplace-backend/internal/checkout/dto"
	"github.com/EdvinasTo/marketplace-backend/internal/digitalkey"
	"github.com/EdvinasTo/marketplace-backend/internal/order"
	"github.com/EdvinasTo/marketplace-backend/internal/orderitem"
	"github.com/EdvinasTo/marketplace-backend/internal/payment"
	"github.com/EdvinasTo/marketplace-backend/internal/product"
	"github.com/EdvinasTo/marketplace-backend/internal/user"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

var (
	ErrInvalidRequest       = errors.New("products and isSuccessful are required; product IDs must be valid and quantities must be positive")
	ErrProductNotFound      = errors.New("one or more products do not exist")
	ErrInsufficientKeys     = errors.New("not enough available digital keys for the requested products")
	ErrPaymentFailed        = errors.New("payment failed")
	ErrUserNotFound         = errors.New("user not found")
	ErrPendingOrderMismatch = errors.New("pending order does not match the requested products")
)

type Service struct {
	db *gorm.DB
}

func NewService(db *gorm.DB) *Service { return &Service{db: db} }

type requestedProduct struct {
	productID uuid.UUID
	quantity  int
}

func (s *Service) Checkout(ctx context.Context, userID uuid.UUID, request dto.CheckoutRequest) error {
	items, err := normalizeRequest(request)
	if err != nil {
		return err
	}

	paymentSucceeded := *request.IsSuccessful
	paymentFailed := false
	transactionErr := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		userRepository := user.NewRepository(tx)
		productRepository := product.NewRepository(tx)
		orderRepository := order.NewRepository(tx)
		paymentRepository := payment.NewRepository(tx)
		orderItemRepository := orderitem.NewRepository(tx)
		digitalKeyRepository := digitalkey.NewRepository(tx)

		account, err := userRepository.FindByID(ctx, userID)
		if err != nil {
			return fmt.Errorf("load checkout user: %w", err)
		}
		if account == nil {
			return ErrUserNotFound
		}

		purchaseOrder, err := orderRepository.FindLatestPendingByUserID(ctx, userID)
		if err != nil {
			return err
		}

		var purchaseItems []orderitem.OrderItem
		if purchaseOrder == nil {
			productIDs := make([]uuid.UUID, 0, len(items))
			for _, item := range items {
				productIDs = append(productIDs, item.productID)
			}
			products, err := productRepository.FindByIDs(ctx, productIDs)
			if err != nil {
				return fmt.Errorf("load checkout products: %w", err)
			}
			productsByID := make(map[uuid.UUID]product.Product, len(products))
			for _, item := range products {
				productsByID[item.ID] = item
			}
			if len(productsByID) != len(items) {
				return ErrProductNotFound
			}

			totalAmount := decimal.Zero
			unitPrices := make(map[uuid.UUID]decimal.Decimal, len(items))
			for _, line := range items {
				unitPrice := discountedUnitPrice(productsByID[line.productID])
				unitPrices[line.productID] = unitPrice
				totalAmount = totalAmount.Add(unitPrice.Mul(decimal.NewFromInt(int64(line.quantity))))
			}

			purchaseOrder = &order.Order{
				UserID:      userID,
				TotalAmount: totalAmount,
				Status:      order.StatusPending,
			}
			if err := orderRepository.Create(ctx, purchaseOrder); err != nil {
				return err
			}
			for _, line := range items {
				purchasedProduct := productsByID[line.productID]
				purchaseItem := orderitem.OrderItem{
					ProductID:   line.productID,
					OrderID:     purchaseOrder.ID,
					ProductName: purchasedProduct.Name,
					UnitPrice:   unitPrices[line.productID],
					Quantity:    line.quantity,
				}
				if err := orderItemRepository.Create(ctx, &purchaseItem); err != nil {
					return err
				}
				purchaseItems = append(purchaseItems, purchaseItem)
			}
		} else {
			purchaseItems, err = orderItemRepository.FindByOrderID(ctx, purchaseOrder.ID)
			if err != nil {
				return err
			}
			if len(purchaseItems) == 0 || !requestMatchesOrderItems(items, purchaseItems) {
				return ErrPendingOrderMismatch
			}
		}

		paymentAttempt := payment.Payment{OrderID: purchaseOrder.ID, Status: payment.StatusPending}
		if err := paymentRepository.Create(ctx, &paymentAttempt); err != nil {
			return err
		}

		if !paymentSucceeded {
			if err := paymentRepository.UpdateStatus(ctx, paymentAttempt.ID, payment.StatusFailed); err != nil {
				return err
			}
			paymentFailed = true
			return nil
		}

		productIDs := make([]uuid.UUID, 0, len(purchaseItems))
		for _, item := range purchaseItems {
			productIDs = append(productIDs, item.ProductID)
		}
		availableKeys, err := digitalKeyRepository.LockAvailableByProductIDs(ctx, productIDs)
		if err != nil {
			return err
		}
		keysByProduct := make(map[uuid.UUID][]digitalkey.DigitalKey, len(purchaseItems))
		for _, key := range availableKeys {
			keysByProduct[key.ProductID] = append(keysByProduct[key.ProductID], key)
		}
		for _, item := range purchaseItems {
			if len(keysByProduct[item.ProductID]) < item.Quantity {
				return ErrInsufficientKeys
			}
		}
		for _, item := range purchaseItems {
			keys := keysByProduct[item.ProductID][:item.Quantity]
			for _, key := range keys {
				updated, err := digitalKeyRepository.MarkSold(ctx, key.ID, item.ID)
				if err != nil {
					return err
				}
				if !updated {
					return ErrInsufficientKeys
				}
			}
			keysByProduct[item.ProductID] = keysByProduct[item.ProductID][item.Quantity:]
		}
		if err := paymentRepository.UpdateStatus(ctx, paymentAttempt.ID, payment.StatusSucceeded); err != nil {
			return err
		}
		if err := orderRepository.UpdateStatus(ctx, purchaseOrder.ID, order.StatusCompleted); err != nil {
			return err
		}
		return nil
	})
	if transactionErr != nil {
		return transactionErr
	}
	if paymentFailed {
		return ErrPaymentFailed
	}
	return nil
}

func requestMatchesOrderItems(requested []requestedProduct, orderItems []orderitem.OrderItem) bool {
	quantities := make(map[uuid.UUID]int, len(orderItems))
	for _, item := range orderItems {
		quantities[item.ProductID] += item.Quantity
	}
	if len(quantities) != len(requested) {
		return false
	}
	for _, item := range requested {
		if quantities[item.productID] != item.quantity {
			return false
		}
	}
	return true
}

func normalizeRequest(request dto.CheckoutRequest) ([]requestedProduct, error) {
	if len(request.Products) == 0 || request.IsSuccessful == nil {
		return nil, ErrInvalidRequest
	}

	items := make([]requestedProduct, 0, len(request.Products))
	indices := make(map[uuid.UUID]int, len(request.Products))
	maxInt := int(^uint(0) >> 1)
	for _, item := range request.Products {
		if item.ProductID == uuid.Nil || item.Quantity < 1 {
			return nil, ErrInvalidRequest
		}
		if index, exists := indices[item.ProductID]; exists {
			if item.Quantity > maxInt-items[index].quantity {
				return nil, ErrInvalidRequest
			}
			items[index].quantity += item.Quantity
			continue
		}
		indices[item.ProductID] = len(items)
		items = append(items, requestedProduct{productID: item.ProductID, quantity: item.Quantity})
	}
	return items, nil
}

func discountedUnitPrice(item product.Product) decimal.Decimal {
	if item.Discount == nil || *item.Discount <= 0 {
		return item.Price
	}
	return item.Price.Mul(decimal.NewFromInt(100).Sub(decimal.NewFromFloat(*item.Discount))).
		Div(decimal.NewFromInt(100)).Round(2)
}
