# Toko Berkah POS

Toko Berkah POS adalah aplikasi kasir berbasis web yang dirancang untuk toko perlengkapan konveksi. Aplikasi ini mencakup pencatatan penjualan, pengelolaan stok, dan laporan penjualan yang dapat diekspor ke Excel.

**Status proyek** — Backend Go dapat dijalankan secara lokal dan siap untuk integrasi frontend. API mencakup akun dan sesi, katalog, persediaan, penjualan Cash dan Transfer, pembatalan, Dashboard, laporan, dan ekspor Excel. Frontend Vue belum diimplementasikan. Acuan produk: PRD v1.1 dan [dokumen implementasi](.agents/docs).

## Cakupan Backend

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

## Setup Backend di Windows

Prasyarat: Go sesuai [`backend/go.mod`](backend/go.mod) (saat ini 1.27.1), PostgreSQL 17 yang berjalan lokal, dan PowerShell. Untuk uji sesi dengan browser, siapkan juga reverse proxy HTTPS lokal seperti [Caddy](https://caddyserver.com/docs/install).

### 1. Buat database dan role

Jalankan dari root repo. Sesuaikan lokasi `psql.exe`, port, dan nama administrator PostgreSQL jika instalasi lokal berbeda.

```powershell
cd backend
$psql = 'C:\Program Files\PostgreSQL\17\bin\psql.exe'
& $psql -X -v ON_ERROR_STOP=1 -h 127.0.0.1 -p 5432 -U postgres -d postgres
```

Di prompt `psql`, buat role jika belum tersedia, tentukan kata sandi melalui prompt, dan buat database kosong:

```sql
CREATE ROLE pos_owner LOGIN;
\password pos_owner
CREATE ROLE pos_runtime LOGIN;
\password pos_runtime
CREATE DATABASE toko_berkah_dev OWNER pos_owner;
\q
```

`pos_owner` menerapkan migrasi. `pos_runtime` digunakan oleh bootstrap dan server; role ini tidak memiliki skema dan tidak mendapat hak DDL dari skrip grant.

### 2. Terapkan migrasi dan izin runtime

```powershell
$owner = 'postgresql://pos_owner@127.0.0.1:5432/toko_berkah_dev'
$files = @(
    '001_accounts.sql'
    '002_catalog_inventory.sql'
    '003_regular_cash_sales.sql'
    '004_thread_cash_sales.sql'
    '005_transfer_cancellations.sql'
    '006_reporting_indexes.sql'
    'grant_runtime.sql'
)
foreach ($file in $files) {
    & $psql -X -v ON_ERROR_STOP=1 -d $owner -f ".\migrations\$file"
    if ($LASTEXITCODE -ne 0) { throw "Gagal menerapkan $file" }
}
```

Jalankan file bernomor sekali dan berurutan. Pada database yang sudah dipakai, mulai dari migrasi pertama yang belum diterapkan. `psql` akan meminta kata sandi jika belum disediakan oleh password file PostgreSQL.

### 3. Bootstrap dan jalankan Go

| Environment variable | Arti |
| --- | --- |
| `DATABASE_URL` | Wajib untuk bootstrap dan server. Gunakan koneksi `pos_runtime`. |
| `HTTP_ADDR` | Alamat HTTP internal Go. Default `127.0.0.1:8080`. |
| `APP_ORIGIN` | Origin HTTPS yang dilihat browser, termasuk port nonstandar dan tanpa slash akhir. Default `https://localhost`. |
| `STORE_TIMEZONE` | Zona waktu IANA untuk sesi, Dashboard, dan laporan. Default `Asia/Jakarta`. |

Go membaca environment proses; [`backend/.env.example`](backend/.env.example) hanya referensi dan tidak dimuat otomatis. Untuk koneksi, simpan kata sandi lokal dalam password file PostgreSQL Windows (`%APPDATA%\postgresql\pgpass.conf`, format `host:port:database:user:password`) atau gunakan URL lokal yang memuat kata sandi dengan pengodean URL yang sesuai. Jangan simpan kredensial di repo.

```powershell
$env:DATABASE_URL = 'postgresql://pos_runtime@127.0.0.1:5432/toko_berkah_dev?sslmode=disable'
$env:HTTP_ADDR = '127.0.0.1:8080'
$env:APP_ORIGIN = 'https://localhost:8443'
$env:STORE_TIMEZONE = 'Asia/Jakarta'

go run ./cmd/bootstrap -username pengelola -display-name 'Pengelola Toko'
if ($LASTEXITCODE -ne 0) { throw 'Bootstrap gagal' }
go run ./cmd/server
```

Bootstrap meminta kata sandi akun Pengelola tanpa echo dan hanya dijalankan ketika tabel akun masih kosong. Pada startup berikutnya langsung jalankan server.

### 4. Cek kesehatan dan sesi HTTPS

Di PowerShell kedua, cek endpoint internal:

```powershell
Invoke-RestMethod http://127.0.0.1:8080/api/v1/health
Invoke-RestMethod http://127.0.0.1:8080/api/v1/ready
```

Untuk uji API HTTPS lokal, jalankan proxy berikut di terminal terpisah. Gunakan sertifikat lokal yang dipercaya browser dan klien PowerShell; Caddy dapat mengelola CA lokal melalui `--internal-certs`.

```powershell
caddy reverse-proxy --from https://localhost:8443 --to http://127.0.0.1:8080 --internal-certs --disable-redirects
```

Origin harus sama persis dengan `APP_ORIGIN`; jangan campur `localhost` dan `127.0.0.1` pada URL publik. Saat frontend tersedia, sajikan UI di origin yang sama dan teruskan `/api/v1` beserta seluruh path ke Go, tanpa menghapus prefix.

```powershell
$origin = 'https://localhost:8443'
$api = "$origin/api/v1"
$anon = Invoke-RestMethod "$api/auth/session" -SessionVariable web
$account = Get-Credential -UserName pengelola -Message 'Akun Pengelola POS'
$body = @{
    username = $account.UserName
    password = $account.GetNetworkCredential().Password
} | ConvertTo-Json
$login = Invoke-RestMethod "$api/auth/login" -Method Post -WebSession $web `
    -Headers @{ Origin = $origin; 'X-CSRF-Token' = $anon.data.csrf_token } `
    -ContentType 'application/json' -Body $body
Remove-Variable body, account
(Invoke-RestMethod "$api/auth/session" -WebSession $web).data.user
Invoke-RestMethod "$api/dashboard" -WebSession $web
Invoke-RestMethod "$api/auth/logout" -Method Post -WebSession $web `
    -Headers @{ Origin = $origin; 'X-CSRF-Token' = $login.data.csrf_token }
```

### Kontrak integrasi frontend

- Mulai dari `GET /api/v1/auth/session`; `data.user` bernilai `null` sebelum login. Browser mengelola cookie sesi `HttpOnly`, `Secure`, `SameSite=Lax`. Kirim `X-CSRF-Token` pada `POST`, `PUT`, dan `PATCH`, serta gunakan token baru dari respons login. Logout sukses mengembalikan `204` tanpa body.
- Kasir mendapat ringkasan Dashboard hari ini dan `trend: null`. Pengelola mendapat tren awal tujuh hari dan dapat mengirim `date_from` serta `date_to` berpasangan. Antrean Transfer tidak terikat periode.
- Baca kesalahan dari `application/problem+json`, terutama `code` dan `detail`; `errors` per field opsional. `X-Request-Id` cocok dengan `request_id` di body. Perlakukan `CSRF_INVALID` sebagai alasan mengambil sesi terkini, bukan izin mengulang mutasi secara otomatis.
- Ketika hasil simpan tidak diketahui, panggil `GET /api/v1/sales/operation-results/{request_key}?operation=SALE_CREATE` (atau kode operasi asal). `404 OPERATION_RESULT_NOT_FOUND` belum memastikan bahwa penyimpanan gagal. Jika diulang, pakai kunci dan payload asli.
- Untuk ekspor, gunakan filter laporan yang sama tanpa cursor. Jika respons sukses, proses body sebagai berkas XLSX dan baca nama dari `Content-Disposition`; jika gagal, baca Problem Details.
