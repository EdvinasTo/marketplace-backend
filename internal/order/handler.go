package order

import (
	"context"
	"errors"
	"net/http"

	"github.com/EdvinasTo/marketplace-backend/internal/auth"
	"github.com/EdvinasTo/marketplace-backend/internal/order/dto"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type orderService interface {
	ListUserOrders(context.Context, uuid.UUID) ([]dto.OrderResponse, error)
	GetDetails(context.Context, uuid.UUID, uuid.UUID) (dto.OrderDetailsResponse, error)
}

func (h *Handler) GetByID(c *gin.Context) {
	orderID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.Status(http.StatusBadRequest)
		return
	}
	userID, ok := auth.CurrentUserID(c)
	if !ok || userID == uuid.Nil {
		c.Status(http.StatusUnauthorized)
		return
	}

	response, err := h.service.GetDetails(c.Request.Context(), orderID, userID)
	if err != nil {
		if errors.Is(err, ErrOrderNotFound) {
			c.Status(http.StatusNotFound)
			return
		}
		c.Status(http.StatusInternalServerError)
		return
	}
	c.JSON(http.StatusOK, response)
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
