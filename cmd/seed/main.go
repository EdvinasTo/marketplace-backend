package main

import (
	"context"
	"log"
	"os"

	"github.com/EdvinasTo/marketplace-backend/internal/platform/database"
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
	log.Println("Promotions seeded")
}
