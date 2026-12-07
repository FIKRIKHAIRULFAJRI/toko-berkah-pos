# Technical Design Document — Toko Berkah POS

**Versi desain** — Draft v0.4  
**Acuan** — PRD Final v1.1, FR-01–FR-22, AC-01–AC-36  
**Cakupan** — Rancangan implementasi aplikasi baru untuk Dashboard, penjualan, pembayaran, stok, riwayat, dan laporan

## 1. Arsitektur

Gunakan aplikasi web Vue 3 berbasis komponen dengan JavaScript. Backend menggunakan satu layanan Go. PostgreSQL tetap menjadi basis data sesuai Spesifikasi Database. Frontend mengelola keranjang dan interaksi pengguna. Backend memiliki otoritas atas harga reguler, total, izin, perubahan status, saldo, dan laporan.

Gunakan satu aplikasi backend dengan batas modul internal dan satu database transaksi. Penjualan yang memengaruhi stok memakai operasi database bersama agar kedua perubahan dapat di-commit atau di-rollback bersama. Pembayaran Cash dan Transfer dicatat berdasarkan konfirmasi kasir. Aplikasi tidak terhubung ke rekening atau gateway pembayaran. Pengembalian dana dilakukan di luar aplikasi.

| Modul | Tanggung jawab |
|---|---|
| Akses | Login, sesi, identitas pengguna, dan pemeriksaan peran pada setiap operasi |
| Katalog | Produk, jenis penjualan, warna benang, satuan jual, harga reguler dan konversi stok |
| Penjualan | Keranjang yang dikirim kasir, transaksi tersimpan, konfirmasi pembayaran dan pembatalan |
| Persediaan | Saldo per produk atau warna, stok awal, stok masuk, penyesuaian dan mutasi |
| Pelaporan | Riwayat, ringkasan Dashboard, omzet, pembatalan, rekap produk, dan Excel |

Alur perubahan data mengikuti lapisan handler → layanan aplikasi → repositori. Pemeriksaan izin dan validasi bisnis berjalan di layanan sebelum perubahan data. Layanan penjualan mengoordinasikan mutasi persediaan dalam transaksi database yang sama. Query riwayat, Dashboard, dan laporan memakai definisi status dan periode yang sama untuk angka penjualan.

## 2. Hak akses dan sesi

| Operasi | Kasir | Pengelola |
|---|---|---|
| Login, Dashboard sesuai peran, dan riwayat | Ya | Ya |
| Cari produk dan warna untuk keranjang, buat penjualan dan konfirmasi pembayaran | Ya | — |
| Koreksi atau batalkan Transfer yang menunggu | Ya | — |
| Kelola katalog, saldo awal, stok masuk, penyesuaian, dan riwayat mutasi | — | Ya |
| Batalkan transaksi Berhasil | — | Ya |
| Laporan, pencarian nama pengirim pada laporan, dan ekspor Excel | — | Ya |

Backend mengambil identitas dan peran dari sesi autentikasi. Identitas pelaku, peran, dan waktu perubahan tidak diterima dari formulir. Untuk aplikasi satu origin, gunakan sesi server dengan cookie HttpOnly, Secure, dan SameSite serta perlindungan CSRF untuk perubahan data. Login berhasil mengarah ke Dashboard. Penyembunyian tombol di UI membantu navigasi. Backend tetap memeriksa izin saat operasi dipanggil langsung. Log operasional menghindari pencatatan kredensial dan nama pengirim transfer.

### 2.1 Pembuatan dan pengelolaan akun

Pengelola pertama membuat akunnya melalui perintah bootstrap Go yang dijalankan dari lingkungan aplikasi dengan akses terbatas. Kredensial dimasukkan melalui input terlindungi. Tidak ada akun default atau endpoint registrasi publik. Bootstrap hanya diizinkan jika daftar akun masih kosong, dengan pemeriksaan dan pembuatan dilakukan dalam satu transaksi yang diserialisasi.

Setelah login, Pengelola dapat membuat akun Kasir atau Pengelola dan menonaktifkan akun. Nonaktifkan akun dan cabut sesinya dalam satu transaksi. Sistem mempertahankan minimal satu Pengelola aktif dan mencatat pelaku, akun sasaran, tindakan, serta waktu. Identitas akun tetap disimpan untuk riwayat penjualan.

