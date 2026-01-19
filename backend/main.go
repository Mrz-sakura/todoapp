package main

import (
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"kanban-backend/config"
	"kanban-backend/handlers"
	"kanban-backend/middleware"
)

func main() {
	// Initialize database
	config.InitDB()

	// Create Gin router
	r := gin.Default()

	// Apply CORS middleware
	r.Use(middleware.CORS())

	// API routes
	api := r.Group("/api")
	{
		api.GET("/tasks", handlers.GetTasks)
		api.POST("/tasks", handlers.CreateTask)
		api.PUT("/tasks/:id", handlers.UpdateTask)
		api.DELETE("/tasks/:id", handlers.DeleteTask)
		api.PUT("/tasks/:id/move", handlers.MoveTask)
		api.PUT("/tasks/reorder", handlers.ReorderTasks)
	}

	// Health check
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "healthy"})
	})

	// Get port from environment or default to 8080
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Server starting on port %s", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
