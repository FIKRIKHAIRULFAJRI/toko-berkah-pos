# Spesifikasi API — Toko Berkah POS

**Versi dokumen** — Draft v0.4  
**Versi API** — /api/v1  
**Acuan** — PRD Final v1.1, TDD v0.4, Spesifikasi Database v0.4  
**Cakupan** — Kontrak implementasi frontend dan backend untuk aplikasi web satu toko

## 1. Konvensi kontrak

- Semua path relatif terhadap `/api/v1`. Pertukaran data menggunakan JSON UTF-8, kecuali ekspor XLSX. Respons entitas memakai `{"data": ...}`. Respons daftar memakai `{"data": [...], "pagination": {"limit": 20, "page": 1, "total": 0, "total_pages": 0, "next_cursor": null}}`. Respons 204 kosong. Nama field memakai snake_case.
- ID PostgreSQL bigint dikirim sebagai string digit positif. Nomor transaksi adalah string berbeda dengan ID. Kuantitas, berat, faktor, dan nominal dikirim sebagai **string desimal tanpa pemisah ribuan, eksponen, atau tanda plus**. Gunakan titik desimal. Nilai rupiah bulat seperti subtotal dan total juga dikirim sebagai string. `revision`, `line_no`, `limit`, dan hitungan daftar dikirim sebagai integer. Operasi keuangan tidak memakai floating point.
- Waktu dikirim sebagai timestamp RFC 3339 UTC. Parameter `date_from` dan `date_to` berupa YYYY-MM-DD dalam zona toko, inklusif bagi pengguna. Backend mengubahnya menjadi interval awal inklusif sampai awal hari berikutnya yang eksklusif. Respons agregat menyertakan `timezone`.
- Nilai status transaksi adalah `PENDING_CONFIRMATION`, `SUCCESS`, dan `CANCELLED`. Metode adalah `CASH` atau `TRANSFER`. Jenis produk adalah `REGULAR` atau `THREAD`. Role adalah `CASHIER` atau `MANAGER`. UI menampilkan label Bahasa Indonesia.
- Field opsional dapat dihilangkan pada request kecuali PATCH yang mendefinisikan field nullable. Response detail memakai null untuk field yang tidak berlaku. Request yang mengandung field tidak dikenal ditolak supaya kesalahan integrasi terlihat.
- Daftar mendukung pagination bernomor dengan `page` (berbasis 1, default 1) dan `limit` (default 20, maksimum 100); respons menyertakan `page`, `limit`, `total`, `total_pages`, dan `next_cursor`. UI memakai default 10 baris per halaman. Parameter `cursor` opaque tetap didukung untuk kompatibilitas dan mengikat filter, urutan, serta versi kontrak; `cursor` tidak boleh digabung dengan `page`. Filter berubah berarti mulai dari halaman pertama. Urutan selalu menyertakan ID sebagai pemutus seri. Pagination langsung mencerminkan data terkini; ekspor memakai snapshot tersendiri.

### 1.1 Diagnostik (publik)

`GET /health` memeriksa proses HTTP tanpa mengakses database: 200 `{"data":{"status":"ok"}}`. `GET /ready` melakukan ping PostgreSQL dengan batas dua detik: 200 `{"data":{"status":"ready"}}` atau 503 Problem Details `TEMPORARILY_UNAVAILABLE`. Keduanya memakai `Cache-Control: no-store`.

## 2. Login, sesi, dan izin

| Metode dan path | Akses | Request | Respons |
|---|---|---|---|
| GET /auth/session | Publik | — | 200 `Session`. Sebelum login, `user` null. Siapkan sesi anonim dan token CSRF. |
| POST /auth/login | Publik dengan CSRF | `username`, `password` | 200 `Session` dan cookie sesi baru. 401 jika kredensial tidak valid. |
| POST /auth/logout | Sesi aktif dan CSRF | — | 204. Cabut sesi dan hapus cookie. |

`Session` berisi `user` dengan `id`, `display_name`, `role` atau null, lalu `csrf_token` serta `timezone`. Rotasi sesi dan token CSRF sesudah login. Set cookie opaque dengan HttpOnly, Secure, SameSite=Lax, Path=/ dan tanpa Domain. Frontend serta API berada pada origin yang sama. Semua POST, PUT, dan PATCH membutuhkan `X-CSRF-Token` dan pemeriksaan Origin yang sesuai. Respons sesi memakai `Cache-Control: no-store`. Setelah login, UI membuka Dashboard sesuai role.

| Kelompok | Kasir | Pengelola |
|---|---|---|
| Dashboard, riwayat, detail transaksi | Ya | Ya |
| Pencarian produk dan warna untuk penjualan serta tindakan kasir | Ya | — |
| Katalog, mutasi stok manual, dan pengelolaan akun | — | Ya |
| Pembatalan transaksi Berhasil | — | Ya |
| Laporan rinci dan ekspor | — | Ya |

Backend mengambil pelaku dari sesi dan memeriksa peran pada setiap request. Field seperti actor_id, confirmed_at, status akhir, dan total server tidak diterima dari body. Saat sesi habis, UI mengarahkan pengguna ke login sambil mempertahankan konteks lokal yang diperlukan untuk tindak lanjut.

