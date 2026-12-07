package dto

import (
	"encoding/json"

	"github.com/shopspring/decimal"
)

type OrderDetailsResponse struct {
	Payments    []OrderPaymentResponse `json:"payments"`
	OrderItems  []OrderItemResponse    `json:"orderItems"`
	TotalAmount decimal.Decimal        `json:"totalAmount"`
	Status      string                 `json:"status"`
	CreatedAt   string                 `json:"created_at"`
}

type OrderPaymentResponse struct {
	Status    string `json:"status"`
	CreatedAt string `json:"createdAt"`
}

type OrderItemResponse struct {
	Title       string          `json:"title"`
	Quantity    int             `json:"quantity"`
	UnitPrice   decimal.Decimal `json:"unitPrice"`
	DigitalKeys []string        `json:"digitalKeys"`
}

func (r OrderDetailsResponse) MarshalJSON() ([]byte, error) {
	type orderItemResponseJSON struct {
		Title       string          `json:"title"`
		Quantity    int             `json:"quantity"`
		UnitPrice   json.RawMessage `json:"unitPrice"`
		DigitalKeys []string        `json:"digitalKeys"`
	}
	type orderDetailsResponseJSON struct {
		Payments    []OrderPaymentResponse  `json:"payments"`
		OrderItems  []orderItemResponseJSON `json:"orderItems"`
		TotalAmount json.RawMessage         `json:"totalAmount"`
		Status      string                  `json:"status"`
		CreatedAt   string                  `json:"created_at"`
	}

	orderItems := make([]orderItemResponseJSON, 0, len(r.OrderItems))
	for _, item := range r.OrderItems {
		orderItems = append(orderItems, orderItemResponseJSON{
			Title:       item.Title,
			Quantity:    item.Quantity,
			UnitPrice:   json.RawMessage(item.UnitPrice.String()),
			DigitalKeys: item.DigitalKeys,
		})
	}
	return json.Marshal(orderDetailsResponseJSON{
		Payments:    r.Payments,
		OrderItems:  orderItems,
		TotalAmount: json.RawMessage(r.TotalAmount.String()),
		Status:      r.Status,
		CreatedAt:   r.CreatedAt,
	})
}
