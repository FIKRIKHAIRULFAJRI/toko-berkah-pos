# Spesifikasi UI dan Alur Layar — Toko Berkah POS

**Versi dokumen** — Draft v0.5  
**Acuan** — PRD Final v1.1, TDD v0.4, Spesifikasi Database v0.4, Spesifikasi API v0.4  
**Target** — Aplikasi web Vue 3 dengan JavaScript dan API Go satu origin  
**Cakupan** — Navigasi, susunan layar, formulir, hak akses, perubahan status, dan penanganan hasil API

## 1. Tata letak dan interaksi

Gunakan tata letak kasir yang mengutamakan input cepat. Pada layar lebar, menu berada di kiri dan halaman transaksi menempatkan pencarian produk di kiri serta keranjang di kanan. Pada layar sempit, tampilkan pencarian dan keranjang dalam satu kolom. Sediakan ringkasan total dan akses ke pembayaran pada bilah bawah yang tidak menutupi field atau tombol saat fokus. Tabel pengelola bisa bergulir horizontal dengan nomor dan aksi tetap mudah dijangkau. Tampilan transaksi sempit dapat memakai kartu.

Semua layar Pengelola memakai satu shell dan tema terpadu: font Poppins, kanvas `#F6F8FC`, kartu putih ber-border `#E4E9F2` dengan radius 14 px, header tabel `#F6F8FC`, tombol dan input radius 8–10 px, serta chip status yang sama. Sidebar putih memuat merek, menu Pengelola, dan menu akun ringkas di dasar berisi tombol profil (avatar inisial, nama tampilan, chevron) yang membuka panel identitas dengan aksi **Keluar**; menu aktif selalu ditandai biru dengan teks putih sesuai rute yang sedang dibuka. Halaman tidak menimpa font, kanvas, border, atau palet dengan nilai sendiri.

Tampilkan angka dengan format Indonesia, misalnya **Rp80.000** dan **0,75 kg**. Field desimal menerima koma atau titik sebagai pemisah desimal tunggal, tanpa pemisah ribuan. Beri petunjuk format jika diperlukan. Normalisasi sebagai string desimal saat dikirim ke API, misalnya **0,75** menjadi `"0.75"`. Gunakan hasil server untuk subtotal dan total yang disetujui. Waktu mengikuti zona toko dari sesi. Jangan meneruskan nama pengguna, nama pengirim, atau label satuan sebagai HTML.

Gunakan label eksplisit pada semua input, fokus keyboard terlihat, urutan fokus mengikuti urutan baca, dan status memakai teks selain warna. Dialog memiliki judul, tindakan utama, serta Jeda/Kembali bila relevan. Saat dialog ditutup, kembalikan fokus ke pemicunya. Kesalahan field tampil di dekat input; pindahkan fokus ke kesalahan pertama setelah submit gagal. Perubahan penting seperti total, simpan berhasil, atau konflik status diumumkan sebagai pesan status yang bisa dijangkau pembaca layar.

## 2. Peta layar dan akses

| Layar | Rute UI | Kasir | Pengelola | API utama |
|---|---|---|---|---|
| Masuk | /login | Publik | Publik | GET /auth/session, POST /auth/login |
| Beranda | /dashboard | Ya | Ya | GET /dashboard |
| Stok habis | /dashboard/stok-habis | Ya | Ya | GET /dashboard/out-of-stock |
| Transaksi baru | /transaksi/baru | Ya | — | GET /products, GET /products/{product_id}, POST /sales/preview, POST /sales |
| Antrean Transfer | /transaksi/transfer | Buka dan tindak lanjuti | Buka dan tindak lanjuti | GET /sales dengan method=TRANSFER dan status=PENDING_CONFIRMATION |
| Riwayat transaksi | /transaksi | Ya | Ya | GET /sales |
| Detail transaksi (pop-up struk) | /transaksi/:id | Ya | Ya | GET /sales/{sale_id} |
| Koreksi Transfer | /transaksi/:id/koreksi | Hanya Transfer menunggu | — | GET /sales/{sale_id}, POST /sales/preview, PUT /sales/{sale_id}/items |
| Produk | /produk | — | Ya | GET/POST /products, DELETE /products/{product_id} |
| Detail produk arsip (hanya baca); produk lain kembali ke Daftar Produk | /produk/:id | — | Ya | GET /products/{product_id} |
| Stok dan riwayat seluruh stok di bawah tabel | /stok | — | Ya | GET /stock-items, GET /stock-movements |
| Detail dan mutasi stok | /stok/:id | — | Ya | GET /stock-items/{stock_item_id}, GET /stock-items/{stock_item_id}/movements, endpoint opening, receipts, adjustments |
| Laporan penjualan | /laporan | — | Ya | GET /reports/sales/summary, transactions, products, cancellations, export |
| Pengelolaan akun | /akun | — | Ya | GET/POST /users, PUT/DELETE /users/{user_id} |

