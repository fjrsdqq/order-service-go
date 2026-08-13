# Spec — Order Service

Dokumen referensi teknis: skema database, endpoint, dan contoh request/response.
AI assistant harus mengikuti spec ini persis, tidak menebak struktur sendiri.

---

## 1. Skema Database (PostgreSQL)

```sql
CREATE TABLE products (
    id SERIAL PRIMARY KEY,
    sku VARCHAR(50) UNIQUE NOT NULL,
    name VARCHAR(255) NOT NULL,
    price NUMERIC(12,2) NOT NULL CHECK (price > 0),
    stock INTEGER NOT NULL DEFAULT 0 CHECK (stock >= 0),
    created_at TIMESTAMP NOT NULL DEFAULT now()
);

CREATE TABLE customers (
    id SERIAL PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    email VARCHAR(255) UNIQUE NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT now()
);

CREATE TABLE orders (
    id SERIAL PRIMARY KEY,
    customer_id INTEGER NOT NULL REFERENCES customers(id),
    status VARCHAR(20) NOT NULL DEFAULT 'PENDING',
    total_amount NUMERIC(12,2) NOT NULL DEFAULT 0,
    created_at TIMESTAMP NOT NULL DEFAULT now()
);

CREATE TABLE order_items (
    id SERIAL PRIMARY KEY,
    order_id INTEGER NOT NULL REFERENCES orders(id),
    product_id INTEGER NOT NULL REFERENCES products(id),
    qty INTEGER NOT NULL CHECK (qty > 0),
    price_at_order NUMERIC(12,2) NOT NULL
);
```

Catatan:
- `price_at_order` adalah snapshot harga produk pada saat order dibuat — tidak berubah meskipun `products.price` berubah kemudian.
- `status` valid values: `PENDING`, `PAID`, `SHIPPED`, `COMPLETED`, `CANCELLED`.

---

## 2. Daftar Endpoint

| Method | Endpoint | Keterangan |
|---|---|---|
| POST | /products | Buat produk |
| GET | /products | Daftar produk (pagination + search) |
| GET | /products/{id} | Detail produk |
| PUT | /products/{id} | Ubah name, price, stock |
| POST | /customers | Buat customer |
| POST | /orders | Buat pesanan |
| GET | /orders/{id} | Detail pesanan + items |
| GET | /orders | Daftar pesanan (filter customer_id, status) |
| PATCH | /orders/{id}/status | Ubah status pesanan |

---

## 3. Contoh Request/Response

### POST /products
Request:
```json
{ "sku": "KAOS-01", "name": "Kaos Polos Hitam", "price": 75000, "stock": 20 }
```
Response 201:
```json
{ "id": 1, "sku": "KAOS-01", "name": "Kaos Polos Hitam", "price": 75000, "stock": 20, "created_at": "2026-08-13T10:00:00Z" }
```
Error validasi (400):
```json
{ "error": "invalid input", "detail": "price must be greater than 0" }
```

### GET /products?page=1&limit=10&q=kaos
Aturan wajib:
- `page` dan `limit` adalah query parameter opsional. Default: `page=1`, `limit=10`.
- `q` adalah pencarian nama produk (partial match, case-insensitive), opsional.
- Response WAJIB menyertakan metadata total data (bukan cuma list produk), supaya client tahu total halaman.

Response 200:
```json
{
  "data": [ { "id": 1, "sku": "KAOS-01", "name": "Kaos Polos Hitam", "price": 75000, "stock": 20 } ],
  "meta": { "page": 1, "limit": 10, "total": 1 }
}
```
Response saat `page`/`limit` tidak valid (misal negatif atau bukan angka) → 400:
```json
{ "error": "invalid query parameter", "detail": "limit must be a positive integer" }
```

### POST /orders
Request:
```json
{
  "customer_id": 1,
  "items": [
    { "product_id": 10, "qty": 2 },
    { "product_id": 15, "qty": 1 }
  ]
}
```
Response 201:
```json
{
  "id": 5,
  "customer_id": 1,
  "status": "PENDING",
  "total_amount": 225000,
  "items": [
    { "product_id": 10, "qty": 2, "price_at_order": 75000 },
    { "product_id": 15, "qty": 1, "price_at_order": 75000 }
  ],
  "created_at": "2026-08-13T10:05:00Z"
}
```
Error stok kurang (400):
```json
{ "error": "insufficient stock", "detail": "product 'KAOS-01' remaining 3, requested 5" }
```
Error produk/customer tidak ditemukan (404):
```json
{ "error": "product not found", "detail": "product with id 99 does not exist" }
```

