package promotions

import (
	"context"
	"net/http"

	"github.com/EdvinasTo/marketplace-backend/internal/promotions/dto"
	"github.com/gin-gonic/gin"
)

type promotionService interface {
	ListVisible(context.Context) ([]Promotion, error)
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
	response := make([]dto.PromotionResponse, 0, len(result))
	for _, promotion := range result {
		response = append(response, dto.PromotionResponse{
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
	c.JSON(http.StatusOK, response)
}
