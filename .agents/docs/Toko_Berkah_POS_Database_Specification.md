# Spesifikasi Database — Toko Berkah POS

**Versi** — Draft v0.4  
**Acuan** — PRD Final v1.1 dan TDD v0.4  
**Target** — PostgreSQL, satu toko, satu basis data transaksional, proyek baru  
**Cakupan** — ERD fisik, struktur tabel, integritas, transaksi tulis, dan jalur baca untuk implementasi

## 1. Konvensi fisik

Gunakan skema aplikasi `pos` dan nama snake_case. ID internal memakai `bigint GENERATED ALWAYS AS IDENTITY`. Semua ID referensi bertipe `bigint`. PK, FK, UNIQUE, CHECK, dan indeks parsial diberi nama eksplisit pada implementasi skema. Kolom pada kamus bersifat wajib kecuali bertanda **opsional** atau diizinkan sementara selama transaksi sebagaimana diatur pada protokol idempotensi. FK historis menggunakan `ON DELETE RESTRICT`. Akun dan katalog yang pernah dipakai dinonaktifkan; riwayat tetap dapat dibaca. Satu pengecualian adalah baris keranjang tersimpan yang masih menunggu konfirmasi, yang boleh diganti melalui operasi koreksi.

Waktu operasional disimpan sebagai `timestamptz`. Konversi batas tanggal menggunakan zona IANA toko yang dikonfigurasi di backend. Gunakan zona yang sama untuk Dashboard, laporan, dan Excel. ID transaksi dibentuk oleh identity, dan nomor tampilan unik dibentuk sebagai `TB-` ditambah ID desimal. Alokasikan ID dari sequence identity pada perintah insert dan gunakan nilai yang sama untuk nomor tampilan serta kolom ID dengan `OVERRIDING SYSTEM VALUE`. Nomor tidak wajib berurutan tanpa celah. Klien tidak memilih ID, nomor transaksi, pelaku, waktu, atau status akhir.

### 1.1 Tipe numerik dan perhitungan

| Simbol kamus | Representasi dan batas |
|---|---|
| QTY | Domain berbasis `numeric` tanpa typmod. Besaran absolut kurang dari 10¹², maksimal 6 angka desimal bermakna. CHECK per kolom mengatur tanda. |
| FACTOR | Domain `numeric`, lebih besar dari nol, kurang dari 10¹², maksimal 6 angka desimal bermakna. |
| UNIT_PRICE | Domain `numeric`, lebih besar dari nol, kurang dari 10¹² rupiah, maksimal 6 angka desimal bermakna. |
| IDR | `bigint` rupiah bulat. Nilai subtotal dan total per transaksi berada dalam rentang 1–999.999.999.999.999. Batas ini menjaga nominal individual di bawah 16 digit untuk ekspor Excel. |
| LABEL | `varchar(80)` dengan CHECK teks hasil trim tidak kosong. Simpan label tampilan transaksi sebagai snapshot. |

Pada setiap domain numerik, cek rentang dengan kedua batas yang eksplisit serta `VALUE = trunc(VALUE, 6)`; domain QTY memakai batas negatif dan positif. Batas rentang menolak NaN dan infinity. Gunakan NOT NULL di kolom wajib. Validasi juga dilakukan sebelum penyimpanan supaya pengguna mendapat pesan spesifik. Input dengan nol tambahan diterima jika nilainya masih dapat diwakili tepat dalam enam desimal. Hasil perkalian stok yang melebihi enam desimal bermakna atau rentang QTY ditolak sebelum menulis transaksi. Batas berlaku juga pada jumlah berat, agregat kebutuhan stok, serta saldo setelah mutasi.

Hitung subtotal sebagai `round(quantity_sold * unit_price, 0)` pada desimal positif. Untuk item benang, `quantity_sold` adalah jumlah rincian berat. Validasi batas hasil sebelum cast ke bigint. Total adalah jumlah subtotal yang sudah dibulatkan. Lakukan agregasi dengan numeric agar penjumlahan dapat diperiksa sebelum disimpan. Untuk setiap nominal atau kuantitas, termasuk harga satuan dan agregat, ekspor nilai yang melampaui 15 digit signifikan sebagai sel teks berisi angka desimal eksak. Nilai yang memenuhi batas tetap diekspor sebagai angka. Konversi stok selalu mengikuti arah satu satuan penjualan = faktor × satuan stok. Faktor tidak dipakai untuk menghitung subtotal. Gunakan desimal eksak di backend dan kirim nilai desimal sebagai string pada kontrak API.

