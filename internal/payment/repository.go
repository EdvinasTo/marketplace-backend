package payment

import (
	"context"
	"fmt"

	"gorm.io/gorm"
)

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository { return &Repository{db: db} }

func (r *Repository) Create(ctx context.Context, item *Payment) error {
	if err := r.db.WithContext(ctx).Omit("Order").Create(item).Error; err != nil {
		return fmt.Errorf("create payment: %w", err)
	}
	return nil
}
