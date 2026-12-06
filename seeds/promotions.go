package seeds

import (
	"context"
	"fmt"
	"time"

	"github.com/EdvinasTo/marketplace-backend/internal/promotions"
	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// SeedPromotions inserts or refreshes the sample promotions using relative dates.
func SeedPromotions(ctx context.Context, db *gorm.DB) error {
	now := time.Now().UTC()
	discountA := 15.0
	discountB := 25.0
	discountC := 10.0
	discountD := 20.0
	optionalDescription := "Browse a curated selection of deals."
	discountCode := "MARKETPLACE15"

	items := []promotions.Promotion{
		{
			ID: uuid.MustParse("a13ca61f-cd11-4fc7-8fd5-9478c2b9c201"), Title: "Weekend game deals",
			Subtitle: "Save on selected favorites", Description: "Discover limited-time offers on selected digital games.",
			AdditionalDescription: &optionalDescription, ImageURL: "https://placehold.co/1200x600?text=Weekend+Deals",
			DiscountCode: &discountCode, Discount: &discountA, ButtonText: "Browse deals", ButtonURL: "weekend-deals",
			StartsAt: now.Add(-24 * time.Hour), EndsAt: now.Add(6 * 24 * time.Hour),
		},
		{
			ID: uuid.MustParse("a13ca61f-cd11-4fc7-8fd5-9478c2b9c202"), Title: "Upcoming RPG picks",
			Subtitle: "A new collection is coming", Description: "Get ready to explore upcoming role-playing game offers.",
			ImageURL: "https://placehold.co/1200x600?text=RPG+Picks", Discount: &discountB,
			ButtonText: "Explore RPGs", ButtonURL: "role-playing-games",
			StartsAt: now.Add(2 * 24 * time.Hour), EndsAt: now.Add(9 * 24 * time.Hour),
		},
		{
			ID: uuid.MustParse("a13ca61f-cd11-4fc7-8fd5-9478c2b9c203"), Title: "Classic console offers",
			Subtitle: "A retro collection for less", Description: "Revisit classic console favorites with these past limited-time offers.",
			ImageURL: "https://placehold.co/1200x600?text=Classic+Console+Offers", Discount: &discountC,
			ButtonText: "Browse classics", ButtonURL: "classic-console-games",
			StartsAt: now.Add(-14 * 24 * time.Hour), EndsAt: now.Add(-8 * 24 * time.Hour),
		},
		{
			ID: uuid.MustParse("a13ca61f-cd11-4fc7-8fd5-9478c2b9c204"), Title: "Indie celebration",
			Subtitle: "Independent hits on sale", Description: "A previous celebration of standout independent games.",
			ImageURL: "https://placehold.co/1200x600?text=Indie+Celebration", Discount: &discountD,
			ButtonText: "Explore indies", ButtonURL: "indie-games",
			StartsAt: now.Add(-10 * 24 * time.Hour), EndsAt: now.Add(-4 * 24 * time.Hour),
		},
		{
			ID: uuid.MustParse("a13ca61f-cd11-4fc7-8fd5-9478c2b9c205"), Title: "Fantasy game offers",
			Subtitle: "Your next world awaits", Description: "Save on currently available fantasy adventures and role-playing games.",
			ImageURL: "https://placehold.co/1200x600?text=Fantasy+Game+Offers", Discount: &discountB,
			ButtonText: "Find adventures", ButtonURL: "fantasy-games",
			StartsAt: now.Add(-3 * 24 * time.Hour), EndsAt: now.Add(4 * 24 * time.Hour),
		},
		{
			ID: uuid.MustParse("a13ca61f-cd11-4fc7-8fd5-9478c2b9c206"), Title: "Adventure game days",
			Subtitle: "A new journey starts soon", Description: "Upcoming savings on action and adventure games.",
			ImageURL: "https://placehold.co/1200x600?text=Adventure+Game+Days", Discount: &discountA,
			ButtonText: "Explore games", ButtonURL: "adventure-games",
			StartsAt: now.Add(5 * 24 * time.Hour), EndsAt: now.Add(12 * 24 * time.Hour),
		},
	}

	result := db.WithContext(ctx).Clauses(clause.OnConflict{
		Columns: []clause.Column{{Name: "id"}},
		DoUpdates: clause.AssignmentColumns([]string{
			"title", "subtitle", "description", "additional_description", "image_url", "discount_code",
			"discount", "button_text", "button_url", "starts_at", "ends_at",
		}),
	}).Create(&items)
	if result.Error != nil {
		return fmt.Errorf("seed promotions: %w", result.Error)
	}
	return nil
}