Path API di atas relatif terhadap `/api/v1`. Menu kasir berisi Beranda, Kasir, Cek Transfer, dan Riwayat, masing-masing dengan ikon Lucide. Menu pengelola berisi Beranda, Cek Transfer, Riwayat, Produk, Stok, Laporan, dan Akun. Aksi pembayaran dan pembatalan dibuka dari detail, sehingga tautan detail tetap bisa dibagikan ke pengguna yang memiliki akses. UI menyembunyikan menu dan aksi yang tidak diizinkan. Jika URL dibuka langsung tanpa izin, tampilkan halaman akses ditolak dengan tautan Beranda. Backend tetap memutuskan izin.

## 3. Masuk, sesi, dan Beranda

### 3.1 Masuk

Form memuat **Nama pengguna**, **Kata sandi**, dan tombol **Masuk**. Ambil sesi anonim dan token CSRF lewat GET /auth/session sebelum POST /auth/login. Saat login berhasil, arahkan ke Beranda untuk kedua peran. Saat login gagal, pertahankan nama pengguna dan kosongkan kata sandi. Gunakan pesan generik untuk kredensial tidak valid. Jangan simpan kata sandi atau token CSRF dalam penyimpanan persisten. Aksi **Keluar** menjalankan POST /auth/logout dan kembali ke layar masuk setelah berhasil.

### 3.2 Beranda

| Area layar | Isi dan perilaku |
|---|---|
| Ringkasan | Omzet total, jumlah transaksi Berhasil, omzet Tunai, dan omzet Transfer. Keempat KPI Pengelola berlatar putih yang sama dan memakai tile ikon Lucide, label, angka tabular, dan keterangan nyata dari API tanpa persentase atau sparkline palsu. Kasir dan pengelola melihat ringkasan hari ini. Pengelola membuka **Lihat laporan** untuk periode lain. |
| Transfer Menunggu Konfirmasi | Jumlah dan hingga lima transaksi tertua. Tampilkan nomor, daftar nama produk yang dipisah koma, waktu dibuat, dan total. Tombol **Lihat semua** membuka antrean lengkap. Periode ringkasan tidak membatasi antrean. |
| Tren omzet | Khusus pengelola. Selalu menampilkan tujuh hari termasuk hari ini. Header memuat tile ikon, judul, dan konteks periode tanpa kotak bacaan tambahan. Area grafik dapat difokuskan dan dinavigasi keyboard dengan `aria-valuetext`; sediakan nilai per tanggal dalam bentuk yang bisa dibaca tanpa bergantung pada warna grafik. |
| Stok habis | Jumlah dan cuplikan maksimal lima identitas stok aktif dengan saldo nol. Tampilkan nama produk, warna bila ada, dan satuan stok. **Lihat semua** membuka daftar lengkap. |
| Transaksi terbaru | Maksimal lima transaksi dengan nomor, metode, status, total, dan waktu pembuatan. Klik membuka detail. |
| Akses cepat | **Lihat laporan** untuk pengelola. Kasir tidak memiliki tombol aksi cepat di header Beranda; menu **Kasir** dan **Cek Transfer** diakses melalui menu navigasi. |

## 4. Kasir dan pembayaran

### 4.1 Susunan layar transaksi

