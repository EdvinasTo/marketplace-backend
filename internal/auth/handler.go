package auth

import (
	"context"
	"errors"
	"net/http"

	"github.com/EdvinasTo/marketplace-backend/internal/auth/dto"
	"github.com/EdvinasTo/marketplace-backend/internal/user"
	"github.com/gin-gonic/gin"
)

type registrationService interface {
	Register(ctx context.Context, email, password string) error
}

type Handler struct {
	service registrationService
}

func NewHandler(service registrationService) *Handler { return &Handler{service: service} }

func (h *Handler) Register(c *gin.Context) {
	var request dto.RegisterRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.Status(http.StatusBadRequest)
		return
	}
	if err := h.service.Register(c.Request.Context(), request.Email, request.Password); err != nil {
		switch {
		case errors.Is(err, ErrInvalidEmail), errors.Is(err, ErrInvalidPassword):
			c.Status(http.StatusBadRequest)
		case errors.Is(err, user.ErrEmailAlreadyExists):
			c.Status(http.StatusConflict)
		default:
			c.Status(http.StatusInternalServerError)
		}
		return
	}
	c.Status(http.StatusCreated)
}
