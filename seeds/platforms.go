package seeds

import (
	"context"
	"fmt"

	"github.com/EdvinasTo/marketplace-backend/internal/platform"
	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const (
	platformPCID     = "e55ca61f-cd11-4fc7-8fd5-9478c2b9c201"
	platformPS5ID    = "e55ca61f-cd11-4fc7-8fd5-9478c2b9c202"
	platformXboxID   = "e55ca61f-cd11-4fc7-8fd5-9478c2b9c203"
	platformSwitchID = "e55ca61f-cd11-4fc7-8fd5-9478c2b9c204"
	platformMobileID = "e55ca61f-cd11-4fc7-8fd5-9478c2b9c205"
)

func SeedPlatforms(ctx context.Context, db *gorm.DB) error {
	items := []platform.Platform{
		{ID: uuid.MustParse(platformPCID), Name: "PC"},
		{ID: uuid.MustParse(platformPS5ID), Name: "PlayStation 5"},
		{ID: uuid.MustParse(platformXboxID), Name: "Xbox Series X|S"},
		{ID: uuid.MustParse(platformSwitchID), Name: "Nintendo Switch"},
		{ID: uuid.MustParse(platformMobileID), Name: "Mobile"},
	}
	if err := db.WithContext(ctx).Clauses(clause.OnConflict{DoNothing: true}).Create(&items).Error; err != nil {
		return fmt.Errorf("seed platforms: %w", err)
	}
	return nil
}
