package main

import (
	"log"
	"os"

	"okblog/ai/pkg/database"
	"okblog/ai/pkg/handler"
	"okblog/ai/pkg/service"

	"github.com/gin-gonic/gin"
)

func main() {
	// Initialize database connections
	mysql, err := database.NewMySQLClient()
	if err != nil {
		log.Fatalf("Failed to connect to MySQL: %v", err)
	}
	defer mysql.Close()

	valkey, err := database.NewValkeyClient()
	if err != nil {
		log.Fatalf("Failed to connect to Valkey: %v", err)
	}
	defer valkey.Close()

	// Initialize AI service
	aiService, err := service.NewAIService()
	if err != nil {
		log.Fatalf("Failed to initialize AI service: %v", err)
	}

	// Initialize Gin router
	r := gin.Default()

	// Health check endpoint
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status":  "ok",
			"service": "okblog-ai",
		})
	})

	// Initialize handlers
	summarizeHandler := handler.NewSummarizeHandler(mysql, valkey, aiService)

	// API routes
	api := r.Group("/api/ai")
	{
		api.GET("/summarize", summarizeHandler.Summarize)
	}

	// Get port from environment or use default
	port := getEnvOrDefault("GIN_PORT", "3003")

	log.Printf("Starting AI service on port %s", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

func getEnvOrDefault(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
