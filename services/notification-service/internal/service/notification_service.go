package service

import (
	"fmt"
	"notification-service/internal/model"
)

type NotificationService struct{}

func NewNotificationService() *NotificationService {
	return &NotificationService{}
}

func (s *NotificationService) SendNotification(req model.NotificationRequest) error {
	// Log notification (simulating sending)
	fmt.Printf("Sending %s to User %s: %s\n", req.Type, req.UserID, req.Message)
	return nil
}
