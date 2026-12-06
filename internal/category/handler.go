package category

import (
	"context"
	"net/http"

	"github.com/EdvinasTo/marketplace-backend/internal/shared/dto"
	"github.com/gin-gonic/gin"
)

type catalogService interface {
	List(context.Context) ([]dto.CatalogItemResponse, error)
}

type Handler struct{ service catalogService }

func NewHandler(service catalogService) *Handler { return &Handler{service: service} }

func (h *Handler) List(c *gin.Context) {
	items, err := h.service.List(c.Request.Context())
	if err != nil {
		c.Status(http.StatusInternalServerError)
		return
	}
	c.JSON(http.StatusOK, items)
}
