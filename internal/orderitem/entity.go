package orderitem

import (
	"github.com/EdvinasTo/marketplace-backend/internal/order"
	"github.com/EdvinasTo/marketplace-backend/internal/product"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

type OrderItem struct {
	ID          uuid.UUID       `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	ProductID   uuid.UUID       `gorm:"type:uuid;not null;index" json:"productId"`
	Product     product.Product `gorm:"foreignKey:ProductID;references:ID" json:"-"`
	OrderID     uuid.UUID       `gorm:"type:uuid;not null;index" json:"orderId"`
	Order       order.Order     `gorm:"foreignKey:OrderID;references:ID" json:"-"`
	ProductName string          `gorm:"type:varchar(100);not null" json:"productName"`
	UnitPrice   decimal.Decimal `gorm:"type:numeric(12,2);not null" json:"unitPrice"`
	Quantity    int             `gorm:"not null" json:"quantity"`
}

func (OrderItem) TableName() string { return "order_items" }