## 2. ERD fisik ringkas

```mermaid
erDiagram
    APP_USERS ||--o{ USER_SESSIONS : memiliki
    APP_USERS ||--o{ SALES : membuat
    PRODUCTS ||--o{ PRODUCT_SALE_UNITS : menawarkan
    PRODUCTS ||--o{ STOCK_ITEMS : menyimpan
    STOCK_ITEMS ||--|| STOCK_BALANCES : memiliki
    SALES ||--|{ SALE_ITEMS : berisi
    PRODUCTS ||--o{ SALE_ITEMS : direkam
    SALE_ITEMS ||--o{ SALE_ITEM_STOCK_LINES : merinci
    STOCK_ITEMS ||--o{ SALE_ITEM_STOCK_LINES : dirujuk
    SALES ||--o| SALE_CANCELLATIONS : dibatalkan
    SALES ||--o{ STOCK_EVENTS : memicu
    STOCK_EVENTS ||--o{ STOCK_MOVEMENTS : menghasilkan
    STOCK_ITEMS ||--o{ STOCK_MOVEMENTS : bermutasi
    APP_USERS ||--o{ IDEMPOTENCY_RECORDS : mengirim
```

Produk reguler mempunyai satu identitas stok dan tepat satu metode penjualan. Produk benang memiliki identitas stok per warna dan tidak memakai metode penjualan reguler. Data lama yang masih memiliki lebih dari satu metode dipertahankan, tetapi penambahan metode baru ditolak API. Satu baris penjualan benang dapat memiliki beberapa rincian stok warna. Satu event persediaan menghasilkan paling banyak satu baris mutasi per identitas stok. Event pembatalan boleh tanpa mutasi jika barang belum kembali.

## 3. Kamus data

### 3.1 Akses

| Tabel | Kolom dan aturan |
|---|---|
| `app_users` | `id` PK, `username varchar(80)`, `username_key varchar(80) UNIQUE`, `display_name varchar(120)`, `password_hash text`, `role varchar(16)` dengan nilai CASHIER atau MANAGER, `is_active boolean default true`, `created_at`, `updated_at`. Kunci pengguna memakai normalisasi trim dan huruf kecil. Simpan hanya hash kata sandi. |
| `user_sessions` | `id` PK, `user_id` FK, `token_digest bytea UNIQUE` berukuran 32 byte, `created_at`, `expires_at`, `revoked_at` opsional. CHECK kedaluwarsa setelah dibuat, dan pencabutan tidak lebih awal dari waktu pembuatan. Simpan digest token, bukan token mentah. Cek status akun dan peran terkini pada operasi. |

Sebelum autentikasi, `anonymous_sessions` menyimpan `token_digest bytea` 32 byte sebagai PK dan `expires_at timestamptz` berindeks. Tidak ada FK ke akun. Saat login, penghapusan sesi anonim dan insert `user_sessions` di-commit bersama. Sesi anonim kedaluwarsa dibersihkan saat penerbitan sesi anonim baru.

Tambahkan tabel `account_events` dengan `id` PK, `action varchar(24)` bernilai BOOTSTRAP, CREATE, UPDATE, ACTIVATE, DEACTIVATE, atau DELETE, `actor_id` dan `target_user_id` FK, serta `occurred_at timestamptz`. Untuk BOOTSTRAP, pelaku dan target adalah akun pertama yang baru dibuat. Jangan simpan kredensial pada event.

Serialisasikan bootstrap dan perubahan akun dengan satu kunci advisory PostgreSQL tingkat transaksi yang khusus untuk administrasi akun. Akun yang dihapus ditandai `deleted_at`, wajib nonaktif, dan tetap menyimpan identitas unik untuk riwayat. Bootstrap hanya berjalan jika belum ada akun. Pembuatan mencatat event dalam transaksi yang sama. Penonaktifan memeriksa jumlah Pengelola aktif saat memegang kunci. Jika target merupakan Pengelola aktif terakhir, tolak operasi. Bila diizinkan, ubah status akun, cabut sesi aktif, dan tulis event dalam satu commit. Pengulangan penonaktifan akun yang sudah nonaktif tidak menulis event kedua.