Cookie `__Host-pos_session` berisi token acak. Sebelum login, server menyimpan digest SHA-256 token selama 15 menit di `pos.anonymous_sessions`, tanpa akun anonim. `GET /auth/session` menggunakan kembali sesi yang masih berlaku. Token CSRF adalah HMAC-SHA-256 dengan kunci token cookie dan pesan `pos/csrf/v1`, dikirim sebagai base64url tanpa padding. Validasi memerlukan sesi yang masih berlaku, header CSRF, dan Origin persis `APP_ORIGIN`. Login berhasil mengonsumsi sesi anonim (atau mencabut sesi akun sebelumnya) dan membuat sesi akun baru selama delapan jam dalam satu transaksi. `pos.user_sessions.user_id` selalu merujuk akun nyata. Logout mencabut sesi di server dan menghapus cookie. Browser mengakses API melalui HTTPS pada origin yang sama.

### 2.1 Pengelolaan akun

Akun pertama dibuat langsung oleh Pengelola melalui prosedur bootstrap Go di lingkungan aplikasi. API pengelolaan akun baru dapat digunakan setelah Pengelola login. Semua endpoint berikut khusus Pengelola dan mutasi memerlukan CSRF.

| Metode dan path | Request | Respons |
|---|---|---|
| GET /users | `role?`, `active?`, pagination | 200 daftar `UserSummary`, urut ID. |
| POST /users | `username`, `display_name`, `role`, `password` | 201 `UserSummary`, akun aktif. Nama pengguna yang sudah ada menghasilkan 409 `USERNAME_TAKEN`. |
| POST /users/{user_id}/deactivate | — | 204. Akun dan sesi dinonaktifkan dalam satu operasi. Akun yang sudah nonaktif tetap mengembalikan 204. |
| PUT /users/{user_id} | `username`, `display_name`, `role`, `is_active` | 204. Perubahan peran atau penonaktifan mencabut seluruh sesi; aktivasi memerlukan login baru. |
| DELETE /users/{user_id} | — | 204. Akun hilang dari daftar, tidak dapat diaktifkan atau login kembali; riwayat dan identitas dipertahankan. Penghapusan, penonaktifan, atau penurunan peran Pengelola aktif terakhir ditolak (409 `LAST_ACTIVE_MANAGER`). |

`UserSummary` berisi `id`, `username`, `display_name`, `role`, `is_active`, dan `created_at`. Pengelola dapat membuat akun Kasir atau Pengelola. Password hanya diterima pada body pembuatan melalui sesi aman dan tidak dikirim kembali atau dicatat pada log. Penonaktifan Pengelola aktif terakhir menghasilkan 409 `LAST_ACTIVE_MANAGER`. Jika akun sendiri dinonaktifkan ketika masih ada Pengelola lain, sesi saat ini ikut dicabut.

## 3. Katalog dan persediaan

### 3.1 Endpoint katalog

| Metode dan path | Akses | Request atau filter | Respons |
|---|---|---|---|
| GET /products | Kasir, pengelola | `q` substring nama (case-insensitive), `kind`, `active` khusus pengelola, pagination | 200 daftar `ProductSummary`. Produk arsip tidak pernah ditampilkan. Kasir hanya melihat produk aktif. Urutan nama lalu ID. |
| GET /products/{product_id} | Kasir, pengelola | — | 200 `ProductDetail`. Pengelola dapat membaca detail produk arsip secara terbatas tanpa akses ubah. Kasir hanya melihat produk aktif non-arsip dengan pilihan dan identitas stok aktif. |
| POST /products | Pengelola | `kind`, `name` | 201 `ProductDetail`. Produk baru belum aktif sampai konfigurasi siap. ID selalu baru; nama produk arsip atau yang sudah dihapus permanen boleh digunakan lagi. |
| PATCH /products/{product_id} | Pengelola | `name?`, `is_active?` | 200 `ProductDetail`. Jenis tidak dapat diubah melalui endpoint ini. 409 `PRODUCT_NAME_TAKEN` untuk nama yang sama dengan produk non-arsip lain dan 409 `PRODUCT_ARCHIVED` untuk produk arsip. |
| GET /products/{product_id}/photo | Kasir, pengelola | — | 200 `image/jpeg`. Kasir hanya dapat membaca foto produk aktif non-arsip; pengelola dapat membaca foto produk arsip. 404 bila produk tidak memiliki foto atau tidak tersedia bagi peran tersebut. |
| PUT /products/{product_id}/photo | Pengelola | Body `image/jpeg` hingga 1 MB dan 800×800 piksel | 200 `{id}`. Gambar didekode, divalidasi maksimal 800×800 piksel, lalu di-encode ulang menjadi JPEG, dan disimpan satu per produk; unggahan berikutnya mengganti foto dan menaikkan revisi URL. 409 `PRODUCT_ARCHIVED` untuk produk arsip. |
| DELETE /products/{product_id} | Pengelola | Origin dan token CSRF wajib | 200 `{id, archived}`. 409 `PRODUCT_DELETE_BLOCKED` bila masih mempunyai saldo stok bukan nol. Bila belum pernah dipakai dan Total Stock nol, produk dihapus permanen (`archived: false`). Bila pernah mempunyai mutasi stok atau riwayat transaksi dengan Total Stock nol, produk diarsipkan (`archived: true`), hilang dari daftar Pengelola, Stok, dan Kasir, tetap dapat dibaca riwayatnya, dan namanya boleh dipakai produk baru. 404 untuk produk arsip atau yang tidak ada. Daftar pengelola memberi `delete_reason` (alasan bila ditolak, kosong bila boleh diproses) dan `delete_mode` (`DELETE` atau `ARCHIVE`). |
| POST /products/{product_id}/sale-units | Pengelola | `label`, `price_idr`, `stock_factor` | 201 `SaleUnit`, hanya REGULAR dengan identitas stok yang sudah ada. 409 `SALE_UNIT_LIMIT` bila produk sudah memiliki satu metode penjualan, termasuk yang nonaktif. 409 `PRODUCT_ARCHIVED` untuk produk arsip. |
| PATCH /products/{product_id}/sale-units/{unit_id} | Pengelola | `label?`, `price_idr?`, `stock_factor?`, `is_active?` | 200 `SaleUnit`. 409 `PRODUCT_ARCHIVED` untuk produk arsip. |
| POST /products/{product_id}/stock-items | Pengelola | `base_unit`, `color_name?` | 201 `StockItem` dengan saldo nol. Warna wajib untuk THREAD dan dilarang untuk REGULAR. 409 `PRODUCT_ARCHIVED` untuk produk arsip. |
| PATCH /products/{product_id}/stock-items/{stock_item_id} | Pengelola | `base_unit?`, `color_name?`, `is_active?` | 200 `StockItem`. Perubahan satuan ditolak 409 `STOCK_UNIT_LOCKED` jika sudah dipakai pada transaksi tersimpan atau mutasi, dan 409 `PRODUCT_ARCHIVED` untuk produk arsip. |

