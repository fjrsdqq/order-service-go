package service

import (
	"errors"
	"fmt"

	"order-service/internal/model"
	"order-service/internal/repository"
)

var (
	ErrNotFound          = repository.ErrNotFound
	ErrDuplicateSKU      = repository.ErrDuplicateSKU
	ErrDuplicateEmail    = repository.ErrDuplicateEmail
	ErrInvalidInput      = errors.New("invalid input")
	ErrInvalidTransition = errors.New("invalid status transition")
)


type InsufficientStockError struct {
	ProductSKU string
	Remaining  int
	Requested  int
}

func (e *InsufficientStockError) Error() string {
	return fmt.Sprintf("product '%s' remaining %d, requested %d", e.ProductSKU, e.Remaining, e.Requested)
}

type ResourceNotFoundError struct {
	Resource string
	ID       int64
}

func (e *ResourceNotFoundError) Error() string {
	return fmt.Sprintf("%s with id %d does not exist", e.Resource, e.ID)
}

type StatusTransitionError struct {
	From model.OrderStatus
	To   model.OrderStatus
}

func (e *StatusTransitionError) Error() string {
	return fmt.Sprintf("cannot transition from %s to %s", e.From, e.To)
}

type ValidationError struct {
	Message string
}

func (e *ValidationError) Error() string {
	return e.Message
}