Pelaku bisnis disimpan melalui FK ke akun. Nama pelaku historis untuk laporan konfirmasi dan pembatalan juga disalin saat peristiwa terjadi.

### 3.2 Katalog dan saldo

| Tabel | Kolom dan aturan |
|---|---|
| `products` | `id` PK, `kind varchar(12)` dengan nilai REGULAR atau THREAD, `name varchar(160)`, `is_active boolean default true`, `archived_at timestamptz` opsional, `created_at`, `updated_at`. UNIQUE `(id, kind)` untuk FK komposit. Jenis tidak berubah setelah konfigurasi stok atau penjualan dibuat. Produk dengan riwayat stok/transaksi yang dihapus dari daftar diisi `archived_at` dan `is_active=false`; barisnya dipertahankan agar referensi historis tetap utuh. Indeks nama aktif parsial memakai `(lower(name), id) WHERE archived_at IS NULL`. |
| `product_photos` | `product_id` PK dan FK ke `products` dengan `ON DELETE CASCADE`, `jpeg bytea` 1–1.048.576 byte, `revision bigint default 1`. Menyimpan satu foto JPEG per produk; revisi dipakai untuk cache-busting URL. Foto ikut terhapus saat produk dihapus permanen dan tidak menyimpan riwayat transaksi. |
| `product_sale_units` | `id` PK, `product_id` FK komposit dengan `product_kind` yang wajib REGULAR, `label LABEL`, `label_key LABEL`, `price UNIT_PRICE`, `stock_factor FACTOR`, `is_active boolean default true`, `created_at`, `updated_at`. UNIQUE `(product_id, label_key)` dan `(id, product_id)`. |
| `stock_items` | `id` PK, `product_id` dan `product_kind` FK komposit ke produk, `color_name LABEL` dan `color_key LABEL` opsional untuk reguler dan wajib untuk benang, `base_unit LABEL`, `is_active boolean default true`, `created_at`, `updated_at`. UNIQUE `(id, product_id)`. Indeks UNIQUE parsial `(product_id)` untuk REGULAR dan `(product_id, color_key)` untuk THREAD. |
| `stock_balances` | `stock_item_id` sekaligus PK dan FK, `quantity QTY default 0 CHECK quantity >= 0`, `revision bigint default 0 CHECK revision >= 0`, `opening_set_at timestamptz` opsional, `opening_set_by` FK opsional, `updated_at`. Buat bersama identitas stok dalam satu transaksi. |

Normalisasi kunci label dan warna menggunakan trim serta lowercase. Sistem tidak menyamakan alias satuan. Admin memasukkan faktor untuk satuan penjualan reguler; faktor untuk satuan yang sama dengan stok harus 1. Penguncian satuan stok utama berlaku setelah ada mutasi pertama atau penggunaan dalam transaksi tersimpan, termasuk Transfer yang menunggu. Penambahan cakupan penguncian ini menjaga snapshot konversi menunggu tetap sebanding dengan saldo saat dikonfirmasi. Pemeriksaan perubahan satuan dan penyimpanan referensi stok mengunci baris saldo yang sama agar keduanya tidak berlomba.

Arsip hanya dilakukan untuk produk yang seluruh saldo stoknya nol dan pernah mempunyai riwayat mutasi atau transaksi. Produk tanpa riwayat dan bersaldo nol dihapus permanen. Produk berarsip tidak boleh diubah konfigurasi maupun ditulisi stoknya, tidak tampil pada daftar katalog, stok, kasir, dan Dashboard, tetapi detail serta riwayatnya tetap dapat dibaca Pengelola. Keunikan nama produk hanya berlaku di antara produk dengan `archived_at IS NULL`, sehingga produk baru boleh memakai nama yang sama dengan ID baru dan tidak mencampur riwayat.

### 3.3 Penjualan dan pembatalan

