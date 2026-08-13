# Alur Prompt di Antigravity — Order Service

Panduan ini berisi urutan prompt yang bisa langsung dipakai (copy-paste, sesuaikan bila perlu).
Kerjakan SATU LANGKAH per prompt. Jangan lompat ke langkah berikutnya sebelum:
1. Baca kode yang dihasilkan AI
2. Pahami logikanya (siap-siap ditanya di sesi diskusi)
3. Tes manual kalau perlu (misal jalankan `go run cmd/main.go` atau `go test ./...`)

Sebelum mulai, pastikan `PROJECT_RULES.md` dan `SPEC.md` sudah ada di root project —
Antigravity biasanya otomatis membaca file ini sebagai konteks, tapi kalau tidak,
sertakan referensinya manual di prompt (sudah saya masukkan di tiap prompt di bawah).

---

## Langkah 0 — Cek project sudah termuat

**Prompt:**
```
Tolong baca PROJECT_RULES.md dan SPEC.md di root project ini, lalu ringkas
dalam 3-4 kalimat: stack yang dipakai, struktur layer, dan aturan bisnis
paling penting yang tidak boleh dilanggar. Ini untuk memastikan kamu paham
konteks sebelum kita mulai coding bertahap.
```
Tujuan: memastikan AI benar-benar membaca dan paham dua file itu sebelum lanjut, bukan menebak sendiri.

---

## Langkah 1 — Repository layer: Products

**Prompt:**
```
Isi file internal/repository/product_repo.go.

Buat struct ProductRepository yang menerima koneksi database (*sql.DB atau
pool pgx, sesuaikan dengan yang sudah ada di project) sebagai dependency.

Fungsi yang dibutuhkan:
- Create(ctx, product) — insert produk baru, kembalikan error khusus kalau
  sku sudah ada (unique violation), supaya bisa dipetakan jadi 409 di handler
- GetByID(ctx, id) — return produk atau error not-found kalau tidak ada
- List(ctx, page, limit, search) — dengan pagination dan pencarian nama
  (ILIKE), sekaligus return total count untuk metadata
- Update(ctx, id, name, price, stock) — update partial

Layer ini HANYA query database, tidak ada validasi bisnis (itu nanti di
service layer). Ikuti struct Product di internal/model/product.go apa adanya,
jangan ubah strukturnya.
```

---

## Langkah 2 — Repository layer: Customers

**Prompt:**
```
Isi file internal/repository/customer_repo.go dengan pola yang sama seperti
product_repo.go yang barusan dibuat.

Fungsi yang dibutuhkan:
- Create(ctx, customer) — kembalikan error khusus kalau email sudah ada
- GetByID(ctx, id) — return customer atau error not-found

Ikuti struct Customer di internal/model/customer.go.
```

---

## Langkah 3 — Repository layer: Orders (paling kompleks)

**Prompt:**
```
Isi file internal/repository/order_repo.go.

Fungsi yang dibutuhkan:
- CreateWithItems(ctx, tx, order, items) — menerima transaction (bukan buka
  transaksi sendiri, karena transaksi dikontrol dari service layer), insert
  ke tabel orders dan order_items sekaligus
- GetByID(ctx, id) — return order lengkap dengan items DAN nama produk
  (JOIN ke tabel products), sesuai contoh response di SPEC.md bagian
  "GET /orders/{id}"
- List(ctx, customerID, status, page, limit) — filter opsional, sesuai
  SPEC.md bagian "GET /orders"
- UpdateStatus(ctx, tx, id, newStatus) — juga menerima transaction dari
  luar (dipakai khusus untuk kasus CANCELLED yang perlu rollback stok
  sekaligus)

Perhatikan: fungsi yang menerima parameter `tx` artinya transaksi
dikontrol dari service layer, bukan dibuka sendiri di sini. Ini penting
untuk memenuhi aturan atomicity di PROJECT_RULES.md bagian 4.
```

---

## Langkah 4 — Service layer: Products & Customers (yang sederhana dulu)

