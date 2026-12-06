package seeds

import (
	"context"
	"fmt"
	"strings"

	"github.com/EdvinasTo/marketplace-backend/internal/digitalkey"
	"github.com/EdvinasTo/marketplace-backend/internal/product"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const digitalKeysPerProduct = 5

func SeedDigitalKeys(ctx context.Context, db *gorm.DB) error {
	var products []product.Product
	if err := db.WithContext(ctx).Order("id ASC").Find(&products).Error; err != nil {
		return fmt.Errorf("load products for digital key seeding: %w", err)
	}

	keys := make([]digitalkey.DigitalKey, 0, len(products)*digitalKeysPerProduct)
	for _, item := range products {
		productCode := strings.ToUpper(strings.ReplaceAll(item.ID.String(), "-", ""))
		for sequence := 1; sequence <= digitalKeysPerProduct; sequence++ {
			keys = append(keys, digitalkey.DigitalKey{
				ProductID: item.ID,
				Key:       fmt.Sprintf("DEMO-%s-%02d", productCode, sequence),
				Status:    digitalkey.StatusAvailable,
			})
		}
	}

	if len(keys) == 0 {
		return nil
	}
	if err := db.WithContext(ctx).Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "key"}},
		DoNothing: true,
	}).Create(&keys).Error; err != nil {
		return fmt.Errorf("seed digital keys: %w", err)
	}
	return nil
}