| Tabel | Kolom dan aturan |
|---|---|
| `sales` | `id` PK, `sale_number varchar(40) UNIQUE`, `method varchar(12)` CASH atau TRANSFER, `status varchar(24)` PENDING_CONFIRMATION, SUCCESS, atau CANCELLED, `revision integer default 1 CHECK revision > 0`, `total_idr IDR`, `created_by` FK, `created_at`, `updated_at`, `confirmed_at`, `confirmed_by` FK, `confirmer_name varchar(120)`, `sender_name varchar(160)` dan `bank_reference varchar(120)` opsional sesuai status. |
| `sale_items` | `id` PK, `sale_id` FK, `line_no integer CHECK line_no > 0`, `product_id` dan `product_kind` FK komposit, `sale_unit_id` opsional FK komposit `(sale_unit_id, product_id)` ke pilihan jual, `product_name varchar(160)`, `sale_unit_label LABEL`, `quantity_sold QTY CHECK quantity_sold > 0`, `unit_price UNIT_PRICE`, `subtotal_idr IDR`. UNIQUE `(sale_id, line_no)` dan `(id, product_id)`. Pilihan jual wajib pada reguler dan kosong pada benang. |
| `sale_item_stock_lines` | `sale_item_id` dan `product_id` FK komposit ke item, `stock_item_id` dan `product_id` FK komposit ke identitas stok, `color_name LABEL` snapshot opsional untuk reguler, `base_unit LABEL` snapshot, `sale_quantity QTY CHECK sale_quantity > 0`, `stock_factor FACTOR`, `stock_quantity QTY CHECK stock_quantity > 0`. PK `(sale_item_id, stock_item_id)`. CHECK `stock_quantity = sale_quantity * stock_factor`. |
| `sale_cancellations` | `sale_id` PK dan FK, `previous_status varchar(24)` PENDING_CONFIRMATION atau SUCCESS, `cancelled_at`, `cancelled_by` FK, `canceller_name varchar(120)`, `reason varchar(500)` wajib terisi untuk pembatalan SUCCESS, opsional untuk transaksi menunggu. Nominal asli diambil dari `sales.total_idr`, yang tetap historis. |

Aturan per baris penjualan:

- PENDING_CONFIRMATION hanya untuk TRANSFER. Kolom konfirmasi harus kosong. Untuk SUCCESS, `confirmed_at`, `confirmed_by`, dan `confirmer_name` wajib. Tiga kolom itu selalu sama-sama terisi atau kosong. CASH yang tersimpan hanya SUCCESS atau CANCELLED dari SUCCESS.
- TRANSFER yang pernah dikonfirmasi wajib memiliki nama pengirim dan referensi bank yang tidak kosong setelah trim. Keduanya disimpan saat konfirmasi, tetap melekat setelah pembatalan, dan kosong pada Transfer yang belum pernah dikonfirmasi serta Cash. Simpan referensi sebagai teks, pertahankan kapitalisasi, tanda, dan nol di depan, serta buang spasi tepi. Buat indeks unik parsial pada `bank_reference COLLATE "C"` dengan predikat `bank_reference IS NOT NULL`. Satu namespace referensi berlaku untuk satu rekening tujuan MVP. Jika rekening tujuan bertambah, identitas rekening harus menjadi bagian dari kunci unik sebelum perluasan tersebut.
- Subtotal harus sama dengan `round(quantity_sold * unit_price, 0)`. Layanan wajib memastikan transaksi memiliki minimal satu baris, jumlah subtotal sama dengan total, satu rincian stok pada item reguler, dan jumlah berat seluruh rincian warna sama dengan kuantitas penjualan item benang. Rincian reguler juga harus sama kuantitasnya dengan item dan mengikuti identitas stok reguler yang sama.
- Snapshot nama produk, satuan jual, harga, warna, satuan stok, dan konversi menjadi sumber riwayat. Koreksi hanya berlaku pada PENDING_CONFIRMATION. Penggantian rincian koreksi menaikkan `revision`; perubahan status juga menaikkannya. Saat dibatalkan, data konfirmasi sebelumnya dipertahankan dan status asal direkam pada catatan pembatalan.

### 3.4 Persediaan dan idempotensi

