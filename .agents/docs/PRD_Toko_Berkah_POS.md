# Product Requirements Document — Toko Berkah POS

**Status** — Final v1.1  
**Disetujui** — 7 Desember 2026  
**Cakupan** — Dashboard, pencatatan penjualan barang kebutuhan konveksi, pengelolaan stok, dan laporan penjualan

## 1. Latar belakang dan tujuan

Toko Berkah membutuhkan sistem untuk mencatat transaksi, menghitung total belanja, dan melihat kembali hasil penjualan. Barang reguler dijual berdasarkan jumlah dan satuan jual. Benang kiloan dijual berdasarkan berat aktual dari timbangan manual di toko. Saat menambahkan item benang kiloan, kasir mengetik harga acuan dan satuannya sebelum menimbang, lalu mencatat angka berat dalam satuan tersebut. Sistem menghitung harga jual dari kedua input tersebut.

| Pengguna | Kebutuhan |
|---|---|
| Kasir | Memilih barang, memasukkan jumlah atau hasil timbang, memeriksa total, dan menyimpan transaksi. |
| Pemilik atau pengelola | Melihat transaksi, omzet, dan rincian barang terjual untuk periode yang dipilih, serta mengonfirmasi atau membatalkan Transfer yang menunggu konfirmasi. |

## 2. Ruang lingkup MVP

Aplikasi dibangun dari awal. Toko mencatat master produk dan saldo stok awal di aplikasi baru. Pemindahan data dari sistem sebelumnya berada di luar cakupan proyek.

- Dashboard menjadi halaman pertama setelah login untuk kasir dan pengelola.
- Data produk minimal mencakup nama dan jenis penjualan. Setiap produk reguler memiliki satu metode penjualan dengan harga dan faktor konversi stok.
- Kasir dapat mencatat barang reguler dan benang kiloan dalam transaksi yang sama.
- Sistem menyimpan riwayat transaksi beserta rincian barang, jumlah atau berat, harga, dan subtotal.
- Pembayaran menggunakan satu metode per transaksi, yaitu Cash atau Transfer. Transfer ke rekening pribadi tujuan diverifikasi secara manual oleh kasir atau pengelola.
- Laporan penjualan menampilkan ringkasan periode dan rincian transaksi.
- Pengelola dapat menetapkan stok awal, mencatat stok masuk, melakukan penyesuaian dengan alasan, dan melihat saldo serta riwayat mutasi. Stok benang dicatat per warna.
- Pengelola dapat mengekspor laporan penjualan ke Excel (.xlsx).
- Diskon, integrasi timbangan digital, dan pencetakan struk berada di luar cakupan MVP.

## 3. Alur penggunaan

### 3.1 Barang reguler

1. Kasir memilih produk dan memasukkan kuantitas pada satuan jual yang digunakan, misalnya pak, lusin, meter, atau rol.
2. Sistem mengambil harga yang ditetapkan untuk satuan jual pilihan kasir dan menghitung subtotal dari kuantitas dikalikan harga tersebut.
3. Kasir memeriksa dan menambahkan item ke transaksi.

### 3.2 Benang kiloan

1. Kasir memilih produk benang kiloan. Jika pembelian mencakup beberapa warna dengan harga acuan yang sama dalam satuan yang sama, kasir mencatatnya dalam satu item. Warna dengan harga berbeda dicatat pada item terpisah.
2. Saat menambahkan produk, misalnya **Benang Putih Kiloan**, kasir mengetik sendiri nominal harga acuan dan satuannya sebelum menimbang, misalnya Rp80.000 dan kg. Form menerima berat setelah harga positif dan satuan telah diisi.
3. Kasir menimbang benang secara manual di toko, lalu mengetik angka berat dalam satuan harga acuan. Jika satu item mencakup beberapa warna, kasir menimbang dan mencatat berat tiap warna. Sistem menjumlahkannya menjadi total berat untuk menghitung satu subtotal. Jika timbangan menunjukkan 750 g dan satuan yang diketik adalah kg, kasir memasukkan 0,75.
4. Sistem mengalikan angka berat dengan harga per satuan dan menampilkan subtotal untuk diperiksa.
5. Kasir menambahkan item. Jika perlu menimbang ulang, kasir memperbarui hasil timbang dan sistem menghitung kembali subtotal. Jika harga acuan perlu dikoreksi setelah hasil timbang dicatat, form meminta kasir mengonfirmasi ulang hasil timbang setelah harga baru ditetapkan.

