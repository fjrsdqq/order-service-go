package model

import "time"

type Product struct {
	ID        int64     `json:"id"`
	SKU       string    `json:"sku"`
	Name      string    `json:"name"`
	Price     int64     `json:"price"` // simpan dalam satuan rupiah utuh (bukan float), lihat PROJECT_RULES.md bagian 3
	Stock     int       `json:"stock"`
	CreatedAt time.Time `json:"created_at"`
}