**Prompt:**
```
Isi file internal/service/product_service.go dan internal/service/customer_service.go.

Untuk product_service.go:
- Validasi: sku & name wajib diisi, price > 0, stock >= 0
- Panggil ProductRepository, teruskan error duplikat sku sebagai error
  bertipe khusus (misal ErrDuplicateSKU) supaya gampang dipetakan ke 409
  di handler nanti

Untuk customer_service.go:
- Validasi: name wajib, email harus format valid (pakai regex sederhana
  atau net/mail)
- Error duplikat email juga sebagai error bertipe khusus

Definisikan error-error khusus ini (ErrDuplicateSKU, ErrDuplicateEmail,
ErrNotFound, dst) di tempat yang masuk akal (bisa file terpisah
internal/service/errors.go) supaya konsisten dipakai di semua service,
termasuk order_service.go nanti.
```

---

## Langkah 5 — Service layer: Orders (INTI dari case study, paling perlu direview pelan-pelan)

**Prompt:**
```
Isi file internal/service/order_service.go. Ini bagian paling penting,
tolong ikuti persis alur di PROJECT_RULES.md bagian 4 dan SPEC.md bagian 5.

Fungsi CreateOrder(ctx, request):
1. Mulai database transaction
2. Untuk tiap item di request.Items:
   - Ambil data produk terkini dari database (dalam transaction yang sama)
   - Kalau produk tidak ditemukan -> rollback, return ErrProductNotFound
   - Kalau stock produk < qty yang diminta -> rollback, return error
     insufficient stock yang menyertakan sku produk dan sisa stok
3. Kalau semua item lolos pengecekan:
   - Hitung total_amount = jumlah (qty x harga saat ini) semua item
   - Simpan order dengan status PENDING
   - Simpan order_items dengan price_at_order = harga produk SAAT INI
     (bukan dari input client)
   - Kurangi stock tiap produk sejumlah qty
4. Commit transaction, return order yang baru dibuat lengkap dengan items

Fungsi UpdateOrderStatus(ctx, orderID, newStatus):
1. Ambil order saat ini
2. Cek transisi status valid sesuai peta di SPEC.md bagian 4 (PENDING->PAID/
   CANCELLED, PAID->SHIPPED/CANCELLED, SHIPPED->COMPLETED, COMPLETED dan
   CANCELLED final). Kalau tidak valid, return ErrInvalidTransition
3. Kalau newStatus == CANCELLED: mulai transaction, kembalikan stock semua
   order_items ke tabel products, update status, commit — semua dalam satu
   transaction
4. Transisi lain: update status saja

PENTING: jangan percaya harga/total dari client sama sekali, semua dihitung
ulang dari database. Setelah selesai, jelaskan singkat ke saya bagaimana
kamu memastikan bagian ini atomik.
```

Setelah AI selesai, **baca ulang pelan-pelan** bagian transaksinya — ini yang paling akan ditanya di sesi diskusi.

---

## Langkah 6 — Handler + Routing

**Prompt:**
```
Isi internal/handler/product_handler.go, customer_handler.go, dan
order_handler.go. Lalu update cmd/main.go untuk mendaftarkan semua route
sesuai daftar endpoint di SPEC.md bagian 2.

Aturan handler:
- Hanya parsing request (JSON body, query params, path params), panggil
  service, format response. Tidak ada logika bisnis di sini.
- Semua response Content-Type: application/json
- Petakan error dari service ke status code yang benar:
  - ErrNotFound -> 404
  - ErrDuplicateSKU / ErrDuplicateEmail -> 409
  - ErrInvalidTransition -> 409
  - error insufficient stock / validasi input -> 400
  - error lain yang tidak dikenali -> 500, dan log error-nya
- Format error body konsisten sesuai contoh di PROJECT_RULES.md bagian 3

Gunakan routing bawaan net/http (Go 1.22+ method-based routing kalau versi
Go mendukung, atau pattern manual kalau tidak). Sesuaikan dengan yang sudah
ada di cmd/main.go.
```

---