### 3.3 Penyelesaian transaksi

1. Kasir memeriksa item dan total, lalu memilih Cash atau Transfer.
2. Untuk Cash, kasir mengonfirmasi setelah menerima uang tunai. Untuk Transfer, kasir menyimpan transaksi dengan status **Menunggu Konfirmasi**. Pelanggan mentransfer langsung ke rekening pribadi tujuan. Kasir atau pengelola memeriksa bahwa dana sudah masuk sesuai total tagihan, mengetik nama pengirim dan menyalin nomor referensi unik dana masuk sesuai mutasi rekening, lalu mengonfirmasi pembayaran.
3. Saat konfirmasi, sistem memeriksa stok. Jika cukup, status menjadi **Berhasil** dan pengurangan stok tersimpan dalam satu operasi. Jika stok kurang, sistem menampilkan penyebabnya dan transaksi Transfer tetap menunggu konfirmasi.
4. Kasir dapat membuka transaksi Transfer yang menunggu di riwayat, mengoreksi rincian penjualannya, atau membatalkan seluruh transaksi. Pengelola dapat membuka transaksi Transfer yang menunggu dan membatalkan seluruh transaksi tanpa mengubah rincian item. Transaksi yang dikoreksi tetap Menunggu Konfirmasi dan diperiksa berdasarkan total terbaru. Transaksi yang dibatalkan berubah menjadi Dibatalkan. Laporan penjualan menghitung transaksi berstatus Berhasil. Pengiriman ulang penyimpanan atau konfirmasi yang sama menghasilkan satu transaksi dan satu pengurangan stok.

### 3.4 Koreksi pembayaran dan pembatalan

- Jika dana Transfer sudah masuk tetapi stok kurang saat konfirmasi, transaksi tetap Menunggu Konfirmasi. Kasir dapat menyesuaikan pesanan dan mencocokkan kembali pembayaran dengan total terbaru. Jika ada selisih, kasir menyelesaikannya secara manual sebelum mengonfirmasi. Kasir atau pengelola juga dapat membatalkan transaksi yang menunggu dan menangani pengembalian dana secara manual.
- Jika transaksi Transfer sudah Berhasil, pengelola dapat membatalkan seluruh transaksi dengan alasan wajib. Sistem mempertahankan rincian transaksi asli. Bila perlu, kasir membuat transaksi baru dengan data yang benar. Transaksi Tunai yang sudah Berhasil tidak dapat dibatalkan.

## 4. Kebutuhan fungsional

