package dto

import (
	"encoding/json"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

type OrderResponse struct {
	ID          uuid.UUID       `json:"id"`
	Date        string          `json:"date"`
	Status      string          `json:"status"`
	TotalAmount decimal.Decimal `json:"totalAmount"`
}

func (r OrderResponse) MarshalJSON() ([]byte, error) {
	type orderResponseJSON struct {
		ID          uuid.UUID       `json:"id"`
		Date        string          `json:"date"`
		Status      string          `json:"status"`
		TotalAmount json.RawMessage `json:"totalAmount"`
	}

	return json.Marshal(orderResponseJSON{
		ID:          r.ID,
		Date:        r.Date,
		Status:      r.Status,
		TotalAmount: json.RawMessage(r.TotalAmount.String()),
	})
}
