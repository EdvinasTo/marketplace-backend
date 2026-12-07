package checkout

import (
	"context"
	"errors"
	"net/http"

	"github.com/EdvinasTo/marketplace-backend/internal/auth"
	"github.com/EdvinasTo/marketplace-backend/internal/checkout/dto"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type checkoutService interface {
	Checkout(context.Context, uuid.UUID, dto.CheckoutRequest) error
}

type Handler struct {
	service checkoutService
}

func NewHandler(service checkoutService) *Handler { return &Handler{service: service} }

func (h *Handler) Checkout(c *gin.Context) {
	var request dto.CheckoutRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": ErrInvalidRequest.Error()})
		return
	}

	userID, ok := auth.CurrentUserID(c)
	if !ok {
		c.Status(http.StatusUnauthorized)
		return
	}

	err := h.service.Checkout(c.Request.Context(), userID, request)
	switch {
	case err == nil:
		c.Status(http.StatusOK)
	case errors.Is(err, ErrInvalidRequest), errors.Is(err, ErrProductNotFound), errors.Is(err, ErrInsufficientKeys), errors.Is(err, ErrPaymentFailed), errors.Is(err, ErrPendingOrderMismatch):
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
	case errors.Is(err, ErrUserNotFound):
		c.Status(http.StatusNotFound)
	default:
		c.Status(http.StatusInternalServerError)
	}
}
