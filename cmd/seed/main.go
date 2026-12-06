package main

import (
	"context"
	"log"
	"os"

	"github.com/EdvinasTo/marketplace-backend/internal/database"
	"github.com/EdvinasTo/marketplace-backend/seeds"
	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found; using environment variables")
	}
	db, err := database.Connect(os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatalf("connect to database: %v", err)
	}
	if err := seeds.SeedPromotions(context.Background(), db); err != nil {
		log.Fatalf("seed promotions: %v", err)
	}
	if err := seeds.SeedCategories(context.Background(), db); err != nil {
		log.Fatalf("seed categories: %v", err)
	}
	if err := seeds.SeedRegions(context.Background(), db); err != nil {
		log.Fatalf("seed regions: %v", err)
	}
	if err := seeds.SeedPlatforms(context.Background(), db); err != nil {
		log.Fatalf("seed platforms: %v", err)
	}
	if err := seeds.SeedProducts(context.Background(), db); err != nil {
		log.Fatalf("seed products: %v", err)
	}
	log.Println("Promotions, categories, regions, platforms, and products seeded")
}
