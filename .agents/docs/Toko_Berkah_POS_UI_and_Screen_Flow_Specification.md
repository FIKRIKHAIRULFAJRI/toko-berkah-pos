# Spesifikasi UI dan Alur Layar — Toko Berkah POS

**Versi dokumen** — Draft v0.3  
**Acuan** — PRD Final v1.1, TDD v0.4, Spesifikasi Database v0.4, Spesifikasi API v0.4  
**Target** — Aplikasi web Vue 3 dengan JavaScript dan API Go satu origin  
**Cakupan** — Navigasi, susunan layar, formulir, hak akses, perubahan status, dan penanganan hasil API

## 1. Tata letak dan interaksi

Gunakan tata letak kasir yang mengutamakan input cepat. Pada layar lebar, menu berada di kiri dan halaman transaksi menempatkan pencarian produk di kiri serta keranjang di kanan. Pada layar sempit, tampilkan pencarian dan keranjang dalam satu kolom. Sediakan ringkasan total dan akses ke pembayaran pada bilah bawah yang tidak menutupi field atau tombol saat fokus. Tabel pengelola bisa bergulir horizontal dengan nomor dan aksi tetap mudah dijangkau. Tampilan transaksi sempit dapat memakai kartu.

Tampilkan angka dengan format Indonesia, misalnya **Rp80.000** dan **0,75 kg**. Field desimal menerima koma atau titik sebagai pemisah desimal tunggal, tanpa pemisah ribuan. Beri petunjuk format jika diperlukan. Normalisasi sebagai string desimal saat dikirim ke API, misalnya **0,75** menjadi `"0.75"`. Gunakan hasil server untuk subtotal dan total yang disetujui. Waktu mengikuti zona toko dari sesi. Jangan meneruskan nama pengguna, nama pengirim, atau label satuan sebagai HTML.

Gunakan label eksplisit pada semua input, fokus keyboard terlihat, urutan fokus mengikuti urutan baca, dan status memakai teks selain warna. Dialog memiliki judul, tindakan utama, serta Jeda/Kembali bila relevan. Saat dialog ditutup, kembalikan fokus ke pemicunya. Kesalahan field tampil di dekat input; pindahkan fokus ke kesalahan pertama setelah submit gagal. Perubahan penting seperti total, simpan berhasil, atau konflik status diumumkan sebagai pesan status yang bisa dijangkau pembaca layar.

## 2. Peta layar dan akses

| Layar | Rute UI | Kasir | Pengelola | API utama |
|---|---|---|---|---|
| Masuk | /login | Publik | Publik | GET /auth/session, POST /auth/login |
| Dashboard | /dashboard | Ya | Ya | GET /dashboard |
| Stok habis | /dashboard/stok-habis | Ya | Ya | GET /dashboard/out-of-stock |
| Transaksi baru | /transaksi/baru | Ya | — | GET /products, GET /products/{product_id}, POST /sales/preview, POST /sales |
| Antrean Transfer | /transaksi/transfer | Buka dan tindak lanjuti | Lihat | GET /sales dengan method=TRANSFER dan status=PENDING_CONFIRMATION |
| Riwayat transaksi | /transaksi | Ya | Ya | GET /sales |
| Detail transaksi | /transaksi/:id | Ya | Ya | GET /sales/{sale_id} |
| Koreksi Transfer | /transaksi/:id/koreksi | Hanya Transfer menunggu | — | GET /sales/{sale_id}, POST /sales/preview, PUT /sales/{sale_id}/items |
| Produk | /produk | — | Ya | GET /products, POST /products |
| Detail dan konfigurasi produk | /produk/:id | — | Ya | GET/PATCH /products/{product_id}, endpoint pilihan jual dan identitas stok |
| Stok | /stok | — | Ya | GET /stock-items |
| Detail dan mutasi stok | /stok/:id | — | Ya | GET /stock-items/{stock_item_id}, GET /stock-items/{stock_item_id}/movements, endpoint opening, receipts, adjustments |
| Laporan penjualan | /laporan | — | Ya | GET /reports/sales/summary, transactions, products, cancellations, export |
| Pengelolaan akun | /akun | — | Ya | GET /users, POST /users, POST /users/{user_id}/deactivate |