## 3. Model transaksi dan status

Keranjang menjadi data sementara pada frontend sampai disimpan sebagai Transfer menunggu atau diselesaikan sebagai Cash. Gunakan satu metode pembayaran per transaksi. Catat metode dan konfirmasi secara eksplisit. Status menunggu berlaku untuk Transfer yang sudah disimpan.

| Operasi | Pelaku | Transisi | Dampak stok dan laporan |
|---|---|---|---|
| Selesaikan Cash setelah uang diterima | Kasir | Keranjang → Berhasil | Buat transaksi dan kurangi stok dalam satu operasi. Masuk omzet pada waktu konfirmasi. |
| Simpan Transfer | Kasir | Keranjang → Menunggu Konfirmasi | Simpan item dan total. Stok belum dikurangi atau dipesan. Belum masuk omzet. |
| Koreksi Transfer | Kasir | Menunggu Konfirmasi → Menunggu Konfirmasi | Perbarui rincian dan hitung ulang total. Pembayaran diperiksa ulang terhadap total terbaru. |
| Konfirmasi Transfer | Kasir | Menunggu Konfirmasi → Berhasil | Nama pengirim dan referensi dana masuk wajib. Referensi unik untuk satu rekening tujuan saat ini. Catat pelaku dan waktu, lalu kurangi stok dalam satu operasi. Masuk omzet pada waktu konfirmasi. |
| Batalkan Transfer menunggu | Kasir | Menunggu Konfirmasi → Dibatalkan | Simpan catatan pembatalan dan pertahankan riwayat. Stok serta omzet tidak berubah. |
| Batalkan penjualan berhasil | Pengelola | Berhasil → Dibatalkan | Wajib alasan. Tambah stok sebesar barang yang tersedia secara fisik. Keluarkan transaksi dari omzet periode awal. Catat pembatalan pada periode pembatalan. |

Dibatalkan adalah status akhir. Item dan nilai finansial transaksi Berhasil atau Dibatalkan dipertahankan sebagai catatan historis. Pengelola membatalkan transaksi Berhasil sebagai satu kesatuan meskipun barang yang kembali hanya sebagian. Kasir dapat membuat transaksi baru bila diperlukan.

### 3.1 Konfirmasi pembayaran dan persediaan

1. Periksa sesi, peran, metode pembayaran, identitas permintaan, dan versi transaksi yang dilihat kasir. Untuk Transfer, ambil baris transaksi dengan kunci tulis dan validasi status serta versi terkini.
2. Untuk Cash baru, baca harga, faktor, dan satuan stok reguler dari konfigurasi aktual serta bandingkan dengan nilai yang dilihat kasir. Untuk Transfer yang menunggu, gunakan rincian dan total versi transaksi yang telah disimpan. Konfirmasi mencatat hasil pemeriksaan manual kasir atas dana masuk, nama pengirim, dan nomor referensi. Klaim referensi melalui constraint unik database dalam transaksi konfirmasi. Referensi ini dipertahankan setelah pembatalan. Konflik referensi membatalkan seluruh perubahan dan Transfer lain tetap menunggu.
3. Gabungkan kebutuhan stok dalam satuan stok utama untuk setiap produk reguler atau warna benang. Kunci semua baris saldo yang terdampak dengan urutan ID yang konsisten, lalu periksa saldo terhadap kebutuhan agregat.
4. Jika stok cukup, simpan status Berhasil, waktu dan pelaku konfirmasi, mutasi penjualan, serta perubahan saldo dalam satu commit. Respons berhasil dikirim setelah commit.
5. Jika stok kurang, kembalikan rincian kebutuhan dan ketersediaan tanpa menyimpan mutasi. Transfer tetap menunggu. Cash tetap di keranjang. Jika kasir sudah menerima uang, penyelesaiannya dilakukan manual sebelum transaksi dicoba kembali.

Saat dana Transfer sudah masuk tetapi stok kurang, kasir dapat mengoreksi pesanan dan mencocokkan ulang total, menyelesaikan selisih secara manual, atau membatalkan dan menangani pengembalian dana secara manual. UI mempertahankan transaksi menunggu agar kasir bisa menindaklanjuti.

### 3.2 Konkurensi dan permintaan ulang

