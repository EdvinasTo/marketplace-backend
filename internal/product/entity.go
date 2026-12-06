package product

import (
	"time"

	"github.com/EdvinasTo/marketplace-backend/internal/category"
	"github.com/EdvinasTo/marketplace-backend/internal/platform"
	"github.com/EdvinasTo/marketplace-backend/internal/region"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

type Product struct {
	ID         uuid.UUID           `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	Name       string              `gorm:"type:varchar(100);not null" json:"name"`
	ImageURL   string              `gorm:"type:text;not null" json:"imageUrl"`
	Type       ProductType         `gorm:"type:varchar(20);not null" json:"type"`
	Price      decimal.Decimal     `gorm:"type:numeric(6,2);not null" json:"price"`
	Discount   *float64            `gorm:"type:double precision" json:"discount,omitempty"`
	BuyCount   int64               `gorm:"not null;default:0" json:"buyCount"`
	CreatedAt  time.Time           `gorm:"not null;autoCreateTime" json:"createdAt"`
	UpdatedAt  time.Time           `gorm:"not null;autoUpdateTime" json:"updatedAt"`
	Categories []category.Category `gorm:"many2many:product_categories;" json:"categories"`
	Regions    []region.Region     `gorm:"many2many:product_regions;" json:"regions"`
	Platforms  []platform.Platform `gorm:"many2many:product_platforms;" json:"platforms"`
}

type ProductType string

const (
	ProductTypeGame     ProductType = "Game"
	ProductTypeSoftware ProductType = "Software"
	ProductTypeDLC      ProductType = "DLC"
	ProductTypeGiftCard ProductType = "Gift Card"
)

func (Product) TableName() string { return "products" }
