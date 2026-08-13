package service

import (
	"context"
	"strings"

	"order-service/internal/model"
	"order-service/internal/repository"
)

type ProductService struct {
	repo *repository.ProductRepository
}

func NewProductService(repo *repository.ProductRepository) *ProductService {
	return &ProductService{repo: repo}
}

func (s *ProductService) Create(ctx context.Context, product *model.Product) error {
	product.SKU = strings.TrimSpace(product.SKU)
	product.Name = strings.TrimSpace(product.Name)

	if product.SKU == "" {
		return &ValidationError{Message: "sku is required"}
	}
	if product.Name == "" {
		return &ValidationError{Message: "name is required"}
	}
	if product.Price <= 0 {
		return &ValidationError{Message: "price must be greater than 0"}
	}
	if product.Stock < 0 {
		return &ValidationError{Message: "stock cannot be negative"}
	}

	return s.repo.Create(ctx, product)
}

func (s *ProductService) GetByID(ctx context.Context, id int64) (*model.Product, error) {
	if id <= 0 {
		return nil, &ValidationError{Message: "id must be positive"}
	}
	return s.repo.GetByID(ctx, id)
}

func (s *ProductService) List(ctx context.Context, page, limit int, search string) ([]model.Product, int, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	}
	return s.repo.List(ctx, page, limit, strings.TrimSpace(search))
}

func (s *ProductService) Update(ctx context.Context, id int64, name string, price int64, stock int) (*model.Product, error) {
	if id <= 0 {
		return nil, &ValidationError{Message: "id must be positive"}
	}
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, &ValidationError{Message: "name is required"}
	}
	if price <= 0 {
		return nil, &ValidationError{Message: "price must be greater than 0"}
	}
	if stock < 0 {
		return nil, &ValidationError{Message: "stock cannot be negative"}
	}
	return s.repo.Update(ctx, id, name, price, stock)
}
