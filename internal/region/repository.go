package region

import (
	"context"
	"fmt"

	"github.com/EdvinasTo/marketplace-backend/internal/shared/dto"
	"gorm.io/gorm"
)

type Repository struct{ db *gorm.DB }

func NewRepository(db *gorm.DB) *Repository { return &Repository{db: db} }

func (r *Repository) List(ctx context.Context) ([]dto.CatalogItemResponse, error) {
	items := make([]dto.CatalogItemResponse, 0)
	if err := r.db.WithContext(ctx).Table("regions").Select("id, name").Order("name ASC, id ASC").Scan(&items).Error; err != nil {
		return nil, fmt.Errorf("list regions: %w", err)
	}
	return items, nil
}
