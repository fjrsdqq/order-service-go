# Panduan Diskusi Teknis & Walkthrough Project: Order Service (REST API Golang)

Dokumen ini disusun sebagai bahan latihan dan acuan penjelasan teknis dalam sesi interview / *code review*. Penjelasan di bawah ini menggunakan sudut pandang pertama ("saya"), agar dapat disampaikan secara alami dan percaya diri saat menjelaskan hasil karya sendiri kepada *reviewer*.

---

## 1. Ringkasan Project

Pada project ini, **saya membangun sebuah REST API Order Service** menggunakan **Golang** untuk mengelola data Produk, Customer, dan Pemrosesan Order (Pesanan).

### Masalah Utama yang Diselesaikan
1. **Integritas Data Transaksi & Stok Produk**: Memastikan saat customer membuat pesanan multi-item, pengurangan stok produk dan pembuatan catatan pesanan terjadi secara **atomik**. Jika ada salah satu produk yang stoknya tidak cukup atau ID produk tidak valid, seluruh transaksi harus dibatalkan (*rollback* total) tanpa meninggalkan data parsial/gantung.
2. **Pencegahan Race Condition**: Menghindari kondisi di mana dua transaksi membuat pesanan secara bersamaan untuk produk dengan stok tersisa sedikit (*concurrent stock deduction*).
3. **Pencatatan Harga Historis (*Price Snapshot*)**: Menjaga integritas data keuangan pesanan agar tidak berubah meskipun harga master produk diubah di kemudian hari.

### Tech Stack yang Saya Gunakan
* **Bahasa Pemrograman**: Go 1.21+
* **HTTP Router / Server**: Standard library `net/http` (memanfaatkan fitur routing modern `http.ServeMux` bawaan Go 1.22+ untuk penanganan metode HTTP seperti `POST /orders`, `GET /products/{id}`).
* **Database**: PostgreSQL
* **Database Driver**: `pgx` (`github.com/jackc/pgx/v5/stdlib`) dipadukan dengan paket bawaan `database/sql`.
* **Arsitektur Tanpa Framework/ORM**: Saya menulis query SQL secara manual dan tidak menggunakan ORM (seperti GORM) maupun HTTP framework eksternal (seperti Gin/Echo), sesuai batasan instruksi teknis untuk menunjukkan pemahaman dasar yang kuat.

---

## 2. Struktur & Alasan Desain

Saya menerapkan pola **Clean Architecture (Layered Architecture)** dengan pemisahan tanggung jawab (*Separation of Concerns*) yang tegas ke dalam folder-folder berikut:

```text
order-service/
├── cmd/
│   └── main.go               # Entry point aplikasi, dependency injection, & routing HTTP
├── internal/
│   ├── model/                # Struct entitas domain data (Product, Customer, Order, OrderItem)
│   ├── repository/           # Layer akses database murni (SQL queries & transaction execution)
│   ├── service/              # Layer bisnis logic, validasi aturan bisnis, & orchestrator transaksi
│   ├── handler/              # Layer HTTP delivery (request parsing, response formatting, HTTP status code)
│   └── middleware/           # Middleware HTTP (logging durasi & status code)
├── migrations/
│   └── schema.sql            # Script DDL skema database PostgreSQL
├── PROJECT_RULES.md          # Aturan bisnis utama project
├── SPEC.md                   # Spesifikasi teknis API & database
├── README.md                 # Dokumentasi umum & petunjuk menjalankan
└── DISCUSSION_PREP.md        # Dokumen panduan diskusi teknis ini
```

### Kenapa Saya Memisahkannya Menjadi Handler-Service-Repository?
1. **Separation of Concerns**: Layer HTTP (`handler`) hanya peduli cara membaca JSON request dan menulis HTTP response. Layer bisnis (`service`) hanya peduli aturan bisnis (seperti validasi stok dan transisi status). Layer data (`repository`) hanya peduli cara mengeksekusi query SQL ke database.
2. **Mudah Diuji (*Testability*)**: Dengan memisahkan bisnis logic di layer `service`, saya dapat melakukan unit test secara terisolasi menggunakan *mock/stub repository* tanpa harus terkoneksi ke database nyata.

