package main

import (
	"fmt"
	"order-service/internal/handler"
	"order-service/internal/service"
	"order-service/pkg/config"

	"github.com/gin-gonic/gin"
)

func main() {
	svc := service.NewOrderService()
	h := handler.NewOrderHandler(svc)

	r := gin.Default()

	r.GET("/health", h.Health)
	r.GET("/orders", h.GetOrders)
	r.POST("/orders", h.CreateOrder)
	r.GET("/orders/:id", h.GetOrder)

	port := config.GetEnv("PORT", "8080")
	fmt.Printf("Order Service running on port %s\n", port)
	r.Run(":" + port)
}
