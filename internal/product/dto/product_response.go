package dto

import (
	"encoding/json"

	shareddto "github.com/EdvinasTo/marketplace-backend/internal/shared/dto"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

type ProductResponse struct {
	ID              uuid.UUID                       `json:"id"`
	Name            string                          `json:"name"`
	ImageURL        string                          `json:"imageUrl"`
	Type            string                          `json:"type"`
	Price           decimal.Decimal                 `json:"price"`
	DiscountedPrice decimal.Decimal                 `json:"discountedPrice"`
	Discount        *float64                        `json:"discount,omitempty"`
	Categories      []shareddto.CatalogItemResponse `json:"categories,omitempty"`
	Regions         []shareddto.CatalogItemResponse `json:"regions,omitempty"`
	Platforms       []shareddto.CatalogItemResponse `json:"platforms,omitempty"`
}

func (p ProductResponse) MarshalJSON() ([]byte, error) {
	type productResponseJSON struct {
		ID              uuid.UUID                       `json:"id"`
		Name            string                          `json:"name"`
		ImageURL        string                          `json:"imageUrl"`
		Type            string                          `json:"type"`
		Price           json.RawMessage                 `json:"price"`
		DiscountedPrice json.RawMessage                 `json:"discountedPrice"`
		Discount        *float64                        `json:"discount,omitempty"`
		Categories      []shareddto.CatalogItemResponse `json:"categories,omitempty"`
		Regions         []shareddto.CatalogItemResponse `json:"regions,omitempty"`
		Platforms       []shareddto.CatalogItemResponse `json:"platforms,omitempty"`
	}
	return json.Marshal(productResponseJSON{
		ID:              p.ID,
		Name:            p.Name,
		ImageURL:        p.ImageURL,
		Type:            p.Type,
		Price:           json.RawMessage(p.Price.String()),
		DiscountedPrice: json.RawMessage(p.DiscountedPrice.String()),
		Discount:        p.Discount,
		Categories:      p.Categories,
		Regions:         p.Regions,
		Platforms:       p.Platforms,
	})
}

type ProductPageResponse struct {
	Items      []ProductResponse `json:"items"`
	Page       int               `json:"page"`
	Limit      int               `json:"limit"`
	Total      int64             `json:"total"`
	TotalPages int64             `json:"totalPages"`
}

type CartProductResponse struct {
	ID              uuid.UUID       `json:"id"`
	ImageURL        string          `json:"imageUrl"`
	DiscountedPrice json.RawMessage `json:"discountedPrice"`
	Title           string          `json:"title"`
}

type CartProductsResponse struct {
	Items []CartProductResponse `json:"items"`
}