### Kenapa Saya Memilih `net/http` Standar & `database/sql` Manual (Bukan Gin/GORM)?
* **Kontrol Penuh atas Query SQL**: Pada transaksi kompleks seperti pembuatan order dan penguncian baris (`FOR UPDATE`), ORM sering kali menyembunyikan query implisit yang sulit dioptimalkan atau berisiko *deadlock*. Menggunakan `database/sql` manual menjamin query yang dieksekusi persis sesuai keinginan saya.
* **Performa & Zero Dependency**: Memakai `net/http` bawaan Go menghilangkan *overhead* dependensi eksternal, membuat biner aplikasi sangat ringan dan cepat di-compile.
* **Membuktikan Pemahaman Dasar**: Ini menunjukkan bahwa saya memahami secara mendalam cara kerja standar HTTP server, parsing JSON, pengelolaan koneksi DB, transaksi SQL, dan penanganan error idiomatik di Go tanpa bergantung pada "magic" framework.

---

## 3. Skema Database & Alasan `price_at_order`

Skema database terdiri dari 4 tabel utama:

1. `products`: Menyimpan data produk (`id`, `sku`, `name`, `price`, `stock`, `created_at`).
2. `customers`: Menyimpan data pelanggan (`id`, `name`, `email`, `created_at`).
3. `orders`: Menyimpan header pesanan (`id`, `customer_id`, `status`, `total_amount`, `created_at`).
4. `order_items`: Menyimpan rincian item pesanan (`id`, `order_id`, `product_id`, `qty`, `price_at_order`).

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

### 💡 Poin Diskusi Utama: Kenapa `price_at_order` Perlu Disimpan Terpisah di `order_items`?
> **Pertanyaan yang Sangat Sering Ditanyakan Reviewer:**  
> *"Mengapa kita harus menyimpan kolom `price_at_order` di tabel `order_items`? Kenapa tidak langsung join saja ke tabel `products` saat mau menampilkan total atau detail harga order?"*

**Jawaban Saya:**
> "Saya menyimpan `price_at_order` sebagai **Snapshot Price (Harga Historis)** pada saat transaksi terjadi.  
> Alasannya: Harga master produk di tabel `products` bersifat dinamis dan bisa berubah sewaktu-waktu di masa depan (misalnya naik dari Rp85.000 menjadi Rp100.000). Jika kita tidak menyimpan harga pada saat order dibuat, maka saat kita melakukan *audit log* atau mencetak nota pesanan lama, harga total pesanan historis akan ikut berubah dan menyebabkan Laporan Keuangan tidak cocok (*discrepancy*).  
> Dengan menyimpan `price_at_order` di `order_items`, nilai transaksi historis dijamin bersifat permanen (*immutable*)."

---

## 4. Alur Logic Pembuatan Order (Paling Detail)

Endpoint `POST /orders` adalah bagian paling krusial dan kompleks dalam aplikasi ini.

### Langkah demi Langkah Alur Pembuatan Order di `OrderService.CreateOrder`:

1. **Validasi Request Dasar**:
   * Memastikan `customer_id > 0` dan list `items` tidak kosong.
   * Memastikan setiap item memiliki `product_id > 0` dan `qty > 0`.
2. **Pengecekan Keberadaan Customer**:
   * Memanggil `customerRepo.GetByID(ctx, req.CustomerID)`. Jika customer tidak ada di DB, langsung kembalikan error `ResourceNotFoundError` (yang dirender sebagai `404 Not Found`).
3. **Memulai Database Transaction**:
   * Membuka transaksi dengan `tx, err := s.db.BeginTx(ctx, nil)`.
   * Menyiapkan `defer tx.Rollback()`. Jika ada error di tengah jalan, transaksi otomatis dibatalkan.
4. **Loop Setiap Item Pesanan (Pengecekan Stok + Penguncian Row)**:
   * Mengambil data harga dan stok produk langsung dari database menggunakan query `SELECT ... FOR UPDATE` via `orderRepo.GetProductForUpdate(ctx, tx, productID)`.
   * **Mengapa `FOR UPDATE`?** Penguncian tingkat baris (*pessimistic row locking*) mencegah *race condition* jika ada transaksi lain yang ingin memotong stok produk yang sama di waktu yang persis bersamaan.
   * Jika produk tidak ditemukan di DB, kembalikan `ResourceNotFoundError` (`404 Not Found`).
   * Jika stok tersisa kurang dari `qty` yang diminta, kembalikan `InsufficientStockError` (`400 Bad Request`).
