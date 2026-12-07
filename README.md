# Toko Berkah POS

Toko Berkah POS adalah aplikasi kasir berbasis web yang dirancang untuk toko perlengkapan konveksi. Aplikasi ini mencakup pencatatan penjualan, pengelolaan stok, dan laporan penjualan yang dapat diekspor ke Excel.

**Status proyek** — Tahap desain teknis. PRD v1.1 sudah ditetapkan dan dokumen implementasi tersedia di [`.agents/docs`](.agents/docs). Aplikasi belum dapat dijalankan dari repositori ini.

## Fitur yang Dirancang

| Area | Cakupan |
| --- | --- |
| Dashboard | Halaman pertama setelah login, dengan ringkasan penjualan, transfer yang menunggu konfirmasi, dan daftar stok habis sesuai peran pengguna. |
| Penjualan barang reguler | Satu produk dapat dijual dalam beberapa satuan, seperti pcs, pak, atau lusin, dengan harga masing-masing. |
| Penjualan benang kiloan | Kasir memasukkan harga acuan dan satuan, menimbang benang secara manual, lalu mencatat berat per warna. Warna dengan harga dan satuan yang sama dapat dicatat dalam satu item. |
| Pembayaran | Mendukung Cash dan Transfer. Kasir memeriksa dana masuk dan mencatat nama pengirim serta nomor referensi sebelum mengonfirmasi Transfer. |
| Persediaan | Mencatat stok barang reguler dan benang per warna, penerimaan barang, penyesuaian stok, dan riwayat mutasi. Stok berkurang saat transaksi berhasil. |
| Laporan penjualan | Menampilkan omzet, transaksi, rincian barang, dan pembatalan. Laporan dapat difilter dan diekspor ke Excel (`.xlsx`). |

## Teknologi

| Komponen | Teknologi |
| --- | --- |
| Frontend | Vue 3 dengan JavaScript |
| Backend | Go |
| Database | PostgreSQL |
| API | REST dengan JSON, menggunakan prefix `/api/v1` |
| Autentikasi | Sesi aplikasi berbasis cookie dengan peran Kasir dan Pengelola |

## Dokumentasi Implementasi

| Dokumen | Isi |
| --- | --- |
| [Product Requirements Document](.agents/docs/PRD_Toko_Berkah_POS.md) | Cakupan MVP, alur operasional, aturan bisnis, dan kriteria penerimaan. |
| [Technical Design Document](.agents/docs/Toko_Berkah_POS_Technical_Design_Document.md) | Arsitektur, hak akses, status transaksi, serta aturan pembayaran dan persediaan. |
| [Database Specification](.agents/docs/Toko_Berkah_POS_Database_Specification.md) | ERD, kamus data, aturan integritas, dan indeks. |
| [API Specification](.agents/docs/Toko_Berkah_POS_API_Specification.md) | Endpoint, format request dan response, validasi, serta penanganan konflik. |
| [UI and Screen Flow Specification](.agents/docs/Toko_Berkah_POS_UI_and_Screen_Flow_Specification.md) | Navigasi, susunan layar, formulir, dan respons antarmuka terhadap hasil API. |

## Pengembangan

Proyek ini dibangun dari awal dengan mengacu pada PRD dan dokumen teknis di atas. Panduan instalasi, konfigurasi, dan cara menjalankan aplikasi secara lokal akan ditambahkan setelah frontend dan backend siap dijalankan.