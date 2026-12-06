package promotions

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

var ErrPromotionNotFound = errors.New("promotion not found")

type promotionRepository interface {
	FindVisible(context.Context, time.Time) ([]Promotion, error)
	FindByID(context.Context, uuid.UUID) (Promotion, error)
}

func (s *Service) GetByID(ctx context.Context, id uuid.UUID) (Promotion, error) {
	item, err := s.repository.FindByID(ctx, id)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return Promotion{}, ErrPromotionNotFound
	}
	if err != nil {
		return Promotion{}, fmt.Errorf("get promotion: %w", err)
	}
	return item, nil
}

type Service struct {
	repository promotionRepository
	now        func() time.Time
}

func NewService(repository promotionRepository) *Service {
	return &Service{repository: repository, now: time.Now}
}

func (s *Service) ListVisible(ctx context.Context) ([]Promotion, error) {
	now := s.now()
	items, err := s.repository.FindVisible(ctx, now)

	if err != nil {
		return nil, fmt.Errorf("list promotions: %w", err)
	}

	return items, nil
}
