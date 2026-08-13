package service

import (
	"context"
	"net/mail"
	"strings"

	"order-service/internal/model"
	"order-service/internal/repository"
)

type CustomerService struct {
	repo *repository.CustomerRepository
}

func NewCustomerService(repo *repository.CustomerRepository) *CustomerService {
	return &CustomerService{repo: repo}
}

func (s *CustomerService) Create(ctx context.Context, customer *model.Customer) error {
	customer.Name = strings.TrimSpace(customer.Name)
	customer.Email = strings.TrimSpace(customer.Email)

	if customer.Name == "" {
		return &ValidationError{Message: "name is required"}
	}
	if customer.Email == "" {
		return &ValidationError{Message: "email is required"}
	}

	if _, err := mail.ParseAddress(customer.Email); err != nil {
		return &ValidationError{Message: "invalid email format"}
	}

	return s.repo.Create(ctx, customer)
}

func (s *CustomerService) GetByID(ctx context.Context, id int64) (*model.Customer, error) {
	if id <= 0 {
		return nil, &ValidationError{Message: "id must be positive"}
	}
	return s.repo.GetByID(ctx, id)
}
