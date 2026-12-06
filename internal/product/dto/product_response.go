package dto

import (
	"encoding/json"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

type CategoryResponse struct {
	ID   uuid.UUID `json:"id"`
	Name string    `json:"name"`
}

type ProductResponse struct {
	ID         uuid.UUID          `json:"id"`
	Name       string             `json:"name"`
	ImageURL   string             `json:"imageUrl"`
	Type       string             `json:"type"`
	Price      decimal.Decimal    `json:"price"`
	Discount   *float64           `json:"discount,omitempty"`
	Categories []CategoryResponse `json:"categories"`
	Regions    []RegionResponse   `json:"regions"`
	Platforms  []PlatformResponse `json:"platforms"`
}

type RegionResponse struct {
	ID   uuid.UUID `json:"id"`
	Name string    `json:"name"`
}

type PlatformResponse struct {
	ID   uuid.UUID `json:"id"`
	Name string    `json:"name"`
}

// MarshalJSON preserves the API's numeric price representation while using
// shopspring/decimal's exact decimal string, avoiding a float conversion.
func (p ProductResponse) MarshalJSON() ([]byte, error) {
	type productResponseJSON struct {
		ID         uuid.UUID          `json:"id"`
		Name       string             `json:"name"`
		ImageURL   string             `json:"imageUrl"`
		Type       string             `json:"type"`
		Price      json.RawMessage    `json:"price"`
		Discount   *float64           `json:"discount,omitempty"`
		Categories []CategoryResponse `json:"categories"`
		Regions    []RegionResponse   `json:"regions"`
		Platforms  []PlatformResponse `json:"platforms"`
	}
	return json.Marshal(productResponseJSON{
		ID:         p.ID,
		Name:       p.Name,
		ImageURL:   p.ImageURL,
		Type:       p.Type,
		Price:      json.RawMessage(p.Price.String()),
		Discount:   p.Discount,
		Categories: p.Categories,
		Regions:    p.Regions,
		Platforms:  p.Platforms,
	})
}

type ProductPageResponse struct {
	Items      []ProductResponse `json:"items"`
	Page       int               `json:"page"`
	Limit      int               `json:"limit"`
	Total      int64             `json:"total"`
	TotalPages int64             `json:"totalPages"`
}
