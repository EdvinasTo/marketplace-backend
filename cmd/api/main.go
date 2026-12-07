package main

import (
	"log"
	"log/slog"
	"os"

	"github.com/EdvinasTo/marketplace-backend/internal/database"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"

	"github.com/EdvinasTo/marketplace-backend/internal/auth"
	"github.com/EdvinasTo/marketplace-backend/internal/category"
	"github.com/EdvinasTo/marketplace-backend/internal/checkout"
	"github.com/EdvinasTo/marketplace-backend/internal/digitalkey"
	"github.com/EdvinasTo/marketplace-backend/internal/order"
	orderservice "github.com/EdvinasTo/marketplace-backend/internal/order/service"
	"github.com/EdvinasTo/marketplace-backend/internal/orderitem"
	"github.com/EdvinasTo/marketplace-backend/internal/payment"
	"github.com/EdvinasTo/marketplace-backend/internal/platform"
	"github.com/EdvinasTo/marketplace-backend/internal/product"
	"github.com/EdvinasTo/marketplace-backend/internal/promotions"
	"github.com/EdvinasTo/marketplace-backend/internal/region"
	"github.com/EdvinasTo/marketplace-backend/internal/user"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found; using environment variables")
	}

	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	db, err := database.Connect(os.Getenv("DATABASE_URL"))
	if err != nil {
		logger.Error("Database connection failed", "error", err)
		os.Exit(1)
	}

	userRepository := user.NewRepository(db)
	categoryHandler := category.NewHandler(category.NewService(category.NewRepository(db)))
	platformHandler := platform.NewHandler(platform.NewService(platform.NewRepository(db)))
	regionHandler := region.NewHandler(region.NewService(region.NewRepository(db)))
	promotionHandler := promotions.NewHandler(promotions.NewService(promotions.NewRepository(db)))
	productHandler := product.NewHandler(product.NewService(product.NewRepository(db)))
	checkoutHandler := checkout.NewHandler(checkout.NewService(db))
	orderHandler := order.NewHandler(orderservice.NewService(
		order.NewRepository(db),
		payment.NewRepository(db),
		orderitem.NewRepository(db),
		digitalkey.NewRepository(db),
	))
	authHandler := auth.NewHandler(auth.NewService(
		userRepository,
		os.Getenv("JWT_SECRET"),
	))

	router := gin.New()
	router.Use(gin.Logger(), gin.Recovery())

	router.Use(cors.New(cors.Config{
		AllowOrigins: []string{
			os.Getenv("FRONTEND_URL"),
		},
		AllowMethods: []string{
			"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS",
		},
		AllowHeaders: []string{
			"Origin", "Content-Type", "Accept", "Authorization",
		},
		AllowCredentials: true,
	}))

	api := router.Group("/api/v1")
	api.POST("/auth/register", authHandler.Register)
	api.POST("/auth/login", authHandler.Login)
	api.GET("/auth/me", auth.AuthMiddleware(os.Getenv("JWT_SECRET")), authHandler.Me)
	api.POST("/checkout", auth.AuthMiddleware(os.Getenv("JWT_SECRET")), checkoutHandler.Checkout)
	api.GET("/orders", auth.AuthMiddleware(os.Getenv("JWT_SECRET")), orderHandler.ListUserOrders)
	api.GET("/orders/:id", auth.AuthMiddleware(os.Getenv("JWT_SECRET")), orderHandler.GetByID)
	api.GET("/promotions", promotionHandler.List)
	api.GET("/promotions/:id", promotionHandler.GetByID)
	api.GET("/products/cart", productHandler.Cart)
	api.GET("/products", productHandler.List)
	api.GET("/products/:id", productHandler.GetByID)
	api.GET("/categories", categoryHandler.List)
	api.GET("/platforms", platformHandler.List)
	api.GET("/regions", regionHandler.List)

	port := os.Getenv("APP_PORT")

	logger.Info("Starting server", "port", port)

	if err := router.Run(":" + port); err != nil {
		logger.Error("Server failed", "error", err)
		os.Exit(1)
	}
}
