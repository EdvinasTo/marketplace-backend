package order

import (
	"context"
	"fmt"

	"github.com/EdvinasTo/marketplace-backend/internal/order/dto"
	"github.com/google/uuid"
)

type orderRepository interface {
	FindByUserID(context.Context, uuid.UUID) ([]Order, error)
}

type Service struct {
	repository orderRepository
}

func NewService(repository orderRepository) *Service {
	return &Service{repository: repository}
}

func (s *Service) ListUserOrders(ctx context.Context, userID uuid.UUID) ([]dto.OrderResponse, error) {
	items, err := s.repository.FindByUserID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("list user orders: %w", err)
	}

	responses := make([]dto.OrderResponse, 0, len(items))
	for _, item := range items {
		responses = append(responses, dto.OrderResponse{
			Date:        item.CreatedAt.Format("01/02/2006, 03:04 PM"),
			Status:      string(item.Status),
			TotalAmount: item.TotalAmount,
		})
	}
	return responses, nil
}