| ID | Kebutuhan |
|---|---|
| FR-01 | Pengelola dapat mencatat produk, menentukan jenis penjualan, dan mengatur tepat satu metode penjualan beserta harga dan faktor konversi stoknya untuk produk reguler. |
| FR-02 | Kasir dapat mencari produk, menggunakan metode penjualan produk tersebut, melihat harga satuannya, dan memasukkan kuantitas. |
| FR-03 | Kasir mengetik nominal harga acuan dan satuan berat di form penambahan setiap item benang kiloan. Satuan menggunakan satu kolom teks bebas yang wajib diisi. |
| FR-04 | Kasir memilih warna dari data stok benang dan mengetik berat setiap warna setelah menimbang. Form menggunakan satuan yang sudah diketik untuk seluruh rincian warna dan menampilkan total berat. |
| FR-05 | Sistem menghitung subtotal dan total transaksi. Kasir dapat memperbarui masukan atau menghapus item sebelum transaksi disimpan. |
| FR-06 | Sistem menyimpan nomor dan waktu transaksi, rincian item, harga yang berlaku pada transaksi, subtotal, dan total. Untuk item reguler, sistem menyimpan kuantitas, satuan jual terpilih, dan harga satuan saat transaksi. Untuk item timbang, sistem menyimpan angka berat, satuan yang diketik, dan nominal harga acuan per satuan tersebut beserta rincian warna dan beratnya. |
| FR-07 | Kasir atau pengelola dapat membuka riwayat dan detail transaksi sebagai pop-up struk terlebih dahulu tanpa meninggalkan halaman asal, serta menyaring riwayat berdasarkan tanggal, metode, dan status. |
| FR-08 | Pengelola dapat memfilter laporan berdasarkan rentang tanggal dan melihat total penjualan, jumlah transaksi, dan daftar transaksi yang dapat dibuka hingga rincian item. |
| FR-09 | Laporan dapat merangkum penjualan per produk. Kuantitas barang reguler dikelompokkan per satuan jual. Rekap menjumlahkan berat benang per produk dan per teks satuan yang sama. Nilai penjualan tetap dapat dijumlahkan dalam rupiah. |
| FR-10 | Pengelola dapat mengatur satuan stok utama dan faktor konversi satuan jual per produk reguler, serta mencatat stok awal satu kali, termasuk ketika nilainya nol, mencatat stok masuk, dan mencatat penyesuaian dengan alasan. Jika saldo berubah sejak penghitungan fisik dimulai, hasil hitung harus diperiksa ulang sebelum penyesuaian disimpan. |
| FR-11 | Pengelola dapat mencatat saldo dan melihat riwayat mutasi per produk reguler atau per warna benang. Mutasi penjualan terhubung dengan nomor transaksi. |
| FR-12 | Saat transaksi berubah menjadi Berhasil, sistem otomatis mengurangi stok reguler sesuai jumlah dalam satuan stok utama dan stok benang sesuai berat tiap warna. |
| FR-13 | Kasir dapat memilih Cash atau Transfer. Kasir atau pengelola dapat mengonfirmasi penerimaan pembayaran Transfer. Transaksi Transfer yang telah disimpan dapat dibuka kembali dari status Menunggu Konfirmasi. |
| FR-14 | Sistem mencatat metode dan status pembayaran pada transaksi. Saat dikonfirmasi, sistem mencatat kasir yang mengonfirmasi dan waktu konfirmasi. |
| FR-15 | Kasir dapat mengoreksi rincian penjualan pada transaksi Transfer saat statusnya Menunggu Konfirmasi, dan sistem menghitung ulang subtotal dan total setelah koreksi. Kasir atau pengelola dapat membatalkan seluruh transaksi Transfer saat statusnya Menunggu Konfirmasi. |
| FR-16 | Kasir atau pengelola wajib mengisi nama pengirim dan nomor referensi dana masuk sebelum mengonfirmasi Transfer. Satu referensi hanya dapat dipakai untuk satu transaksi yang pernah berhasil dikonfirmasi, termasuk jika transaksi itu kemudian dibatalkan. Nama pengirim tampil pada antrean, detail, dan laporan; referensi dapat diperiksa pada detail transaksi. |
| FR-17 | Pengelola dapat memfilter laporan berdasarkan rentang tanggal dan metode pembayaran, mencari nama pengirim untuk transaksi Transfer, dan mengekspor hasil filter ke Excel (.xlsx). |
| FR-18 | Setelah login berhasil, sistem menampilkan Dashboard sesuai peran pengguna. |
| FR-19 | Kasir dapat melihat ringkasan omzet Cash dan Transfer hari ini, daftar transfer yang masih menunggu, transaksi terbaru, dan stok habis. |
| FR-20 | Pengelola dapat melihat ringkasan penjualan hari ini, grafik tren tujuh hari, dan membuka laporan untuk periode lain dari Dashboard. |
| FR-21 | Pengelola dapat membatalkan seluruh transaksi Transfer Berhasil dengan mencatat alasan serta jumlah atau berat barang yang secara fisik masih ada di toko atau sudah dikembalikan. Sistem mencatat pelaku, waktu, dan mutasi pengembalian stok jika ada. Transaksi Tunai yang sudah Berhasil tidak dapat dibatalkan. |
| FR-22 | Pengelola dapat melihat catatan pembatalan transaksi Transfer yang sebelumnya Berhasil pada laporan dan ekspor Excel, termasuk nomor transaksi asli, waktu pembatalan, alasan, dan nominal asli. |

