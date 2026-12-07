package digitalkey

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

func (r *Repository) LockAvailableByProductIDs(ctx context.Context, productIDs []uuid.UUID) ([]DigitalKey, error) {
	var keys []DigitalKey
	if err := r.db.WithContext(ctx).
		Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("product_id IN ? AND status = ?", productIDs, StatusAvailable).
		Order("product_id ASC, created_at ASC, id ASC").
		Find(&keys).Error; err != nil {
		return nil, fmt.Errorf("lock available digital keys: %w", err)
	}
	return keys, nil
}

func (r *Repository) MarkSold(ctx context.Context, id, orderItemID uuid.UUID) (bool, error) {
	result := r.db.WithContext(ctx).
		Model(&DigitalKey{}).
		Where("id = ? AND status = ?", id, StatusAvailable).
		Updates(map[string]any{
			"status":        StatusSold,
			"order_item_id": orderItemID,
		})
	if result.Error != nil {
		return false, fmt.Errorf("mark digital key sold: %w", result.Error)
	}
	return result.RowsAffected == 1, nil
}

func (r *Repository) FindByOrderItemIDs(ctx context.Context, orderItemIDs []uuid.UUID) ([]DigitalKey, error) {
	if len(orderItemIDs) == 0 {
		return []DigitalKey{}, nil
	}
	var keys []DigitalKey
	if err := r.db.WithContext(ctx).
		Where("order_item_id IN ?", orderItemIDs).
		Order("created_at ASC, id ASC").
		Find(&keys).Error; err != nil {
		return nil, fmt.Errorf("find digital keys by order items: %w", err)
	}
	return keys, nil
}
