package seeds

import (
	"context"
	"fmt"

	"github.com/EdvinasTo/marketplace-backend/internal/category"
	"github.com/EdvinasTo/marketplace-backend/internal/platform"
	"github.com/EdvinasTo/marketplace-backend/internal/product"
	"github.com/EdvinasTo/marketplace-backend/internal/region"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type productSeed struct {
	name     string
	price    string
	category []category.Category
	platform []platform.Platform
	regions  []region.Region
}

func SeedProducts(ctx context.Context, db *gorm.DB) error {
	action := category.Category{ID: uuid.MustParse(actionCategoryID)}
	rpg := category.Category{ID: uuid.MustParse(rpgCategoryID)}
	indie := category.Category{ID: uuid.MustParse(indieCategoryID)}
	strategy := category.Category{ID: uuid.MustParse(strategyCategoryID)}
	classic := category.Category{ID: uuid.MustParse(classicCategoryID)}
	pc := platform.Platform{ID: uuid.MustParse(platformPCID)}
	ps5 := platform.Platform{ID: uuid.MustParse(platformPS5ID)}
	xbox := platform.Platform{ID: uuid.MustParse(platformXboxID)}
	switchPlatform := platform.Platform{ID: uuid.MustParse(platformSwitchID)}
	global := region.Region{ID: uuid.MustParse(regionGlobalID)}
	europe := region.Region{ID: uuid.MustParse(regionEuropeID)}
	northAmerica := region.Region{ID: uuid.MustParse(regionNorthAmID)}

	games := []productSeed{
		{"Skybound Legends", "49.99", []category.Category{action, rpg}, []platform.Platform{pc, ps5}, []region.Region{global, europe}},
		{"Clockwork Kingdoms", "29.99", []category.Category{strategy, indie}, []platform.Platform{pc, switchPlatform}, []region.Region{global, northAmerica}},
		{"Neon Drift", "19.99", []category.Category{action, indie}, []platform.Platform{pc, xbox}, []region.Region{global, europe}},
		{"Mythic Vale", "59.99", []category.Category{rpg}, []platform.Platform{ps5, xbox}, []region.Region{global, northAmerica}},
		{"Pixel Raiders", "9.99", []category.Category{indie, classic}, []platform.Platform{switchPlatform, pc}, []region.Region{global, europe}},
		{"Frontier Tactics", "39.99", []category.Category{strategy, classic}, []platform.Platform{pc, ps5}, []region.Region{global, northAmerica}},
		{"Starlight Circuit", "34.99", []category.Category{action, indie}, []platform.Platform{pc, xbox}, []region.Region{global, europe}},
		{"Ironwood Chronicles", "44.99", []category.Category{rpg, classic}, []platform.Platform{ps5, switchPlatform}, []region.Region{global, northAmerica}},
		{"Shadow Protocol", "54.99", []category.Category{action, strategy}, []platform.Platform{pc, ps5}, []region.Region{global, europe}},
		{"Garden of Echoes", "24.99", []category.Category{indie, rpg}, []platform.Platform{switchPlatform, xbox}, []region.Region{global, northAmerica}},
	}
	software := []productSeed{
		{"PixelForge Studio", "79.99", nil, []platform.Platform{pc}, []region.Region{global, europe}},
		{"Soundwave Creator Pro", "59.99", nil, []platform.Platform{pc}, []region.Region{global, northAmerica}},
		{"DesignLab Essentials", "39.99", nil, []platform.Platform{pc}, []region.Region{global, europe}},
		{"SecureShield Plus", "29.99", nil, []platform.Platform{pc}, []region.Region{global, northAmerica}},
		{"VideoCraft Suite", "89.99", nil, []platform.Platform{pc}, []region.Region{global, europe}},
		{"NoteFlow Premium", "14.99", nil, []platform.Platform{pc}, []region.Region{global, northAmerica}},
		{"ModelWorks 3D", "99.99", nil, []platform.Platform{pc}, []region.Region{global, europe}},
		{"CloudSync Personal", "19.99", nil, []platform.Platform{pc}, []region.Region{global, northAmerica}},
		{"CodePilot Toolkit", "49.99", nil, []platform.Platform{pc}, []region.Region{global, europe}},
		{"AudioMaster FX", "69.99", nil, []platform.Platform{pc}, []region.Region{global, northAmerica}},
	}
	dlcs := []productSeed{
		{"Skybound: Frozen Frontier", "12.99", []category.Category{action, rpg}, []platform.Platform{pc, ps5}, []region.Region{global, europe}},
		{"Clockwork: Royal Arsenal", "7.99", []category.Category{strategy}, []platform.Platform{pc, switchPlatform}, []region.Region{global, northAmerica}},
		{"Neon Drift: After Dark", "5.99", []category.Category{action, indie}, []platform.Platform{pc, xbox}, []region.Region{global, europe}},
		{"Mythic Vale: Dragonfall", "14.99", []category.Category{rpg}, []platform.Platform{ps5, xbox}, []region.Region{global, northAmerica}},
		{"Pixel Raiders: Lost Temple", "3.99", []category.Category{indie, classic}, []platform.Platform{switchPlatform, pc}, []region.Region{global, europe}},
		{"Frontier Tactics: New Campaign", "9.99", []category.Category{strategy, classic}, []platform.Platform{pc, ps5}, []region.Region{global, northAmerica}},
		{"Starlight Circuit: Turbo Pack", "4.99", []category.Category{action}, []platform.Platform{pc, xbox}, []region.Region{global, europe}},
		{"Ironwood: The Sunken Keep", "8.99", []category.Category{rpg, classic}, []platform.Platform{ps5, switchPlatform}, []region.Region{global, northAmerica}},
		{"Shadow Protocol: Blackout", "6.99", []category.Category{action, strategy}, []platform.Platform{pc, ps5}, []region.Region{global, europe}},
		{"Garden of Echoes: Springtide", "2.99", []category.Category{indie, rpg}, []platform.Platform{switchPlatform, xbox}, []region.Region{global, northAmerica}},
	}
	giftCards := []productSeed{
		{"Marketplace Gift Card 10", "10.00", nil, []platform.Platform{pc}, []region.Region{global}},
		{"Marketplace Gift Card 15", "15.00", nil, []platform.Platform{pc}, []region.Region{global}},
		{"Marketplace Gift Card 20", "20.00", nil, []platform.Platform{pc}, []region.Region{global}},
		{"Marketplace Gift Card 25", "25.00", nil, []platform.Platform{pc}, []region.Region{global}},
		{"Marketplace Gift Card 30", "30.00", nil, []platform.Platform{pc}, []region.Region{global}},
		{"Marketplace Gift Card 40", "40.00", nil, []platform.Platform{pc}, []region.Region{global}},
		{"Marketplace Gift Card 50", "50.00", nil, []platform.Platform{pc}, []region.Region{global}},
		{"Marketplace Gift Card 60", "60.00", nil, []platform.Platform{pc}, []region.Region{global}},
		{"Marketplace Gift Card 75", "75.00", nil, []platform.Platform{pc}, []region.Region{global}},
		{"Marketplace Gift Card 100", "100.00", nil, []platform.Platform{pc}, []region.Region{global}},
	}

	groups := []struct {
		typeName product.ProductType
		items    []productSeed
	}{
		{product.ProductTypeGame, games},
		{product.ProductTypeSoftware, software},
		{product.ProductTypeDLC, dlcs},
		{product.ProductTypeGiftCard, giftCards},
	}
	items := make([]product.Product, 0, 40)
	discounts := map[int]float64{0: 20, 1: 35, 3: 15}
	for _, group := range groups {
		for _, seed := range group.items {
			id := uuid.MustParse(fmt.Sprintf("c33ca61f-cd11-4fc7-8fd5-9478c2b9c%03d", 201+len(items)))
			var discount *float64
			if discountValue, exists := discounts[len(items)]; exists {
				discount = &discountValue
			}
			items = append(items, product.Product{
				ID:         id,
				Name:       seed.name,
				ImageURL:   fmt.Sprintf("https://placehold.co/600x800?text=%s", seed.name),
				Type:       group.typeName,
				Price:      decimal.RequireFromString(seed.price),
				Discount:   discount,
				BuyCount:   int64((len(items) + 1) * 123),
				Categories: seed.category,
				Platforms:  seed.platform,
				Regions:    seed.regions,
			})
		}
	}

	updates := []string{"name", "image_url", "type", "price", "discount", "buy_count", "updated_at"}
	if err := db.WithContext(ctx).Omit("Categories", "Platforms", "Regions").Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "id"}},
		DoUpdates: clause.AssignmentColumns(updates),
	}).Create(&items).Error; err != nil {
		return fmt.Errorf("seed products: %w", err)
	}

	for i := range items {
		if err := db.WithContext(ctx).Model(&items[i]).Association("Categories").Replace(items[i].Categories); err != nil {
			return fmt.Errorf("seed product categories for %s: %w", items[i].ID, err)
		}
		if err := db.WithContext(ctx).Model(&items[i]).Association("Platforms").Replace(items[i].Platforms); err != nil {
			return fmt.Errorf("seed product platforms for %s: %w", items[i].ID, err)
		}
		if err := db.WithContext(ctx).Model(&items[i]).Association("Regions").Replace(items[i].Regions); err != nil {
			return fmt.Errorf("seed product regions for %s: %w", items[i].ID, err)
		}
	}
	return nil
}
