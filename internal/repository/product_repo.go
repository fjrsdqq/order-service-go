package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5/pgconn"
	"order-service/internal/model"
)

type ProductRepository struct {
	db *sql.DB
}

func NewProductRepository(db *sql.DB) *ProductRepository {
	return &ProductRepository{db: db}
}

func (r *ProductRepository) Create(ctx context.Context, product *model.Product) error {
	query := `
		INSERT INTO products (sku, name, price, stock)
		VALUES ($1, $2, $3, $4)
		RETURNING id, created_at
	`
	err := r.db.QueryRowContext(ctx, query, product.SKU, product.Name, product.Price, product.Stock).
		Scan(&product.ID, &product.CreatedAt)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return ErrDuplicateSKU
		}
		if strings.Contains(err.Error(), "23505") || strings.Contains(err.Error(), "unique constraint") || strings.Contains(err.Error(), "products_sku_key") {
			return ErrDuplicateSKU
		}
		return fmt.Errorf("failed to create product: %w", err)
	}
	return nil
}

func (r *ProductRepository) GetByID(ctx context.Context, id int64) (*model.Product, error) {
	query := `
		SELECT id, sku, name, price::BIGINT, stock, created_at
		FROM products
		WHERE id = $1
	`
	var p model.Product
	err := r.db.QueryRowContext(ctx, query, id).
		Scan(&p.ID, &p.SKU, &p.Name, &p.Price, &p.Stock, &p.CreatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("failed to get product by id: %w", err)
	}
	return &p, nil
}

func (r *ProductRepository) List(ctx context.Context, page, limit int, search string) ([]model.Product, int, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	}
	offset := (page - 1) * limit

	var countQuery string
	var listQuery string
	var countArgs []interface{}
	var listArgs []interface{}

	if search != "" {
		pattern := "%" + strings.ToLower(search) + "%"
		countQuery = `SELECT COUNT(*) FROM products WHERE LOWER(name) LIKE $1`
		countArgs = append(countArgs, pattern)

		listQuery = `
			SELECT id, sku, name, price::BIGINT, stock, created_at
			FROM products
			WHERE LOWER(name) LIKE $1
			ORDER BY id ASC
			LIMIT $2 OFFSET $3
		`
		listArgs = append(listArgs, pattern, limit, offset)
	} else {
		countQuery = `SELECT COUNT(*) FROM products`
		listQuery = `
			SELECT id, sku, name, price::BIGINT, stock, created_at
			FROM products
			ORDER BY id ASC
			LIMIT $1 OFFSET $2
		`
		listArgs = append(listArgs, limit, offset)
	}

	var total int
	err := r.db.QueryRowContext(ctx, countQuery, countArgs...).Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to count products: %w", err)
	}

	rows, err := r.db.QueryContext(ctx, listQuery, listArgs...)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to list products: %w", err)
	}
	defer rows.Close()

	var products []model.Product
	for rows.Next() {
		var p model.Product
		if err := rows.Scan(&p.ID, &p.SKU, &p.Name, &p.Price, &p.Stock, &p.CreatedAt); err != nil {
			return nil, 0, fmt.Errorf("failed to scan product: %w", err)
		}
		products = append(products, p)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("rows error: %w", err)
	}

	if products == nil {
		products = []model.Product{}
	}

	return products, total, nil
}

func (r *ProductRepository) Update(ctx context.Context, id int64, name string, price int64, stock int) (*model.Product, error) {
	query := `
		UPDATE products
		SET name = $1, price = $2, stock = $3
		WHERE id = $4
		RETURNING id, sku, name, price::BIGINT, stock, created_at
	`
	var p model.Product
	err := r.db.QueryRowContext(ctx, query, name, price, stock, id).
		Scan(&p.ID, &p.SKU, &p.Name, &p.Price, &p.Stock, &p.CreatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("failed to update product: %w", err)
	}
	return &p, nil
}
