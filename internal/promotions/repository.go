package promotions

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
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

func (r *Repository) FindByID(ctx context.Context, id uuid.UUID) (Promotion, error) {
	var result Promotion
	if err := r.db.WithContext(ctx).Where("id = ?", id).First(&result).Error; err != nil {
		return Promotion{}, fmt.Errorf("find promotion by ID: %w", err)
	}
	return result, nil
}

func visiblePromotionsQuery(db *gorm.DB, at time.Time) *gorm.DB {
	return db.
		Where("ends_at >= ?", at).
		Order("starts_at ASC")
}
