package order

import (
	"context"
	"fmt"

	"gorm.io/gorm"
)

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository { return &Repository{db: db} }

func (r *Repository) Create(ctx context.Context, item *Order) error {
	if err := r.db.WithContext(ctx).Omit("User").Create(item).Error; err != nil {
		return fmt.Errorf("create order: %w", err)
	}
	return nil
}
