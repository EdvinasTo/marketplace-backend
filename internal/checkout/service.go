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
	ErrInvalidRequest   = errors.New("products and isSuccessful are required; product IDs must be valid and quantities must be positive")
	ErrProductNotFound  = errors.New("one or more products do not exist")
	ErrInsufficientKeys = errors.New("not enough available digital keys for the requested products")
	ErrPaymentFailed    = errors.New("payment failed")
	ErrUserNotFound     = errors.New("user not found")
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

		availableKeys, err := digitalKeyRepository.LockAvailableByProductIDs(ctx, productIDs)
		if err != nil {
			return err
		}
		keysByProduct := make(map[uuid.UUID][]digitalkey.DigitalKey, len(items))
		for _, key := range availableKeys {
			keysByProduct[key.ProductID] = append(keysByProduct[key.ProductID], key)
		}
		for _, item := range items {
			if len(keysByProduct[item.productID]) < item.quantity {
				return ErrInsufficientKeys
			}
		}

		statusOrder := order.StatusFailed
		statusPayment := payment.StatusFailed
		if paymentSucceeded {
			statusOrder = order.StatusCompleted
			statusPayment = payment.StatusSucceeded
		}

		totalAmount := decimal.Zero
		unitPrices := make(map[uuid.UUID]decimal.Decimal, len(items))
		for _, line := range items {
			unitPrice := discountedUnitPrice(productsByID[line.productID])
			unitPrices[line.productID] = unitPrice
			totalAmount = totalAmount.Add(unitPrice.Mul(decimal.NewFromInt(int64(line.quantity))))
		}

		purchaseOrder := order.Order{
			UserID:      userID,
			TotalAmount: totalAmount,
			Status:      statusOrder,
		}
		if err := orderRepository.Create(ctx, &purchaseOrder); err != nil {
			return err
		}

		transaction := payment.Payment{OrderID: purchaseOrder.ID, Status: statusPayment}
		if err := paymentRepository.Create(ctx, &transaction); err != nil {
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

			if !paymentSucceeded {
				continue
			}
			keys := keysByProduct[line.productID][:line.quantity]
			for _, key := range keys {
				updated, err := digitalKeyRepository.MarkSold(ctx, key.ID, purchaseItem.ID)
				if err != nil {
					return err
				}
				if !updated {
					return ErrInsufficientKeys
				}
			}
			keysByProduct[line.productID] = keysByProduct[line.productID][line.quantity:]
		}
		return nil
	})
	if transactionErr != nil {
		return transactionErr
	}
	if !paymentSucceeded {
		return ErrPaymentFailed
	}
	return nil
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