## 5. Aturan bisnis

- Harga barang reguler ditetapkan pada satu metode penjualan produk. Subtotal menggunakan harga metode tersebut. Contoh, produk jarum dijual Rp11.000/lusin dengan faktor 12 pcs.

- Item benang kiloan yang berisi beberapa warna menggunakan satu harga acuan, satu satuan, dan satu total berat. Riwayat dan laporan menampilkan item gabungan sesuai transaksi. Rincian berat per warna tercatat pada item untuk pengurangan stok.

- Harga acuan benang berarti harga untuk **satu** unit berat acuan. Kasir mengetik satuan satu kali per item. Sistem menerima teks satuan yang terisi, memakai teks tersebut untuk label harga dan berat, serta menghitung langsung dari angka yang dimasukkan kasir.
- Stok barang reguler berkurang sebesar kuantitas jual dikali faktor konversi yang ditetapkan pengelola untuk produk dan satuan jual tersebut. Harga jual ditetapkan secara terpisah dari faktor konversi.
- Stok benang berkurang sesuai berat masing-masing warna. Kolom satuan harga dan timbang tetap berupa teks bebas. Jika satuan yang dipakai berbeda dengan satuan stok utama, kasir memasukkan faktor secara manual dalam bentuk jumlah satuan stok untuk satu satuan timbang. Contoh satuan timbang kg dan satuan stok g menggunakan faktor 1.000. Nilai faktor yang dipakai disimpan bersama mutasi.
- Sistem memeriksa kebutuhan stok gabungan per produk atau warna saat konfirmasi. Selama transaksi menunggu konfirmasi, stok belum berkurang. Jika stok kurang, sistem menahan perubahan status menjadi Berhasil. Konfirmasi yang dikirim ulang tidak mengurangi stok untuk kedua kalinya.
- Berat aktual, kuantitas, dan harga satuan/acuan harus lebih besar dari nol. Data wajib yang kosong dan subtotal yang menjadi Rp0 setelah pembulatan mencegah penyimpanan item.
- Subtotal benang = berat aktual dalam satuan acuan × harga per satuan acuan. Contoh dengan harga Rp80.000/kg dan berat tercatat 0,75 kg menghasilkan 0,75 × Rp80.000 = **Rp60.000**.
- Sistem mempertahankan angka desimal berat selama perhitungan. Subtotal item dibulatkan ke rupiah terdekat dengan metode half-up. Total transaksi adalah jumlah subtotal item yang sudah dibulatkan.
- Detail transaksi memakai data yang tercatat saat penjualan. Perubahan nama atau harga produk setelah penjualan tetap mempertahankan rincian historis transaksi.
- Sistem memeriksa bahwa transaksi masih berstatus Menunggu Konfirmasi saat menyimpan koreksi atau pembatalan Transfer. Dibatalkan merupakan status akhir pada alur ini. Transaksi tersebut tetap terlihat di riwayat, tidak masuk laporan penjualan, dan tidak mengurangi stok.
- Pembatalan transaksi Transfer Berhasil mengubah status menjadi Dibatalkan dan mengembalikan stok hanya sebesar jumlah atau berat yang tersedia secara fisik di toko, paling banyak sebesar pengurangan awal per barang atau warna. Mutasi memakai satuan stok dan dasar konversi yang tersimpan pada transaksi asal. Perubahan status dan mutasi tersimpan sebagai satu kesatuan. Pembatalan yang terkirim ulang tidak menambah stok lagi. Jika pembayaran perlu dikembalikan, petugas menanganinya secara manual. Transaksi Tunai Berhasil tidak dapat dibatalkan; permintaan pembatalan ditolak tanpa mengubah status atau stok.
- Laporan menggunakan waktu konfirmasi berhasil dalam zona waktu toko. Total penjualan adalah jumlah total transaksi berstatus Berhasil yang dikonfirmasi dalam periode. Jumlah transaksi dihitung dari nomor transaksi unik. Rincian laporan menampilkan nilai yang sama dengan riwayat transaksi. Transaksi yang kemudian dibatalkan dikeluarkan dari omzet periode konfirmasi. Catatan pembatalannya tampil berdasarkan waktu pembatalan, dan nominal aslinya tidak ditambahkan ke omzet. Contoh: penjualan Rp60.000 dikonfirmasi Senin dan dibatalkan Selasa. Saat laporan Senin dibuka kembali, omzet Senin berkurang Rp60.000. Laporan Selasa menampilkan catatan pembatalan Rp60.000. Perhitungan yang sama berlaku di aplikasi dan di Excel yang diekspor setelah pembatalan.