Path API di atas relatif terhadap `/api/v1`. Menu kasir berisi Dashboard, Transaksi Baru, Cek Transfer, dan Riwayat. Menu pengelola berisi Dashboard, Cek Transfer, Riwayat, Produk, Stok, Laporan, dan Akun. Aksi pembayaran dan pembatalan dibuka dari detail, sehingga tautan detail tetap bisa dibagikan ke pengguna yang memiliki akses. UI menyembunyikan menu dan aksi yang tidak diizinkan. Jika URL dibuka langsung tanpa izin, tampilkan halaman akses ditolak dengan tautan Dashboard. Backend tetap memutuskan izin.

## 3. Masuk, sesi, dan Dashboard

### 3.1 Masuk

Form memuat **Nama pengguna**, **Kata sandi**, dan tombol **Masuk**. Ambil sesi anonim dan token CSRF lewat GET /auth/session sebelum POST /auth/login. Saat login berhasil, arahkan ke Dashboard untuk kedua peran. Saat login gagal, pertahankan nama pengguna dan kosongkan kata sandi. Gunakan pesan generik untuk kredensial tidak valid. Jangan simpan kata sandi atau token CSRF dalam penyimpanan persisten. Aksi **Keluar** menjalankan POST /auth/logout dan kembali ke layar masuk setelah berhasil.

### 3.2 Dashboard

| Area layar | Isi dan perilaku |
|---|---|
| Ringkasan | Omzet total, jumlah transaksi Berhasil, omzet Cash, dan omzet Transfer. Kasir melihat hari ini. Pengelola dapat memilih Hari Ini, 7 Hari Terakhir, Bulan Ini, atau tanggal khusus. |
| Transfer Menunggu Konfirmasi | Jumlah dan hingga lima transaksi tertua. Tampilkan nomor, waktu dibuat, dan total. Tombol **Lihat semua** membuka antrean lengkap. Periode ringkasan tidak membatasi antrean. |
| Tren omzet | Khusus pengelola. Tampilan awal tujuh hari termasuk hari ini. Ketika filter periode dipilih, grafik mengikuti periode tersebut. Sediakan nilai per tanggal dalam bentuk yang bisa dibaca tanpa bergantung pada warna grafik. |
| Stok habis | Jumlah dan cuplikan maksimal lima identitas stok aktif dengan saldo nol. Tampilkan nama produk, warna bila ada, dan satuan stok. **Lihat semua** membuka daftar lengkap. |
| Transaksi terbaru | Maksimal lima transaksi dengan nomor, metode, status, total, dan waktu pembuatan. Klik membuka detail. |
| Akses cepat | **Transaksi Baru** untuk kasir; **Cek Transfer** sesuai hak akses; **Lihat Laporan** untuk pengelola. |

## 4. Kasir dan pembayaran

### 4.1 Susunan layar transaksi

| Kolom produk | Kolom keranjang |
|---|---|
| Input pencarian awalan nama, jenis produk, hasil pencarian, dan pemilih satuan jual atau formulir timbang. | Daftar item, jumlah atau berat, satuan, harga per satuan, subtotal, **Ubah**, dan **Hapus**. |
| Ketersediaan stok dan satuan ditampilkan saat memilih item. | Ringkasan total dari pratinjau backend, tombol **Pilih Pembayaran**, dan lokasi pesan konflik. |

