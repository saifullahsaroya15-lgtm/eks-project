package service

import (
	"errors"
	"order-service/internal/model"
	"time"

	"github.com/google/uuid"
)

type OrderService struct {
	orders []model.Order
}

func NewOrderService() *OrderService {
	return &OrderService{
		orders: []model.Order{},
	}
}

func (s *OrderService) CreateOrder(order model.Order) (*model.Order, error) {
	order.ID = uuid.New().String()
	order.Status = "PENDING"
	order.CreatedAt = time.Now()

	s.orders = append(s.orders, order)
	return &order, nil
}

func (s *OrderService) GetOrder(id string) (*model.Order, error) {
	for _, o := range s.orders {
		if o.ID == id {
			return &o, nil
		}
	}
	return nil, errors.New("order not found")
}

func (s *OrderService) GetAllOrders() []model.Order {
	return s.orders
}