## 6. Kriteria penerimaan

| ID | Skenario | Hasil yang diharapkan |
|---|---|---|
| AC-01 | Kasir mencatat 2 pak jarum dengan harga Rp12.000/pak. | Sistem menampilkan subtotal Rp24.000. |
| AC-02 | Harga acuan atau satuan acuan benang belum diisi. | Form belum menerima pencatatan hasil timbang. |
| AC-03 | Kasir menambahkan Benang Putih Kiloan, mengetik Rp80.000 dan kg sebelum menimbang, lalu memasukkan 0,75 setelah menimbang. | Sistem menampilkan subtotal Rp60.000 dan menyimpan 0,75 kg serta Rp80.000/kg di detail transaksi. |
| AC-04 | Kasir mengubah berat tercatat menjadi 0,80 kg sebelum menyimpan. | Subtotal diperbarui menjadi Rp64.000 dengan harga acuan semula. |
| AC-05 | Kasir mengisi berat nol, berat negatif, atau satuan kosong. | Sistem menandai input yang salah dan mencegah penyimpanan item. |
| AC-06 | Kasir mencatat hasil AC-01 dan AC-03 dalam satu transaksi dan mengonfirmasi pembayaran Cash. | Sistem menyimpan satu transaksi dengan dua item dan total Rp84.000. |
| AC-07 | Harga atau nama master produk berubah setelah AC-06 selesai. | Detail riwayat dan laporan untuk transaksi terdahulu menampilkan data penjualan semula dan total Rp84.000. |
| AC-08 | Pengelola membuka laporan untuk periode yang hanya memuat transaksi AC-06. | Ringkasan menampilkan satu transaksi dan total Rp84.000. Detail menampilkan kedua item. |
| AC-09 | Permintaan simpan AC-06 terkirim ulang dengan identitas penyimpanan yang sama. | Riwayat dan laporan tetap menghitung satu transaksi. Stok hanya berkurang sekali. |
| AC-10 | Kasir mengetik satuan ons, harga Rp8.000, dan berat 7,5. | Sistem menerima satuan yang diketik, menghitung Rp60.000, dan menyimpan berat 7,5 ons. |
| AC-11 | Kasir menjual benang putih 0,5 kg dan benang hitam 0,25 kg dengan harga acuan Rp80.000/kg. | Sistem menyimpan satu item benang kiloan dengan berat total 0,75 kg dan subtotal Rp60.000. Riwayat dan laporan menampilkan satu item gabungan. Stok putih berkurang 0,5 kg dan stok hitam berkurang 0,25 kg. |
| AC-12 | Untuk produk jarum dengan pilihan Rp1.000/pcs, Rp10.000/pak, dan Rp11.000/lusin, kasir memilih lusin dan memasukkan kuantitas 2. | Sistem memakai harga Rp11.000/lusin, menghitung subtotal Rp22.000, dan menyimpan 2 lusin pada detail transaksi dan rekap. |
| AC-13 | Stok jarum 100 pcs. Pengelola menetapkan 1 lusin = 12 pcs. Kasir berhasil menjual 2 lusin. | Stok berkurang 24 pcs menjadi 76 pcs, dan riwayat mencatat mutasi untuk nomor transaksi tersebut. |
| AC-14 | Kasir mencoba menyimpan transaksi campuran yang membutuhkan 0,25 kg benang hitam saat stok hitam hanya 0,20 kg. | Sistem menolak penyelesaian transaksi dan saldo setiap barang tetap. |
| AC-15 | Kasir mengetik satuan kg, mencatat 0,25 kg benang hitam, dan memasukkan faktor 1.000 karena stok dicatat dalam gram. | Sistem mengurangi 250 g dari saldo benang hitam setelah transaksi berhasil. |
| AC-16 | Kasir menyimpan transaksi Transfer, tetapi dana belum terlihat di rekening tujuan. | Transaksi berstatus Menunggu Konfirmasi, terlihat di riwayat, belum masuk laporan, dan stok belum berkurang. |
| AC-17 | Kasir memastikan dana Transfer sudah masuk sesuai total, lalu mengonfirmasi. | Status menjadi Berhasil, kasir dan waktu konfirmasi tercatat, stok berkurang sekali, dan transaksi masuk laporan pada periode konfirmasi. |
| AC-18 | Kasir menerima pembayaran Cash lalu mengonfirmasi. | Status menjadi Berhasil dan transaksi masuk laporan. |
| AC-19 | Kasir mengoreksi jumlah barang pada transaksi Transfer yang Menunggu Konfirmasi. | Subtotal dan total dihitung ulang, status tetap Menunggu Konfirmasi, dan stok serta laporan belum berubah. Kasir memeriksa transfer berdasarkan total terbaru sebelum mengonfirmasi. |
| AC-20 | Kasir membatalkan transaksi Transfer yang Menunggu Konfirmasi. | Transaksi tampil di riwayat sebagai Dibatalkan, tidak dapat dikonfirmasi, tidak masuk laporan, dan tidak mengurangi stok. |
| AC-21 | Kasir mencoba mengonfirmasi Transfer tanpa mengisi nama pengirim. | Sistem meminta nama pengirim dan transaksi tetap Menunggu Konfirmasi. |
| AC-22 | Pengelola memfilter laporan Transfer untuk rentang tanggal tertentu lalu mengekspor Excel. | Ringkasan, transaksi, dan rincian barang di Excel mengikuti filter. Nama pengirim tampil pada lembar transaksi, dan total penjualan sama dengan hasil di aplikasi. |
| AC-23 | Kasir atau pengelola berhasil login. | Dashboard langsung ditampilkan dengan informasi dan akses sesuai perannya. |
| AC-24 | Hari ini ada transaksi Cash Berhasil, Transfer Berhasil, dan Transfer Menunggu Konfirmasi yang dibuat kemarin. | Ringkasan hanya menghitung dua transaksi Berhasil pada hari konfirmasi. Transfer yang masih menunggu tampil pada daftar tindak lanjut. |
| AC-25 | Saldo benang putih nol dan saldo benang hitam masih positif. | Daftar stok habis menampilkan benang putih dengan satuan stoknya. |
| AC-26 | Pengelola membatalkan transaksi Transfer Berhasil dengan alasan dan hanya sebagian barang sudah kembali ke toko. | Status menjadi Dibatalkan, transaksi asli tetap di riwayat, stok bertambah hanya sebesar barang yang diterima kembali, dan pembatalan tercatat pada laporan. |
| AC-27 | Kasir mencatat pembelian dua warna benang yang memiliki harga acuan berbeda. | Kasir dapat mencatat keduanya sebagai dua item dengan harga dan subtotal masing-masing. |
| AC-28 | Dana Transfer sudah masuk, tetapi stok kurang saat konfirmasi. | Transaksi tetap Menunggu Konfirmasi dan belum masuk omzet. Kasir dapat mengoreksi pesanan dan mencocokkan nilai pembayaran terbaru atau membatalkan dan menangani pengembalian dana secara manual. |
| AC-29 | Satu penjualan Transfer senilai Rp60.000 dikonfirmasi Senin. Pengelola membatalkannya Selasa. | Setelah pembatalan, transaksi asli tetap terlihat di riwayat. Ringkasan dan lembar Transaksi periode Senin tidak menghitung Rp60.000 tersebut. Laporan dan lembar Pembatalan periode Selasa menampilkan pembatalan Rp60.000 tanpa menambah omzet Selasa. Filter metode Transfer berlaku pada keduanya. |
| AC-30 | Permintaan pembatalan yang sama dikirim ulang setelah stok dikembalikan. | Sistem mempertahankan satu pembatalan dan satu pengembalian stok untuk setiap rincian yang dikembalikan. |
| AC-31 | Kasir mencoba membatalkan transaksi Berhasil, mengubah master produk atau stok, atau mengekspor laporan. | Sistem menolak tindakan tersebut dan data tetap. |
| AC-32 | Dua transaksi Transfer berbeda dikonfirmasi bersamaan dengan referensi dana masuk yang sama. | Hanya satu konfirmasi berhasil. Transaksi lainnya tetap menunggu dan stoknya tidak berkurang. Pembatalan transaksi pertama tidak membebaskan referensinya. |
| AC-33 | Pengelola menghitung fisik saat saldo 100 pcs, lalu kasir menjual 5 pcs sebelum penyesuaian disimpan. | Penyesuaian yang memakai revisi stok lama ditolak dan saldo 95 pcs dipertahankan. |
| AC-34 | Respons Cash terputus dan halaman dimuat ulang sebelum kasir menerima nomor transaksi. | Kasir dapat memeriksa hasil atau mengirim ulang permintaan asli dengan kunci yang sama. Satu penjualan dan satu pengurangan stok tercatat. |
| AC-35 | Pengelola menetapkan stok awal 0 lalu mencoba menetapkan stok awal sekali lagi. | Penetapan pertama tersimpan tanpa mutasi stok. Penetapan baru kedua ditolak. |
| AC-36 | Kuantitas atau harga satuan per baris melebihi 15 digit signifikan. | Excel menyimpan nilai tersebut sebagai teks eksak. Nilai yang masih dapat diekspor dengan aman tetap berupa angka. |
| AC-37 | Pengelola mencoba membatalkan transaksi Tunai yang sudah Berhasil. | Struk tidak menampilkan aksi **Batalkan Transaksi**. Permintaan cancel-success ditolak 409 `SALE_NOT_CANCELLABLE`; status tetap Berhasil dan stok tidak berubah. |
| AC-38 | Pengelola membuka Cek Transfer lalu mengonfirmasi atau membatalkan Transfer Menunggu Konfirmasi. | Tabel menampilkan kolom **Status** dan **Aksi**. Pengelola dapat membuka dialog **Konfirmasi Transfer** atau **Batalkan Transfer** dari kolom **Aksi**; pelaku tercatat atas akun pengelola. Pop-up struk tidak menampilkan kedua aksi tersebut. |