`ProductSummary` memuat `id`, `name`, `kind`, `is_active`, `photo_url` (null bila belum ada foto), `sale_unit_count`, `price_from_idr`, `price_to_idr`, `stock_item_count`, `stock_total`, dan `base_unit`. Kasir juga menerima `sale_unit_label`, `sale_unit_factor`, dan `has_stock` untuk kartu katalog. Pengelola juga menerima `delete_reason`, `delete_mode`, `sale_unit_label`, dan `sale_unit_price_idr`; label dan harga metode diambil dari metode pertama dengan prioritas yang aktif dan bernilai null bila belum ada metode. Ringkasan katalog menghitung hanya satuan jual dan identitas stok yang aktif: `price_from_idr`/`price_to_idr` adalah harga satuan terendah/tertinggi (null bila tidak ada satuan aktif, selalu null untuk THREAD), `stock_total` adalah jumlah saldo (null bila identitas stok aktif memakai lebih dari satu satuan), dan `base_unit` hanya terisi bila seluruh identitas stok aktif memakai satuan yang sama. `ProductDetail` menambah `archived`, `archived_at`, `sale_units`, dan `stock_items`; untuk entitas arsip, `archived` bernilai true dan data dikembalikan lengkap untuk membaca riwayat. `SaleUnit` memuat `id`, `product_id`, `label`, `price_idr`, `stock_factor`, `is_active`. `StockItem` memuat `id`, `product_id`, `color_name` nullable, `base_unit`, `quantity`, `is_active`. Harga, faktor, label dan warna mengikuti batas di Spesifikasi Database. Untuk satuan jual dan satuan stok dengan label yang sama setelah trim dan lowercase, faktor harus 1. Penggantian satuan stok sebelum penggunaan harus tetap kompatibel dengan pilihan jual yang sudah dikonfigurasi, atau ditolak dengan konflik konfigurasi. Produk aktif harus mempunyai identitas stok reguler dan minimal satu pilihan jual aktif, atau minimal satu warna aktif untuk benang. Pengecekan nama ganda hanya membandingkan produk yang belum diarsipkan, sehingga nama produk arsip atau yang terhapus permanen boleh ditambahkan lagi sebagai produk ber-ID baru dengan stok awal nol dan konfigurasi sendiri. Pengelola dapat menonaktifkan katalog tanpa menghapus snapshot historis. Item baru menggunakan katalog aktif non-arsip. Konfirmasi Transfer yang sudah tersimpan memakai snapshot penjualan dan tetap memeriksa saldo terbaru.

### 3.2 Endpoint stok manual

| Metode dan path | Akses | Request atau filter | Respons |
|---|---|---|---|
| GET /stock-items | Pengelola | `product_id`, `out_of_stock`, `q`, pagination | 200 daftar `StockItem`, urut ID, termasuk `product_is_active` dan `latest_movement` (null jika belum ada perubahan). Produk arsip tidak ditampilkan. |
| GET /stock-items/{stock_item_id} | Pengelola | — | 200 `StockItem` dengan `product_name`, `product_archived`, termasuk identitas nonaktif dan arsip untuk dibaca, serta `stock_revision`, `opening_set`, dan `can_set_opening`. 404 jika ID tidak ditemukan. `can_set_opening` bernilai true saat stok awal belum ditetapkan dan belum ada mutasi. |
| GET /stock-items/{stock_item_id}/movements | Pengelola | `date_from`, `date_to`, `kind`, pagination | 200 daftar `StockMovement`, terbaru dahulu. |
| GET /stock-movements | Pengelola | `date_from`, `date_to`, `kind`, pagination | 200 riwayat semua identitas stok, termasuk `product_name` dan `color_name`, terbaru dahulu. |
| POST /stock-items/{stock_item_id}/opening | Pengelola | `quantity` ≥ 0 | 200 `StockOperationResult`. Hanya satu kali sebelum mutasi pertama. Saldo awal nol menandai penetapan selesai tanpa membuat mutasi. |
| POST /stock-items/{stock_item_id}/receipts | Pengelola | `quantity` > 0, `reason` wajib | 201 `StockOperationResult`. |
| POST /stock-items/{stock_item_id}/adjustments | Pengelola | `counted_quantity` ≥ 0, `reason` wajib, `expected_stock_revision` wajib | 200 `StockOperationResult`. Hitung selisih dari saldo yang terkunci. |

