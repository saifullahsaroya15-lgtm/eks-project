package service

import (
	"errors"
	"product-service/internal/model"
)

type ProductService struct {
	products []model.Product
}

func NewProductService() *ProductService {
	// Mock database
	return &ProductService{
		products: []model.Product{
			{ID: "1", Name: "Laptop", Price: 999.99, Stock: 50},
			{ID: "2", Name: "Smartphone", Price: 499.99, Stock: 100},
			{ID: "3", Name: "Headphones", Price: 99.99, Stock: 200},
		},
	}
}

func (s *ProductService) GetAll() []model.Product {
	return s.products
}

func (s *ProductService) GetByID(id string) (*model.Product, error) {
	for _, p := range s.products {
		if p.ID == id {
			return &p, nil
		}
	}
	return nil, errors.New("product not found")
}
