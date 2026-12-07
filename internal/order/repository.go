package order

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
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

func (r *Repository) FindByUserID(ctx context.Context, userID uuid.UUID) ([]Order, error) {
	var items []Order
	if err := r.db.WithContext(ctx).
		Where("user_id = ?", userID).
		Order("created_at DESC").
		Find(&items).Error; err != nil {
		return nil, fmt.Errorf("find user orders: %w", err)
	}
	if items == nil {
		items = []Order{}
	}
	return items, nil
}

func (r *Repository) FindByIDAndUserID(ctx context.Context, id, userID uuid.UUID) (*Order, error) {
	var item Order
	err := r.db.WithContext(ctx).Where("id = ? AND user_id = ?", id, userID).First(&item).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, fmt.Errorf("find order by ID and user: %w", err)
	}
	return &item, nil
}

func (r *Repository) FindLatestPendingByUserID(ctx context.Context, userID uuid.UUID) (*Order, error) {
	var item Order
	err := r.db.WithContext(ctx).
		Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("user_id = ? AND status = ?", userID, StatusPending).
		Order("created_at DESC").
		First(&item).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, fmt.Errorf("find pending order for user: %w", err)
	}
	return &item, nil
}

func (r *Repository) UpdateStatus(ctx context.Context, id uuid.UUID, status Status) error {
	result := r.db.WithContext(ctx).Model(&Order{}).Where("id = ?", id).Update("status", status)
	if result.Error != nil {
		return fmt.Errorf("update order status: %w", result.Error)
	}
	if result.RowsAffected != 1 {
		return fmt.Errorf("update order status: order %s not found", id)
	}
	return nil
}