5. **Perhitungan Total Harga di Server (Keamanan Business Logic)**:
   * Saya **tidak pernah mempercayai harga dari client**. Harga diambil murni dari hasil query database `p.Price`.
   * Menambahkan total harga: `totalAmount += p.Price * int64(itemReq.Qty)`.
6. **Pengurangan Stok Produk secara Atomik**:
   * Mengurangi stok produk di dalam transaksi: `orderRepo.UpdateProductStock(ctx, tx, p.ID, -itemReq.Qty)`.
7. **Simpan Header Order & Order Items**:
   * Memanggil `orderRepo.CreateWithItems(ctx, tx, &order, orderItems)` untuk memasukkan data ke tabel `orders` dan `order_items`.
8. **Commit Transaksi**:
   * Memanggil `tx.Commit()`. Jika commit sukses, seluruh perubahan stok dan record pesanan tersimpan secara permanen. Jika ada error sebelumnya, `defer tx.Rollback()` akan membatalkan seluruh operasi.

### Potongan Kode Asli Pembuatan Order (`internal/service/order_service.go`):

```go
func (s *OrderService) CreateOrder(ctx context.Context, req model.CreateOrderRequest) (*model.Order, error) {
	if req.CustomerID <= 0 {
		return nil, &ValidationError{Message: "customer_id must be positive"}
	}
	if len(req.Items) == 0 {
		return nil, &ValidationError{Message: "items cannot be empty"}
	}

	// 1. Cek keberadaan customer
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

	// 2. Mulai transaksi database
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback() // Rollback otomatis jika return error sebelum commit

	var totalAmount int64
	var orderItems []model.OrderItem

	// 3. Iterasi tiap item, kunci baris produk (FOR UPDATE), cek stok & hitung total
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

		// Potong stok produk di dalam transaksi
		if err := s.orderRepo.UpdateProductStock(ctx, tx, p.ID, -itemReq.Qty); err != nil {
			return nil, err
		}
	}

	order := model.Order{
		CustomerID:  req.CustomerID,
		Status:      model.StatusPending,
		TotalAmount: totalAmount,
	}

	// 4. Insert order & order_items
	if err := s.orderRepo.CreateWithItems(ctx, tx, &order, orderItems); err != nil {
		return nil, err
	}

	// 5. Commit transaksi jika semua sukses
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("failed to commit transaction: %w", err)
	}

	return &order, nil
}
```

---

## 5. Alur Transisi Status Order

Perubahan status order dikelola melalui endpoint `PATCH /orders/{id}/status`.

### Diagram & Aturan Transisi Status
Sesuai aturan bisnis di `PROJECT_RULES.md`, alur transisi status adalah mesin status berarah (*State Machine*):

```text
       ┌───────────┐
       │  PENDING  │
       └─────┬─────┘
             │
      ┌──────┴──────┐
      ▼             ▼
┌───────────┐ ┌───────────┐
│   PAID    │ │ CANCELLED │ (Terminal)
└─────┬─────┘ └───────────┘
      │             ▲
      ├─────────────┘
      ▼
┌───────────┐
│  SHIPPED  │
└─────┬─────┘
      ▼
┌───────────┐
│ COMPLETED │ (Terminal)
└───────────┘
```

1. `PENDING` $\rightarrow$ `PAID` atau `CANCELLED`
2. `PAID` $\rightarrow$ `SHIPPED` atau `CANCELLED`
3. `SHIPPED` $\rightarrow$ `COMPLETED`
4. Status `COMPLETED` dan `CANCELLED` adalah **status terminal (final)**. Tidak bisa diubah ke status mana pun lagi.
5. Transisi tidak boleh berjalan mundur (misal `SHIPPED` $\rightarrow$ `PAID` disatroni/ditolak).

### Pemulihan Stok Atomik Saat `CANCELLED`
Jika status order diubah menjadi `CANCELLED` (baik dari `PENDING` maupun `PAID`), aplikasi harus mengembalikan stok seluruh produk yang dipesan secara atomik di dalam database transaction:

