package dto

import "github.com/google/uuid"

type PromotionListResponse struct {
	ID         uuid.UUID `json:"id"`
	Title      string    `json:"title"`
	Subtitle   string    `json:"subtitle"`
	ImageURL   string    `json:"imageUrl"`
	ButtonText string    `json:"buttonText"`
}
