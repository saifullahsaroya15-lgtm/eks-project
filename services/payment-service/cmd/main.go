package main

import (
	"fmt"
	"payment-service/internal/handler"
	"payment-service/internal/service"
	"payment-service/pkg/config"

	"github.com/gin-gonic/gin"
)

func main() {
	// Dependencies
	svc := service.NewPaymentService()
	h := handler.NewPaymentHandler(svc)

	// Router
	r := gin.Default()

	// Routes
	r.GET("/health", h.Health)
	r.POST("/payments", h.ProcessPayment)

	// Server
	port := config.GetEnv("PORT", "8080")
	fmt.Printf("Payment Service running on port %s\n", port)
	r.Run(":" + port)
}
