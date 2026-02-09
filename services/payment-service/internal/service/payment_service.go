package service

import (
	"fmt"
	"math/rand"
	"payment-service/internal/model"
	"time"
)

type PaymentService struct{}

func NewPaymentService() *PaymentService {
	return &PaymentService{}
}

func (s *PaymentService) ProcessPayment(req *model.PaymentRequest) (*model.PaymentResponse, error) {
	if req.Amount <= 0 {
		return &model.PaymentResponse{
			Status: "failed",
			Reason: "Invalid amount",
		}, nil
	}

	// Simulate random failure
	if rand.Intn(100) < 10 { // 10% failure rate
		return &model.PaymentResponse{
			Status: "failed",
			Reason: "Insufficient funds",
		}, nil
	}

	return &model.PaymentResponse{
		Status:        "success",
		TransactionID: fmt.Sprintf("txn_%d", time.Now().UnixNano()),
		OrderID:       req.OrderID,
	}, nil
}
