package main

import (
	"auth-service/internal/handler"
	"auth-service/internal/service"
	"auth-service/pkg/config"
	"fmt"

	"github.com/gin-gonic/gin"
)

func main() {
	// Initialize dependencies
	authService := service.NewAuthService()
	authHandler := handler.NewAuthHandler(authService)

	// Setup Router
	r := gin.Default()

	// Routes
	r.GET("/health", authHandler.Health)
	r.POST("/login", authHandler.Login)
	r.POST("/verify", authHandler.Verify)

	// Server
	port := config.GetEnv("PORT", "8080")
	fmt.Printf("Auth Service running on port %s\n", port)
	r.Run(":" + port)
}
