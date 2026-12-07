package payment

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

func (r *Repository) Create(ctx context.Context, item *Payment) error {
	if err := r.db.WithContext(ctx).Omit("Order").Create(item).Error; err != nil {
		return fmt.Errorf("create payment: %w", err)
	}
	return nil
}

func (r *Repository) UpdateStatus(ctx context.Context, id uuid.UUID, status Status) error {
	result := r.db.WithContext(ctx).Model(&Payment{}).Where("id = ?", id).Update("status", status)
	if result.Error != nil {
		return fmt.Errorf("update payment status: %w", result.Error)
	}
	if result.RowsAffected != 1 {
		return fmt.Errorf("update payment status: payment %s not found", id)
	}
	return nil
}
