package product

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository { return &Repository{db: db} }

func (r *Repository) List(ctx context.Context, options ListOptions) ([]Product, int64, error) {
	countQuery := buildProductQuery(r.db.WithContext(ctx), options)
	var total int64
	if err := countQuery.
		Distinct("products.id").
		Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("count products: %w", err)
	}

	listQuery := buildProductQuery(r.db.WithContext(ctx), options)

	var result []Product
	if options.Search != "" {
		pattern := productSearchPattern(options.Search)
		listQuery = listQuery.
			Order(gorm.Expr(`CASE WHEN lower(products.name) = lower(?) THEN 0 WHEN lower(products.name) LIKE ? ESCAPE '\' THEN 1 ELSE 2 END`, options.Search, pattern)).
			Order(gorm.Expr("word_similarity(lower(?), lower(products.name)) DESC", options.Search))
	}
	if err := listQuery.
		Preload("Regions").
		Order(productOrder(options)).
		Limit(options.Limit).
		Offset((options.Page - 1) * options.Limit).
		Find(&result).Error; err != nil {
		return nil, 0, fmt.Errorf("find products: %w", err)
	}
	if result == nil {
		result = []Product{}
	}
	return result, total, nil
}

func (r *Repository) FindByID(ctx context.Context, id uuid.UUID) (Product, error) {
	var result Product
	if err := r.db.WithContext(ctx).
		Preload("Categories").
		Preload("Regions").
		Preload("Platforms").
		Where("id = ?", id).
		First(&result).Error; err != nil {
		return Product{}, fmt.Errorf("find product by ID: %w", err)
	}
	return result, nil
}

func (r *Repository) FindByIDs(ctx context.Context, ids []uuid.UUID) ([]Product, error) {
	if len(ids) == 0 {
		return []Product{}, nil
	}

	var result []Product
	if err := r.db.WithContext(ctx).
		Preload("Regions").
		Where("id IN ?", ids).
		Find(&result).Error; err != nil {
		return nil, fmt.Errorf("find products by IDs: %w", err)
	}

	requestedOrder := make(map[uuid.UUID]int, len(ids))
	for index, id := range ids {
		requestedOrder[id] = index
	}
	sort.SliceStable(result, func(i, j int) bool {
		return requestedOrder[result[i].ID] < requestedOrder[result[j].ID]
	})
	if result == nil {
		result = []Product{}
	}
	return result, nil
}

func buildProductQuery(db *gorm.DB, options ListOptions) *gorm.DB {
	query := db.Model(&Product{})
	if options.Search != "" {
		query = query.Where(
			`(lower(products.name) LIKE ? ESCAPE '\' OR lower(products.name) %> lower(?))`,
			productSearchPattern(options.Search),
			options.Search,
		)
	}
	if len(options.CategoryIDs) > 0 {
		categoryProducts := db.Session(&gorm.Session{NewDB: true}).
			Table("product_categories").
			Select("product_id").
			Where("category_id IN ?", options.CategoryIDs)
		query = query.Where("products.id IN (?)", categoryProducts)
	}
	if len(options.PlatformIDs) > 0 {
		platformProducts := db.Session(&gorm.Session{NewDB: true}).
			Table("product_platforms").
			Select("product_id").
			Where("platform_id IN ?", options.PlatformIDs)
		query = query.Where("products.id IN (?)", platformProducts)
	}
	if len(options.RegionIDs) > 0 {
		regionProducts := db.Session(&gorm.Session{NewDB: true}).
			Table("product_regions").
			Select("product_id").
			Where("region_id IN ?", options.RegionIDs)
		query = query.Where("products.id IN (?)", regionProducts)
	}
	if options.Deals {
		query = query.Where("products.discount IS NOT NULL AND products.discount > 0")
	}
	return query
}

func productSearchPattern(search string) string {
	escaped := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(search)
	return "%" + escaped + "%"
}

func productOrder(options ListOptions) string {
	if options.Deals {
		if options.Bestsellers {
			return "products.discount DESC, products.buy_count DESC, products.id ASC"
		}
		return "products.discount DESC, products.id ASC"
	}
	if options.Bestsellers {
		return "products.buy_count DESC, products.id ASC"
	}

	columns := map[string]string{
		"name":     "products.name",
		"price":    "products.price",
		"buyCount": "products.buy_count",
	}
	direction := "ASC"
	if options.SortDirection == "desc" {
		direction = "DESC"
	}
	return columns[options.SortField] + " " + direction + ", products.id ASC"
}
