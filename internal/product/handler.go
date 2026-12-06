package product

import (
	"context"
	"encoding/json"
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
	GetByIDs(context.Context, []uuid.UUID) ([]Product, error)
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

func (h *Handler) Cart(c *gin.Context) {
	ids, err := parseUUIDFilters(c.Request.URL.Query(), "id", "ids")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}

	products, err := h.service.GetByIDs(c.Request.Context(), ids)
	if err != nil {
		c.Status(http.StatusInternalServerError)
		return
	}
	items := make([]productdto.CartProductResponse, 0, len(products))
	for _, item := range products {
		items = append(items, productdto.CartProductResponse{
			ID:              item.ID,
			ImageURL:        item.ImageURL,
			DiscountedPrice: json.RawMessage(discountedPrice(item).String()),
			Title:           item.Name,
		})
	}
	c.JSON(http.StatusOK, productdto.CartProductsResponse{Items: items})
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

func mapProductResponse(item Product, includeDetailCatalogs bool) productdto.ProductResponse {
	var platforms []shareddto.CatalogItemResponse
	var categories []shareddto.CatalogItemResponse
	regions := make([]shareddto.CatalogItemResponse, 0, len(item.Regions))
	for _, region := range item.Regions {
		regions = append(regions, shareddto.CatalogItemResponse{ID: region.ID, Name: region.Name})
	}
	if includeDetailCatalogs {
		platforms = make([]shareddto.CatalogItemResponse, 0, len(item.Platforms))
		for _, platform := range item.Platforms {
			platforms = append(platforms, shareddto.CatalogItemResponse{ID: platform.ID, Name: platform.Name})
		}
		categories = make([]shareddto.CatalogItemResponse, 0, len(item.Categories))
		for _, category := range item.Categories {
			categories = append(categories, shareddto.CatalogItemResponse{ID: category.ID, Name: category.Name})
		}
	}

	discounted := discountedPrice(item)

	return productdto.ProductResponse{
		ID:              item.ID,
		Name:            item.Name,
		ImageURL:        item.ImageURL,
		Type:            string(item.Type),
		Price:           item.Price,
		DiscountedPrice: discounted,
		Discount:        item.Discount,
		Categories:      categories,
		Regions:         regions,
		Platforms:       platforms,
	}
}

func discountedPrice(item Product) decimal.Decimal {
	discountedPrice := item.Price
	if item.Discount != nil && *item.Discount > 0 {
		discountRate := decimal.NewFromFloat(*item.Discount)
		discountedPrice = item.Price.Mul(
			decimal.NewFromInt(100).Sub(discountRate),
		).Div(decimal.NewFromInt(100)).Round(2)
	}
	return discountedPrice
}
