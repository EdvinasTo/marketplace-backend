package promotions

import (
	"context"
	"errors"
	"net/http"

	"github.com/EdvinasTo/marketplace-backend/internal/promotions/dto"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type promotionService interface {
	ListVisible(context.Context) ([]Promotion, error)
	GetByID(context.Context, uuid.UUID) (Promotion, error)
}

type Handler struct {
	service promotionService
}

func NewHandler(service promotionService) *Handler { return &Handler{service: service} }

func (h *Handler) List(c *gin.Context) {
	result, err := h.service.ListVisible(c.Request.Context())
	if err != nil {
		c.Status(http.StatusInternalServerError)
		return
	}
	response := make([]dto.PromotionListResponse, 0, len(result))
	for _, promotion := range result {
		response = append(response, dto.PromotionListResponse{
			ID:         promotion.ID,
			Title:      promotion.Title,
			Subtitle:   promotion.Subtitle,
			ImageURL:   promotion.ImageURL,
			ButtonText: promotion.ButtonText,
		})
	}
	c.JSON(http.StatusOK, response)
}

func (h *Handler) GetByID(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.Status(http.StatusBadRequest)
		return
	}

	promotion, err := h.service.GetByID(c.Request.Context(), id)
	if errors.Is(err, ErrPromotionNotFound) {
		c.Status(http.StatusNotFound)
		return
	}
	if err != nil {
		c.Status(http.StatusInternalServerError)
		return
	}
	c.JSON(http.StatusOK, dto.PromotionResponse{
		ID:                    promotion.ID,
		Title:                 promotion.Title,
		Subtitle:              promotion.Subtitle,
		Description:           promotion.Description,
		AdditionalDescription: promotion.AdditionalDescription,
		ImageURL:              promotion.ImageURL,
		DiscountCode:          promotion.DiscountCode,
		Discount:              promotion.Discount,
		ButtonText:            promotion.ButtonText,
		ButtonURL:             promotion.ButtonURL,
	})
}