Ketiga endpoint tulis stok wajib memakai `Idempotency-Key` dan menolak 409 `PRODUCT_ARCHIVED` bila produk sudah diarsipkan; riwayat mutasi produk arsip tetap dapat dibaca. `StockMovement` memuat `event_id`, `kind` (OPENING, RECEIPT, ADJUSTMENT, SALE, SALE_REVERSAL), `stock_item_id`, `delta`, `balance_before`, `balance_after`, `base_unit`, `reason` nullable, `occurred_at`, `actor_id`, dan `sale_number` nullable. Mutasi diurutkan berdasarkan `occurred_at DESC, event_id DESC`. `StockOperationResult` memuat `stock_item_id`, `quantity`, `event_id` nullable, `stock_revision` string digit, `opening_set` boolean, dan `changed` boolean. Penyesuaian membandingkan `expected_stock_revision` berupa string digit dengan revisi saldo yang dikunci, termasuk bila hasil hitung sama dengan saldo. Penyesuaian tanpa selisih mengembalikan saldo tanpa mutasi. Penetapan nol mengembalikan `opening_set: true` dan `changed: true`, tanpa event mutasi.

## 4. Penjualan dan pembayaran

### 4.1 Endpoint

| Metode dan path | Akses | Body atau query | Respons |
|---|---|---|---|
| POST /sales/preview | Kasir | `items`; opsional `sale_id` dan `revision` berpasangan untuk pratinjau koreksi | 200 `SalePreview`. Operasi baca yang tidak menyimpan atau menahan stok. |
| POST /sales | Kasir | `method`, `items`, `expected_total_idr` | 201 `SaleWriteResult`. CASH tercatat SUCCESS jika berhasil. TRANSFER tercatat PENDING_CONFIRMATION. |
| GET /sales | Kasir, pengelola | `sale_number` pencarian tepat, `status`, `method`, `date_from`, `date_to`, pagination | 200 daftar `SaleSummary`. Tanggal memakai waktu pembuatan. Urut terbaru dahulu. |
| GET /sales/{sale_id} | Kasir, pengelola | — | 200 `SaleDetail`. |
| PUT /sales/{sale_id}/items | Kasir | `revision`, `items` sebagai daftar pengganti penuh, `expected_total_idr` | 200 `SaleWriteResult`. Hanya untuk TRANSFER menunggu. |
| POST /sales/{sale_id}/confirm-transfer | Kasir, pengelola | `revision`, `sender_name`, `bank_name`, `account_or_phone` | 200 `SaleWriteResult`. Kasir atau pengelola memanggil setelah dana masuk dan sesuai total revisi yang dilihat. |
| POST /sales/{sale_id}/cancel-pending-transfer | Kasir, pengelola | `revision`, `reason?` | 200 `SaleWriteResult`. Hanya untuk TRANSFER menunggu. |
| POST /sales/{sale_id}/cancel-success | Pengelola | `revision`, `reason`, `returned_stock` | 200 `SaleWriteResult`. Hanya untuk TRANSFER berstatus SUCCESS. Transaksi CASH yang sudah Berhasil ditolak 409 `SALE_NOT_CANCELLABLE`. |

Semua operasi yang mengubah penjualan membutuhkan `Idempotency-Key`. Respons 201 menyertakan `Location: /api/v1/sales/{sale_id}`. Untuk CASH, kasir hanya mengirim POST /sales setelah menerima uang tunai. Untuk TRANSFER, penyimpanan awal tidak mengurangi atau memesan saldo. Status dan mutasi stok ditentukan server. Pembatalan tidak memindahkan dana melalui API.

### 4.2 Kontrak item dan validasi

| Field | REGULAR | THREAD |
|---|---|---|
| `kind`, `product_id` | Wajib | Wajib |
| `sale_unit_id`, `quantity` | Wajib, kuantitas positif | — |
| `expected_unit_price_idr`, `expected_stock_factor`, `expected_stock_unit` | Wajib pada simpan/koreksi. Opsional pada preview. Ambil dari harga dan rincian stok yang ditampilkan kepada kasir. | — |
| `existing_line_id` | Opsional saat koreksi. Jika dikirim, harus merujuk baris milik transaksi dengan produk dan pilihan jual yang sama. Unik dalam satu request. | — |
| `unit_label`, `unit_price_idr` | — | Wajib. Label satuan teks bebas dan harga acuan dari kasir. |
| `colors` | — | Daftar wajib minimal satu rincian, masing-masing `stock_item_id`, `weight`, `stock_factor?`. |
| `expected_stock_unit` | — | Wajib per warna pada simpan/koreksi. Opsional pada preview. Memuat label satuan stok yang tampil saat faktor dimasukkan. |

