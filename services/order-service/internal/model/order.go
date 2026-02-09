package model

import "time"

type Order struct {
	ID        string    `json:"id"`
	ProductID string    `json:"product_id"`
	Quantity  int       `json:"quantity"`
	Status    string    `json:"status"` // PENDING, PAID, SHIPPED
	CreatedAt time.Time `json:"created_at"`
}
