# Project Rules — Order Service (Golang)

Dokumen ini adalah aturan main untuk AI assistant saat membantu ngoding project ini.
Baca dan ikuti aturan di sini di setiap sesi, supaya prompt tidak perlu mengulang konteks yang sama.

---

## 1. Stack & Tools

- Bahasa: Go 1.21+
- HTTP: net/http standar (SUDAH DIPUTUSKAN — jangan pakai Gin/Echo)
- Database: PostgreSQL
- Akses database: database/sql + driver pgx/pq, ditulis manual (SUDAH DIPUTUSKAN — jangan pakai GORM/ORM apa pun)
- Testing: package `testing` bawaan Go (`go test ./...`)
- Tidak ada framework tambahan kecuali disebutkan eksplisit oleh user

## 2. Struktur Folder (WAJIB DIIKUTI, jangan diubah tanpa diminta)

```
order-service/
├── cmd/
│   └── main.go
├── internal/
│   ├── handler/
│   ├── service/
│   ├── repository/
│   ├── model/
│   └── middleware/
├── migrations/
│   └── schema.sql
├── .env.example
├── go.mod
└── README.md
```

Aturan lapisan:
- `handler`: hanya terima HTTP request, parsing input, panggil service, kembalikan response. TIDAK BOLEH ada logika bisnis di sini.
- `service`: semua logika bisnis (validasi aturan, perhitungan, transaksi) ada di sini.
- `repository`: hanya query ke database. Tidak ada logika bisnis di sini.

## 3. Aturan Penulisan Kode

- Tipe data uang (price, total_amount): JANGAN pakai `float32`/`float64`. Gunakan `int64` (satuan sen/rupiah terkecil) atau library decimal. Di database gunakan `NUMERIC`/`DECIMAL`, bukan `FLOAT`.
- Semua akses database yang melibatkan lebih dari satu perubahan data (misal: buat order + kurangi stok) HARUS dibungkus dalam database transaction (`Begin`, `Commit`, `Rollback` via `defer`).
- Semua endpoint mengembalikan `Content-Type: application/json`, termasuk saat error.
- Format error konsisten di semua endpoint:
  ```json
  { "error": "insufficient stock", "detail": "product 'KAOS-01' remaining 3, requested 5" }
  ```
- Gunakan HTTP status code yang sesuai konteks: 200, 201, 204, 400, 404, 409, 500. Jangan mengembalikan 200 untuk kondisi error.
- Konfigurasi (koneksi database, port) HARUS lewat environment variable. Jangan hardcode. Jangan commit file `.env` asli (hanya `.env.example`).
- Validasi input di level service, bukan hanya di handler: qty harus > 0, price harus > 0, stock tidak boleh negatif, email harus valid.

## 4. Aturan Bisnis yang Tidak Boleh Dilanggar

- Harga dan total SELALU dihitung ulang di server dari data `products`, meskipun client mengirim harga/total di request. Data dari client untuk field ini diabaikan.
- `order_items.price_at_order` adalah snapshot harga saat pesanan dibuat — tidak boleh diambil ulang dari `products.price` setelah order tersimpan.
- Stok tidak boleh menjadi negatif. Jika stok kurang, seluruh proses pembuatan order dibatalkan (rollback), bukan hanya item yang gagal.
- Pembuatan order bersifat atomik: jika satu item gagal, tidak ada perubahan apa pun yang tersimpan (tidak ada order, tidak ada pengurangan stok).
- Transisi status order hanya boleh mengikuti alur berikut, tidak boleh mundur:
  ```
  PENDING -> PAID -> SHIPPED -> COMPLETED
       |        |
       -> CANCELLED <-
  ```
  Status COMPLETED dan CANCELLED bersifat final. Transisi yang tidak sesuai alur ini mengembalikan 409 Conflict.
- Saat status berubah menjadi CANCELLED, stok seluruh item pada order tersebut dikembalikan, juga dalam satu transaksi.
- Duplikasi `sku` produk atau `email` customer mengembalikan 409 Conflict, bukan 500.

## 5. Larangan

- Jangan membuat struktur folder baru di luar yang sudah ditentukan tanpa konfirmasi.
- Jangan menambahkan library/dependency baru tanpa disebutkan atau dikonfirmasi ke user terlebih dahulu.
- Jangan generate seluruh project sekaligus dalam satu langkah. Ikuti pemecahan task per lapisan (lihat bagian 7).
- Jangan implementasikan fitur bonus (auth/JWT, Docker, CI, React UI) kecuali diminta eksplisit — fokus ke bagian wajib dulu.
- Jangan generate unit test yang hanya "lulus" tanpa benar-benar menguji skenario yang diminta (hindari test palsu/placeholder).

## 6. Definisi Selesai (acceptance criteria) — cek ini sebelum menganggap task selesai

- [ ] Semua endpoint wajib berjalan dan sesuai format response yang ditentukan
- [ ] Total order dihitung di server, tidak percaya input client
- [ ] Stok berkurang saat order dibuat, dan tidak bisa minus
- [ ] Pembuatan order atomik (rollback total jika satu item gagal)
- [ ] Transisi status mengikuti alur yang benar, ditolak dengan 409 jika salah
- [ ] Pembatalan order mengembalikan stok
- [ ] Minimal 5 unit test sesuai daftar di spec.md, semua lulus saat `go test ./...`
- [ ] Logging request (method, path, status, durasi) dan error server berjalan
- [ ] Tidak ada kredensial/hardcoded config di kode

## 7. Cara Bekerja dengan AI (urutan prompt yang disarankan)

Jangan minta seluruh project sekaligus. Ikuti urutan ini, satu langkah per prompt:

1. Setup project skeleton (folder + go.mod + .env.example) — jika belum ada
2. Migration schema.sql sesuai spec.md
3. Model struct (Product, Customer, Order, OrderItem)
4. Repository layer: products dulu, baru customers, baru orders
5. Service layer: products & customers dulu (sederhana), baru order (paling kompleks, dengan transaksi)
6. Handler + routing
7. Middleware logging
8. Unit test per skenario di spec.md
9. Review README bersama user

Setiap AI menyelesaikan satu langkah, tunjukkan kode singkat, jelaskan alasan keputusan desain, dan tunggu konfirmasi sebelum lanjut ke langkah berikutnya.
