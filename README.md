# Toko Berkah POS

**Toko Berkah POS** adalah aplikasi kasir (Point of Sale) berbasis web yang dirancang khusus untuk operasional toko perlengkapan konveksi. Sistem ini membantu kasir dan pengelola mencatat penjualan tunai maupun transfer, memantau stok per warna/satuan secara akurat, serta menghasilkan laporan penjualan yang siap diekspor ke Excel.

---

## Fitur Utama

### 1. Tiga Mode Penentuan Harga Produk
Dirancang menyesuaikan cara jual barang di toko perlengkapan konveksi:
- **Harga tetap** — Satu satuan per produk (misalnya `pcs`, `lusin`, `pack`, `roll`) dengan harga tetap dan pengurangan stok 1:1.
- **Harga eceran** — Untuk barang yang harga jualnya ditentukan langsung di kasir (misalnya benang jahit satuan, jarum, busa). Mendukung produk **dengan pilihan warna** maupun **tanpa warna**.
- **Ditimbang (Benang Kiloan)** — Stok dicatat dalam satuan `pcs` per warna. Saat transaksi, kasir memilih warna & jumlah `pcs`, lalu menginput manual **harga per kg**, **hasil timbang (kg)**, dan **harga jual** sesuai layar timbangan toko.

### 2. Transaksi Kasir (Tunai & Transfer)
- Pencarian produk cepat, keranjang transaksi, dan tampilan struk penjualan.
- **Pembayaran Tunai:** Langsung selesai dan otomatis memotong stok.
- **Pembayaran Transfer:** Masuk ke antrean **Cek Transfer** sampai dana diverifikasi (mencatat nama pengirim, bank, dan nomor referensi).
- **Pembatalan Transaksi:** Transaksi Transfer yang masih menunggu konfirmasi dapat dibatalkan beserta catatan alasannya sebelum dana dikonfirmasi.

### 3. Manajemen Produk & Stok
- Tambah, ubah, nonaktifkan, atau arsipkan produk lengkap dengan foto produk.
- Pencatatan **Stok awal**, **Barang masuk**, dan **Hasil hitung fisik** (stok opname) dengan deteksi konflik revisi stok.
- Riwayat mutasi stok untuk melacak setiap perubahan keluar-masuk barang.

### 4. Beranda Operasional
- Ringkasan omzet total, jumlah transaksi berhasil, serta rincian omzet Tunai dan Transfer.
- **Tren omzet 7 hari** (khusus Pengelola) dengan filter rentang tanggal.
- Kartu pantauan cepat untuk **Transfer menunggu konfirmasi**, **Stok habis**, dan **Transaksi terbaru**.

### 5. Laporan Penjualan & Ekspor Excel (`.xlsx`)
- Filter laporan berdasarkan rentang tanggal dan metode pembayaran (`Tunai` / `Transfer`).
- Dua tampilan rincian: **Transaksi** dan **Rekap Produk**.
- Ekspor langsung ke file **Excel (`.xlsx`)** berisi Ringkasan Omzet dan Rincian Penjualan sesuai filter aktif.

### 6. Keamanan & Manajemen Akun
- Autentikasi berbasis sesi cookie (`HttpOnly`, `Secure`, `SameSite=Lax`) dan proteksi **CSRF**.
- Pembatasan percobaan login dan reset kata sandi (*rate limiter*), mendukung mode reverse proxy (`TRUST_PROXY`).
- Pengelolaan akun Kasir/Pengelola serta fitur lupa kata sandi menggunakan **PIN pemulihan 6 digit**.

---

## Peran Pengguna

| Fitur | Kasir | Pengelola |
| --- | :---: | :---: |
| Beranda ringkasan harian & transaksi terbaru | ✓ | ✓ |
| Grafik tren omzet & filter rentang tanggal | — | ✓ |
| Buat transaksi (Tunai & Transfer) | ✓ | — |
| Cek & konfirmasi antrean Transfer | ✓ | ✓ |
| Riwayat & pembatalan transaksi | ✓ | ✓ |
| Kelola produk, foto, & stok | — | ✓ |
| Laporan penjualan & ekspor Excel | — | ✓ |
| Kelola akun & reset PIN pemulihan | — | ✓ |

---

## Teknologi & Arsitektur

| Lapisan | Teknologi |
| --- | --- |
| **Frontend** | Vue 3, Vite, Tailwind CSS v4, Lucide Icons |
| **Backend** | Go (`net/http`), `pgx/v5`, `excelize/v2`, `bcrypt` |
| **Database** | PostgreSQL 17 / Supabase (`pos` schema dengan pemisahan role `pos_owner` & `pos_runtime`) |
| **API** | REST JSON di prefix `/api/v1` dengan standar error `application/problem+json` |

---
