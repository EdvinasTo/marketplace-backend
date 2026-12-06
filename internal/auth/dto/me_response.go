package dto

import "github.com/google/uuid"

type MeResponse struct {
	UserID      uuid.UUID `json:"userId"`
	Email       string    `json:"email"`
	DisplayName string    `json:"display_name"`
}
