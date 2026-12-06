package product

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strconv"
	"strings"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

const (
	DefaultPage  = 1
	DefaultLimit = 20
	MaxLimit     = 20
)

type ListOptions struct {
	Search        string
	CategoryIDs   []uuid.UUID
	PlatformIDs   []uuid.UUID
	RegionIDs     []uuid.UUID
	SortField     string
	SortDirection string
	Bestsellers   bool
	Deals         bool
	Page          int
	Limit         int
}

type Page struct {
	Products   []Product
	Page       int
	Limit      int
	Total      int64
	TotalPages int64
}

type productRepository interface {
	List(context.Context, ListOptions) ([]Product, int64, error)
	FindByIDs(context.Context, []uuid.UUID) ([]Product, error)
	FindByID(context.Context, uuid.UUID) (Product, error)
}

var ErrProductNotFound = errors.New("product not found")

type Service struct {
	repository productRepository
}

func NewService(repository productRepository) *Service {
	return &Service{repository: repository}
}

func ParseListOptions(values url.Values) (ListOptions, error) {
	options := ListOptions{
		Search:        strings.TrimSpace(values.Get("search")),
		SortField:     values.Get("sort"),
		SortDirection: strings.ToLower(values.Get("direction")),
		Page:          DefaultPage,
		Limit:         DefaultLimit,
	}
	if options.SortField == "" {
		options.SortField = "name"
	}
	if options.SortDirection == "" {
		options.SortDirection = "asc"
	}
	if options.SortField != "name" && options.SortField != "price" && options.SortField != "buyCount" {
		return ListOptions{}, fmt.Errorf("sort must be name, price, or buyCount")
	}
	if options.SortDirection != "asc" && options.SortDirection != "desc" {
		return ListOptions{}, fmt.Errorf("direction must be asc or desc")
	}

	var err error
	if options.CategoryIDs, err = parseUUIDFilters(values, "category", "categories"); err != nil {
		return ListOptions{}, err
	}
	if options.PlatformIDs, err = parseUUIDFilters(values, "platform", "platforms"); err != nil {
		return ListOptions{}, err
	}
	if options.RegionIDs, err = parseUUIDFilters(values, "region", "regions"); err != nil {
		return ListOptions{}, err
	}

	if rawPage := values.Get("page"); rawPage != "" {
		parsed, parseErr := strconv.ParseInt(rawPage, 10, 32)
		if parseErr != nil || parsed < 1 {
			return ListOptions{}, fmt.Errorf("page must be a positive integer")
		}
		options.Page = int(parsed)
	}
	if rawLimit := values.Get("limit"); rawLimit != "" {
		options.Limit, err = strconv.Atoi(rawLimit)
		if err != nil || options.Limit < 1 {
			return ListOptions{}, fmt.Errorf("limit must be a positive integer")
		}
		if options.Limit > MaxLimit {
			options.Limit = MaxLimit
		}
	}
	options.Bestsellers, err = parseFlag(values, "bestsellers")
	if err != nil {
		return ListOptions{}, err
	}
	options.Deals, err = parseFlag(values, "deals")
	if err != nil {
		return ListOptions{}, err
	}
	return options, nil
}

func parseUUIDFilters(values url.Values, singular, plural string) ([]uuid.UUID, error) {
	filters := append([]string(nil), values[singular]...)
	filters = append(filters, values[plural]...)
	ids := make([]uuid.UUID, 0, len(filters))
	seen := make(map[uuid.UUID]struct{})
	for _, raw := range filters {
		for _, value := range strings.Split(raw, ",") {
			value = strings.TrimSpace(value)
			if value == "" {
				continue
			}
			id, err := uuid.Parse(value)
			if err != nil {
				return nil, fmt.Errorf("%s must contain valid UUIDs", plural)
			}
			if _, exists := seen[id]; !exists {
				ids = append(ids, id)
				seen[id] = struct{}{}
			}
		}
	}
	return ids, nil
}

func parseFlag(values url.Values, key string) (bool, error) {
	value := values.Get(key)
	if value == "" {
		return false, nil
	}
	parsed, err := strconv.ParseBool(value)
	if err != nil {
		return false, fmt.Errorf("%s must be true or false", key)
	}
	return parsed, nil
}

func (s *Service) List(ctx context.Context, options ListOptions) (Page, error) {
	products, total, err := s.repository.List(ctx, options)
	if err != nil {
		return Page{}, fmt.Errorf("list products: %w", err)
	}
	return Page{
		Products:   products,
		Page:       options.Page,
		Limit:      options.Limit,
		Total:      total,
		TotalPages: (total + int64(options.Limit) - 1) / int64(options.Limit),
	}, nil
}

func (s *Service) GetByID(ctx context.Context, id uuid.UUID) (Product, error) {
	item, err := s.repository.FindByID(ctx, id)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return Product{}, ErrProductNotFound
	}
	if err != nil {
		return Product{}, fmt.Errorf("get product: %w", err)
	}
	return item, nil
}

func (s *Service) GetByIDs(ctx context.Context, ids []uuid.UUID) ([]Product, error) {
	products, err := s.repository.FindByIDs(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("get products by IDs: %w", err)
	}
	return products, nil
}
