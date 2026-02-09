package main

import (
	"fmt"
	"product-service/internal/handler"
	"product-service/internal/service"
	"product-service/pkg/config"

	"github.com/gin-gonic/gin"
)

func main() {
	// Dependencies
	svc := service.NewProductService()
	h := handler.NewProductHandler(svc)

	// Router
	r := gin.Default()

	// Routes
	r.GET("/health", h.Health)
	r.GET("/products", h.GetProducts)
	r.GET("/products/:id", h.GetProduct)

	// Server
	port := config.GetEnv("PORT", "8080")
	fmt.Printf("Product Service running on port %s\n", port)
	r.Run(":" + port)
}