- REGULAR mengambil harga dan faktor dari katalog. Pada koreksi, baris dengan `existing_line_id` yang cocok mempertahankan harga dan faktor historis. Baris baru memakai konfigurasi katalog terbaru. Backend membandingkan nilai ekspektasi dengan sumber tersebut. Selisih menghasilkan `PRICE_CHANGED`, `STOCK_FACTOR_CHANGED`, atau `STOCK_UNIT_CHANGED`. Jika beberapa nilai berubah pada baris yang sama, gunakan prioritas satuan, faktor, lalu harga, dan sertakan seluruh nilai terbaru pada context. Urutan pemeriksaan baris mengikuti urutan request. Backend tidak menyimpan perubahan penjualan atau saldo pada konflik ini. UI meninjau ulang pratinjau dan menunjukkan kebutuhan stok yang baru sebelum kasir mengirim permintaan dengan kunci baru.
- Untuk THREAD, warna harus milik produk dan unik dalam item. `weight` memakai `unit_label` untuk semua warna dalam item. Jika label satuan stok sama dengan label timbang setelah trim dan lowercase, faktor default 1 dan faktor lain ditolak. Jika berbeda, faktor positif wajib. Label stok yang berubah setelah preview menghasilkan `STOCK_UNIT_CHANGED` sebelum transaksi disimpan. Warna berbeda harga dikirim sebagai item terpisah.
- Body hanya membawa input kalkulasi. Backend menghitung subtotal, total, total berat, dan kebutuhan stok per identitas stok. `expected_total_idr` diperiksa ulang sebelum simpan/koreksi. Aturan presisi dan rentang mengikuti spesifikasi database. Preview menampilkan harga dan kebutuhan stok untuk diperiksa. Hasil preview tidak menjamin saldo saat konfirmasi.
- Pengembalian barang untuk cancel-success berupa `returned_stock: [{"stock_item_id":"54","quantity":"500"}]`. Kuantitas memakai satuan stok mutasi asli. ID harus berasal dari debit penjualan dan tidak boleh berulang. Jumlah boleh lebih kecil dari debit asli. Daftar kosong menyatakan belum ada barang tersedia kembali. Pengelola tetap memberikan alasan pembatalan. Transaksi CASH tidak dapat dibatalkan setelah Berhasil; server menolak permintaan cancel-success untuk CASH dengan 409 `SALE_NOT_CANCELLABLE` tanpa mengubah status atau stok.

Contoh: penyimpanan Transfer satu item benang dengan dua warna. Kirim header `Idempotency-Key` dan `X-CSRF-Token`.

```json
{
  "method": "TRANSFER",
  "expected_total_idr": "60000",
  "items": [
    {
      "kind": "THREAD",
      "product_id": "41",
      "unit_label": "kg",
      "unit_price_idr": "80000",
      "colors": [
        {
          "stock_item_id": "54",
          "weight": "0.5",
          "stock_factor": "1000",
          "expected_stock_unit": "g"
        },
        {
          "stock_item_id": "55",
          "weight": "0.25",
          "stock_factor": "1000",
          "expected_stock_unit": "g"
        }
      ]
    }
  ]
}
```

```json
{
  "data": {
    "id": "900",
    "sale_number": "TB-900",
    "method": "TRANSFER",
    "status": "PENDING_CONFIRMATION",
    "revision": 1,
    "total_idr": "60000"
  }
}
```

Konfirmasi menggunakan `POST /sales/900/confirm-transfer` dengan body `{"revision":1,"sender_name":"Rina","bank_name":"BCA","account_or_phone":"0012345678"}`. Jika stok cukup, respons menjadi SUCCESS dengan revisi 2. Klien lalu mengambil detail untuk menampilkan data konfirmasi. Jika stok kurang, tampilkan masalah per warna dan pertahankan transaksi menunggu. Pemeriksaan dana yang sudah masuk, penyelesaian selisih, dan pengembalian dana tetap menjadi tindakan manual. `bank_name` (maksimal 160 karakter) dan `account_or_phone` (maksimal 120 karakter) wajib pada formulir baru. Nomor disimpan sebagai teks dan dapat digunakan pada beberapa transaksi. Klien lama dapat mengirim `bank_reference` sebagai pengganti kedua field tersebut, berupa teks maksimal 120 karakter setelah trim, disalin persis dari mutasi, termasuk kapitalisasi dan nol di depan. Referensi harus unik untuk rekening tujuan MVP. Referensi yang sudah digunakan tetap terkunci setelah transaksi dibatalkan. Konflik mengembalikan 409 `BANK_REFERENCE_ALREADY_USED` tanpa mengubah status atau saldo transaksi kedua. Pengulangan sukses dengan idempotency key yang sama tetap mereplay hasil asli. Referensi hanya tampil pada detail transaksi berizin dan tidak ikut laporan, ekspor, atau hasil replay ringkas.

### 4.3 Bentuk respons penjualan

| Skema | Field |
|---|---|
| `SaleWriteResult` | `id`, `sale_number`, `method`, `status`, `revision`, `total_idr`. Bentuk ringkas dapat disimpan untuk replay tanpa nama pengirim. |
| `SaleSummary` | Seluruh field hasil tulis ditambah `created_at`, `confirmed_at` nullable, `cancelled_at` nullable, `sender_name` nullable sesuai transaksi, dan `item_names` berupa array nama produk sesuai urutan `line_no`. |
| `SaleLine` | `id`, `line_no`, `kind`, `product_id`, `product_name`, `sale_unit_id` nullable, `unit_label`, `quantity`, `unit_price_idr`, `subtotal_idr`, `stock_lines`. Tiap rincian stok berisi `stock_item_id`, `color_name` nullable, `sale_quantity`, `stock_factor`, `stock_quantity`, `base_unit`. |
| `SaleDetail` | Seluruh field ringkasan ditambah `created_by`, `created_by_name`, `items` berupa daftar SaleLine, `payment` dan `cancellation`. `created_by_name` adalah nama tampilan pembuat transaksi dari akun terkait. `payment` memuat `sender_name`, `bank_name`, `account_or_phone`, `bank_reference` (format lama), `confirmed_by`, dan `confirmer_name` yang nullable. `cancellation` null atau memuat `previous_status`, `cancelled_by`, `canceller_name`, `reason` nullable, dan `returned_stock` berupa daftar `stock_item_id`, `quantity`, `base_unit`. |
| `SalePreview` | `total_idr`, `items` dengan field kalkulasi SaleLine tanpa ID item tersimpan, dan `stock_requirements`. Tiap kebutuhan berisi `stock_item_id`, `required`, `available`, `base_unit`. |