| Tabel | Kolom dan aturan |
|---|---|
| `stock_events` | `id` PK, `kind varchar(24)` OPENING, RECEIPT, ADJUSTMENT, SALE, atau SALE_REVERSAL, `sale_id` FK opsional, `occurred_at`, `actor_id` FK, `reason varchar(500)` opsional dan wajib terisi untuk ADJUSTMENT. `sale_id` wajib untuk SALE/SALE_REVERSAL dan kosong untuk event manual. UNIQUE `(sale_id, kind)` ketika sale_id terisi. |
| `stock_movements` | `event_id` FK, `stock_item_id` FK, `delta QTY`, `balance_before QTY`, `balance_after QTY`, `base_unit LABEL` snapshot. PK `(event_id, stock_item_id)`. CHECK delta ≠ 0, kedua saldo ≥ 0, dan `balance_after = balance_before + delta`. |
| `idempotency_records` | `actor_id` FK, `operation varchar(40)`, `request_key uuid`, `request_digest bytea` 32 byte, `created_at`, `response_status smallint`, `response_body jsonb`, `sale_id` dan `stock_event_id` FK opsional sesuai hasil operasi. PK `(actor_id, operation, request_key)`. Simpan respons commit yang diperlukan untuk replay tanpa menyalin nama pengirim atau kredensial. |

Jenis perubahan menentukan tanda delta melalui layanan: SALE negatif, RECEIPT dan SALE_REVERSAL positif, ADJUSTMENT bertanda sesuai selisih stok fisik, OPENING positif untuk stok awal di atas nol. Saldo awal nol tidak memerlukan mutasi, tetapi penetapan eksplisit tetap mengisi `opening_set_at` dan `opening_set_by`. Kedua kolom harus sama-sama kosong atau terisi. OPENING hanya boleh bila belum ada penetapan dan belum ada mutasi. Kunci saldo sebelum memeriksa syarat dan mencatat penetapan. Setiap mutasi menaikkan `revision` satu kali per identitas stok. Penetapan nol turut menaikkan revisi satu kali. Penyesuaian tanpa selisih tidak menaikkan revisi. Pembatalan Berhasil membuat satu SALE_REVERSAL; setiap delta adalah kuantitas fisik yang bisa dikembalikan, paling banyak sebesar debit penjualan asli per identitas stok. Jika belum ada barang yang kembali, tidak ada baris mutasi. Catatan pembatalan dan event tetap menyimpan jejak tindakan. Basis konversi untuk debit dan pengembalian dapat ditelusuri dari `sale_item_stock_lines`; satu mutasi agregat dapat bersumber dari beberapa baris dengan faktor berbeda.

## 4. Integritas dan pembagian tanggung jawab

| Mekanisme | Aturan |
|---|---|
| PK, FK, UNIQUE, CHECK | Identitas, nilai peran dan referensi pelaku, kepemilikan produk lintas tabel, eksklusivitas warna, status dan kolom yang konsisten, presisi, saldo nonnegatif, dan keunikan efek per operasi. |
| Layanan tulis dalam satu transaksi database | Izin pelaku, transisi, otorisasi produk aktif untuk item baru, jumlah item, total, keseimbangan rincian warna, kecukupan stok agregat, batas pengembalian, dan konsistensi event dengan status. |
| Hak tulis | Akun aplikasi menjalankan mutasi melalui jalur layanan. Runtime tidak diberi hak perubahan skema. Mutasi, pembatalan, dan snapshot transaksi selesai tidak ditulis ulang lewat jalur fitur biasa. |
| Pemeriksaan konsistensi operasional | Saldo harus sama dengan jumlah delta historis dari saldo nol. Rincian stok transaksi yang sukses atau pernah sukses harus sama dengan debit SALE. Catatan pembatalan sebelumnya sukses harus sesuai dengan status CANCELLED dan memiliki paling banyak satu pembalikan. |

Gunakan CHECK untuk aturan satu baris. Aturan yang menjumlahkan atau membandingkan baris antar tabel divalidasi oleh layanan dalam transaksi sebelum commit. Jangan menggantungkan CHECK pada pembacaan tabel lain. Pembelian yang menunggu dapat dikoreksi, tetapi identitas stok historis yang telah digunakan tidak boleh diganti atau dihapus.

