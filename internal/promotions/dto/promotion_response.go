package dto

import "github.com/google/uuid"

type PromotionResponse struct {
	ID                    uuid.UUID `json:"id"`
	Title                 string    `json:"title"`
	Subtitle              string    `json:"subtitle"`
	Description           string    `json:"description"`
	AdditionalDescription *string   `json:"additionalDescription,omitempty"`
	ImageURL              string    `json:"imageUrl"`
	DiscountCode          *string   `json:"discountCode,omitempty"`
	Discount              *float64  `json:"discount,omitempty"`
	ButtonText            string    `json:"buttonText"`
	ButtonURL             string    `json:"buttonUrl"`
}