## 5. Idempotensi, status, dan konflik

- Gunakan UUID pada header `Idempotency-Key`. Scope adalah akun dan operasi API. Digest mencakup target path dan body JSON yang dikanonisasi, termasuk revisi. Pertahankan kunci dan request yang sama saat timeout atau hasil commit tidak diketahui.
- Jika kunci dan digest cocok dengan operasi yang telah committed, backend mengembalikan status, hasil tulis ringkas, dan `Location` bila relevan. Tambahkan `Idempotency-Replayed: true`. Respons replay merepresentasikan hasil operasi asal; GET detail menampilkan status terkini.
- Kunci sama dengan target atau isi berbeda menghasilkan 409 `IDEMPOTENCY_CONFLICT`. Setiap operasi baru setelah koreksi memakai request dan kunci baru. Jika transaksi berubah setelah layar dibuka, backend mengembalikan 409 `REVISION_CONFLICT`. UI mengambil detail terbaru sebelum meminta konfirmasi ulang.
- Konfirmasi memeriksa status dan versi, kemudian stok. Jika stok kurang, tidak ada pengurangan stok parsial. Permintaan bersamaan yang memakai kunci berbeda tetap dibatasi aturan status dan saldo. Pembatalan Berhasil menyimpan catatan dan perubahan stok dalam satu commit.

### 5.1 Pemeriksaan hasil simpan saat respons tidak diterima

`GET /sales/operation-results/{request_key}?operation=SALE_CREATE` mengembalikan hasil komit atas operasi penjualan pengguna yang sedang login. Endpoint baca ini tidak menjalankan mutasi. UUID berasal dari header `Idempotency-Key` pada permintaan tulis asli. Operation wajib dan dipetakan ke scope penyimpanan yang sama dengan endpoint tulis berikut.

| Operation | Endpoint asal | Akses |
|---|---|---|
| SALE_CREATE | POST /sales | Kasir |
| SALE_UPDATE_ITEMS | PUT /sales/{sale_id}/items | Kasir |
| SALE_CONFIRM_TRANSFER | POST /sales/{sale_id}/confirm-transfer | Kasir, pengelola |
| SALE_CANCEL_PENDING_TRANSFER | POST /sales/{sale_id}/cancel-pending-transfer | Kasir, pengelola |
| SALE_CANCEL_SUCCESS | POST /sales/{sale_id}/cancel-success | Pengelola |

Cari berdasarkan ID akun dari sesi, operation, dan request_key. Tidak ada parameter akun. Role tetap diperiksa sesuai izin operasi asal. Jika hasil committed ditemukan, kembalikan 200 dengan `data.operation` dan `data.result` berbentuk SaleWriteResult yang disimpan saat operasi selesai. Respons hanya memuat hasil ringkas, tanpa payload asli atau nama pengirim. Gunakan `Cache-Control: no-store`. Jangan tulis UUID pemulihan ke log akses tanpa penyamaran.

Jika hasil belum terlihat, termasuk ketika operasi masih berjalan atau kunci milik akun lain, kembalikan 404 `OPERATION_RESULT_NOT_FOUND`. Ini bukan bukti bahwa transaksi gagal. Klien dapat memeriksa kembali atau mengulang request identik dengan kunci lama jika payload tersedia. Jika payload tidak tersedia, periksa detail transaksi yang diketahui atau rekonsiliasi melalui riwayat sebelum membuat transaksi pengganti. Untuk Cash, UI mempertahankan payload asli dan kunci dalam sesi tab sebelum mengirim, sehingga dapat mengirim ulang secara identik setelah reload. Hasil yang ditemukan merupakan snapshot operasi awal. GET /sales/{sale_id} tetap menjadi sumber status terkini.

```json
{
  "data": {
    "operation": "SALE_CREATE",
    "result": {
      "id": "900",
      "sale_number": "TB-900",
      "method": "CASH",
      "status": "SUCCESS",
      "revision": 1,
      "total_idr": "60000"
    }
  }
}
```

## 6. Dashboard, laporan, dan Excel

| Metode dan path | Akses | Filter | Respons |
|---|---|---|---|
| GET /dashboard | Kasir, pengelola | `date_from/date_to` berpasangan khusus pengelola | 200 `Dashboard`. |
| GET /dashboard/out-of-stock | Kasir, pengelola | Pagination | 200 daftar StockItem dengan product_name. |
| GET /reports/sales/summary | Pengelola | `date_from/date_to`, `method?`, `sender_name?` | 200 `ReportSummary`. |
| GET /reports/sales/transactions | Pengelola | Filter bersama dan pagination | 200 daftar `ReportSale`. |
| GET /reports/sales/products | Pengelola | Filter bersama dan pagination | 200 rekap per produk dan satuan. |
| GET /reports/sales/cancellations | Pengelola | Filter bersama dan pagination | 200 daftar `ReportCancellation`. |
| GET /reports/sales/export | Pengelola | Filter bersama | 200 XLSX. |

