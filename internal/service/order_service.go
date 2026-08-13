package service

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"order-service/internal/model"
	"order-service/internal/repository"
)

type OrderService struct {
	db           *sql.DB
	orderRepo    *repository.OrderRepository
	customerRepo *repository.CustomerRepository
	productRepo  *repository.ProductRepository
}

func NewOrderService(
	db *sql.DB,
	orderRepo *repository.OrderRepository,
	customerRepo *repository.CustomerRepository,
	productRepo *repository.ProductRepository,
) *OrderService {
	return &OrderService{
		db:           db,
		orderRepo:    orderRepo,
		customerRepo: customerRepo,
		productRepo:  productRepo,
	}
}

func IsValidTransition(from, to model.OrderStatus) bool {
	switch from {
	case model.StatusPending:
		return to == model.StatusPaid || to == model.StatusCancelled
	case model.StatusPaid:
		return to == model.StatusShipped || to == model.StatusCancelled
	case model.StatusShipped:
		return to == model.StatusCompleted
	case model.StatusCompleted, model.StatusCancelled:
		return false
	default:
		return false
	}
}

func (s *OrderService) CreateOrder(ctx context.Context, req model.CreateOrderRequest) (*model.Order, error) {
	if req.CustomerID <= 0 {
		return nil, &ValidationError{Message: "customer_id must be positive"}
	}
	if len(req.Items) == 0 {
		return nil, &ValidationError{Message: "items cannot be empty"}
	}

	_, err := s.customerRepo.GetByID(ctx, req.CustomerID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, &ResourceNotFoundError{Resource: "customer", ID: req.CustomerID}
		}
		return nil, err
	}

	for _, item := range req.Items {
		if item.ProductID <= 0 {
			return nil, &ValidationError{Message: "product_id must be positive"}
		}
		if item.Qty <= 0 {
			return nil, &ValidationError{Message: "qty must be greater than 0"}
		}
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	var totalAmount int64
	var orderItems []model.OrderItem

	for _, itemReq := range req.Items {
		p, err := s.orderRepo.GetProductForUpdate(ctx, tx, itemReq.ProductID)
		if err != nil {
			if errors.Is(err, repository.ErrNotFound) {
				return nil, &ResourceNotFoundError{Resource: "product", ID: itemReq.ProductID}
			}
			return nil, err
		}

		if p.Stock < itemReq.Qty {
			return nil, &InsufficientStockError{
				ProductSKU: p.SKU,
				Remaining:  p.Stock,
				Requested:  itemReq.Qty,
			}
		}

		totalAmount += p.Price * int64(itemReq.Qty)
		orderItems = append(orderItems, model.OrderItem{
			ProductID:    p.ID,
			ProductName:  p.Name,
			Qty:          itemReq.Qty,
			PriceAtOrder: p.Price,
		})

		if err := s.orderRepo.UpdateProductStock(ctx, tx, p.ID, -itemReq.Qty); err != nil {
			return nil, err
		}
	}

	order := model.Order{
		CustomerID:  req.CustomerID,
		Status:      model.StatusPending,
		TotalAmount: totalAmount,
	}

	if err := s.orderRepo.CreateWithItems(ctx, tx, &order, orderItems); err != nil {
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("failed to commit transaction: %w", err)
	}

	return &order, nil
}

func (s *OrderService) GetByID(ctx context.Context, id int64) (*model.Order, error) {
	if id <= 0 {
		return nil, &ValidationError{Message: "id must be positive"}
	}
	order, err := s.orderRepo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, &ResourceNotFoundError{Resource: "order", ID: id}
		}
		return nil, err
	}
	return order, nil
}

func (s *OrderService) List(ctx context.Context, customerID int64, status model.OrderStatus, page, limit int) ([]model.Order, int, error) {
	if status != "" {
		switch status {
		case model.StatusPending, model.StatusPaid, model.StatusShipped, model.StatusCompleted, model.StatusCancelled:
		default:
			return nil, 0, &ValidationError{Message: "status must be one of PENDING, PAID, SHIPPED, COMPLETED, CANCELLED"}
		}
	}
	return s.orderRepo.List(ctx, customerID, status, page, limit)
}

func (s *OrderService) UpdateOrderStatus(ctx context.Context, id int64, newStatus model.OrderStatus) (*model.Order, error) {
	if id <= 0 {
		return nil, &ValidationError{Message: "id must be positive"}
	}

	switch newStatus {
	case model.StatusPending, model.StatusPaid, model.StatusShipped, model.StatusCompleted, model.StatusCancelled:
	default:
		return nil, &ValidationError{Message: "status must be one of PENDING, PAID, SHIPPED, COMPLETED, CANCELLED"}
	}

	order, err := s.orderRepo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, &ResourceNotFoundError{Resource: "order", ID: id}
		}
		return nil, err
	}

	if !IsValidTransition(order.Status, newStatus) {
		return nil, &StatusTransitionError{From: order.Status, To: newStatus}
	}

	if newStatus == model.StatusCancelled {
		tx, err := s.db.BeginTx(ctx, nil)
		if err != nil {
			return nil, fmt.Errorf("failed to begin tx: %w", err)
		}
		defer tx.Rollback()

		items, err := s.orderRepo.GetOrderItems(ctx, tx, id)
		if err != nil {
			return nil, err
		}

		for _, item := range items {
			if err := s.orderRepo.UpdateProductStock(ctx, tx, item.ProductID, item.Qty); err != nil {
				return nil, err
			}
		}

		if err := s.orderRepo.UpdateStatus(ctx, tx, id, newStatus); err != nil {
			return nil, err
		}

		if err := tx.Commit(); err != nil {
			return nil, fmt.Errorf("failed to commit tx: %w", err)
		}
	} else {
		if err := s.orderRepo.UpdateStatus(ctx, nil, id, newStatus); err != nil {
			return nil, err
		}
	}

	order.Status = newStatus
	return order, nil
}
