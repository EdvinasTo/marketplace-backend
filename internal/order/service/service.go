package orderservice

import (
	"context"
	"fmt"

	"github.com/EdvinasTo/marketplace-backend/internal/digitalkey"
	orderentity "github.com/EdvinasTo/marketplace-backend/internal/order"
	"github.com/EdvinasTo/marketplace-backend/internal/order/dto"
	"github.com/EdvinasTo/marketplace-backend/internal/orderitem"
	"github.com/EdvinasTo/marketplace-backend/internal/payment"
	"github.com/google/uuid"
)

type orderRepository interface {
	FindByUserID(context.Context, uuid.UUID) ([]orderentity.Order, error)
	FindByIDAndUserID(context.Context, uuid.UUID, uuid.UUID) (*orderentity.Order, error)
}

type paymentRepository interface {
	FindByOrderID(context.Context, uuid.UUID) ([]payment.Payment, error)
}

type orderItemRepository interface {
	FindByOrderID(context.Context, uuid.UUID) ([]orderitem.OrderItem, error)
}

type digitalKeyRepository interface {
	FindByOrderItemIDs(context.Context, []uuid.UUID) ([]digitalkey.DigitalKey, error)
}

type Service struct {
	repository  orderRepository
	payments    paymentRepository
	orderItems  orderItemRepository
	digitalKeys digitalKeyRepository
}

func NewService(
	repository orderRepository,
	payments paymentRepository,
	orderItems orderItemRepository,
	digitalKeys digitalKeyRepository,
) *Service {
	return &Service{
		repository:  repository,
		payments:    payments,
		orderItems:  orderItems,
		digitalKeys: digitalKeys,
	}
}

func (s *Service) ListUserOrders(ctx context.Context, userID uuid.UUID) ([]dto.OrderResponse, error) {
	items, err := s.repository.FindByUserID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("list user orders: %w", err)
	}

	responses := make([]dto.OrderResponse, 0, len(items))
	for _, item := range items {
		responses = append(responses, dto.OrderResponse{
			ID:          item.ID,
			Date:        item.CreatedAt.Format("01/02/2006, 03:04 PM"),
			Status:      string(item.Status),
			TotalAmount: item.TotalAmount,
		})
	}
	return responses, nil
}

func (s *Service) GetDetails(ctx context.Context, orderID, userID uuid.UUID) (dto.OrderDetailsResponse, error) {
	item, err := s.repository.FindByIDAndUserID(ctx, orderID, userID)
	if err != nil {
		return dto.OrderDetailsResponse{}, fmt.Errorf("get order: %w", err)
	}
	if item == nil {
		return dto.OrderDetailsResponse{}, orderentity.ErrOrderNotFound
	}

	payments, err := s.payments.FindByOrderID(ctx, orderID)
	if err != nil {
		return dto.OrderDetailsResponse{}, fmt.Errorf("load order payments: %w", err)
	}
	orderItems, err := s.orderItems.FindByOrderID(ctx, orderID)
	if err != nil {
		return dto.OrderDetailsResponse{}, fmt.Errorf("load order items: %w", err)
	}

	orderItemIDs := make([]uuid.UUID, 0, len(orderItems))
	for _, orderItem := range orderItems {
		orderItemIDs = append(orderItemIDs, orderItem.ID)
	}
	keys, err := s.digitalKeys.FindByOrderItemIDs(ctx, orderItemIDs)
	if err != nil {
		return dto.OrderDetailsResponse{}, fmt.Errorf("load order digital keys: %w", err)
	}
	keysByOrderItemID := make(map[uuid.UUID][]string, len(orderItems))
	for _, key := range keys {
		if key.OrderItemID != nil {
			keysByOrderItemID[*key.OrderItemID] = append(keysByOrderItemID[*key.OrderItemID], key.Key)
		}
	}

	response := dto.OrderDetailsResponse{
		Payments:    make([]dto.OrderPaymentResponse, 0, len(payments)),
		OrderItems:  make([]dto.OrderItemResponse, 0, len(orderItems)),
		TotalAmount: item.TotalAmount,
		Status:      string(item.Status),
		CreatedAt:   item.CreatedAt.Format("01/02/2006, 03:04 PM"),
	}
	for _, paymentAttempt := range payments {
		response.Payments = append(response.Payments, dto.OrderPaymentResponse{
			Status:    string(paymentAttempt.Status),
			CreatedAt: paymentAttempt.CreatedAt.Format("01/02/2006, 03:04 PM"),
		})
	}
	for _, orderItem := range orderItems {
		digitalKeys := keysByOrderItemID[orderItem.ID]
		if digitalKeys == nil {
			digitalKeys = []string{}
		}
		response.OrderItems = append(response.OrderItems, dto.OrderItemResponse{
			Title:       orderItem.ProductName,
			Quantity:    orderItem.Quantity,
			UnitPrice:   orderItem.UnitPrice,
			DigitalKeys: digitalKeys,
		})
	}
	return response, nil
}