Untuk laporan, periode wajib. `method` jika diisi adalah CASH atau TRANSFER. `sender_name` adalah substring tanpa sensitivitas kapital pada nama pengirim yang tercatat dan otomatis membatasi hasil ke TRANSFER. Penggabungan `method=CASH` dengan filter nama pengirim ditolak. Dashboard default hari ini. Grafik default pengelola mencakup tujuh hari termasuk hari ini; filter eksplisit mengganti periode omzet dan grafik. Dashboard kasir menggunakan periode hari ini dan field `trend` bernilai null. Antrean Transfer, stok habis, serta lima transaksi terakhir tidak dibatasi periode grafik.

| Skema | Bentuk data |
|---|---|
| `ReportSummary` | `period` dengan `date_from`, `date_to`, `timezone`; `sales_count`, `revenue_idr`; `by_method` selalu memuat CASH dan TRANSFER, masing-masing `method`, `sales_count`, `revenue_idr`. |
| `ReportSale` | `id`, `sale_number`, `confirmed_at`, `method`, `sender_name` nullable, `confirmer_name`, `total_idr`. Klik untuk detail melalui GET /sales/{id}. |
| Rekap produk | `product_id`, `product_name`, `kind`, `unit_label`, `quantity`, `revenue_idr`. Kelompokkan berdasarkan ID produk dan teks satuan tersimpan. Jika snapshot nama berbeda, tampilkan nama dari item terakhir berdasarkan waktu konfirmasi, ID transaksi, lalu nomor baris. |
| `ReportCancellation` | `sale_id`, `sale_number`, `cancelled_at`, `method`, `original_total_idr`, `reason`, `canceller_name`. |
| `Dashboard` | `summary` berupa ReportSummary, `pending_transfers` dengan `count` dan `items` berisi hingga lima SaleSummary tertua, `out_of_stock` dengan `count` dan `items` berisi hingga lima StockItem disertai `product_name`, `recent_sales` berupa daftar hingga lima SaleSummary terbaru, `trend` berupa deret `date`, `revenue_idr` atau null. Hari tanpa penjualan dalam tren pengelola memiliki `revenue_idr: "0"`. |

Daftar antrean lengkap tersedia lewat GET /sales dengan `status=PENDING_CONFIRMATION&method=TRANSFER`. GET /sales memakai urutan terbaru dahulu; cuplikan di Dashboard diurutkan tertua dahulu. Daftar stok habis lengkap untuk kedua peran tersedia lewat `GET /dashboard/out-of-stock` dengan pagination, urut nama produk lalu ID stok, hanya saldo nol dari produk aktif non-arsip dan identitas stok aktif. Endpoint ini merupakan tampilan operasional terbatas. Riwayat mutasi tetap khusus pengelola.

Volume penjualan mencakup hanya transaksi SUCCESS dalam periode konfirmasi. Pembatalan yang sebelumnya SUCCESS memakai tanggal pembatalan dan tercatat terpisah. Penjualan yang kemudian dibatalkan dikeluarkan dari omzet periode konfirmasi asal. Daftar transaksi laporan diurutkan `confirmed_at DESC, id DESC`; daftar pembatalan `cancelled_at DESC, sale_id DESC`; rekap `product_id, unit_label`.

Ekspor mengembalikan `Content-Type: application/vnd.openxmlformats-officedocument.spreadsheetml.sheet` dengan attachment `Laporan_Penjualan_YYYY-MM-DD_YYYY-MM-DD.xlsx`. Lembar Ringkasan, Transaksi, Rincian Barang, dan Pembatalan memakai snapshot database yang sama. Excel mencakup seluruh hasil filter. Rincian barang dihubungkan melalui nomor transaksi. Terapkan konvensi angka eksak dari Spesifikasi Database. Nilai individual maupun agregat yang melebihi 15 digit signifikan ditulis sebagai sel teks eksak. File dibuat dari data snapshot sebelum respons sukses dikirim.

## 7. Kontrak kesalahan

Gunakan Problem Details sesuai RFC 9457 dengan `Content-Type: application/problem+json`. Field `type` menggunakan `about:blank`, `title` memakai frasa status HTTP, `status` mengikuti respons, dan `detail` menjelaskan masalah spesifik. Ekstensi `code` stabil untuk logika UI. `errors` opsional berisi `field` berbentuk JSON Pointer dan `code`. `context` opsional berisi metadata bisnis. Sertakan `request_id` di respons dan header `X-Request-Id` untuk penelusuran. Data internal, kredensial, dan stack trace tidak dikirim.