Fokus awal berada di pencarian. Gunakan GET /products dengan `q` dan filter jenis, lalu GET detail produk terpilih. Pada perubahan keranjang, tandai pratinjau lama tidak berlaku. Pratinjau baru memakai POST /sales/preview. Abaikan respons pencarian atau pratinjau yang sudah didahului input lebih baru. Saat pratinjau gagal, pertahankan keranjang dan beri aksi coba ulang. Submission hanya aktif untuk keranjang valid dengan pratinjau terkini. Jika item belum lengkap, simpan sebagai nilai formulir sementara dalam halaman sampai kasir menyelesaikannya.

### 4.2 Barang reguler

1. Kasir memilih barang dan satuan jual aktif, misalnya **Jarum — lusin**. Tampilkan harga per satuan, kuantitas, dan faktor ke satuan stok. Kuantitas wajib positif.
2. Saat item masuk keranjang, tampilkan subtotal pratinjau dan kebutuhan stok, misalnya **2 lusin × Rp11.000 = Rp22.000** dan **24 pcs dari stok**.
3. Untuk simpan, isi `expected_unit_price_idr`, `expected_stock_factor`, dan `expected_stock_unit` dari hasil yang terakhir ditinjau. Jika harga, faktor, atau satuan berubah, tampilkan dialog **Tinjau perubahan barang** dengan nilai sebelumnya dan terbaru. Contoh **2 pak akan mengurangi 24 pcs, sebelumnya 20 pcs**. Setelah pratinjau baru, tombol **Gunakan perubahan** kembali ke ringkasan pembayaran. Selesaikan transaksi hanya dengan tindakan simpan baru yang eksplisit.

### 4.3 Benang kiloan

| Bagian formulir | Field dan perilaku |
|---|---|
| Harga sebelum menimbang | **Harga per satuan** dan **Satuan timbang** adalah input wajib. Satuan timbang berupa teks bebas. Field berat diaktifkan setelah harga positif dan satuan terisi. |
| Rincian timbang | Kasir memilih warna dari stok, menimbang manual, lalu mengisi **Berat [satuan yang diketik]**. Satu warna hanya sekali per item. **Tambah warna** menambahkan rincian pada item yang sama. |
| Konversi untuk stok | Tampilkan satuan stok di setiap warna. Jika label berbeda dari satuan timbang, minta **1 [satuan timbang] = [faktor] [satuan stok]**. Tampilkan kebutuhan stok hasil konversi. Jika label sama setelah trim dan lowercase, faktor 1. Kasir tidak memilih satuan timbang dari daftar satuan stok. |
| Ringkasan | Tampilkan daftar berat per warna, total berat, harga per satuan, dan subtotal gabungan. Contoh putih **0,5 kg** dan hitam **0,25 kg** menghasilkan **0,75 kg × Rp80.000 = Rp60.000**. |

Tampilkan **Konfirmasi ulang hasil timbang** ketika harga setelah penimbangan berubah. Saat satuan diubah, kasir harus memasukkan kembali atau mengonfirmasi angka timbang dalam satuan baru dan meninjau konversinya. Warna dengan harga berbeda ditambahkan sebagai item lain. POST /sales/preview menghitung ulang angka setelah input lengkap. Request simpan menyertakan satuan stok yang dilihat kasir per warna agar perubahan satuan dapat terdeteksi.

### 4.4 Pilih metode dan simpan

Pembayaran menampilkan total terbaru dan pilihan **Cash** atau **Transfer**. Satu metode per transaksi. Tombol kembali mempertahankan isi keranjang.

| Cash | Transfer |
|---|---|
| Setelah uang diterima, kasir menekan **Konfirmasi Cash**. Kirim POST /sales dengan method CASH. | Kasir menekan **Simpan Transfer**. Kirim POST /sales dengan method TRANSFER. Pelanggan mentransfer langsung ke rekening tujuan toko. |
| Jika berhasil, buka detail berstatus **Berhasil**. Jika stok kurang atau harga/faktor berubah, pertahankan keranjang. Jika uang sudah diterima, beri pesan agar kasir menyelesaikan penyesuaian pembayaran secara manual sebelum mencoba lagi. | Buka detail berstatus **Menunggu Konfirmasi**. Nama pengirim diisi saat verifikasi dana, bukan saat penyimpanan awal. Tampilkan keterangan bahwa stok baru berkurang setelah konfirmasi berhasil. |

