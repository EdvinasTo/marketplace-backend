package promotions

import (
	"context"
	"fmt"
	"time"
)

type promotionRepository interface {
	FindVisible(context.Context, time.Time) ([]Promotion, error)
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