### Izin runtime katalog dan persediaan

Setelah migrasi `001_accounts.sql` sampai `010_product_photos.sql`, pemilik skema (`pos_owner`, melalui `SET ROLE pos_owner` dari login administrator PostgreSQL) menjalankan `backend/migrations/grant_runtime.sql`. `pos_runtime` memerlukan `USAGE` pada skema `pos`, `SELECT` dan `INSERT` pada tabel katalog/persediaan (`product_photos` juga memerlukan `UPDATE`), serta `UPDATE` hanya pada kolom konfigurasi katalog (termasuk `archived_at`), perubahan saldo/revisi/penetapan awal, dan hasil klaim idempotensi. Event dan mutasi stok hanya dapat dibaca dan ditambahkan. Tidak diperlukan `DELETE` pada tabel Tahap 3, hak DDL, atau kepemilikan tabel.

Migrasi 003 menambah penjualan Cash reguler, snapshot item dan rincian stok, serta FK penjualan pada event dan hasil idempotensi. Saat mengganti satuan utama, periksa mutasi dan referensi penjualan di bawah kunci saldo yang sama. Runtime hanya membaca dan menambah data ketiga tabel penjualan; `USAGE` pada `pos.sales_id_seq` diperlukan untuk alokasi nomor `TB-<id>`.

Migrasi `004_thread_cash_sales.sql` memperluas tabel yang sama untuk CASH benang: `sale_unit_id` tetap wajib untuk REGULAR dan harus null untuk THREAD. Tiap rincian stok menyimpan snapshot `color_name` pada penjualan benang. Hak `SELECT` dan `INSERT` tingkat tabel dari migrasi sebelumnya sudah cukup untuk `pos_runtime`.

Migrasi 005 menambah status Transfer, referensi bank unik, catatan pembatalan dan event `SALE_REVERSAL`. Runtime mendapat `UPDATE` pada kolom transisi, pembayaran, dan total di `sales`; `DELETE` pada dua tabel rincian untuk mengganti item setelah layanan mengunci dan memvalidasi Transfer menunggu; serta `SELECT, INSERT` pada `sale_cancellations`. Pengembalian fisik dibaca dari mutasi event pembalikan, terpisah dari debit penjualan asli.

Migrasi 007 menambah tabel `replaced_sale_products` untuk mengingat produk yang terdampak koreksi transaksi dan mengizinkan penghapusan terbatas produk yang belum pernah dipakai. Migrasi 008 menambah kolom `archived_at` pada `products` beserta indeks nama aktif parsial; runtime mendapat `UPDATE` pada kolom `archived_at`. Produk yang memiliki riwayat tidak dihapus permanen melainkan diarsipkan dengan mengisi `archived_at`.

## 5. Protokol perubahan data dan konkurensi

Gunakan READ COMMITTED untuk operasi tulis dengan penguncian eksplisit. Urutan penguncian untuk perubahan penjualan adalah kunci idempotensi → baris transaksi bila sudah ada → saldo terdampak dalam urutan naik `stock_item_id`. Operasi manual persediaan mengunci saldo yang relevan dengan urutan sama. Jalur admin yang mengubah dimensi satuan stok juga mengikuti penguncian saldo.

