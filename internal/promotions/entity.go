package promotions

import (
	"time"

	"github.com/google/uuid"
)

type Promotion struct {
	ID                    uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	Title                 string    `gorm:"type:varchar(30);not null" json:"title"`
	Subtitle              string    `gorm:"type:varchar(60);not null" json:"subtitle"`
	Description           string    `gorm:"type:text;not null" json:"description"`
	AdditionalDescription *string   `gorm:"type:text" json:"additionalDescription,omitempty"`
	ImageURL              string    `gorm:"type:text;not null" json:"imageUrl"`
	DiscountCode          *string   `gorm:"type:varchar(30)" json:"discountCode,omitempty"`
	Discount              *float64  `gorm:"type:double precision" json:"discount,omitempty"`
	ButtonText            string    `gorm:"type:varchar(20);not null" json:"buttonText"`
	ButtonURL             string    `gorm:"type:text;not null" json:"buttonUrl"`
	StartsAt              time.Time `gorm:"not null;index" json:"startsAt"`
	EndsAt                time.Time `gorm:"not null;index" json:"endsAt"`
	CreatedAt             time.Time `gorm:"not null;autoCreateTime" json:"createdAt"`
}

func (Promotion) TableName() string { return "promotions" }
