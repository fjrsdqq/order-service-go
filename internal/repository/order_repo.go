package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"order-service/internal/model"
)

type DBExecutor interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

type OrderRepository struct {
	db *sql.DB
}

func NewOrderRepository(db *sql.DB) *OrderRepository {
	return &OrderRepository{db: db}
}

func (r *OrderRepository) getExec(tx *sql.Tx) DBExecutor {
	if tx != nil {
		return tx
	}
	return r.db
}

func (r *OrderRepository) CreateWithItems(ctx context.Context, tx *sql.Tx, order *model.Order, items []model.OrderItem) error {
	exec := r.getExec(tx)

	orderQuery := `
		INSERT INTO orders (customer_id, status, total_amount)
		VALUES ($1, $2, $3)
		RETURNING id, created_at
	`
	err := exec.QueryRowContext(ctx, orderQuery, order.CustomerID, order.Status, order.TotalAmount).
		Scan(&order.ID, &order.CreatedAt)
	if err != nil {
		return fmt.Errorf("failed to insert order: %w", err)
	}

	itemQuery := `
		INSERT INTO order_items (order_id, product_id, qty, price_at_order)
		VALUES ($1, $2, $3, $4)
		RETURNING id
	`
	for i := range items {
		items[i].OrderID = order.ID
		err := exec.QueryRowContext(ctx, itemQuery, items[i].OrderID, items[i].ProductID, items[i].Qty, items[i].PriceAtOrder).
			Scan(&items[i].ID)
		if err != nil {
			return fmt.Errorf("failed to insert order item (product_id %d): %w", items[i].ProductID, err)
		}
	}

	order.Items = items
	return nil
}

func (r *OrderRepository) GetByID(ctx context.Context, id int64) (*model.Order, error) {
	orderQuery := `
		SELECT id, customer_id, status, total_amount::BIGINT, created_at
		FROM orders
		WHERE id = $1
	`
	var order model.Order
	err := r.db.QueryRowContext(ctx, orderQuery, id).
		Scan(&order.ID, &order.CustomerID, &order.Status, &order.TotalAmount, &order.CreatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("failed to get order: %w", err)
	}

	itemsQuery := `
		SELECT oi.id, oi.order_id, oi.product_id, p.name, oi.qty, oi.price_at_order::BIGINT
		FROM order_items oi
		JOIN products p ON oi.product_id = p.id
		WHERE oi.order_id = $1
		ORDER BY oi.id ASC
	`
	rows, err := r.db.QueryContext(ctx, itemsQuery, id)
	if err != nil {
		return nil, fmt.Errorf("failed to query order items: %w", err)
	}
	defer rows.Close()

	var items []model.OrderItem
	for rows.Next() {
		var item model.OrderItem
		if err := rows.Scan(&item.ID, &item.OrderID, &item.ProductID, &item.ProductName, &item.Qty, &item.PriceAtOrder); err != nil {
			return nil, fmt.Errorf("failed to scan order item: %w", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows error: %w", err)
	}

	if items == nil {
		items = []model.OrderItem{}
	}
	order.Items = items

	return &order, nil
}

func (r *OrderRepository) List(ctx context.Context, customerID int64, status model.OrderStatus, page, limit int) ([]model.Order, int, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	}
	offset := (page - 1) * limit

	var whereClauses []string
	var args []interface{}
	paramIdx := 1

	if customerID > 0 {
		whereClauses = append(whereClauses, fmt.Sprintf("customer_id = $%d", paramIdx))
		args = append(args, customerID)
		paramIdx++
	}

	if status != "" {
		whereClauses = append(whereClauses, fmt.Sprintf("status = $%d", paramIdx))
		args = append(args, string(status))
		paramIdx++
	}

	whereStmt := ""
	if len(whereClauses) > 0 {
		whereStmt = "WHERE " + strings.Join(whereClauses, " AND ")
	}

	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM orders %s", whereStmt)
	var total int
	err := r.db.QueryRowContext(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to count orders: %w", err)
	}

	listArgs := append([]interface{}{}, args...)
	listQuery := fmt.Sprintf(`
		SELECT id, customer_id, status, total_amount::BIGINT, created_at
		FROM orders
		%s
		ORDER BY id DESC
		LIMIT $%d OFFSET $%d
	`, whereStmt, paramIdx, paramIdx+1)
	listArgs = append(listArgs, limit, offset)

	rows, err := r.db.QueryContext(ctx, listQuery, listArgs...)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to list orders: %w", err)
	}
	defer rows.Close()

	var orders []model.Order
	for rows.Next() {
		var o model.Order
		if err := rows.Scan(&o.ID, &o.CustomerID, &o.Status, &o.TotalAmount, &o.CreatedAt); err != nil {
			return nil, 0, fmt.Errorf("failed to scan order: %w", err)
		}
		orders = append(orders, o)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("rows error: %w", err)
	}

	if orders == nil {
		orders = []model.Order{}
	}

	return orders, total, nil
}

func (r *OrderRepository) UpdateStatus(ctx context.Context, tx *sql.Tx, id int64, newStatus model.OrderStatus) error {
	exec := r.getExec(tx)
	query := `
		UPDATE orders
		SET status = $1
		WHERE id = $2
	`
	res, err := exec.ExecContext(ctx, query, string(newStatus), id)
	if err != nil {
		return fmt.Errorf("failed to update order status: %w", err)
	}
	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}
	if rowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *OrderRepository) GetProductForUpdate(ctx context.Context, tx *sql.Tx, productID int64) (*model.Product, error) {
	exec := r.getExec(tx)
	query := `
		SELECT id, sku, name, price::BIGINT, stock, created_at
		FROM products
		WHERE id = $1
		FOR UPDATE
	`
	var p model.Product
	err := exec.QueryRowContext(ctx, query, productID).
		Scan(&p.ID, &p.SKU, &p.Name, &p.Price, &p.Stock, &p.CreatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("failed to get product for update: %w", err)
	}
	return &p, nil
}

func (r *OrderRepository) UpdateProductStock(ctx context.Context, tx *sql.Tx, productID int64, amount int) error {
	exec := r.getExec(tx)
	query := `
		UPDATE products
		SET stock = stock + $1
		WHERE id = $2
	`
	res, err := exec.ExecContext(ctx, query, amount, productID)
	if err != nil {
		return fmt.Errorf("failed to update product stock: %w", err)
	}
	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}
	if rowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *OrderRepository) GetOrderItems(ctx context.Context, tx *sql.Tx, orderID int64) ([]model.OrderItem, error) {
	exec := r.getExec(tx)
	query := `
		SELECT id, order_id, product_id, qty, price_at_order::BIGINT
		FROM order_items
		WHERE order_id = $1
	`
	rows, err := exec.QueryContext(ctx, query, orderID)
	if err != nil {
		return nil, fmt.Errorf("failed to query order items: %w", err)
	}
	defer rows.Close()

	var items []model.OrderItem
	for rows.Next() {
		var item model.OrderItem
		if err := rows.Scan(&item.ID, &item.OrderID, &item.ProductID, &item.Qty, &item.PriceAtOrder); err != nil {
			return nil, fmt.Errorf("failed to scan order item: %w", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows error: %w", err)
	}
	return items, nil
}