Selama request berlangsung, tombol aksi dinonaktifkan. Buat kunci idempotensi per tindakan dan pakai ulang pada retry dari tindakan yang sama. Keranjang dikosongkan hanya setelah hasil simpan berhasil diterima atau dipastikan.

## 5. Penelusuran, verifikasi, dan pembatalan

### 5.1 Antrean dan riwayat

Antrean menampilkan Transfer Menunggu Konfirmasi dari semua periode, dengan nomor, waktu dibuat, total, dan tombol **Buka transaksi**. Daftar lengkap mengikuti urutan terbaru dahulu dari API. Riwayat umum menyediakan pencarian nomor transaksi tepat dan filter metode, status, serta tanggal pembuatan. Bedakan filter tanggal riwayat dengan tanggal konfirmasi pada laporan. Gunakan cursor **Muat berikutnya** dan reset cursor ketika filter berubah.

Detail transaksi menampilkan status, metode, waktu, pelaku yang tersedia, item, dan total asli. Untuk benang, tampilkan satu item gabungan dengan rincian warna yang dapat dibuka. Untuk Transfer, tampilkan **Nama pengirim** dan **Nomor referensi dana masuk** saat sudah dikonfirmasi. Detail Dibatalkan menampilkan waktu, pelaku, alasan jika tersedia, dan rincian barang yang kembali bila ada.

| Status | Aksi Kasir | Aksi Pengelola |
|---|---|---|
| Transfer Menunggu Konfirmasi | **Konfirmasi Transfer**, **Koreksi Pesanan**, **Batalkan Transfer** | Lihat detail |
| Berhasil | Lihat detail | **Batalkan Transaksi** |
| Dibatalkan | Lihat detail | Lihat detail |

### 5.2 Verifikasi Transfer

```mermaid
flowchart TD
    A["Buka Transfer menunggu"] --> B["Cek dana dan nama pengirim"]
    B --> C{"Konfirmasi berhasil?"}
    C -->|Ya| D["Berhasil, stok berkurang"]
    C -->|Stok kurang| E["Tetap menunggu"]
    E --> F["Koreksi pesanan atau batalkan"]
    C -->|Revisi berubah| G["Muat detail dan cek ulang"]
```

1. Buka dialog yang menampilkan nomor dan total untuk dicocokkan dengan mutasi rekening pribadi tujuan. Minta **Nama pengirim sesuai mutasi rekening** dan **Nomor referensi dana masuk**. Referensi berupa teks. Pertahankan nol di depan dan salin karakter sesuai mutasi. Jangan minta nama pembeli. Tombol **Konfirmasi dana masuk** digunakan sesudah kasir memastikan nominal sesuai.
2. Kirim POST /sales/{id}/confirm-transfer memakai `revision` yang tampil, nama pengirim, serta referensi. Jika referensi sudah dipakai, pertahankan data form dan status Menunggu Konfirmasi. Tampilkan **Referensi ini sudah dipakai. Cek kembali dana yang masuk.** Setelah sukses, muat kembali detail dan ringkasan terkait. Omzet dihitung menurut waktu konfirmasi.
3. Jika stok kurang, pertahankan status menunggu dan tunjukkan kebutuhan serta saldo per produk/warna, misalnya **Benang hitam: perlu 250 g, tersedia 200 g**. Sediakan **Koreksi Pesanan** dan **Kembali ke Detail**. Pembatalan tetap dapat dijalankan dari detail.
4. Koreksi membuka formulir transaksi dengan item saat ini, harga historis untuk baris yang memenuhi syarat, dan revisi terkini. Gunakan preview dengan transaksi serta revisi, lalu PUT daftar item pengganti. Setelah simpan, tampilkan total baru dan pesan **Cocokkan kembali dana dengan total terbaru**. Penyelesaian selisih atau pengembalian dana dilakukan manual.