## 7. Format laporan penjualan dan Excel

Laporan di aplikasi menampilkan ringkasan omzet dan jumlah transaksi di atas daftar transaksi. Pengelola dapat membuka rincian barang dari nomor transaksi dan mencari pembayaran Transfer berdasarkan nama pengirim. Ekspor Excel memakai periode dan filter yang sama dengan tampilan. Periode lembar Ringkasan, Transaksi, dan Rincian Barang memakai waktu konfirmasi. Periode lembar Pembatalan memakai waktu pembatalan. Filter metode pembayaran berlaku pada seluruh lembar.

| Lembar Excel | Isi |
|---|---|
| Ringkasan | Rentang tanggal, filter metode pembayaran, total omzet, jumlah transaksi, serta nominal dan jumlah transaksi per metode Cash dan Transfer. |
| Transaksi | Satu baris per transaksi. Kolomnya mencakup nomor transaksi, tanggal dan waktu konfirmasi, metode pembayaran, nama pengirim Transfer, total, dan kasir yang mengonfirmasi. Nama pengirim kosong untuk Cash. |
| Rincian Barang | Satu baris per item penjualan. Kolomnya mencakup nomor transaksi, nama produk, jumlah atau berat, satuan, harga satuan, dan subtotal. Benang beberapa warna tetap satu item, dengan rincian warna dan berat yang bisa dilihat pada detail transaksi. |
| Pembatalan | Satu baris per pembatalan transaksi yang sebelumnya Berhasil. Memuat nomor transaksi asli, waktu pembatalan, metode pembayaran, nominal asli, alasan, dan pengelola yang membatalkan. |

