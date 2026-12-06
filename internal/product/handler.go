package product

import (
	"context"
	"errors"
	"net/http"

	productdto "github.com/EdvinasTo/marketplace-backend/internal/product/dto"
	shareddto "github.com/EdvinasTo/marketplace-backend/internal/shared/dto"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

type productService interface {
	List(context.Context, ListOptions) (Page, error)
	GetByID(context.Context, uuid.UUID) (Product, error)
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
	for _, item := range page.Products {
		items = append(items, mapProductResponse(item, false))
	}
	c.JSON(http.StatusOK, productdto.ProductPageResponse{
		Items: items, Page: page.Page, Limit: page.Limit, Total: page.Total, TotalPages: page.TotalPages,
	})
}

func (h *Handler) GetByID(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.Status(http.StatusBadRequest)
		return
	}

	item, err := h.service.GetByID(c.Request.Context(), id)
	if errors.Is(err, ErrProductNotFound) {
		c.Status(http.StatusNotFound)
		return
	}
	if err != nil {
		c.Status(http.StatusInternalServerError)
		return
	}
	c.JSON(http.StatusOK, mapProductResponse(item, true))
}

func mapProductResponse(item Product, includeCategoriesAndRegions bool) productdto.ProductResponse {
	platforms := make([]shareddto.CatalogItemResponse, 0, len(item.Platforms))
	for _, platform := range item.Platforms {
		platforms = append(platforms, shareddto.CatalogItemResponse{ID: platform.ID, Name: platform.Name})
	}

	var categories []shareddto.CatalogItemResponse
	var regions []shareddto.CatalogItemResponse
	if includeCategoriesAndRegions {
		categories = make([]shareddto.CatalogItemResponse, 0, len(item.Categories))
		for _, category := range item.Categories {
			categories = append(categories, shareddto.CatalogItemResponse{ID: category.ID, Name: category.Name})
		}
		regions = make([]shareddto.CatalogItemResponse, 0, len(item.Regions))
		for _, region := range item.Regions {
			regions = append(regions, shareddto.CatalogItemResponse{ID: region.ID, Name: region.Name})
		}
	}

	discountedPrice := item.Price
	if item.Discount != nil && *item.Discount > 0 {
		discountRate := decimal.NewFromFloat(*item.Discount)
		discountedPrice = item.Price.Mul(
			decimal.NewFromInt(100).Sub(discountRate),
		).Div(decimal.NewFromInt(100)).Round(2)
	}

	return productdto.ProductResponse{
		ID:              item.ID,
		Name:            item.Name,
		ImageURL:        item.ImageURL,
		Type:            string(item.Type),
		Price:           item.Price,
		DiscountedPrice: discountedPrice,
		Discount:        item.Discount,
		Categories:      categories,
		Regions:         regions,
		Platforms:       platforms,
	}
}