### GET /orders?customer_id=1&status=PENDING
Aturan wajib:
- `customer_id` dan `status` adalah query parameter opsional, bisa dipakai sendiri-sendiri atau bersamaan.
- Kalau tidak ada parameter sama sekali → kembalikan semua order (pertimbangkan tambah pagination juga agar konsisten dengan GET /products, opsional tapi disarankan).
- Kalau `status` yang dikirim bukan salah satu dari PENDING/PAID/SHIPPED/COMPLETED/CANCELLED → 400.

Response 200:
```json
{
  "data": [
    { "id": 5, "customer_id": 1, "status": "PENDING", "total_amount": 225000, "created_at": "2026-08-13T10:05:00Z" }
  ],
  "meta": { "total": 1 }
}
```
Response saat status filter tidak valid (400):
```json
{ "error": "invalid query parameter", "detail": "status must be one of PENDING, PAID, SHIPPED, COMPLETED, CANCELLED" }
```

### GET /orders/{id}
Response WAJIB menyertakan daftar item lengkap dengan nama produk dan harga saat pemesanan, bukan cuma product_id.

Response 200:
```json
{
  "id": 5,
  "customer_id": 1,
  "status": "PENDING",
  "total_amount": 225000,
  "items": [
    { "product_id": 10, "product_name": "Kaos Polos Hitam", "qty": 2, "price_at_order": 75000, "subtotal": 150000 },
    { "product_id": 15, "product_name": "Topi", "qty": 1, "price_at_order": 75000, "subtotal": 75000 }
  ],
  "created_at": "2026-08-13T10:05:00Z"
}
```
Response tidak ditemukan (404):
```json
{ "error": "order not found", "detail": "order with id 999 does not exist" }
```

### PATCH /orders/{id}/status
Request:
```json
{ "status": "PAID" }
```
Response 200:
```json
{ "id": 5, "status": "PAID" }
```
Error transisi invalid (409):
```json
{ "error": "invalid status transition", "detail": "cannot transition from SHIPPED to PAID" }
```

---

## 4. Aturan Transisi Status

```
PENDING   -> PAID, CANCELLED
PAID      -> SHIPPED, CANCELLED
SHIPPED   -> COMPLETED
COMPLETED -> (final, tidak ada transisi lanjutan)
CANCELLED -> (final, tidak ada transisi lanjutan)
```

---

## 5. Skenario Unit Test Wajib (minimal 5)

1. Buat pesanan berhasil → total dihitung benar sesuai `price_at_order`
2. Buat pesanan gagal karena stok salah satu produk kurang → response 400 dengan detail produk & sisa stok
3. Setelah skenario #2 gagal, stok produk tidak berubah sama sekali (menguji atomicity)
4. Transisi status tidak valid (misal SHIPPED -> PAID) ditolak dengan 409
5. Request ke resource yang tidak ada (misal GET /orders/9999) mengembalikan 404

---

## 6. Keputusan Teknis

Sudah difinalkan:
- [x] HTTP router: **net/http standar** (bukan Gin/Echo) — dipilih agar semua alur eksplisit dan mudah dijelaskan
- [x] Akses DB: **database/sql manual** (bukan GORM) — dipilih agar semua query eksplisit, tidak ada "magic" ORM
- [x] Produk/customer tidak ditemukan saat create order → **404 Not Found**, bukan 400. Alasan: `product_id`/`customer_id` yang dikirim valid secara format (angka), tapi resource yang direferensikan memang tidak ada — ini konsisten dengan makna 404 di endpoint lain (mis. GET /products/{id}). 400 dipakai khusus untuk kesalahan format/isi input, bukan referensi yang tidak ditemukan.

Semua keputusan teknis sudah final. Tidak ada lagi yang perlu dikonfirmasi sebelum mulai coding.
