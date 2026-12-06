package payment

import (
	"time"

	"github.com/EdvinasTo/marketplace-backend/internal/order"
	"github.com/google/uuid"
)

type Payment struct {
	ID        uuid.UUID   `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	OrderID   uuid.UUID   `gorm:"type:uuid;not null;index" json:"orderId"`
	Order     order.Order `gorm:"foreignKey:OrderID;references:ID" json:"-"`
	Status    Status      `gorm:"type:varchar(20);not null;default:Pending" json:"status"`
	CreatedAt time.Time   `gorm:"not null;autoCreateTime" json:"createdAt"`
}

type Status string

const (
	StatusPending   Status = "Pending"
	StatusSucceeded Status = "Succeeded"
	StatusFailed    Status = "Failed"
	StatusRefunded  Status = "Refunded"
)

func (Payment) TableName() string { return "payments" }
