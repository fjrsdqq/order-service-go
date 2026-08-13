# Order Service

Backend REST API untuk pengelolaan produk, customer, dan pesanan.
Dikerjakan sebagai studi kasus teknis — Junior Developer, Track A (Golang).

## Stack

- Go 1.21+
- net/http standar (tanpa framework HTTP eksternal)
- PostgreSQL, akses via database/sql + pgx (manual query SQL, tanpa ORM)

## Cara Menjalankan

```bash
# 1. Copy dan isi environment variable
cp .env.example .env

# 2. Buat database, lalu jalankan migration
psql -U postgres -d order_service -f migrations/schema.sql

# 3. Install dependency
go mod tidy

# 4. Jalankan aplikasi
go run cmd/main.go

# 5. Jalankan unit test
go test ./...
```

## Asumsi Design & Keputusan Teknis

- Produk/customer tidak ditemukan saat POST /orders → response 404 Not Found, bukan 400 Bad Request. Alasan: ID valid secara format tetapi referensi resource target tidak ada di database.
- Tipe data harga (`price`, `total_amount`, `price_at_order`) disimpan sebagai integer (`int64`) rupiah utuh untuk menghindari kehilangan presisi desimal floating point (`float64`).
- Database menggunakan `NUMERIC(12,2)` dan dipetakan ke `int64` di aplikasi via SQL casting (`price::BIGINT`).
- Pembuatan pesanan bersifat atomik dengan database transaction (`*sql.Tx`) dan row locking (`FOR UPDATE`) untuk mencegah *race condition* stok saat concurrent order.
- Pembatalan pesanan (`CANCELLED`) mengembalikan stok seluruh produk terkait dalam satu transaksi database.

## Status Pengerjaan

- [x] Repository Layer (Products, Customers, Orders)
- [x] Service Layer (Product Service, Customer Service, Order Service dengan Transaksi & Validasi Stok)
- [x] Handler & Routing Layer (`net/http` Standar Mux)
- [x] Middleware Logging (Duration, HTTP Status Code, Server Error 500)
- [x] 5 Skenario Unit Test Wajib di `order_service_test.go`
- [x] Bonus Frontend React (Single Page Product Catalog & Order Creation Form)

## Cara Menjalankan Bonus Frontend (React.js)

Aplikasi React disimpan di folder `/frontend`. Frontend memanggil backend REST API secara otomatis melalui proxy Vite di `http://localhost:8080`.

```bash
# 1. Masuk ke folder frontend
cd frontend

# 2. Install dependensi React (jika belum)
npm install

# 3. Jalankan server dev React (port 3000)
npm run dev
```

Buka browser di `http://localhost:3000` untuk berinteraksi dengan antarmuka React.

