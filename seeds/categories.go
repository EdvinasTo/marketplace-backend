package seeds

import (
	"context"
	"fmt"

	"github.com/EdvinasTo/marketplace-backend/internal/category"
	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const (
	actionCategoryID   = "b22ca61f-cd11-4fc7-8fd5-9478c2b9c201"
	rpgCategoryID      = "b22ca61f-cd11-4fc7-8fd5-9478c2b9c202"
	indieCategoryID    = "b22ca61f-cd11-4fc7-8fd5-9478c2b9c203"
	strategyCategoryID = "b22ca61f-cd11-4fc7-8fd5-9478c2b9c204"
	classicCategoryID  = "b22ca61f-cd11-4fc7-8fd5-9478c2b9c205"
)

func SeedCategories(ctx context.Context, db *gorm.DB) error {
	items := []category.Category{
		{ID: uuid.MustParse(actionCategoryID), Name: "Action"},
		{ID: uuid.MustParse(rpgCategoryID), Name: "Role-playing games"},
		{ID: uuid.MustParse(indieCategoryID), Name: "Indie"},
		{ID: uuid.MustParse(strategyCategoryID), Name: "Strategy"},
		{ID: uuid.MustParse(classicCategoryID), Name: "Classic games"},
	}
	if err := db.WithContext(ctx).Clauses(clause.OnConflict{DoNothing: true}).Create(&items).Error; err != nil {
		return fmt.Errorf("seed categories: %w", err)
	}
	return nil
}
