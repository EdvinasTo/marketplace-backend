package category

import (
	"context"

	"github.com/EdvinasTo/marketplace-backend/internal/shared/dto"
)

type catalogRepository interface {
	List(context.Context) ([]dto.CatalogItemResponse, error)
}

type Service struct{ repository catalogRepository }

func NewService(repository catalogRepository) *Service { return &Service{repository: repository} }

func (s *Service) List(ctx context.Context) ([]dto.CatalogItemResponse, error) {
	return s.repository.List(ctx)
}
