package product

import (
	"context"
	"net/http"

	productdto "github.com/EdvinasTo/marketplace-backend/internal/product/dto"
	shareddto "github.com/EdvinasTo/marketplace-backend/internal/shared/dto"
	"github.com/gin-gonic/gin"
	"github.com/shopspring/decimal"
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
	items := make([]productdto.ProductResponse, 0, len(page.Products))
	for _, product := range page.Products {
		categories := make([]shareddto.CatalogItemResponse, 0, len(product.Categories))
		for _, category := range product.Categories {
			categories = append(categories, shareddto.CatalogItemResponse{ID: category.ID, Name: category.Name})
		}
		regions := make([]shareddto.CatalogItemResponse, 0, len(product.Regions))
		for _, region := range product.Regions {
			regions = append(regions, shareddto.CatalogItemResponse{ID: region.ID, Name: region.Name})
		}
		platforms := make([]shareddto.CatalogItemResponse, 0, len(product.Platforms))
		for _, platform := range product.Platforms {
			platforms = append(platforms, shareddto.CatalogItemResponse{ID: platform.ID, Name: platform.Name})
		}
		discountedPrice := product.Price
		if product.Discount != nil && *product.Discount > 0 {
			discountRate := decimal.NewFromFloat(*product.Discount)
			discountedPrice = product.Price.Mul(
				decimal.NewFromInt(100).Sub(discountRate),
			).Div(decimal.NewFromInt(100)).Round(2)
		}
		items = append(items, productdto.ProductResponse{
			ID:              product.ID,
			Name:            product.Name,
			ImageURL:        product.ImageURL,
			Type:            string(product.Type),
			Price:           product.Price,
			DiscountedPrice: discountedPrice,
			Discount:        product.Discount,
			Categories:      categories,
			Regions:         regions,
			Platforms:       platforms,
		})
	}
	c.JSON(http.StatusOK, productdto.ProductPageResponse{
		Items: items, Page: page.Page, Limit: page.Limit, Total: page.Total, TotalPages: page.TotalPages,
	})
}
