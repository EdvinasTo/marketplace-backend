package seeds

import (
	"context"
	"fmt"

	"github.com/EdvinasTo/marketplace-backend/internal/region"
	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const (
	regionGlobalID  = "d44ca61f-cd11-4fc7-8fd5-9478c2b9c201"
	regionEuropeID  = "d44ca61f-cd11-4fc7-8fd5-9478c2b9c202"
	regionNorthAmID = "d44ca61f-cd11-4fc7-8fd5-9478c2b9c203"
	regionAsiaID    = "d44ca61f-cd11-4fc7-8fd5-9478c2b9c204"
	regionLatinAmID = "d44ca61f-cd11-4fc7-8fd5-9478c2b9c205"
)

func SeedRegions(ctx context.Context, db *gorm.DB) error {
	items := []region.Region{
		{ID: uuid.MustParse(regionGlobalID), Name: "Global"},
		{ID: uuid.MustParse(regionEuropeID), Name: "Europe"},
		{ID: uuid.MustParse(regionNorthAmID), Name: "North America"},
		{ID: uuid.MustParse(regionAsiaID), Name: "Asia Pacific"},
		{ID: uuid.MustParse(regionLatinAmID), Name: "Latin America"},
	}
	if err := db.WithContext(ctx).Clauses(clause.OnConflict{DoNothing: true}).Create(&items).Error; err != nil {
		return fmt.Errorf("seed regions: %w", err)
	}
	return nil
}
