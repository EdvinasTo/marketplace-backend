package product

import (
	"context"
	"net/http"

	"github.com/EdvinasTo/marketplace-backend/internal/product/dto"
	"github.com/gin-gonic/gin"
)

type productService interface {
	List(context.Context, ListOptions) (Page, error)
}

type Handler struct {
	service productService
}

func NewHandler(service productService) *Handler { return &Handler{service: service} }

func (h *Handler) List(c *gin.Context) {
	options, err := ParseListOptions(c.Request.URL.Query())
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}

	page, err := h.service.List(c.Request.Context(), options)
	if err != nil {
		c.Status(http.StatusInternalServerError)
		return
	}
	items := make([]dto.ProductResponse, 0, len(page.Products))
	for _, product := range page.Products {
		categories := make([]dto.CategoryResponse, 0, len(product.Categories))
		for _, category := range product.Categories {
			categories = append(categories, dto.CategoryResponse{ID: category.ID, Name: category.Name})
		}
		regions := make([]dto.RegionResponse, 0, len(product.Regions))
		for _, region := range product.Regions {
			regions = append(regions, dto.RegionResponse{ID: region.ID, Name: region.Name})
		}
		platforms := make([]dto.PlatformResponse, 0, len(product.Platforms))
		for _, platform := range product.Platforms {
			platforms = append(platforms, dto.PlatformResponse{ID: platform.ID, Name: platform.Name})
		}
		items = append(items, dto.ProductResponse{
			ID:         product.ID,
			Name:       product.Name,
			ImageURL:   product.ImageURL,
			Type:       string(product.Type),
			Price:      product.Price,
			Discount:   product.Discount,
			Categories: categories,
			Regions:    regions,
			Platforms:  platforms,
		})
	}
	c.JSON(http.StatusOK, dto.ProductPageResponse{
		Items: items, Page: page.Page, Limit: page.Limit, Total: page.Total, TotalPages: page.TotalPages,
	})
}