- Pakai kunci idempotensi untuk operasi penyimpanan, konfirmasi, pembatalan, dan perubahan stok. Simpan cakupan operasi, sidik isi permintaan, serta identitas hasil bersama commit bisnis. Kunci dan isi yang sama mengembalikan hasil sebelumnya. Kunci sama dengan isi berbeda menghasilkan konflik.
- Gunakan nomor versi pada transaksi menunggu. Koreksi menaikkan versi. Konfirmasi dan pembatalan memvalidasi versi serta status terkini. Jika kasir lain sudah mengoreksi transaksi, kasir memuat ulang rincian dan memeriksa pembayaran terhadap total baru.
- Kunci saldo dari dalam transaksi database dan baca ulang saldo setelah kunci diperoleh. Dua transaksi yang bersaing untuk saldo terakhir hanya dapat berhasil selama masing-masing masih memenuhi ketersediaan.
- Lindungi mutasi dengan identitas sumber unik. Koreksi/cancel/confirm yang berlomba hanya dapat melanjutkan dari status dan versi yang dikunci. Kegagalan sebelum commit membatalkan perubahan terkait. Jika respons hilang setelah commit, klien mengirim ulang dengan kunci yang sama.
- Untuk pembatalan Berhasil, ambil rincian mutasi penjualan asal, batas pengembalian per produk atau warna, dan basis konversi historis. Kunci transaksi dan saldo, lalu simpan status, alasan, rincian pengembalian aktual, serta mutasi yang dihasilkan dalam satu commit.

## 4. Perhitungan harga dan stok

| Jenis | Harga dan subtotal | Kuantitas stok |
|---|---|---|
| Reguler | Kuantitas jual × harga pilihan satuan jual yang berlaku saat item disimpan | Kuantitas jual × faktor satuan jual ke satuan stok utama |
| Benang kiloan | Jumlah berat seluruh warna dalam satu item × harga per satuan yang diketik kasir | Berat masing-masing warna × faktor satuan timbang ke satuan stok warna |

- Kasir mengisi harga dan satuan teks bebas sebelum memasukkan angka hasil timbang. Setelah berat diisi, perubahan harga meminta konfirmasi ulang hasil timbang. Perubahan satuan meminta kasir memasukkan kembali atau mengonfirmasi angka berat dan faktor sesuai satuan baru.
- Satu item benang boleh memuat beberapa warna bila satuannya sama dan harga acuannya sama. Warna dengan harga berbeda menjadi item terpisah. Simpan berat per warna dan jumlah berat untuk item gabungan.
- Pertahankan label satuan transaksi. Untuk menentukan apakah faktor 1 dapat digunakan, perbandingan label hanya menormalkan spasi tepi dan kapitalisasi. Alias seperti kg dan kilogram tidak dianggap identik otomatis. Jika berbeda, kasir memasukkan faktor positif dalam arah satu satuan jual/timbang = sejumlah satuan stok. Tampilkan hasil konversi sebelum kasir menyimpan.
- Gunakan desimal eksak untuk berat, kuantitas, harga satuan, dan faktor. Bulatkan subtotal setiap item ke rupiah dengan half-up, lalu jumlahkan subtotal. Validasi numerik dan harga positif di backend, serta tolak item yang menghasilkan subtotal Rp0. Spesifikasi database menetapkan batas numerik yang konsisten untuk penyimpanan dan hasil perkalian. Nilai di luar batas ditolak sebelum mutasi.
- Untuk item reguler baru, jika harga, faktor konversi, atau satuan stok berubah setelah pratinjau, backend menolak simpan sebelum ada perubahan penjualan atau stok. UI menampilkan nilai lama dan baru beserta dampaknya pada kebutuhan stok, lalu meminta kasir meninjau ulang sebelum mengirim permintaan baru. Contoh perubahan satu pak dari 10 menjadi 12 pcs tetap memerlukan peninjauan walaupun harga jual sama. Saat mengoreksi Transfer, pertahankan harga historis pada baris reguler dengan produk dan satuan yang sama. Penambahan baris atau perubahan pilihan jual menggunakan harga katalog saat koreksi. Tampilkan total sebelum kasir menyimpan koreksi.
- Satuan stok utama terkunci setelah ada saldo atau mutasi pertama agar dimensi saldo dan nilai historis tetap konsisten. Penyesuaian stok mencatat saldo fisik yang dihitung, revisi saldo saat hitung dimulai, selisih terhadap saldo saat penguncian, dan alasan. Jika revisi telah berubah, tolak penyesuaian dan minta hitung ulang. Setiap mutasi menaikkan revisi, termasuk perubahan yang kemudian membawa saldo ke nilai sebelumnya. Penetapan stok awal dicatat sekali, termasuk nol, dalam transaksi yang mengunci saldo. Penyesuaian tanpa selisih tidak menghasilkan mutasi.