## Langkah 7 — Middleware Logging

**Prompt:**
```
Isi internal/middleware/logging.go. Buat middleware yang mencatat untuk
setiap request: method, path, status code, dan durasi proses. Juga catat
secara terpisah setiap kali terjadi error tingkat server (500).

Pasang middleware ini di cmd/main.go supaya berlaku untuk semua route.
```

---

## Langkah 8 — Unit Test

**Prompt:**
```
Isi internal/service/order_service_test.go dengan 5 skenario berikut
(sudah tercantum sebagai TODO di file ini), sesuai SPEC.md bagian 5:

1. TestCreateOrder_Success_TotalCalculatedCorrectly
2. TestCreateOrder_Fails_InsufficientStock
3. TestCreateOrder_StockUnchangedAfterFailure
4. TestUpdateOrderStatus_RejectsInvalidTransition
5. TestGetOrder_ReturnsNotFoundForMissingResource

Gunakan pendekatan yang membuat test bisa dijalankan berulang tanpa efek
samping (misal test database terpisah, atau wrap tiap test dalam transaction
yang di-rollback di akhir). Pastikan test ini benar-benar menguji perilaku,
bukan sekadar lulus tanpa makna. Setelah selesai, jalankan `go test ./...`
dan tunjukkan hasilnya ke saya.
```

Setelah ini, **jalankan sendiri** `go test ./...` untuk verifikasi manual — jangan cuma percaya laporan AI.

---

## Langkah 9 — Review Manual + README

**Prompt:**
```
Baca ulang seluruh kode di internal/service/order_service.go dan
internal/handler/order_handler.go. Buatkan daftar poin (bullet list) yang
menjelaskan, per baris-baris penting: apa yang dilakukan dan kenapa
ditulis seperti itu. Saya akan pakai ini untuk latihan menjelaskan kode
di sesi diskusi.
```

Lalu **isi README.md manual** (bukan lewat AI, supaya benar-benar dari pemahaman sendiri):
- Bagian "Asumsi" — sudah ada 2 poin, tambahkan kalau ada asumsi lain yang diambil
- Bagian "Bagian yang Belum Selesai" — isi jujur kalau ada
- Cara menjalankan project — cek ulang apakah instruksinya masih akurat

---

## Langkah 10 (opsional, hanya kalau waktu masih ada) — Bonus

Baru mulai bagian ini setelah Langkah 1-9 semua selesai dan dites. Pilih salah satu prioritas dulu, jangan sekaligus semua:

**Prompt untuk race condition (paling relevan dengan logic yang sudah ada):**
```
Bagian CreateOrder di order_service.go saat ini mengecek stok lalu
menguranginya dalam transaction yang sama. Untuk menangani race condition
saat dua request bersamaan memesan stok terakhir, tolong ubah query
pengurangan stok menjadi menggunakan row locking (SELECT ... FOR UPDATE)
saat mengambil data produk di dalam transaction. Jelaskan ke saya kenapa
pendekatan ini mencegah race condition.
```

**Prompt untuk Docker (kalau mau memudahkan penguji):**
```
Buatkan Dockerfile untuk aplikasi Go ini (multi-stage build) dan
docker-compose.yml yang menjalankan aplikasi bersama PostgreSQL, termasuk
menjalankan migrations/schema.sql otomatis saat container database
pertama kali start.
```

---

## Catatan Penting Sepanjang Proses

- Kalau AI menghasilkan kode yang menyimpang dari PROJECT_RULES.md/SPEC.md
  (misal tiba-tiba pakai ORM, atau ubah struktur folder), **tolak dan minta
  ulang** dengan menunjuk ke bagian spesifik yang dilanggar.
- Kalau ada bagian yang tidak Anda pahami, tanya balik ke AI: "jelaskan
  baris ini kenapa ditulis begini" — sebelum lanjut ke langkah berikutnya.
- Commit ke Git setelah tiap langkah selesai dan dipahami, bukan di akhir
  saja (lihat PROJECT_RULES.md bagian catatan Git).
