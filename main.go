package main

import (
	"live-be/config"
	"live-be/routes"
	"live-be/utils"
	"log"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func main() {
	// Load environment variables
	config.LoadEnv()

	// Initialize MongoDB
	config.ConnectDB()

	// Create database indexes
	if err := config.CreateIndexes(); err != nil {
		log.Printf("Warning: Failed to create indexes: %v", err)
	}

	// Initialize Razorpay
	config.InitRazorpay()

	// Initialize MediaMTX
	config.InitMediaMTX()

	// Check MediaMTX health
	if err := config.MediaMTX.HealthCheck(); err != nil {
		log.Printf("Warning: MediaMTX health check failed: %v", err)
		log.Println("Please ensure MediaMTX server is running")
	} else {
		log.Println("MediaMTX server is healthy and ready")
	}

	// Initialize Gin router
	r := gin.Default()

	// Global panic recovery middleware
	r.Use(gin.CustomRecovery(utils.HandlePanic))

	// Request ID middleware for tracking
	r.Use(func(c *gin.Context) {
		// Generate a unique request ID and set in context
		requestID := utils.GenerateRequestID()
		c.Set("request_id", requestID)
		c.Next()
	})

	// CORS middleware
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"*"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"*"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	// Setup routes
	routes.SetupRoutes(r)

	// Start server
	log.Printf("Server starting on port %s", config.AppConfig.Port)
	r.Run(":" + config.AppConfig.Port)
}