```go
if newStatus == model.StatusCancelled {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to begin tx: %w", err)
	}
	defer tx.Rollback()

	// 1. Ambil daftar item yang dipesan
	items, err := s.orderRepo.GetOrderItems(ctx, tx, id)
	if err != nil {
		return nil, err
	}

	// 2. Kembalikan stok setiap produk (+qty)
	for _, item := range items {
		if err := s.orderRepo.UpdateProductStock(ctx, tx, item.ProductID, item.Qty); err != nil {
			return nil, err
		}
	}

	// 3. Update status order menjadi CANCELLED
	if err := s.orderRepo.UpdateStatus(ctx, tx, id, newStatus); err != nil {
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("failed to commit tx: %w", err)
	}
}
```

---

## 6. Penanganan Error & Status Code

Saya menerapkan format error JSON yang seragam untuk seluruh endpoint:

```json
{
  "error": "ringkasan error singkat",
  "detail": "rincian pesan error pendukung"
}
```

### Tabel Pemetaan Error ke HTTP Status Code

| HTTP Status Code | Jenis Error | Contoh Skenario |
|------------------|-------------|-----------------|
| **`400 Bad Request`** | `ValidationError`<br>`InsufficientStockError` | JSON body tidak valid, `price <= 0`, `qty <= 0`, stok produk kurang. |
| **`404 Not Found`** | `ResourceNotFoundError`<br>`ErrNotFound` | ID produk/customer/order tidak ditemukan di database. |
| **`409 Conflict`** | `ErrDuplicateSKU`<br>`ErrDuplicateEmail`<br>`StatusTransitionError` | SKU produk sudah ada, Email customer sudah terdaftar, transisi status ilegal (misal `SHIPPED` -> `PAID`). |
| **`500 Internal Server Error`** | Error Sistem Tak Terduga | Gagal koneksi database, komit transaksi SQL gagal. |

### 💡 Poin Keputusan Desain: Kenapa Resource Tidak Ada Mengembalikan `404` (Bukan `400`)?
> **Alasan Keputusan:**  
> Pada `POST /orders`, jika client mengisikan `customer_id: 9999` atau `product_id: 9999`, nilai `9999` secara tipe data dan format sintaksis sudah **valid** sebagai integer positif.  
> Namun, resource target dengan ID tersebut **tidak ditemukan di database server**. Oleh karena itu, sesuai standar REST API idiomatik, status code yang tepat adalah **`404 Not Found`** (bukan `400 Bad Request`), karena masalahnya terletak pada ketersediaan resource (*resource non-existence*), bukan kesalahan format sintaksis request body.

---

## 7. Ringkasan Unit Test

Saya membuat 5 skenario unit test wajib di `internal/service/order_service_test.go` untuk memvalidasi bisnis logic tanpa bergantung pada database fisik:

| Nama Unit Test | Skenario yang Dites | Hasil Asersi / Validasi |
|----------------|---------------------|-------------------------|
| `TestCreateOrder_Success_TotalCalculatedCorrectly` | Pembuatan order sukses dengan 2 item berbeda. | Memastikan `total_amount` dihitung tepat di server (`(75.000*2) + (75.000*1) = 225.000`) dan stok kedua produk berkurang dengan benar. |
| `TestCreateOrder_Fails_InsufficientStock` | Pembuatan order saat kuantitas pesanan melebihi stok yang ada. | Memastikan mengembalikan `InsufficientStockError` dengan detail sisa stok dan kuantitas yang diminta. |
| `TestCreateOrder_StockUnchangedAfterFailure` | Memastikan sifat *atomicity* & *invariant state* saat pembuatan order gagal. | Memastikan stok produk di memori tetap utuh (tidak terpotong parsial) ketika pembuatan order mengalami error. |
| `TestUpdateOrderStatus_RejectsInvalidTransition` | Percobaan transisi status yang dilarang (misal `SHIPPED` $\rightarrow$ `PAID` atau `COMPLETED` $\rightarrow$ `CANCELLED`). | Memastikan fungsi `IsValidTransition` mengembalikan `false` dan menolak transisi ilegal. |
| `TestGetOrder_ReturnsNotFoundForMissingResource` | Pencarian order berdasarkan ID yang tidak ada di database (`9999`). | Memastikan mengembalikan error `repository.ErrNotFound`. |

---

## 8. Ringkasan Manual Testing yang Sudah Dilakukan

Seluruh pengujian integrasi manual dilakukan menggunakan perintah `curl` terhadap server yang berjalan di `http://localhost:8080`:

