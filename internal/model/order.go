package model

import "time"

type OrderStatus string

const (
	StatusPending   OrderStatus = "PENDING"
	StatusPaid      OrderStatus = "PAID"
	StatusShipped   OrderStatus = "SHIPPED"
	StatusCompleted OrderStatus = "COMPLETED"
	StatusCancelled OrderStatus = "CANCELLED"
)

// TODO: implementasikan fungsi validasi transisi status di sini atau di service,
// sesuai alur di SPEC.md bagian 4:
// PENDING -> PAID, CANCELLED
// PAID -> SHIPPED, CANCELLED
// SHIPPED -> COMPLETED
// COMPLETED / CANCELLED -> final, tidak ada transisi lanjutan

type Order struct {
	ID          int64       `json:"id"`
	CustomerID  int64       `json:"customer_id"`
	Status      OrderStatus `json:"status"`
	TotalAmount int64       `json:"total_amount"`
	Items       []OrderItem `json:"items,omitempty"`
	CreatedAt   time.Time   `json:"created_at"`
}

type OrderItem struct {
	ID           int64  `json:"id,omitempty"`
	OrderID      int64  `json:"order_id,omitempty"`
	ProductID    int64  `json:"product_id"`
	ProductName  string `json:"product_name,omitempty"` // diisi saat join dengan products, lihat SPEC.md GET /orders/{id}
	Qty          int    `json:"qty"`
	PriceAtOrder int64  `json:"price_at_order"`
}

// CreateOrderItemRequest merepresentasikan item yang dikirim client saat POST /orders.
// Perhatikan: TIDAK ADA field price di sini — harga selalu diambil dari database di server,
// sesuai aturan bisnis di PROJECT_RULES.md bagian 4.
type CreateOrderItemRequest struct {
	ProductID int64 `json:"product_id"`
	Qty       int   `json:"qty"`
}

type CreateOrderRequest struct {
	CustomerID int64                     `json:"customer_id"`
	Items      []CreateOrderItemRequest  `json:"items"`
}
