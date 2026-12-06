package promotions

import (
	"context"
	"fmt"
	"time"

	"gorm.io/gorm"
)

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository { return &Repository{db: db} }

func (r *Repository) FindVisible(ctx context.Context, at time.Time) ([]Promotion, error) {
	var result []Promotion
	err := visiblePromotionsQuery(r.db.WithContext(ctx), at).Find(&result).Error

	if err != nil {
		return nil, fmt.Errorf("find visible promotions: %w", err)
	}

	return result, nil
}

func visiblePromotionsQuery(db *gorm.DB, at time.Time) *gorm.DB {
	return db.
		Where("ends_at >= ?", at).
		Order("starts_at ASC")
}