## 5. Model data logis

| Entitas | Data penting dan hubungan |
|---|---|
| Pengguna dan sesi | Identitas, peran, status akun, dan sesi login |
| Produk dan satuan jual | Jenis produk, nama, label pilihan jual, harga dan faktor ke satuan stok |
| Identitas stok dan saldo | Satu saldo per produk reguler atau per pasangan produk benang dan warna, disimpan dalam satuan stok utama |
| Transaksi | Nomor unik, status, metode, total, versi, waktu buat, waktu konfirmasi dan pelakunya. Nama pengirim khusus Transfer. |
| Item transaksi | Snapshot nama produk, satuan jual atau timbang, harga, kuantitas atau berat, subtotal, serta referensi katalog |
| Rincian warna | Rujukan ke item benang, identitas stok warna, snapshot nama warna, berat dan konversi yang dipakai |
| Catatan pembatalan | Satu catatan per transaksi yang dibatalkan, status asal, pelaku, waktu, alasan untuk transaksi Berhasil, dan rincian pengembalian fisik |
| Mutasi stok | Jenis, perubahan bertanda, kuantitas dalam satuan stok, faktor terkait, pelaku, waktu, sumber, dan tautan ke transaksi asal bila tersedia |
| Kunci idempotensi | Cakupan, pemilik operasi, sidik isi, dan identitas hasil yang telah di-commit |

Layar detail stok membaca saldo per identitas stok langsung melalui endpoint khusus Pengelola. Riwayat mutasi dibaca terpisah dan dipaginasi. Saldo operasional dibaca dari tabel saldo. Riwayat mutasi menjadi catatan penjelas perubahan. Setiap perubahan saldo harus memiliki mutasi dan saldo tidak boleh negatif. Pembatalan tidak menghapus mutasi awal. Referensi historis dipertahankan saat nama atau harga katalog berubah. Satu hasil penjualan dapat memiliki mutasi agregat per identitas stok dan tetap mempertahankan rincian item serta berat per warna pada transaksi.

## 6. Dashboard, riwayat, laporan, dan Excel

- Gunakan zona waktu toko sebagai konfigurasi. Simpan waktu sebagai instan, terjemahkan rentang tanggal lokal ke interval awal inklusif dan akhir eksklusif. Dashboard kasir menggunakan hari ini. Pengelola dapat memilih periode dan melihat grafik awal tujuh hari.
- Hitung omzet dan jumlah transaksi dari transaksi yang saat query berstatus Berhasil, berdasarkan waktu konfirmasi. Gabungkan rincian barang setelah transaksi terpilih agar transaksi multi-item tidak menggandakan omzet. Rekap reguler dikelompokkan per produk dan satuan jual. Rekap berat benang dikelompokkan per produk dan teks satuan yang sama.
- Saat transaksi Berhasil dibatalkan belakangan, angka pada periode konfirmasi awal berubah saat laporan dibuka kembali. Laporan pembatalan memakai waktu pembatalan dan menampilkan nominal awal sebagai informasi. Nominal ini tidak ditambahkan atau dikurangkan lagi pada omzet periode pembatalan. Pembatalan Transfer yang belum berhasil tetap terlihat di riwayat transaksi.
- Dashboard menampilkan lima transaksi terbaru, saldo nol untuk reguler atau warna benang, dan antrean Transfer menunggu lintas periode. Ringkasan Dashboard hanya menggunakan transaksi Berhasil sesuai periode. Akses laporan penuh dan ekspor untuk pengelola.
- Ekspor memakai filter yang sama dan satu snapshot baca konsisten untuk seluruh lembar. Buat empat lembar sesuai PRD, yaitu Ringkasan, Transaksi, Rincian Barang, dan Pembatalan. Periode Pembatalan mengikuti waktu pembatalan. Penyaringan nama pengirim memakai nilai pada transaksi asal. Nama pengirim untuk Cash kosong. Tulis nominal dan kuantitas sebagai angka jika presisinya dapat dipertahankan. Nilai individual maupun agregat yang melebihi 15 digit signifikan diekspor sebagai teks eksak. Teks masukan pengguna tetap bertipe teks.

