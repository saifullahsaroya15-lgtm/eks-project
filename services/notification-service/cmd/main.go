package main

import (
	"fmt"
	"notification-service/internal/handler"
	"notification-service/internal/service"
	"notification-service/pkg/config"

	"github.com/gin-gonic/gin"
)

func main() {
	svc := service.NewNotificationService()
	h := handler.NewNotificationHandler(svc)

	r := gin.Default()

	r.GET("/health", h.Health)
	r.POST("/notify", h.SendNotification)

	port := config.GetEnv("PORT", "8080")
	fmt.Printf("Notification Service running on port %s\n", port)
	r.Run(":" + port)
}