Nomor transaksi menghubungkan lembar Transaksi dan Rincian Barang. Omzet dihitung dari total di lembar Transaksi agar transaksi dengan beberapa item dihitung satu kali. Kolom nominal dan kuantitas diekspor sebagai angka agar bisa dijumlahkan dan difilter di Excel. Nilai dengan lebih dari 15 digit signifikan ditulis sebagai teks eksak, baik untuk nilai per baris maupun agregat, agar nilainya tetap utuh.

## 8. Dashboard

Dashboard menjadi halaman pertama setelah login berhasil.

| Bagian | Kasir | Pengelola |
|---|---|---|
| Ringkasan penjualan | Total omzet, jumlah transaksi Berhasil, serta omzet Cash dan Transfer hari ini. | Metrik yang sama untuk hari ini. Periode lain dilihat melalui **Lihat Laporan**. |
| Transfer Menunggu Konfirmasi | Jumlah dan daftar transaksi dengan nomor, waktu dibuat, serta total tagihan. Kasir dapat mengonfirmasi atau membatalkan langsung dari kolom aksi Cek Transfer tanpa membuka detail. | Dapat melihat antrean transfer yang menunggu dan menindaklanjutinya dari Cek Transfer. |
| Tren penjualan | — | Grafik omzet per hari untuk tujuh hari termasuk hari ini. |
| Stok habis | Daftar barang reguler dan benang per warna dengan saldo nol, beserta satuan stok. | Daftar yang sama. |
| Transaksi terbaru | Lima transaksi terakhir dengan nomor, waktu, metode pembayaran, total, dan status. | Daftar yang sama. |
| Akses cepat | Tidak ada tombol aksi cepat di header; Transaksi Baru dan Cek Transfer diakses melalui menu navigasi. | Lihat Laporan untuk membuka rincian dan mengekspor Excel. |