### 5.3 Pembatalan

- **Transfer menunggu:** kasir membuka dialog **Batalkan Transfer**, melihat nomor dan total, serta dapat mengisi alasan opsional. Dialog mengingatkan bahwa dana yang sudah masuk ditangani secara manual. Simpan lewat cancel-pending-transfer. Barang dan omzet tetap.
- **Transaksi Berhasil:** Pengelola membuka dialog **Batalkan Transaksi**, mengisi alasan wajib, dan memasukkan kuantitas fisik yang kembali per produk/warna. Tampilkan debit asli, satuan stok asli, dan batas maksimum per baris. Kelompokkan referensi stok yang sama agar total retur tidak melampaui debit asli. Default pengembalian nol. Hanya kirim baris positif ke cancel-success. Dialog menjelaskan bahwa transaksi asli tetap di riwayat dan omzet periode konfirmasi berkurang. Pengembalian dana ditangani manual.
- Kedua aksi memerlukan revisi yang sedang terlihat. Jika status atau revisi berubah saat dialog terbuka, tutup tahap konfirmasi dan muat ulang detail sebelum tindakan baru.

## 6. Layar pengelola

| Layar | Formulir dan aturan | Tindakan API |
|---|---|---|
| Produk | Cari berdasarkan awalan nama dan filter jenis/status. Buat dengan **Nama** dan **Jenis penjualan**. Produk dibuat nonaktif sampai konfigurasi siap. | GET/POST /products |
| Detail produk reguler | Atur satu identitas stok dan **Satuan stok utama**. Tambah beberapa pilihan jual dengan **Label satuan**, **Harga per satuan**, dan **Faktor ke stok**. Tampilkan contoh konversi. Produk baru dapat diaktifkan sesudah konfigurasi yang diwajibkan lengkap. | GET/PATCH produk, POST/PATCH sale-units dan stock-items |
| Detail produk benang | Tambah identitas stok masing-masing warna dengan nama warna dan satuan stok. Aktifkan produk setelah memiliki warna aktif. Pada transaksi, label satuan timbang tetap diketik kasir. | POST/PATCH stock-items, PATCH produk |
| Daftar stok dan mutasi | Tampilkan produk, warna, saldo, dan satuan. Filter stok habis. Tombol detail membuka riwayat dengan perubahan, saldo sebelum/sesudah, waktu, alasan, dan sumber transaksi bila ada. | GET /stock-items dan GET movements |
| Stok awal, masuk, penyesuaian | Pilih satu tindakan. Stok awal memakai kuantitas ≥ 0. Stok masuk memakai kuantitas > 0 dan alasan opsional. Penyesuaian memasukkan **Jumlah fisik saat ini** dan **Alasan** wajib. Ambil revisi saldo sebelum penghitungan fisik dimulai dan kirim saat penyesuaian. Jika revisi berubah, tampilkan saldo terbaru dan minta hitung ulang secara eksplisit. Jangan mengganti revisi lalu menyimpan angka lama secara otomatis. Sembunyikan aksi stok awal setelah saldo awal ditetapkan, termasuk nol, atau ketika tidak lagi memenuhi syarat. | POST opening, receipts, adjustments |
| Akun | Filter role dan status. Form tambah memuat **Nama pengguna**, **Nama tampilan**, **Peran**, dan **Kata sandi**. Konfirmasi penonaktifan menyebut akun yang dipilih dan pencabutan sesi aktif. | GET/POST /users, POST deactivate |

Saat detail stok dibuka langsung atau dimuat ulang, panggil GET /stock-items/{stock_item_id} untuk produk, warna, satuan dan saldo terkini. Muat mutasi secara terpisah dengan pagination. Setelah perubahan stok berhasil, perbarui kedua bagian. Bila detail mengembalikan 404, tampilkan pesan dan tautan kembali ke daftar stok.

