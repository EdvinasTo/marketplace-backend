package orderitem

import (
	"context"
	"fmt"

	"gorm.io/gorm"
)

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository { return &Repository{db: db} }

func (r *Repository) Create(ctx context.Context, item *OrderItem) error {
	if err := r.db.WithContext(ctx).Omit("Product", "Order").Create(item).Error; err != nil {
		return fmt.Errorf("create order item: %w", err)
	}
	return nil
}
