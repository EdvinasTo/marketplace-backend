package order

import (
	"context"
	"net/http"

	"github.com/EdvinasTo/marketplace-backend/internal/auth"
	"github.com/EdvinasTo/marketplace-backend/internal/order/dto"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type orderService interface {
	ListUserOrders(context.Context, uuid.UUID) ([]dto.OrderResponse, error)
}

type Handler struct {
	service orderService
}

func NewHandler(service orderService) *Handler {
	return &Handler{service: service}
}

func (h *Handler) ListUserOrders(c *gin.Context) {
	userID, ok := auth.CurrentUserID(c)
	if !ok || userID == uuid.Nil {
		c.Status(http.StatusUnauthorized)
		return
	}

	items, err := h.service.ListUserOrders(c.Request.Context(), userID)
	if err != nil {
		c.Status(http.StatusInternalServerError)
		return
	}
	c.JSON(http.StatusOK, items)
}
