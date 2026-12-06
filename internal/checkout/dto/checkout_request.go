package dto

import "github.com/google/uuid"

type CheckoutRequest struct {
	Products     []CheckoutProduct `json:"products"`
	IsSuccessful *bool             `json:"isSuccessful"`
}

type CheckoutProduct struct {
	ProductID uuid.UUID `json:"productId"`
	Quantity  int       `json:"quantity"`
}
