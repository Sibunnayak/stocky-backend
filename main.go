package main

import (
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"

	"github.com/Sibunnayak/stocky-assignment/db"
	"github.com/Sibunnayak/stocky-assignment/internal/handler"
	"github.com/Sibunnayak/stocky-assignment/internal/helper"
	"github.com/Sibunnayak/stocky-assignment/internal/middleware"
	"go.uber.org/zap"
)

func main() {
	// Load environment variables
	if err := godotenv.Load(); err != nil {
		log.Println("⚠️  No .env file found, reading environment from system")
	}

	// Setup Zap logger
	logger, _ := zap.NewProduction()
	defer func() { _ = logger.Sync() }()
	sugar := logger.Sugar()
	sugar.Info("🚀 Starting Stocky backend...")

	// Initialize Snowflake ID generator
	if err := helper.InitSnowflake(); err != nil {
		sugar.Fatalw("❌ Failed to initialize Snowflake", "error", err)
	}

	// Connect to PostgreSQL
	db.Connect()

	r := gin.New()
	r.Use(gin.Recovery())
	r.Use(middleware.LoggerMiddleware())

	api := r.Group("/api")
	{
		// Normal user routes
		handler.RegisterUserRoutes(api)  // no role restriction
		handler.RegisterStockRoutes(api) // public

		// Admin-only routes
		adminAPI := api.Group("/")
		adminAPI.Use(middleware.JWTAuthMiddleware("admin"))
		{
			handler.AdminRoutes(adminAPI)
		}

		// Routes accessible by both admin and user
		bothRolesAPI := api.Group("/")
		bothRolesAPI.Use(middleware.JWTAuthMiddleware("user", "admin"))
		{
			handler.RegisterSharedRoutes(bothRolesAPI)
		}
	}

	// Get port
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	sugar.Infof("✅ Server running on port %s", port)
	if err := r.Run(":" + port); err != nil {
		sugar.Fatalw("Failed to start server", "error", err)
	}
}