1. Sebelum perubahan bisnis, klaim `(actor_id, operation, request_key)` menggunakan INSERT dalam transaksi yang sama. Implementasi boleh menempatkan kolom respons sebagai nullable sementara selama transaksi; gunakan constraint trigger deferred atau prosedur commit penulisan untuk menjamin baris yang di-commit selalu punya respons. Jika konflik kunci, tunggu transaksi pemilik dan ambil rekaman yang sudah committed. Digest yang berbeda ditolak. Digest sama mengembalikan hasil tersimpan setelah izin pelaku diperiksa kembali.
2. Periksa peran, status, dan versi transaksi. Harga reguler saat simpan berasal dari konfigurasi tervalidasi. Baca harga, faktor, dan satuan stok dalam satu snapshot per operasi. Untuk item baru, bandingkan ketiganya dengan nilai ekspektasi dari kasir. Perbedaan menghasilkan konflik sebelum penjualan atau stok ditulis. Pada koreksi yang merujuk item reguler lama dengan produk dan satuan jual yang sama, perbandingan memakai snapshot transaksi tersebut. Jika transaksi baru atau koreksi menciptakan referensi baru ke stok, periksa lagi satuan stok setelah saldo dikunci agar perubahan satuan yang berlangsung serentak tetap terdeteksi. Konfirmasi Transfer memakai snapshot total tersimpan. Bila versi basi, kembalikan konflik sebelum mengurangi stok.
3. Kunci saldo, periksa agregat kuantitas dan saldo terbaru, kemudian simpan sale, event, mutasi, serta saldo dalam satu commit. Dalam penyesuaian, bandingkan revisi yang dibawa dari awal hitung dengan revisi terkunci sebelum menghitung selisih. Dalam konfirmasi Transfer, tulis referensi dengan constraint unik database. Jika konflik constraint referensi, rollback seluruh konfirmasi dan petakan ke konflik referensi pada API. Untuk pembatalan Berhasil, periksa status dan debit asli sebelum menyimpan event pembalikan. Untuk Transfer menunggu, pembatalan tidak membuat event stok.
4. Catat hasil idempotensi sebelum commit. Kegagalan bisnis atau rollback tidak meninggalkan catatan operasi berhasil. Saat hasil commit tidak diketahui oleh klien, klien memakai kunci dan isi permintaan yang sama. Retry database akibat konflik sementara harus mengulang seluruh transaksi. Jangan mengganti kunci hanya karena respons terputus.
5. Untuk koreksi Transfer, kunci transaksi dan validasi versi sebelum mengganti item. Periksa referensi satuan dan stok yang baru dipakai, lalu perbarui total serta versi bersama rincian. Konfirmasi yang datang dari tampilan lama tidak boleh memakai total baru secara diam-diam.

Pilih mekanisme claim secara eksplisit pada implementasi DDL: kolom hasil nullable selama transaksi, dengan constraint trigger deferred yang membaca kondisi akhir baris berdasarkan PK. Dengan cara ini, klaim dapat dibuat sebelum ID hasil tersedia dan baris belum selesai tidak bisa ikut commit. Kunci untuk operasi keuangan dipertahankan bersama riwayat supaya permintaan ulang lama tidak menggandakan efek.

## 6. Indeks dan jalur baca

| Tabel | Indeks tambahan yang dirancang | Jalur baca |
|---|---|---|
| `user_sessions` | `(user_id, expires_at)` | Sesi akun dan pencabutan |
| `products` | `(lower(name), id) WHERE is_active` | Pencarian awalan dan pengurutan katalog |
| `sales` | `(created_at DESC, id DESC)` | Riwayat dan lima transaksi terakhir |
| `sales` | `(created_at, id) WHERE status = 'PENDING_CONFIRMATION' AND method = 'TRANSFER'` | Antrean Transfer lintas periode |
| `sales` | `(confirmed_at, id) WHERE status = 'SUCCESS'` dan `(method, confirmed_at, id) WHERE status = 'SUCCESS'` | Ringkasan dan detail penjualan periode |
| `sale_cancellations` | `(cancelled_at, sale_id) WHERE previous_status = 'SUCCESS'` | Pembatalan pada periode pelaporan |
| `sale_item_stock_lines` | `(stock_item_id, sale_item_id)` | Penelusuran pemakaian identitas stok |
| `stock_movements` | `(stock_item_id, event_id DESC)` | Riwayat saldo dan audit per produk atau warna |

Gunakan indeks yang sudah tercipta dari PK serta UNIQUE. Pembacaan hasil operasi penjualan memakai PK `idempotency_records (actor_id, operation, request_key)`. Gunakan ID pelaku dari sesi dan kode operasi asal yang disepakati API. Hanya baca hasil committed. Jangan memakai read replica yang tertinggal untuk keputusan pemulihan. Operasi yang belum committed tidak meninggalkan hasil yang dapat dibaca. Detail stok membaca `stock_items` dan `stock_balances` melalui PK, dengan nama produk dari FK, dalam satu query. Indeks `(sale_id, line_no)` mendukung daftar item. Indeks `(product_id, label_key)` mendukung pilihan satuan per produk. Untuk pencarian nama pengirim, mulai dengan pencocokan substring tanpa membedakan kapital pada populasi laporan terfilter. Tambahkan indeks khusus hanya jika jalur baca tersebut membutuhkan optimasi.

