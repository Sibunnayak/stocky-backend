package main

import (
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"github.com/sirupsen/logrus"

	"github.com/Sibunnayak/stocky-assignment/db"
	"github.com/Sibunnayak/stocky-assignment/internal/handler"
	"github.com/Sibunnayak/stocky-assignment/internal/helper"
	"github.com/Sibunnayak/stocky-assignment/internal/job"
	"github.com/Sibunnayak/stocky-assignment/internal/middleware"
	"github.com/Sibunnayak/stocky-assignment/internal/service"
)

func main() {
	// Load environment variables
	if err := godotenv.Load(); err != nil {
		log.Println("⚠️  No .env file found, reading environment from system")
	}
	logger := logrus.New()
	logger.SetOutput(os.Stdout)
	logger.SetLevel(logrus.InfoLevel)
	logger.SetFormatter(&logrus.TextFormatter{
		FullTimestamp: true,
		ForceColors:   true,
	})
	handler.SetLogger(logger)
	helper.SetLogger(logger)
	job.SetLogger(logger)
	service.SetLogger(logger)
	middleware.SetLogger(logger)

	logger.Info("🚀 Starting Stocky backend...")

	// Initialize Snowflake ID generator
	if err := helper.InitSnowflake(); err != nil {
		logger.WithError(err).Fatal("❌ Failed to initialize Snowflake")
	}

	// Connect to PostgreSQL
	db.Connect()
	logger.Info("📦 Database connected successfully")

	// Setup Gin
	r := gin.New()
	r.Use(gin.Recovery())
	r.Use(middleware.LoggerMiddleware())

	api := r.Group("/api")
	{
		// Normal user routes
		handler.RegisterUserRoutes(api)
		handler.RegisterStockRoutes(api)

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

	logger.WithField("port", port).Info("✅ Server running")

	// Start server
	if err := r.Run(":" + port); err != nil {
		logger.WithError(err).Fatal("❌ Failed to start server")
	}
}