Omzet dan grafik menggunakan transaksi berstatus Berhasil berdasarkan waktu konfirmasi dalam zona waktu toko. Daftar transfer mencakup seluruh transaksi yang masih Menunggu Konfirmasi, termasuk yang dibuat sebelum periode penjualan yang ditampilkan.

## 9. Matriks hak akses

| Tindakan | Kasir | Pengelola | Rujukan |
|---|---|---|---|
| Membuka Dashboard sesuai peran | Ya | Ya | FR-18–FR-20 |
| Melihat riwayat dan detail transaksi | Ya | Ya | FR-07 |
| Mencatat penjualan dan mengonfirmasi pembayaran Cash | Ya | — | FR-02–FR-06, FR-13 |
| Mengonfirmasi pembayaran Transfer atau membatalkan Transfer berstatus Menunggu Konfirmasi | Ya | Ya | FR-13, FR-15, FR-16 |
| Mengoreksi rincian Transfer berstatus Menunggu Konfirmasi | Ya | — | FR-15 |
| Mengelola produk, metode penjualan, harga master, dan konversi stok | — | Ya | FR-01, FR-10 |
| Mencatat stok awal, stok masuk, dan penyesuaian, serta melihat riwayat mutasi | — | Ya | FR-10–FR-11 |
| Membatalkan seluruh transaksi berstatus Berhasil dengan alasan | — | Ya | FR-21 |
| Membuka laporan penjualan, melihat catatan pembatalan, dan mengekspor Excel | — | Ya | FR-08–FR-09, FR-17, FR-22 |

Tanda — berarti tindakan tersebut tidak diberikan pada peran itu. Ringkasan omzet hari ini untuk kasir tersedia di Dashboard.