| Endpoint | Skenario Testing | Curl Request | Expected Result | Actual Result | Status |
|----------|------------------|--------------|-----------------|---------------|--------|
| `POST /products` | Create produk valid | `curl -i -X POST ... -d '{"sku":"KAOS-01","name":"Kaos Polos","price":85000,"stock":15}'` | `201 Created` | `201 Created` | ✅ Sesuai |
| `POST /products` | Validasi SKU kosong | `curl -i -X POST ... -d '{"sku":"","name":"Topi","price":50000,"stock":10}'` | `400 Bad Request` | `400 Bad Request` | ✅ Sesuai |
| `POST /products` | Validasi Price $\le$ 0 | `curl -i -X POST ... -d '{"sku":"TOPI-01","name":"Topi","price":0,"stock":10}'` | `400 Bad Request` | `400 Bad Request` | ✅ Sesuai |
| `POST /products` | Duplikasi SKU | `curl -i -X POST ... -d '{"sku":"KAOS-01","name":"Kaos Duplikat","price":85000,"stock":5}'` | `409 Conflict` | `409 Conflict` | ✅ Sesuai |
| `POST /customers` | Create customer valid | `curl -i -X POST ... -d '{"name":"Budi","email":"budi@example.com"}'` | `201 Created` | `201 Created` | ✅ Sesuai |
| `POST /orders` | Order valid 1 item | `curl -i -X POST ... -d '{"customer_id":1,"items":[{"product_id":1,"qty":1}]}'` | `201 Created` | `201 Created` | ✅ Sesuai |
| `POST /orders` | Customer ID 9999 (tidak ada) | `curl -i -X POST ... -d '{"customer_id":9999,"items":[{"product_id":1,"qty":1}]}'` | `404 Not Found` | `404 Not Found` | ✅ Sesuai |
| `POST /orders` | Product ID 9999 (tidak ada) | `curl -i -X POST ... -d '{"customer_id":1,"items":[{"product_id":9999,"qty":1}]}'` | `404 Not Found` | `404 Not Found` | ✅ Sesuai |
| `POST /orders` | Multi-item atomicity test (Item-2 stok 99999) | `curl -i -X POST ... -d '{"customer_id":1,"items":[{"product_id":1,"qty":1},{"product_id":1,"qty":99999}]}'` | `400 Bad Request` (Stok item 1 tidak boleh terpotong) | `400 Bad Request` (Stok item 1 terverifikasi utuh di DB) | ✅ Sesuai |
| `GET /orders/{id}` | Cek detail order & nama produk | `curl -i http://localhost:8080/orders/1` | `200 OK` (dengan field `product_name`) | `200 OK` (memiliki `product_name`) | ✅ Sesuai |
| `PATCH /orders/{id}/status` | Transisi status `PENDING` $\rightarrow$ `CANCELLED` | `curl -i -X PATCH ... -d '{"status":"CANCELLED"}'` | `200 OK` (stok produk dikembalikan) | `200 OK` (stok produk kembali bertambah) | ✅ Sesuai |

---

## 9. Asumsi yang Diambil

Berikut adalah asumsi teknis yang saya ambil selama pengerjaan project beserta alasannya:

1. **Format Mata Uang Rupiah Utuh (`int64`)**:
   * *Asumsi*: Semua nilai uang (`price`, `total_amount`, `price_at_order`) direpresentasikan sebagai integer rupiah utuh tanpa pecahan sen.
   * *Alasan*: Menghindari masalah kehilangan presisi matematika *floating point* (`float64`) yang berisiko pada aplikasi finansial. Di tingkat database, dipetakan ke `NUMERIC(12,2)` dan dikonversi via SQL casting `price::BIGINT`.
2. **Resource Tidak Ada Mengembalikan `404 Not Found`**:
   * *Asumsi*: Jika `customer_id` atau `product_id` tidak ada di database saat `POST /orders`, handler merespons `404 Not Found`.
   * *Alasan*: Membedakan kesalahan format payload request (yang menghasilkan `400 Bad Request`) dengan ketiadaan entitas data di database.
3. **Penguncian Baris Pessimistis (`SELECT ... FOR UPDATE`)**:
   * *Asumsi*: Penguncian baris pada tabel `products` saat pembuatan order diperlukan untuk mencegah *race condition*.
   * *Alasan*: Menjamin bahwa dua order bersamaan yang membeli produk yang sama akan mengantre secara berurutan (*serialized access*) dalam memotong stok.