Laporan sales memakai filter status SUCCESS dan interval waktu konfirmasi. Laporan pembatalan mengambil `previous_status = 'SUCCESS'` dan interval waktu pembatalan, lalu merujuk transaksi asli untuk filter metode dan nama pengirim. Gunakan rentang `[start_at, end_at)` dalam instan. Jumlah transaksi dan omzet dihitung sebelum bergabung dengan item. Untuk pembatalan lintas periode, pengeluaran dari omzet terjadi pada periode konfirmasi karena status sudah CANCELLED. Baris pembatalan tampil pada periode pembatalan tanpa dikurangkan lagi dari omzet.

Dashboard memakai query sales yang sama untuk periode omzet, query antrean lintas periode, dan saldo nol untuk stok aktif. Laporan di aplikasi dan ekspor Excel memakai filter yang sama. Saat mengambil beberapa lembar, gunakan satu transaksi baca READ ONLY REPEATABLE READ untuk materialisasi data sumber, lalu tutup snapshot sebelum menulis file. Nama pengirim dan label dari input pengguna diekspor sebagai sel teks.

Migrasi `006_reporting_indexes.sql` menambah indeks parsial waktu konfirmasi untuk `SUCCESS` dan waktu pembatalan untuk pembatalan dari `SUCCESS`. Dashboard, laporan dan ekspor menggunakan izin baca runtime yang sudah diberikan pada tahap sebelumnya.

## 7. Contoh pemetaan transaksi

Kasir mencatat benang putih 0,5 kg dan hitam 0,25 kg, masing-masing menggunakan harga acuan Rp80.000/kg. Satuan stok kedua warna adalah g. Tersimpan satu `sale_items` dengan kuantitas 0,75 dan subtotal Rp60.000, serta dua `sale_item_stock_lines` dengan faktor 1.000 dan kebutuhan stok 500 g serta 250 g. Selama Transfer menunggu, belum ada event SALE. Setelah dikonfirmasi, satu event SALE mencatat dua delta sebesar −500 g dan −250 g.

Jika pengelola membatalkan penjualan tersebut kemudian dan hanya benang putih sudah tersedia kembali di toko, satu event SALE_REVERSAL mencatat +500 g untuk putih. Saldo benang hitam tidak berubah. Nilai transaksi, pembayaran, rincian warna, dan debit asli tetap dapat ditelusuri. Omzet periode konfirmasi berkurang Rp60.000 saat laporan dihitung ulang.

## 8. Keterlacakan ke PRD

| Bagian desain | Rujukan |
|---|---|
| Katalog, pilihan satuan, dan snapshot harga | FR-01–FR-06, AC-01–AC-07, AC-10–AC-13, AC-27 |
| Saldo, mutasi, dan konfirmasi atomik | FR-10–FR-14, AC-09, AC-13–AC-18 |
| Transfer menunggu, nama pengirim, dan koreksi | FR-13–FR-17, AC-16–AC-22, AC-28 |
| Dashboard dan laporan | FR-07–FR-09, FR-17–FR-20, AC-08, AC-22–AC-25 |
| Pembatalan, pengembalian, dan pembatasan peran | FR-21–FR-22, AC-26, AC-29–AC-31 |

## 9. Dasar teknis PostgreSQL

- [Numeric Types](https://www.postgresql.org/docs/current/datatype-numeric.html) menjelaskan desimal eksak, pembulatan numeric, dan penyesuaian skala saat kolom memakai typmod.
- [Constraints](https://www.postgresql.org/docs/current/ddl-constraints.html) menjelaskan CHECK, kunci unik, dan FK.
- [Explicit Locking](https://www.postgresql.org/docs/current/explicit-locking.html) dan [Transaction Isolation](https://www.postgresql.org/docs/current/transaction-iso.html) menjadi dasar penguncian tulis dan snapshot laporan.