| HTTP | Code | Kondisi dan tindakan UI |
|---|---|---|
| 400 | `INVALID_REQUEST` | JSON rusak, query salah, `page` atau `cursor` tidak valid, kombinasi `cursor` dan `page`, atau header wajib hilang. |
| 401 | `INVALID_CREDENTIALS`, `UNAUTHENTICATED` | Login gagal atau sesi tidak berlaku. |
| 403 | `FORBIDDEN`, `CSRF_INVALID` | Role tidak berhak atau pemeriksaan CSRF gagal. |
| 404 | `NOT_FOUND` | Entitas tidak ada atau katalog tidak tersedia bagi peran tersebut. |
| 404 | `OPERATION_RESULT_NOT_FOUND` | Hasil commit belum terlihat atau kunci tidak dapat ditemukan untuk akun ini. Status operasi belum dapat dipastikan. |
| 405 | `METHOD_NOT_ALLOWED` | Metode HTTP tidak tersedia pada endpoint tersebut. Header `Allow` memuat metode yang didukung. |
| 409 | `PRICE_CHANGED`, `TOTAL_CHANGED`, `STOCK_FACTOR_CHANGED`, `STOCK_UNIT_CHANGED` | Tampilkan data terkini dan minta kasir meninjau sebelum simpan. Context untuk konflik item reguler berisi `line_index` berbasis nol, `current_unit_price_idr`, `current_stock_factor`, `current_stock_unit`, dan `current_stock_quantity`. Konflik total memuat `current_total_idr`. Konflik satuan benang memuat `line_index`, `stock_item_id` dan `current_stock_unit`. |
| 409 | `INSUFFICIENT_STOCK` | Tampilkan kebutuhan dan saldo per barang/warna. Transfer tetap menunggu. |
| 409 | `REVISION_CONFLICT`, `INVALID_STATUS_TRANSITION` | Muat detail terbaru sebelum melakukan tindakan lain. |
| 409 | `SALE_NOT_CANCELLABLE` | Transaksi CASH yang sudah Berhasil tidak dapat dibatalkan. Status dan stok tetap. |
| 409 | `IDEMPOTENCY_CONFLICT`, `CATALOG_CONFLICT`, `STOCK_UNIT_LOCKED`, `PRODUCT_ARCHIVED`, `PRODUCT_NAME_TAKEN`, `PRODUCT_DELETE_BLOCKED`, `SALE_UNIT_LIMIT` | Kunci dipakai ulang dengan isi berbeda, konfigurasi katalog bertentangan, satuan sudah dipakai, produk sudah diarsipkan, nama produk sudah dipakai produk lain, produk masih mempunyai saldo stok bukan nol, atau produk sudah memiliki satu metode penjualan. |
| 409 | `USERNAME_TAKEN`, `LAST_ACTIVE_MANAGER` | Nama pengguna sudah dipakai atau operasi akan menonaktifkan Pengelola aktif terakhir. |
| 409 | `STOCK_REVISION_CONFLICT`, `OPENING_ALREADY_SET`, `OPENING_NOT_ALLOWED` | Revisi hitung stok telah berubah, stok awal sudah ditetapkan, atau sudah ada mutasi. Konflik revisi memuat `current_stock_revision` dan `current_quantity`. |
| 409 | `BANK_REFERENCE_ALREADY_USED` | Referensi sudah dipakai pada transaksi yang pernah dikonfirmasi. Cek ulang dana masuk tanpa mengubah stok. |
| 422 | `VALIDATION_FAILED` | Field hilang seperti nama pengirim atau referensi bank, konversi tidak tepat, nilai di luar rentang, atau pengembalian melebihi debit asli. |
| 500 / 503 | `INTERNAL_ERROR`, `TEMPORARILY_UNAVAILABLE` | Hasil tulis dapat belum diketahui klien. Untuk request yang membutuhkan idempotensi, ulang dengan kunci dan isi yang sama. |

```json
{
  "type": "about:blank",
  "title": "Conflict",
  "status": 409,
  "code": "INSUFFICIENT_STOCK",
  "detail": "Stok benang hitam tidak cukup untuk mengonfirmasi transaksi.",
  "request_id": "req-01",
  "context": {
    "sale_status": "PENDING_CONFIRMATION",
    "shortages": [
      {
        "stock_item_id": "55",
        "required": "250",
        "available": "200",
        "base_unit": "g"
      }
    ]
  }
}
```

Contoh konflik perubahan faktor: kasir memasukkan 2 pak dengan `expected_stock_factor: "10"`. Pengelola mengubahnya menjadi 12. API mengembalikan 409 `STOCK_FACTOR_CHANGED` dengan `current_stock_factor: "12"`, `current_stock_unit: "pcs"`, dan `current_stock_quantity: "24"`. Kasir meninjau perubahan dari 20 menjadi 24 pcs, walaupun harga jual sama.

## 8. Keterlacakan dan keputusan kontrak

| Area | Rujukan PRD |
|---|---|
| Katalog, satuan, harga dan stok manual | FR-01–FR-06, FR-10–FR-12 |
| Konfirmasi, koreksi dan pembatalan | FR-12–FR-16, FR-21; AC-09, AC-14–AC-21, AC-26–AC-31 |
| Dashboard, riwayat, laporan dan ekspor | FR-07–FR-09, FR-17–FR-20, FR-22; AC-22–AC-25, AC-29 |

Keputusan desain yang ditetapkan di kontrak ini mencakup versioning melalui path, sesi cookie satu origin, pemisahan aksi pembatalan menurut status dan peran, pratinjau tanpa reservasi, serta format string untuk angka eksak. Kontrak ini menjadi rujukan Spesifikasi UI dan Alur Layar. Contoh memakai data ilustratif dan tidak mewakili transaksi toko.

**Rujukan format kesalahan** — [RFC 9457 — Problem Details for HTTP APIs](https://www.rfc-editor.org/rfc/rfc9457)