4. **Pembatalan Order Mengembalikan Stok Sepenuhnya**:
   * *Asumsi*: Perubahan status order menjadi `CANCELLED` mengembalikan seluruh stok barang yang ada pada order tersebut.
   * *Alasan*: Mengatur agar barang yang batal dibeli langsung siap dijual kembali ke pelanggan lain.

---

## 10. Kemungkinan Pertanyaan Sesi Diskusi & Draft Jawaban

Berikut adalah 12 pertanyaan teknis yang paling mungkin diajukan oleh reviewer saat sesi diskusi / wawancara, lengkap dengan strategi jawabannya:

---

### Q1: Mengapa Anda tidak menggunakan ORM seperti GORM dan memilih `database/sql` manual?
> **Jawaban:**  
> "Saya memilih `database/sql` manual karena ingin memiliki kontrol penuh dan transparansi terhadap query SQL yang dieksekusi, terutama pada operasi kritis seperti transaksi order multi-item dan penguncian baris `FOR UPDATE`. ORM sering kali menambahkan *query overhead* implisit yang sulit dideteksi. Dengan query manual, saya bisa memastikan transaksi berjalan efisien, aman dari race condition, dan tanpa dependensi eksternal yang tidak diperlukan."

---

### Q2: Bagaimana Anda menangani kondisi *race condition* jika ada 100 user membeli produk yang stoknya tersisa 1 secara bersamaan?
> **Jawaban:**  
> "Saya menanganinya dengan dua lapisan keamanan:  
> Pertama, di tingkat database transaksi, saya menggunakan query `SELECT ... FOR UPDATE` saat mengambil data produk. Ini melakukan *pessimistic row locking*, sehingga transaksi lain yang mencoba membaca produk yang sama harus menunggu sampai transaksi pertama selesai (*commit* atau *rollback*).  
> Kedua, di skema database, tabel `products` memiliki *constraint* `CHECK (stock >= 0)`. Jika ada kasus ekstrem yang lolos, database PostgreSQL akan secara otomatis menolak update yang membuat stok menjadi negatif."

---

### Q3: Kenapa `price_at_order` disimpan di tabel `order_items`, bukankah itu redundan dengan `products.price`?
> **Jawaban:**  
> "`price_at_order` bukan redundansi, melainkan *Price Snapshot* (harga historis). Harga produk di tabel master `products` bisa berubah naik atau turun kapan saja. Jika kita hanya mengandalkan JOIN ke tabel `products`, maka harga order historis tahun lalu akan ikut berubah mengikuti harga saat ini, yang akan merusak laporan keuangan dan audit pesanan. `price_at_order` memastikan nilai transaksi historis bersifat permanen (*immutable*)."

---

### Q4: Mengapa Anda menggunakan `int64` untuk harga dan bukan `float64`?
> **Jawaban:**  
> "Dalam pemrograman sistem keuangan, penggunaan `float64` sangat dihindari karena sifat representasi biner *floating point* (IEEE 754) yang menyebabkan masalah *rounding error* atau hilangnya presisi desimal (misalnya `0.1 + 0.2 = 0.30000000000000004`). Menggunakan `int64` (rupiah utuh) menjamin perhitungan aritmatika persis 100% tanpa ada pembulatan yang salah."

---

### Q5: Jelaskan bagaimana mekanisme *Rollback* bekerja jika pembuatan order dengan 3 item gagal pada item ke-3!
> **Jawaban:**  
> "Ketika metode `CreateOrder` dipanggil, saya membuka transaksi database dengan `tx, err := s.db.BeginTx(ctx, nil)` dan memasang `defer tx.Rollback()`.  
> Pada item 1 dan item 2, stok di memori transaksi database memang dipotong. Namun, ketika iterasi mencapai item ke-3 dan mendeteksi stok tidak cukup, fungsi langsung mengembalikan error (`return nil, &InsufficientStockError{...}`).  
> Karena fungsi return dengan error sebelum mencapai baris `tx.Commit()`, maka instruksi `defer tx.Rollback()` akan dieksekusi secara otomatis oleh Go. PostgreSQL akan membatalkan seluruh perubahan yang dilakukan di item 1 dan 2, sehingga stok produk 1 dan 2 kembali utuh seperti sebelum transaksi dimulai (*atomic rollback*)."

