package digitalkey

import (
	"time"

	"github.com/EdvinasTo/marketplace-backend/internal/orderitem"
	"github.com/EdvinasTo/marketplace-backend/internal/product"
	"github.com/google/uuid"
)

type DigitalKey struct {
	ID          uuid.UUID            `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	ProductID   uuid.UUID            `gorm:"type:uuid;not null;index" json:"productId"`
	Product     product.Product      `gorm:"foreignKey:ProductID;references:ID" json:"-"`
	OrderItemID *uuid.UUID           `gorm:"type:uuid;index" json:"orderItemId,omitempty"`
	OrderItem   *orderitem.OrderItem `gorm:"foreignKey:OrderItemID;references:ID" json:"-"`
	Key         string               `gorm:"type:text;not null;uniqueIndex" json:"key"`
	Status      Status               `gorm:"type:varchar(20);not null;default:Available;index" json:"status"`
	CreatedAt   time.Time            `gorm:"not null;autoCreateTime" json:"createdAt"`
}

type Status string

const (
	StatusSold      Status = "Sold"
	StatusAvailable Status = "Available"
)

func (DigitalKey) TableName() string { return "digital_keys" }