## 7. Batas kontrak antarlapisan

| Kelompok operasi | Masukan utama | Hasil yang dibutuhkan UI |
|---|---|---|
| Login dan sesi | Kredensial, lalu sesi autentikasi | Identitas dan peran untuk menampilkan Dashboard |
| Katalog dan pencarian | Nama/ID produk, konfigurasi pilihan jual dan stok | Harga reguler, satuan jual, daftar warna dan satuan stok |
| Simpan Cash atau Transfer | Item, metode, pilihan satuan, harga/berat untuk benang, kunci idempotensi | Nomor, status, versi, rincian dan total dari backend |
| Koreksi dan konfirmasi Transfer | ID, versi, perubahan yang diminta atau nama pengirim, kunci operasi | Versi dan total terbaru atau status Berhasil. Konflik harga, versi, atau stok dapat ditindaklanjuti. |
| Pembatalan | ID, versi, alasan dan rincian pengembalian bila sudah Berhasil | Status akhir, jejak pembatalan, dan dampak stok |
| Stok | Identitas stok, kuantitas, dan alasan untuk penyesuaian | Saldo terbaru serta mutasi |
| Riwayat, Dashboard dan laporan | Periode, metode, pencarian, dan paginasi sesuai layar | Data sesuai hak akses, angka ringkasan, atau berkas Excel |

Kontrak API turunan menetapkan URL, skema, dan kode kesalahan. Gunakan kategori kesalahan yang dapat dikenali antarmuka, antara lain input tidak valid, akses ditolak, harga berubah, versi kedaluwarsa, stok kurang, status tidak mengizinkan operasi, dan konflik idempotensi. Saat permintaan berhasil, UI memperbarui data dari respons backend. Saat hasil simpan belum diketahui karena koneksi putus, UI mempertahankan kunci yang sama. Hasil operasi penjualan yang sudah committed bisa diperiksa melalui endpoint baca yang hanya dapat diakses akun pelaku dengan izin operasi asal. Hasil yang belum terlihat tidak membuktikan kegagalan. Untuk Cash, simpan sementara payload dan kunci asli dalam sesi tab sebelum request, terikat pada akun pelaku. Jika reload, periksa hasil terlebih dahulu dan ulang hanya dengan kunci dan isi yang sama. Hapus penanda ketika hasil sudah pasti. Data Transfer yang mengandung nama atau referensi bank tidak dipersistenkan di sesi tab.

## 8. Keterlacakan dan urutan implementasi

| Urutan | Implementasi | Rujukan PRD |
|---|---|---|
| 1 | Akses, sesi, peran, katalog, satuan, warna, saldo dan mutasi dasar | FR-01–02, FR-10–11, FR-18 |
| 2 | Harga reguler, formulir benang, konversi, Cash, dan pencatatan item | FR-02–06, FR-12–14. AC-01–15, AC-18, AC-27 |
| 3 | Transfer menunggu, koreksi, konfirmasi, pembatalan dan penanganan konflik stok | FR-12–16, FR-21. AC-16–21, AC-26, AC-28, AC-30–31 |
| 4 | Riwayat, Dashboard, laporan, rekap dan Excel | FR-07–09, FR-17–20, FR-22. AC-07–08, AC-22–25, AC-29 |

Dokumen turunan berikutnya adalah Spesifikasi Database, lalu Spesifikasi API dan Spesifikasi UI. Spesifikasi Database menetapkan ERD fisik, presisi, kendala unik, indeks, dan kolom. Spesifikasi API menetapkan skema dan aturan respons. Spesifikasi UI menetapkan susunan layar, field, tindakan per status, dan pesan. Ketiganya memakai FR/AC dari PRD Final v1.1 sebagai rujukan. Draft ini membatasi pekerjaan pada desain implementasi sesuai cakupan proyek baru.