Satuan stok yang sudah terkunci ditampilkan sebagai nilai baca jika keterkunciannya diketahui. Jika backend mengembalikan STOCK_UNIT_LOCKED, jelaskan bahwa satuan telah dipakai pada transaksi atau mutasi. Harga dan faktor baru berlaku untuk item reguler baru. Pengelola tidak mengubah snapshot transaksi lama.

Pengelola pertama disiapkan lewat prosedur bootstrap. Layar login hanya menerima akun yang sudah dibuat. Pengelola aktif terakhir tidak dapat dinonaktifkan. Jika Pengelola menonaktifkan akunnya sendiri dan operasi sah, sesi dicabut; arahkan ke login. Kosongkan kata sandi setelah akunnya dibuat atau form ditutup.

## 7. Laporan dan ekspor

- Bagian atas memuat filter **Dari tanggal**, **Sampai tanggal**, **Metode**, dan **Nama pengirim**. Periode awal adalah hari ini sebagai default UI. Nama pengirim mengarahkan filter ke Transfer. Jika memilih Cash, kosongkan nama pengirim sehingga filter konsisten. Sediakan **Terapkan filter** dan aksi reset.
- Di bawah filter, tampilkan ringkasan omzet dan jumlah transaksi total serta per metode. Gunakan tab **Transaksi**, **Rekap Produk**, dan **Pembatalan**. Ketiganya memakai filter yang sama. Transaksi memakai tanggal konfirmasi. Pembatalan memakai tanggal pembatalan dan memuat pembatalan yang sebelumnya Berhasil. Tampilkan keterangan periode pada tab agar perbedaan tanggal terlihat.
- Contoh lintas periode: transaksi Senin yang dibatalkan Selasa hilang dari omzet Senin dan terlihat pada tab Pembatalan Selasa. Nominal pada tab Pembatalan merupakan nilai asli transaksi. Nominal tersebut tidak dijumlahkan menjadi omzet Selasa.
- **Ekspor Excel** memakai filter yang terakhir diterapkan, termasuk nama pengirim. Unduh XLSX, tanpa membatasi isinya ke halaman tabel yang terlihat. Bedakan respons berkas dan Problem Details. Nilai individual atau agregat yang melampaui 15 digit signifikan disajikan sebagai teks eksak di berkas. Referensi dana masuk tersedia pada detail transaksi, di luar ekspor. Dalam keadaan hasil kosong, tampilkan nilai total nol dan pesan yang menyebut periode saat ini.

## 8. Keadaan layar dan pemulihan

| Keadaan API/UI | Perilaku layar |
|---|---|
| Pemuatan, kosong, atau gagal | Gunakan indikator pemuatan yang jelas. Halaman kosong menjelaskan langkah berikutnya. Pada kegagalan baca, beri tombol coba lagi tanpa menghapus filter atau data form. |
| 422 VALIDATION_FAILED | Jika `errors` tersedia, petakan JSON Pointer ke field, termasuk indeks item dan warna. Jika tidak tersedia, tampilkan `detail` di tingkat formulir dan pertahankan input agar pengguna bisa memperbaikinya. |
| 409 PRICE_CHANGED, TOTAL_CHANGED, STOCK_FACTOR_CHANGED, STOCK_UNIT_CHANGED | Pertahankan keranjang. Tampilkan perbedaan, minta pratinjau baru, lalu konfirmasi ulang tindakan. Jangan mengirim otomatis ke pembayaran. |
| 409 INSUFFICIENT_STOCK | Tampilkan kekurangan per identitas stok. Cash tetap belum selesai; Transfer tetap menunggu. |
| 409 REVISION_CONFLICT atau INVALID_STATUS_TRANSITION | Muat ulang detail dan perlihatkan revisi/status terbaru. Jangan menimpa koreksi pengguna lain atau memakai konfirmasi dari revisi lama. |
| 409 LAST_ACTIVE_MANAGER | Tampilkan **Pengelola aktif terakhir tidak dapat dinonaktifkan**. Pertahankan akun dan sesi. |
| 401 atau 403 | Untuk 401, minta login ulang. Untuk 403 karena izin, hentikan tindakan dan tampilkan pesan akses. Jika CSRF gagal, ambil sesi/token terkini untuk tindakan baru; jangan membuat request bisnis kedua secara otomatis. |
| Timeout, koneksi terputus, atau 500/503 pada aksi pembayaran dan mutasi | Tampilkan **Hasil belum diketahui**. Ketika payload masih tersedia, retry dengan kunci dan isi yang sama. Jangan menawarkan simpan baru selama hasil lama belum dipastikan. |