| Kolom produk | Kolom keranjang |
|---|---|
| Input pencarian sebagian nama produk, hasil pencarian, dan formulir pemilih satuan jual atau timbang dalam dialog pop-up. | Daftar item, jumlah atau berat, satuan, harga per satuan, subtotal, ikon pensil **Ubah**, dan ikon tempat sampah **Hapus** di bawah harga, rata kanan, tanpa bingkai tombol dan tidak berdempetan dengan harga. |
| Ketersediaan stok dan satuan ditampilkan saat memilih item. | Ringkasan total dari pratinjau backend, pilihan metode **Tunai**/**Transfer** tepat di bawah total, tombol akhir tunggal, dan lokasi pesan konflik atau stok kurang. |

Katalog produk aktif langsung tampil sebagai grid kartu saat halaman dibuka: foto produk (atau ikon pengganti), nama, harga tanpa label satuan atau keterangan timbang, konversi/stok, dan penanda **Stok habis** pada kartu yang tidak tersedia (kartu dinonaktifkan). Seluruh kartu dapat diketuk; tidak ada filter jenis produk maupun aksi **+ Tambah** pada kartu. Pencarian nama berlabel **Cari nama produk** dengan ikon pencarian tetap tersedia di atas katalog dan memakai GET /products dengan `q`. Katalog menampilkan seluruh produk aktif yang cocok tanpa pagination. Di layar sempit, saat katalog terlihat dan keranjang berisi, bilah bawah menampilkan total dan tombol **Lihat keranjang**; bilah disembunyikan ketika panel keranjang terlihat. Mengklik kartu produk langsung mengambil GET detail produk lalu menampilkan formulir item dalam dialog pop-up terlebih dahulu; item baru masuk keranjang setelah kasir mengisi formulir dan menekan **Simpan**. Formulir dapat ditutup dengan tombol **Batal** atau Escape. Aksi **Ubah** dan **Hapus** pada baris keranjang berupa ikon pensil dan tempat sampah tanpa bingkai atau latar tombol, diletakkan di bawah harga dan rata kanan dengan jarak dari baris harga, serta memiliki label aksesibel dan tooltip. Kartu benang dengan satu warna langsung menampilkan warna tersebut; benang dengan beberapa warna membuka pilihan warna di formulir. Pada perubahan keranjang, tandai pratinjau lama tidak berlaku. Pratinjau baru memakai POST /sales/preview. Abaikan respons pencarian atau pratinjau yang sudah didahului input lebih baru. Saat pratinjau gagal, pertahankan keranjang dan beri aksi coba ulang. Submission hanya aktif untuk keranjang valid dengan pratinjau terkini. Jika item belum lengkap, simpan sebagai nilai formulir sementara dalam halaman sampai kasir menyelesaikannya.

### 4.2 Barang reguler

1. Kasir memilih barang dan satuan jual aktif, misalnya **Jarum — lusin**. Tampilkan **Stok tersedia**, harga per satuan, isian **Jumlah** sesuai satuan jual terpilih, dan faktor ke satuan stok. Jumlah wajib positif. Pilihan dropdown **Satuan jual** tetap memakai label konfigurasi asli (misalnya **Persatuan**), sedangkan label satuan **Persatuan** pada isian jumlah, keranjang, struk, laporan, dan daftar produk ditampilkan sebagai **Produk**.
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

Keranjang dan pembayaran menjadi satu panel bergaya struk: daftar item, total terbaru, pilihan metode, lalu tombol akhir. Tidak ada tombol **Pilih Pembayaran** maupun panel pembayaran kedua. Bagian pembayaran berada di bawah total: saat keranjang kosong hanya tombol akhir dan petunjuk yang tampil, sedangkan dropdown **Metode pembayaran** dengan placeholder **Pilih metode pembayaran** serta opsi **Tunai** atau **Transfer** baru ditampilkan setelah produk ditambahkan ke keranjang dan tetap tersedia saat pratinjau belum siap; awalnya belum ada metode yang dipilih dan pilihan metode dipertahankan saat item keranjang berubah. Memilih metode belum menyimpan transaksi. Satu metode per transaksi. Saat total dihitung ulang, angka total diganti keterangan **Menghitung total…**. Jika stok kurang, pesan ditampilkan di dekat barang terkait dan tombol akhir tetap nonaktif sampai keranjang diperbaiki. Tombol akhir selalu tampil namun nonaktif hingga keranjang siap dan metode dipilih, dengan label **Konfirmasi Tunai** atau **Simpan Transfer** (atau **Konfirmasi Pembayaran** sebelum metode dipilih). Selama penyimpanan, dropdown metode dan tombol dinonaktifkan serta tombol menampilkan **Menyimpan…**.

| Tunai | Transfer |
|---|---|
| Setelah uang diterima, kasir menekan **Konfirmasi Tunai**. Kirim POST /sales dengan method CASH. | Kasir menekan **Simpan Transfer**. Kirim POST /sales dengan method TRANSFER. Pelanggan mentransfer langsung ke rekening tujuan toko. |
| Jika berhasil, kosongkan keranjang, tetap di halaman Kasir, dan tampilkan toast sukses berisi nomor transaksi serta total tanpa membuka struk. Jika stok kurang atau harga/faktor berubah, pertahankan keranjang. Jika uang sudah diterima, beri pesan agar kasir menyelesaikan penyesuaian pembayaran secara manual sebelum mencoba lagi. | Jika berhasil, kosongkan keranjang, tetap di halaman Kasir, dan tampilkan toast info bahwa transfer tersimpan serta menunggu konfirmasi dana masuk, tanpa membuka struk. Nama pengirim diisi saat verifikasi dana, bukan saat penyimpanan awal. Tampilkan keterangan bahwa stok baru berkurang setelah konfirmasi berhasil. |

Selama request berlangsung, tombol aksi dinonaktifkan. Buat kunci idempotensi per tindakan dan pakai ulang pada retry dari tindakan yang sama. Keranjang dikosongkan hanya setelah hasil simpan berhasil diterima atau dipastikan.

## 5. Penelusuran, verifikasi, dan pembatalan

### 5.1 Antrean dan riwayat

Antrean menampilkan Transfer Menunggu Konfirmasi dari semua periode, dengan nomor (tautan yang membuka pop-up struk), waktu dibuat, nama pengirim dana masuk (**Nama pengirim**; tampil **Belum diisi** sebelum dikonfirmasi), daftar nama produk yang ditulis lengkap dan dipisah koma, status per baris pada kolom **Status**, serta total dengan urutan kolom **Nomor transaksi**, **Nama pengirim**, **Produk**, **Status**, **Total**, dan **Aksi**. **Cek Transfer hanya untuk aksi Transfer**: menu ini tidak menampilkan ikon mata atau tautan detail. Kasir dan Pengelola melihat kolom **Aksi** berisi dua tombol ikon tanpa latar 40×40 px yang mengikuti tampilan aksi **Edit** dan **Hapus** pada tabel Pengelola: ikon centang biru **Konfirmasi Transfer** dan ikon X merah **Batalkan Transfer**. Kedua tombol membuka dialog tindakan dari antrean tanpa membuka halaman detail; setelah berhasil atau terjadi konflik revisi/status, antrean dimuat ulang dan pesan status diumumkan sebagai toast di tengah atas (hijau untuk berhasil, biru untuk konflik), bukan banner di atas halaman. Daftar lengkap mengikuti urutan terbaru dahulu dari API. Antrean Cek Transfer menampilkan seluruh Transfer menunggu tanpa pagination, dengan teks isi baris berketebalan regular (tidak ditebalkan). Riwayat umum menyediakan filter metode, status, serta tanggal pembuatan; daftar Riwayat menampilkan kolom **Produk** dan kolom **Aksi** untuk Kasir maupun Pengelola berupa tombol ikon mata biru 40×40 px tanpa latar yang membuka pop-up struk tanpa berpindah halaman (kartu ponsel juga menampilkan **Produk** dan ikon mata). Nomor transaksi pada Riwayat, Beranda, dan Laporan membuka pop-up struk yang sama. Tutup pop-up lewat tombol X, Escape, atau klik latar belakang selama tidak menyimpan; fokus kembali ke pemicu. Bedakan filter tanggal riwayat dengan tanggal konfirmasi pada laporan. Khusus Riwayat Transaksi, gunakan pagination bernomor dengan tetap 10 baris per halaman, footer `Menampilkan X–Y dari N`, tombol panah chevron `‹`/`›` tanpa label teks, serta nomor halaman dan elipsis maksimal 7 tombol dalam kotak membulat berborder tipis; halaman aktif berupa kotak biru solid `--primary` dengan teks putih. Tidak ada pemilih jumlah baris per halaman. Di layar sempit tampilkan `‹ 2 / 8 ›` dengan teks `Halaman 2 dari 8`. Atur ulang ke halaman 1 ketika filter atau pencarian berubah, dan gulir area tabel ke atas saat halaman berganti.

Detail transaksi adalah pop-up struk di atas halaman asal, dengan rute `/transaksi/:id` sebagai akses langsung yang merender pop-up yang sama. Pop-up menampilkan status, metode, waktu, pelaku yang tersedia, item, dan total asli. Untuk benang, tampilkan satu item gabungan dengan rincian warna yang dapat dibuka. Untuk Transfer, tampilkan **Nama pengirim** dan **Nomor referensi dana masuk** saat sudah dikonfirmasi. Detail Dibatalkan menampilkan waktu, pelaku, alasan jika tersedia, dan rincian barang yang kembali bila ada. Pop-up Transfer Menunggu Konfirmasi tidak menampilkan **Konfirmasi Transfer** maupun **Batalkan Transfer**; kedua aksi dilakukan dari kolom **Aksi** di Cek Transfer. Transaksi Tunai yang sudah Berhasil tidak menampilkan aksi pembatalan dan tidak dapat dibatalkan.

| Status | Aksi Kasir | Aksi Pengelola |
|---|---|---|
| Transfer Menunggu Konfirmasi | **Koreksi Pesanan** | — |
| Berhasil (Transfer) | Lihat detail | **Batalkan Transaksi** |
| Berhasil (Tunai) | Lihat detail | Lihat detail |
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

1. Buka dialog yang menampilkan nomor dan total untuk dicocokkan dengan mutasi rekening pribadi tujuan. Minta **Nama pengirim sesuai mutasi rekening** dan **Nomor referensi dana masuk**. Referensi berupa teks. Pertahankan nol di depan dan salin karakter sesuai mutasi. Jangan minta nama pembeli. Tombol **Konfirmasi dana masuk** digunakan sesudah kasir atau pengelola memastikan nominal sesuai.
2. Kirim POST /sales/{id}/confirm-transfer memakai `revision` yang tampil, nama pengirim, serta referensi. Jika referensi sudah dipakai, pertahankan data form dan status Menunggu Konfirmasi. Tampilkan **Referensi ini sudah dipakai. Cek kembali dana yang masuk.** Setelah sukses, muat kembali detail dan ringkasan terkait. Omzet dihitung menurut waktu konfirmasi.
3. Jika stok kurang, pertahankan status menunggu dan tunjukkan kebutuhan serta saldo per produk/warna, misalnya **Benang hitam: perlu 250 g, tersedia 200 g**. Sediakan **Koreksi Pesanan** dan **Kembali ke Detail**. Pembatalan tetap dapat dijalankan dari detail.
4. Koreksi membuka formulir transaksi dengan item saat ini, harga historis untuk baris yang memenuhi syarat, dan revisi terkini. Gunakan preview dengan transaksi serta revisi, lalu PUT daftar item pengganti. Setelah simpan, tampilkan total baru dan pesan **Cocokkan kembali dana dengan total terbaru**. Penyelesaian selisih atau pengembalian dana dilakukan manual. **Koreksi Pesanan** hanya tersedia untuk Kasir.

### 5.3 Pembatalan

- **Transfer menunggu:** kasir atau pengelola membuka dialog **Batalkan Transfer**, melihat nomor dan total, serta dapat mengisi alasan opsional. Dialog mengingatkan bahwa dana yang sudah masuk ditangani secara manual. Simpan lewat cancel-pending-transfer. Barang dan omzet tetap.
- **Transaksi Berhasil (Transfer):** Pengelola membuka dialog **Batalkan Transaksi**, mengisi alasan wajib, dan memasukkan kuantitas fisik yang kembali per produk/warna. Tampilkan debit asli, satuan stok asli, dan batas maksimum per baris. Kelompokkan referensi stok yang sama agar total retur tidak melampaui debit asli. Default pengembalian nol. Hanya kirim baris positif ke cancel-success. Dialog menjelaskan bahwa transaksi asli tetap di riwayat dan omzet periode konfirmasi berkurang. Pengembalian dana ditangani manual.
- **Transaksi Berhasil (Tunai):** Tidak tersedia aksi **Batalkan Transaksi** di struk. Permintaan cancel-success langsung ke server ditolak 409 `SALE_NOT_CANCELLABLE` tanpa mengubah status atau stok.
- Kedua aksi memerlukan revisi yang sedang terlihat. Jika status atau revisi berubah saat dialog terbuka, tutup tahap konfirmasi dan muat ulang detail sebelum tindakan baru.

## 6. Layar pengelola

| Layar | Formulir dan aturan | Tindakan API |
|---|---|---|
| Produk | Pencarian sebagian nama berjalan otomatis tanpa filter jenis/status. Tabel menampilkan **Produk**, **Metode Penjualan** (label langsung tanpa klik), **Harga**, **Satuan Stok**, **Status**, dan **Aksi**. Pop-up **Tambah Produk** memuat **Nama**, **Foto produk** opsional (satu foto untuk seluruh warna produk), **Jenis penjualan**, satuan stok, dan tepat satu **Metode Penjualan** (label, harga, dan faktor), atau centang bayar saat transaksi untuk benang. Kolom **Aksi** hanya memuat tombol ikon pensil biru **Edit** dan tombol ikon tempat sampah merah **Hapus**. **Edit** membuka formulir yang sama dengan data tersimpan, termasuk **Status produk** Aktif/Nonaktif; jenis produk tidak dapat diubah dan formulir hanya mengubah satu metode penjualan. **Hapus** memakai `delete_mode` dari server: **Arsipkan produk** bila produk punya riwayat, atau **Hapus** untuk penghapusan permanen bila belum pernah dipakai dan Total Stok nol. Bila tambah produk berhasil dan produk aktif, dialog langsung ditutup, daftar dimuat ulang, dan toast hijau berjudul **Produk ditambahkan** dengan detail **{nama} · Isi stok awal di menu Stok** tampil. Bila produk terbuat tetapi konfigurasinya gagal diselesaikan, dialog ditutup dan toast merah **Konfigurasi produk belum lengkap** berisi pesan kesalahan serta arahan membuka Edit produk tampil; layar hasil di dalam dialog tidak lagi digunakan. | GET/POST /products, GET/PATCH/DELETE /products/{product_id} |
| Edit produk | Nama produk pada tabel berupa teks. Klik **Edit** untuk mengubah data produk, termasuk konfigurasi metode penjualan atau warna benang. Stok awal, masuk, penyesuaian, dan riwayat mutasi diakses melalui menu **Stok**. | GET/PATCH produk, POST/PATCH sale-units dan stock-items |
| Daftar stok dan mutasi | Tampilkan Produk (beserta warna), Total Stok, Keterangan perubahan terakhir, Status Produk dari menu Produk, dan Aksi. Ikon pensil biru di kolom **Aksi** membuka pop-up editor stok. Riwayat di bawah daftar menampilkan Waktu, Produk, Perubahan, Sisa Stok, dan Keterangan. Keberhasilan simpan produk, arsip/hapus produk, dan perubahan stok diumumkan sebagai toast di tengah atas (hijau untuk sukses, biru bila tidak ada mutasi) dengan judul tindakan dan detail produk/nilai stok terbaru, bukan banner di atas halaman; error validasi tetap tampil di dialog. | GET /stock-items dan GET movements |
| Stok awal, masuk, penyesuaian | Pilih satu tindakan. Stok awal memakai kuantitas ≥ 0. Stok masuk memakai kuantitas > 0 dan **Keterangan** wajib. Penyesuaian memasukkan **Jumlah fisik saat ini** dan **Keterangan** wajib. Ambil revisi stok sebelum penghitungan fisik dimulai dan kirim saat penyesuaian. Jika revisi berubah, tampilkan stok terbaru dan minta hitung ulang secara eksplisit. Jangan mengganti revisi lalu menyimpan angka lama secara otomatis. Sembunyikan aksi stok awal setelah stok awal ditetapkan, termasuk nol, atau ketika tidak lagi memenuhi syarat. | POST opening, receipts, adjustments |
| Akun | Filter role dan status; seluruh akun yang cocok ditampilkan tanpa pagination. Form tambah memuat **Nama pengguna**, **Nama tampilan**, **Peran**, dan **Kata sandi**. Ikon Edit membuka profil dan status Aktif/Nonaktif. Ikon Hapus meminta konfirmasi, mencabut semua sesi dan menyembunyikan akun tanpa menghapus riwayat. | GET/POST /users, PUT/DELETE /users/{user_id} |

Saat detail stok dibuka langsung atau dimuat ulang, panggil GET /stock-items/{stock_item_id} untuk produk, warna, satuan dan saldo terkini. Muat mutasi secara terpisah dengan pagination. Setelah perubahan stok berhasil, perbarui kedua bagian. Bila detail mengembalikan 404, tampilkan pesan dan tautan kembali ke daftar stok.

Satuan stok yang sudah terkunci ditampilkan sebagai nilai baca jika keterkunciannya diketahui. Jika backend mengembalikan STOCK_UNIT_LOCKED, jelaskan bahwa satuan telah dipakai pada transaksi atau mutasi. Harga dan faktor baru berlaku untuk item reguler baru. Pengelola tidak mengubah snapshot transaksi lama.

Produk berarsip tidak tampil di Daftar Produk, Stok, Kasir, dan Beranda, tetapi detail produk serta detail stoknya tetap dapat dibuka Pengelola dalam mode baca. Pada detail produk/stok arsip, tampilkan label **Diarsipkan** dan pemberitahuan bahwa data hanya dapat dibaca; sembunyikan **Ubah produk**, **Tambah satuan jual**, editor stok, serta aksi stok awal/masuk/penyesuaian. Riwayat transaksi dan mutasi tetap ditampilkan.

Pengelola pertama disiapkan lewat prosedur bootstrap. Layar login hanya menerima akun yang sudah dibuat. Pengelola aktif terakhir tidak dapat dinonaktifkan. Jika Pengelola menonaktifkan akunnya sendiri dan operasi sah, sesi dicabut; arahkan ke login. Kosongkan kata sandi setelah akunnya dibuat atau form ditutup.

## 7. Laporan dan ekspor

- Bagian atas memuat filter **Dari tanggal**, **Sampai tanggal**, **Metode**, dan **Nama pengirim**. Periode awal adalah hari ini sebagai default UI. Nama pengirim mengarahkan filter ke Transfer. Jika memilih Tunai, kosongkan nama pengirim sehingga filter konsisten. Sediakan tombol **Filter** dan tombol ikon tempat sampah merah tanpa teks berlabel **Hapus filter**.
- Di bawah filter, tampilkan ringkasan omzet dan jumlah transaksi total serta per metode. Gunakan tab **Transaksi**, **Rekap Produk**, dan **Pembatalan**. Ketiganya memakai filter yang sama. Transaksi memakai tanggal konfirmasi. Pembatalan memakai tanggal pembatalan dan memuat pembatalan yang sebelumnya Berhasil. Tampilkan keterangan periode pada tab agar perbedaan tanggal terlihat.
- Contoh lintas periode: transaksi Senin yang dibatalkan Selasa hilang dari omzet Senin dan terlihat pada tab Pembatalan Selasa. Nominal pada tab Pembatalan merupakan nilai asli transaksi. Nominal tersebut tidak dijumlahkan menjadi omzet Selasa.
- **Unduh Excel** memakai filter yang terakhir diterapkan, termasuk nama pengirim. Unduh XLSX, tanpa membatasi isinya ke halaman tabel yang terlihat. Bedakan respons berkas dan Problem Details. Nilai individual atau agregat yang melampaui 15 digit signifikan disajikan sebagai teks eksak di berkas. Referensi dana masuk tersedia pada detail transaksi, di luar ekspor. Dalam keadaan hasil kosong, tampilkan nilai total nol dan pesan yang menyebut periode saat ini.

## 8. Keadaan layar dan pemulihan

| Keadaan API/UI | Perilaku layar |
|---|---|
| Pemuatan, kosong, atau gagal | Gunakan indikator pemuatan yang jelas. Halaman kosong menjelaskan langkah berikutnya. Pada kegagalan baca, beri tombol coba lagi tanpa menghapus filter atau data form. |
| 422 VALIDATION_FAILED | Jika `errors` tersedia, petakan JSON Pointer ke field, termasuk indeks item dan warna. Jika tidak tersedia, tampilkan `detail` di tingkat formulir dan pertahankan input agar pengguna bisa memperbaikinya. |
| 409 PRICE_CHANGED, TOTAL_CHANGED, STOCK_FACTOR_CHANGED, STOCK_UNIT_CHANGED | Pertahankan keranjang. Tampilkan perbedaan, minta pratinjau baru, lalu konfirmasi ulang tindakan. Jangan mengirim otomatis ke pembayaran. |
| 409 INSUFFICIENT_STOCK | Tampilkan kekurangan per identitas stok. Tunai tetap belum selesai; Transfer tetap menunggu. |
| 409 REVISION_CONFLICT atau INVALID_STATUS_TRANSITION | Muat ulang detail dan perlihatkan revisi/status terbaru. Jangan menimpa koreksi pengguna lain atau memakai konfirmasi dari revisi lama. |
| 409 LAST_ACTIVE_MANAGER | Tampilkan **Pengelola aktif terakhir tidak dapat dinonaktifkan**. Pertahankan akun dan sesi. |
| 401 atau 403 | Untuk 401, minta login ulang. Untuk 403 karena izin, hentikan tindakan dan tampilkan pesan akses. Jika CSRF gagal, ambil sesi/token terkini untuk tindakan baru; jangan membuat request bisnis kedua secara otomatis. |
| Timeout, koneksi terputus, atau 500/503 pada aksi pembayaran dan mutasi | Tampilkan **Hasil belum diketahui**. Ketika payload masih tersedia, retry dengan kunci dan isi yang sama. Jangan menawarkan simpan baru selama hasil lama belum dipastikan. |

Untuk aksi penjualan, simpan penanda pemulihan di sesi tab **sebelum** mengirim request: ID akun pelaku, kode operasi, kunci idempotensi, dan ID transaksi jika sudah tersedia. Untuk pembuatan Tunai, simpan payload asli bersama kunci sebelum mengirim. Simpan hanya di sesi tab, terikat ke akun pelaku, dan hapus ketika hasil diketahui. Jangan simpan kata sandi, token CSRF, nama pengirim Transfer, atau referensi dana masuk di sesi tab. Sesudah halaman dimuat ulang, pastikan akun sesi sama dengan pemilik penanda. Tampilkan **Periksa hasil transaksi** dan panggil GET /sales/operation-results/{request_key} dengan kode operasi asal.

- **Hasil ditemukan:** buka detail dari ID yang dikembalikan, muat status terkini, dan hapus penanda. Tunai baru dapat ditemukan walaupun nomor transaksinya belum sempat tampil.
- **Hasil belum ditemukan:** pertahankan penanda dan tampilkan **Hasil belum dapat dipastikan**. Pengguna dapat memeriksa ulang. Setelah pemeriksaan awal, Tunai bisa dikirim ulang memakai payload asli yang tersimpan dan kunci operasi yang sama. Untuk operasi lain, pengiriman ulang hanya tersedia jika isi request asli masih ada dan kunci yang sama dapat dipakai. Jika isi hilang, rekonsiliasi melalui detail atau riwayat sebelum membuat transaksi pengganti.
- **Aksi persediaan manual:** pemulihan tetap memakai retry identik dengan kunci yang sama bila payload masih tersedia. Jika payload hilang, periksa saldo dan riwayat mutasi sebelum mengulangi tindakan.

## 9. Struktur implementasi frontend dan keterlacakan

Pisahkan komponen layar dari komponen formulir yang dapat digunakan kembali. Gunakan satu klien API untuk cookie, CSRF, parsing Problem Details, dan unduhan file. Kelola keranjang dan pratinjau pada state fitur penjualan. Rute, izin, modal, dan status formulir menjadi state Vue. Batalkan atau abaikan respons permintaan baca yang sudah kedaluwarsa saat filter berubah.

| Kelompok layar | Rujukan acuan |
|---|---|
| Login, Beranda dan menu | FR-18–FR-20, AC-23–AC-25; API v0.4 bagian 2 dan 6 |
| Kasir reguler, benang dan checkout | FR-01–FR-06, FR-12–FR-16; AC-01–AC-21, AC-27–AC-28; API v0.4 bagian 4–5 |
| Riwayat, koreksi dan pembatalan | FR-07, FR-15, FR-21–FR-22; AC-19–AC-20, AC-26, AC-29–AC-31 |
| Katalog, stok dan akun | FR-01–FR-02, FR-10–FR-11; pengelolaan akun mengikuti TDD/API v0.4 |
| Laporan dan Excel | FR-08–FR-09, FR-17, FR-22; AC-08, AC-22, AC-29 |

Spesifikasi ini menetapkan susunan fungsional layar dan perilaku implementasinya. Nama menu, rute, pilihan susunan desktop/mobile, dan batas cuplikan mengikuti keputusan desain UI serta kontrak API yang dirujuk.
