package orderitem

import (
	"context"
	"fmt"

	"github.com/google/uuid"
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

func (r *Repository) FindByOrderID(ctx context.Context, orderID uuid.UUID) ([]OrderItem, error) {
	var items []OrderItem
	if err := r.db.WithContext(ctx).Where("order_id = ?", orderID).Order("id ASC").Find(&items).Error; err != nil {
		return nil, fmt.Errorf("find order items: %w", err)
	}
	return items, nil
}