---

### Q6: Kenapa Anda memilih status HTTP `404 Not Found` ketika `customer_id` tidak ditemukan saat `POST /orders`, bukan `400 Bad Request`?
> **Jawaban:**  
> "Karena secara sintaksis dan tipe data, angka `customer_id` yang dikirimkan client sudah valid sebagai integer positif (tidak melanggar format JSON request). Masalahnya adalah entitas target (*resource*) dengan ID tersebut tidak wujud di database. Mengembalikan `404 Not Found` lebih informatif dan sesuai dengan kaidah REST API untuk menyatakan bahwa *resource referensi tidak ditemukan*."

---

### Q7: Bagaimana struktur arsitektur project ini diatur dan apa keuntungannya?
> **Jawaban:**  
> "Project ini menggunakan pola *Layered Architecture*: `Handler` $\rightarrow$ `Service` $\rightarrow$ `Repository`.  
> Keuntungannya adalah *Separation of Concerns*. Handler hanya mengurusi HTTP/JSON, Service mengurusi logika bisnis & transaksi, dan Repository mengurusi query database. Selain itu, arsitektur ini membuat kode sangat mudah diuji (*testable*) karena Service dapat diuji menggunakan *mock repository* tanpa butuh database fisik."

---

### Q8: Apa fungsi dari Middleware Logging yang Anda buat?
> **Jawaban:**  
> "Middleware Logging bertugas mengepit (*intercept*) setiap request HTTP yang masuk. Middleware mencatat HTTP Method, URL Path, HTTP Status Code yang dihasilkan, serta durasi eksekusi request. Jika server merespons dengan status `500 Internal Server Error`, middleware juga akan mencatat *alert log* khusus agar tim developer dapat segera mengetahui terjadinya kegagalan pada sistem server."

---

### Q9: Mengapa Anda membuat `mock` repository di file unit test `order_service_test.go`?
> **Jawaban:**  
> "Saya membuat *mock/stub repository* berbasis memori agar unit test dapat berjalan secara independen, deterministik, dan sangat cepat tanpa ketergantungan pada koneksi database PostgreSQL fisik. Ini memungkinkan unit test dijalankan di lingkungan *Continuous Integration (CI)* mana pun dengan cepat."

---

### Q10: Bagaimana aplikasi menangani pembatalan order (`CANCELLED`)?
> **Jawaban:**  
> "Saat status order diubah menjadi `CANCELLED` melalui `PATCH /orders/{id}/status`, `OrderService` akan membuka transaksi database, membaca seluruh item barang dalam order tersebut, lalu menambahkan kembali kuantitas barang ke stok master produk (`UPDATE products SET stock = stock + $1`). Setelah stok berhasil dikembalikan, barulah status order diubah menjadi `CANCELLED` dan transaksi di-commit."

---

### Q11: Mengapa Anda tidak mempercayai harga produk yang dikirim dari client saat `POST /orders`?
> **Jawaban:**  
> "Mempercayai data harga dari client adalah celah keamanan yang sangat berbahaya (*security vulnerability*). Client bisa saja mengubah payload JSON dengan manipulasi harga (misalnya mengubah harga produk dari Rp85.000 menjadi Rp1). Oleh karena itu, endpoint `POST /orders` hanya menerima `product_id` dan `qty`, sedangkan harga produk wajib diambil langsung secara independen dari database server."

---

### Q12: Bagaimana aplikasi memastikan transisi status order tidak berjalan acak atau mundur?
> **Jawaban:**  
> "Saya membuat fungsi validator `IsValidTransition(from, to model.OrderStatus)` di layer service yang menerapkan aturan *State Machine*. Fungsi ini memeriksa apakah transisi dari status lama ke status baru diizinkan (misal `PENDING` $\rightarrow$ `PAID`). Jika ada request yang mencoba mengubah status secara ilegal (misal `SHIPPED` $\rightarrow$ `PENDING`), fungsi mengembalikan `StatusTransitionError` yang langsung direspon sebagai `409 Conflict` oleh handler."

---

### Summary Penutup
Dokumen panduan ini mencakup seluruh aspek penting dari desain, arsitektur, keamanan transaksi, hingga strategi wawancara teknis untuk project **Order Service**. Dokumen ini siap digunakan sebagai acuan diskusi teknis dengan reviewer! 🚀