Untuk aksi penjualan, simpan penanda pemulihan di sesi tab **sebelum** mengirim request: ID akun pelaku, kode operasi, kunci idempotensi, dan ID transaksi jika sudah tersedia. Untuk pembuatan Cash, simpan payload asli bersama kunci sebelum mengirim. Simpan hanya di sesi tab, terikat ke akun pelaku, dan hapus ketika hasil diketahui. Jangan simpan kata sandi, token CSRF, nama pengirim Transfer, atau referensi dana masuk di sesi tab. Sesudah halaman dimuat ulang, pastikan akun sesi sama dengan pemilik penanda. Tampilkan **Periksa hasil transaksi** dan panggil GET /sales/operation-results/{request_key} dengan kode operasi asal.

- **Hasil ditemukan:** buka detail dari ID yang dikembalikan, muat status terkini, dan hapus penanda. Cash baru dapat ditemukan walaupun nomor transaksinya belum sempat tampil.
- **Hasil belum ditemukan:** pertahankan penanda dan tampilkan **Hasil belum dapat dipastikan**. Pengguna dapat memeriksa ulang. Setelah pemeriksaan awal, Cash bisa dikirim ulang memakai payload asli yang tersimpan dan kunci operasi yang sama. Untuk operasi lain, pengiriman ulang hanya tersedia jika isi request asli masih ada dan kunci yang sama dapat dipakai. Jika isi hilang, rekonsiliasi melalui detail atau riwayat sebelum membuat transaksi pengganti.
- **Aksi persediaan manual:** pemulihan tetap memakai retry identik dengan kunci yang sama bila payload masih tersedia. Jika payload hilang, periksa saldo dan riwayat mutasi sebelum mengulangi tindakan.

## 9. Struktur implementasi frontend dan keterlacakan

Pisahkan komponen layar dari komponen formulir yang dapat digunakan kembali. Gunakan satu klien API untuk cookie, CSRF, parsing Problem Details, dan unduhan file. Kelola keranjang dan pratinjau pada state fitur penjualan. Rute, izin, modal, dan status formulir menjadi state Vue. Batalkan atau abaikan respons permintaan baca yang sudah kedaluwarsa saat filter berubah.

| Kelompok layar | Rujukan acuan |
|---|---|
| Login, Dashboard dan menu | FR-18–FR-20, AC-23–AC-25; API v0.4 bagian 2 dan 6 |
| Kasir reguler, benang dan checkout | FR-01–FR-06, FR-12–FR-16; AC-01–AC-21, AC-27–AC-28; API v0.4 bagian 4–5 |
| Riwayat, koreksi dan pembatalan | FR-07, FR-15, FR-21–FR-22; AC-19–AC-20, AC-26, AC-29–AC-31 |
| Katalog, stok dan akun | FR-01–FR-02, FR-10–FR-11; pengelolaan akun mengikuti TDD/API v0.4 |
| Laporan dan Excel | FR-08–FR-09, FR-17, FR-22; AC-08, AC-22, AC-29 |

Spesifikasi ini menetapkan susunan fungsional layar dan perilaku implementasinya. Nama menu, rute, pilihan susunan desktop/mobile, dan batas cuplikan mengikuti keputusan desain UI serta kontrak API yang dirujuk.
