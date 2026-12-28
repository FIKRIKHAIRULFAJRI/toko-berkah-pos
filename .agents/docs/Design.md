# Design Specification — Toko Berkah POS

**Versi** — v1.6  
**Target** — Frontend Vue 3 dengan JavaScript  
**Referensi visual** — Northwind Admin, dari arsip yang diberikan pengguna  
**Acuan perilaku** — PRD Final v1.1, Spesifikasi API, dan Spesifikasi UI dan Alur Layar  
**Lokasi yang disarankan di repo** — `.agents/docs/design.md`

## 1. Arah visual

Gunakan **tema terang saja**, dengan permukaan putih dan aksen biru. Ambil pola dari referensi berupa navigasi samping, empat kartu ringkasan, serta grafik area dengan garis melengkung dan isian gradien. Gunakan identitas Toko Berkah POS, susunan modul toko, dan komponen Vue yang sudah ada. Shell layar **Pengelola** dan **Kasir** (`.cashier-shell`) memakai font **Poppins** (tersedia lewat `@fontsource/poppins`) secara konsisten.

Tetapkan `color-scheme: light`. Hapus toggle tema dan aturan yang otomatis berpindah ke tema gelap mengikuti pengaturan sistem. Palet utama memakai satu biru dari referensi, `#0033FF`, dan putih. Semua aksen biru merujuk ke token yang sama. Untuk permukaan ringan dan gradien, gunakan opasitas dari biru yang sama di atas putih. Tambahan netral `#F6F8FC` untuk kanvas konten Pengelola, `#E4E9F2` untuk hairline kartu/tabel, dan pasangan amber `#624810`/`#F8EDCC` untuk status menunggu tidak menggantikan aksen utama. Merah `#D71920` menjadi satu-satunya aksen merah untuk tombol ikon hapus filter, **Batal**, aksi hapus pada baris/tombol teks, **Keluar**, **Batalkan Transaksi/Transfer**, pesan error, serta keterangan status **Nonaktif**. Tombol aksi utama di dialog konfirmasi hapus produk memakai biru aksen primer; lihat bagian **Tombol merah**. Keterangan status **Aktif** memakai hijau `#15803D` dengan titik indikator `#22C55E` dan latar `#ECFDF3`. Gunakan teks, ikon, dan gaya garis untuk membedakan makna; warna bukan satu-satunya penanda.

## 2. Token desain

| Token | Nilai | Penggunaan |
|---|---|---|
| `--surface` | `#FFFFFF` | Kartu, sidebar, tabel, modal, dan formulir |
| `--canvas` | `var(--surface)` | Latar halaman |
| `--canvas-subtle` | `#F6F8FC` | Latar konten Pengelola, header tabel, dan panel informatif ringan |
| `--accent` | `#0033FF` | Tombol utama, tautan, ikon aksen, indikator navigasi/tab aktif, dan grafik |
| `--surface-hover` | Biru aksen 5% di atas putih | Hover baris dan kontrol |
| `--surface-selected` | Biru aksen 8% di atas putih | Latar menu dan tab aktif, tile ikon, serta panel informatif ringan |
| `--border` | Biru aksen 14% di atas putih | Pemisah, batas kartu, dan grid grafik |
| `--border-subtle` | `#E4E9F2` | Hairline kartu, tabel, sidebar, dan pemisah bagian di layar Pengelola |
| `--control-border` | `#727780` | Batas input |
| `--action-red` | `#D71920` | Latar tombol ikon hapus filter, Batal, aksi hapus baris/tombol teks, Keluar, Batalkan Transaksi/Transfer; ring fokus tombol merah; teks error dan status Dibatalkan |
| `--action-red-soft` | Merah aksen 9% di atas putih | Latar chip/status Nonaktif dan status Dibatalkan |
| `--status-active` | `#15803D` | Teks dan ikon keterangan Aktif |
| `--status-active-bright` | `#22C55E` | Titik indikator status Aktif |
| `--status-active-bg` | `#ECFDF3` | Latar chip status Aktif |
| `--status-inactive` | `var(--action-red)` (`#D71920`) | Teks dan titik indikator keterangan Nonaktif |
| `--status-inactive-bg` | `var(--action-red-soft)` | Latar chip status Nonaktif |
| `--status-pending` | `#624810` | Teks chip Menunggu Konfirmasi, peringatan filter belum diterapkan, dan penurunan stok |
| `--status-pending-bg` | `#F8EDCC` | Latar chip Menunggu Konfirmasi dan peringatan |
| `--shadow-card` | `0 2px 8px` warna `--ink` 4% | Bayangan halus kartu dan panel |
| `--ink` | `#171923` | Judul, nominal, dan label |
| `--ink-muted` | `#4B5563` | Teks pendukung dan label sumbu |
| `--focus` | `var(--accent)` | Ring fokus kontrol umum |
| `--chart-area` | `var(--accent)` | Isian grafik dengan opasitas dari sekitar 28–32% ke 0% |

Tombol utama memakai latar biru aksen dan teks putih. Saat hover, pertahankan warna birunya dan bedakan keadaan dengan bayangan. Ukuran dasar memakai grid 4/8 px. Gunakan radius 12–16 px untuk kartu dan 8–10 px untuk input. Judul halaman 28–32 px pada desktop, 24 px pada layar sempit. Teks utama 14–16 px. Nominal KPI menggunakan angka tabular agar mudah dibandingkan.

### Tipografi Pengelola

Shell `.manager-shell` memakai Poppins 400/500/600 dengan ukuran dasar 14,4 px dan tinggi baris 1,55. Judul halaman memakai 600 dengan `letter-spacing` rapat, label formulir 500, nilai KPI 600 dan tabular, serta teks pendukung 0,78–0,86 rem. Hierarki dibedakan lewat ukuran, ketebalan, dan warna `--ink-muted`, bukan dengan menambah warna baru.

### Tombol merah

Tombol **Batal** pada formulir atau dialog, aksi **Hapus** pada baris atau tombol teks seperti hapus item/varian, serta **Batalkan Transaksi** dan **Batalkan Transfer** memakai latar merah terang solid `#D71920` dengan teks dan ikon putih. Aksi **Keluar** berada di dalam menu akun dan memakai ikon pintu serta teks merah `#D71920` tanpa latar solid; saat hover memakai latar `--action-red-soft`. Tombol hapus filter berupa tombol ikon tempat sampah merah solid tanpa teks berukuran 44×44 px dengan label aksesibel dan `title` **Hapus filter**; tombol **Filter** di sebelahnya memakai gaya primer. Pengecualian: aksi ikon **Ubah** dan **Hapus** pada baris keranjang berupa ikon tanpa bingkai atau latar tombol, diletakkan di bawah harga dan rata kanan dengan jarak yang cukup dari baris harga; ikon pensil memakai warna netral dan ikon tempat sampah memakai merah `#D71920`. Aksi baris tabel Pengelola memakai tombol ikon 40×40 px: **Edit** memakai latar biru aksen primer dengan ikon putih dan **Hapus** memakai merah solid. Gunakan warna merah yang sama pada desktop dan seluler, termasuk pada header/navigasi Pengelola. Saat hover, gunakan perubahan bayangan tanpa mengganti warna merah. Ring fokus memakai token yang sama dan keadaan nonaktif tetap terlihat jelas.

Dialog konfirmasi hapus produk memakai tombol **Batal** merah solid dan aksi utama **Hapus** atau **Arsipkan produk** biru aksen primer dengan teks putih; tombol aksi utama tidak memakai merah. Ikon dan teks tersusun rata kiri di kepala dialog; tombol aksi rata kanan di footer. Kartu dialog berlatar putih penuh tanpa strip peringatan atau footer berwarna; bahaya tindakan ditandai lewat ikon pada kepala dialog dan teks akibatnya. Saat menyimpan, tampilkan spinner dan label **Menghapus…** atau **Mengarsipkan…**; di layar sempit kedua tombol tersusun penuh satu kolom.

### Status aktif dan nonaktif

Keterangan status **Aktif** selalu ditulis dan memakai warna teks `#15803D` (token `--status-active`) dengan latar chip `#ECFDF3`; titik indikator memakai hijau terang `#22C55E` (`--status-active-bright`). Keterangan **Nonaktif** memakai teks merah `#D71920` (`--status-inactive`, sama dengan `--action-red`) dengan latar merah lembut dari token yang sama. Status netral lain seperti **Diarsipkan** tetap memakai abu-abu netral dari `--surface-hover` dan `--ink-muted`. **Menunggu Konfirmasi** memakai amber `--status-pending`/`--status-pending-bg`. Semua chip memakai satu pola: pil radius penuh, titik indikator 6 px, dan teks status yang selalu ada. Terapkan pada chip/badge status di Daftar Produk, Akun, Stok, Detail Stok, Detail Produk, Riwayat, Cek Transfer, dan Beranda. Kontras teks terhadap latar chip harus tetap memadai.

## 3. Kerangka halaman

| Area | Desktop | Layar sempit |
|---|---|---|
| Navigasi | Sidebar putih 244 px. Tampilkan merek, menu sesuai peran, dan menu aktif berlatar biru aksen solid dengan teks dan ikon putih. Ikon Lucide memakai ukuran 18 px dan stroke 1,8. | Sidebar menjadi drawer. Tampilkan tombol pembuka menu dengan label yang dapat dibaca pembaca layar. |
| Header dan akun | Judul halaman di area konten. Menu akun berada di dasar sidebar, dipisahkan hairline `--border-subtle`, dan tertutup secara bawaan: tombol profil menampilkan avatar inisial 36×36 px, nama tampilan, dan chevron kecil. Saat dibuka, panel putih berborder tipis dan berbayang halus terbuka ke atas di dekat avatar, berisi inisial, nama, peran, garis pemisah, dan aksi **Keluar** berupa ikon pintu dengan teks merah. Tombol profil tidak memakai kursor tangan. Setelah ditekan, label berubah menjadi **Sedang keluar…** dan tombol dinonaktifkan. Panel ditutup oleh klik di luar, Escape, atau perpindahan halaman. | Kontrol berbaris ulang. Tombol profil cukup menampilkan avatar 44×44 px. Untuk Kasir dan Pengelola, menu akun tampil di bagian bawah drawer menu; panel menu selalu terbuka ke atas dari tombol profil dan tetap berada di dalam layar. |
| Konten | Latar `--canvas-subtle`, padding 24–32 px, dan jarak antarkartu 16–24 px. Kartu putih ber-border `--border-subtle`, radius 14 px, dan `--shadow-card`. | Padding 16 px. Kartu menjadi 2 kolom bila cukup dan 1 kolom bila sempit. |
| Tabel | Header berlatas `--canvas-subtle`, teks `--ink-muted` 500, sel padding 12×16 px, hairline `--border-subtle`, hover `--surface-hover`, dan hairlines hilang pada baris terakhir. Tabel berpaginasi bernomor dengan tetap 10 baris per halaman tanpa scroll vertikal internal; scroll horizontal tetap tersedia untuk tabel lebar dan daftar kartu seluler menggantikan tabel di layar sempit. Footer `.table-footer` di luar tabel memuat rentang `Menampilkan X–Y dari N` serta navigasi `‹ 1 2 3 … N ›` dengan maksimal 7 tombol nomor dan elipsis; tidak ada pemilih jumlah baris per halaman. Semua item navigasi—tombol panah chevron tanpa label teks, nomor halaman, dan elipsis—berbentuk kotak membulat radius 10px berborder tipis `--border-subtle` dengan latar putih dan teks gelap; halaman aktif berupa kotak biru solid `--primary` (#0033FF) dengan teks putih, sedangkan tombol nonaktif memudar. Di layar sempit navigasi diringkas menjadi `‹ 2 / 8 ›` dengan teks `Halaman 2 dari 8`, dan perubahan halaman menggulir area tabel ke atas. Filter atau pencarian baru selalu mereset ke halaman 1. Tabel Akun, antrean Cek Transfer, dan katalog produk pada halaman Kasir tidak berpaginasi; ketiganya menampilkan seluruh baris yang cocok. | Izinkan scroll horizontal di dalam tabel atau ubah baris menjadi kartu ringkas. Pada kasir, keranjang tetap mudah dipindai dan tombol utama tidak menutupi field. |

### Tema Pengelola terpadu

Semua rute Pengelola (Beranda, Cek Transfer, Riwayat, Produk, Stok, Laporan, Akun, Detail Stok, Detail Produk, Detail Transaksi) berada dalam satu shell `.manager-shell`. Shell ini menyediakan font, latar kanvas, kartu, tabel, tombol, input, dialog, chip status, badge jumlah, dan aksi baris yang sama. Halaman tidak boleh mendefinisikan ulang font, warna teks, latar kanvas, atau border sendiri. Warna hardcode biru gelap atau biru muda yang menyimpang dari token dihapus.

Jadikan batas 1024 px sebagai titik awal perpindahan sidebar ke drawer. Gunakan fokus keyboard yang jelas, kembalikan fokus saat drawer atau modal ditutup, dan hindari gerakan dekoratif saat pengguna memilih reduced motion. Gunakan label Indonesia dari spesifikasi UI yang berlaku.

## 4. Beranda

### Pengelola

1. Tampilkan judul **Beranda Pengelola** tanpa pemilih periode, dengan konteks tanggal hari ini dan zona waktu. Ringkasan selalu menampilkan data hari ini dan grafik tren tujuh hari; periode lain dibuka melalui tautan **Lihat laporan** ke halaman Laporan Penjualan.
2. Susun empat KPI dalam satu baris pada desktop: **Omzet total**, **Transaksi berhasil**, **Omzet Tunai**, dan **Omzet Transfer**. Keempat kartu berlatar putih yang sama dengan border seragam; setiap kartu memakai tile ikon Lucide 38×38 px berlatar `--surface-selected` dan berwarna aksen, label 500, angka tabular besar 600, serta keterangan nyata dari API (misalnya jumlah transaksi per metode).
3. Tempatkan **Tren omzet** sebagai kartu utama berukuran sekitar dua pertiga area desktop. Di sisi kanan, susun **Transfer menunggu** dan **Stok habis** dalam panel terpisah. Panel daftar memakai header dengan tile ikon, judul, badge jumlah, dan tautan **Lihat semua**; baris menampilkan identitas, daftar nama produk, waktu, dan nominal secara ringkas dengan nama produk dan nominal berteks regular (tidak ditebalkan). Tampilkan **Transaksi terbaru** di bawahnya dengan tabel lima kolom di layar cukup dan daftar kartu ringkas di layar sempit. Saat kolom menyempit, susun kartu berturut-turut.
4. Gunakan sparkline KPI hanya apabila seri historis yang benar tersedia untuk metrik tersebut. Jangan membuat garis, persentase pertumbuhan, atau angka demo dari nilai ringkasan tunggal.

### Kasir

Tampilkan ringkasan hari ini, antrean Transfer, stok habis, dan transaksi terbaru sesuai hak akses. Jangan tampilkan tombol aksi cepat di header Beranda Kasir; menu **Kasir** dan **Cek Transfer** diakses melalui menu navigasi. Tren omzet hanya tampil untuk Pengelola.

## 5. Grafik Tren Omzet

Gunakan **grafik area melengkung** seperti referensi Northwind. Pertahankan garis berujung bulat, gradien lembut di bawah garis, grid horizontal putus-putus, label waktu di bawah, dan titik penanda pada nilai yang dipilih. Gunakan biru aksen yang sama untuk garis dan titik penanda, dan letakkan grafik di atas kartu putih.

| Bagian | Rancangan |
|---|---|
| Header | Tile ikon, judul **Tren omzet**, dan konteks periode tujuh hari. Tidak ada kotak bacaan tambahan maupun pemilih periode di kartu grafik; periode lain memakai halaman Laporan Penjualan. |
| Garis | Satu seri omzet dengan garis biru sekitar 2,5 px, sudut halus, dan data tetap tepat pada titik tanggal. Gunakan kurva yang tidak membuat lonjakan palsu atau nilai negatif di antara titik. |
| Area | Gradien dari biru aksen paling terlihat dekat garis (sekitar 28%) dan memudar menuju baseline. |
| Sumbu | Tanggal lokal toko di sumbu X dan nominal rupiah di sumbu Y, mulai dari nol. Kurangi jumlah label tanggal di layar sempit. |
| Interaksi | Titik penanda mengikuti tanggal yang dipilih saat area disentuh atau diarahkan pointer. Area grafik dapat difokuskan dan dinavigasi dengan tombol panah, Home, dan End; nilai tanggal dan omzet dibacakan lewat `aria-valuetext`. Sediakan daftar nilai yang dapat diakses tanpa mengandalkan visual grafik. |
| Data | Gunakan `trend[].date` dan `trend[].revenue_idr` dari API Beranda. Tren Pengelola selalu menampilkan tujuh hari termasuk hari ini sesuai kontrak API Beranda. |
| Keadaan kosong | Jika API mengirim hari bernilai nol, gambarkan garis datar di nol. Jika tidak ada seri, tampilkan keterangan kosong. Saat gagal, tampilkan pesan dan aksi coba lagi. |

Referensi memiliki dua seri. Beranda POS saat ini menyediakan **satu seri omzet harian**, jadi bentuk grafiknya dipertahankan dengan satu kurva. Seri Tunai dan Transfer per tanggal hanya dapat ditambahkan setelah datanya tersedia melalui kontrak API yang disetujui. Nilai ringkasan Tunai dan Transfer tetap tampil pada kartu KPI.

## 6. Penerapan pada layar lain

| Layar | Arahan desain |
|---|---|
| Login | Panel biru aksen melengkung berisi ilustrasi kasir statis berdampingan dengan formulir di permukaan putih. Field nama pengguna dan kata sandi memakai ikon Lucide, placeholder **Masukan nama** dan **Masukan password**, serta tombol **Masuk** biru solid. Latar netral dan responsif dari 320 hingga 1280 px. |
| Produk, stok, dan akun | Gunakan pola judul, deskripsi singkat, aksi utama di kanan, pencarian/filter di kartu, dan tabel yang konsisten. Status selalu tertulis memakai chip seragam. Aksi baris berupa tombol ikon Edit dan Hapus. Dialog penonaktifan atau perubahan stok menjelaskan akibat tindakan. Keberhasilan tambah, simpan, arsip/hapus produk, dan perubahan stok diumumkan lewat toast singkat di tengah atas, bukan banner di atas halaman maupun layar hasil di dialog; dialog tambah/edit produk langsung ditutup setelah disimpan, dan kegagalan konfigurasi setelah produk terbuat dilaporkan lewat toast merah. Toast berbentuk kartu putih beradius 14 px dengan hairline netral, shadow lembut, lebar mengikuti isi hingga 24 rem, tile ikon 32 px bernuansa lemah (hijau untuk sukses, merah untuk error, biru untuk info), pesan 14 px weight 400 dengan line-height 20 px dan baris detail opsional 13 px weight 400 berwarna muted dengan line-height 20 px, serta tombol tutup 32 px; muncul dengan fade + geser 8 px, jeda selama kursor atau fokus ada di atasnya, dan hilang otomatis ±3,5 detik. |
| Detail stok dan detail produk | Gunakan tautan kembali dengan ikon panah, judul, baris status berisi chip dan keterangan, kartu ringkasan dengan angka tabular, serta tabel riwayat. Produk arsip memakai chip netral **Diarsipkan** dan pemberitahuan mode baca. |
| Riwayat dan Cek Transfer | Gunakan judul dan deskripsi, kartu filter, ringkasan filter aktif, tabel dengan nominal rata kanan, chip status seragam, dan daftar kartu ringkas pada layar sempit. Keduanya menampilkan nama produk secara langsung; antrean Transfer juga menampilkan nama pengirim. **Cek Transfer** hanya memuat aksi Transfer: Kasir dan Pengelola melihat kolom **Status** dan kolom **Aksi** berisi tombol ikon tanpa latar 40×40 px seperti aksi baris **Edit**/**Hapus** (ikon centang biru untuk **Konfirmasi Transfer** dan X merah untuk **Batalkan Transfer**) yang membuka dialog tindakan tanpa membuka detail. **Koreksi Pesanan** pada pop-up struk tetap hanya tersedia untuk Kasir. **Riwayat Transaksi** memiliki kolom **Produk** dan kolom **Aksi** untuk Kasir maupun Pengelola berisi tombol ikon mata biru 40×40 px tanpa latar yang membuka pop-up struk tanpa berpindah halaman; kartu ponsel Riwayat juga menampilkan **Produk** dan ikon mata. Nomor transaksi pada antrean, Riwayat, Beranda, dan Laporan juga membuka pop-up struk yang sama. |
| Detail transaksi | Tampilkan sebagai pop-up dialog modal di atas halaman asal, bukan halaman penuh. Kepala pop-up berisi judul **Struk pembelian** dan tombol tutup X 40×40 px; pop-up dapat ditutup dengan tombol tutup, Escape, atau klik latar belakang selama tidak sedang menyimpan, lalu fokus kembali ke pemicu. Rute `/transaksi/:id` tetap tersedia untuk akses langsung dan merender pop-up yang sama. Di dalam pop-up, tampilkan satu lembar struk pembelian vertikal (lebar maksimal 30rem) di tengah kanvas bergulir, bukan kartu ringkasan terpisah. Struk memuat identitas Toko Berkah POS, nomor transaksi sebagai judul, chip status dan metode, baris **Dibuat** dan **Kasir** dengan nilai rata kanan, **Rincian pembelian** dengan nama produk, kuantitas × harga satuan, catatan stok, dan subtotal rata kanan, lalu **Total** besar dengan angka tabular. Garis pemisah putus-putus dan perforasi titik halus di tepi atas/bawah membingkai kertas putih berbayang lembut. Transfer menunggu menampilkan blok amber **Menunggu konfirmasi dana masuk**; Transfer terkonfirmasi menampilkan blok biru lembut **Dana diterima** berisi nama pengirim, nomor referensi, dan waktu konfirmasi; transaksi dibatalkan menampilkan blok merah lembut **Pembatalan** berisi waktu, pelaku, alasan, barang yang kembali, dan catatan pengembalian dana manual. Tombol aksi (**Batalkan Transaksi**, **Koreksi Pesanan**) diletakkan di luar kertas struk, dapat dibungkus ke satu kolom di layar sempit, dan memakai token tombol yang sama. Pop-up Transfer Menunggu Konfirmasi tidak menampilkan **Konfirmasi Transfer** maupun **Batalkan Transfer**; kedua aksi dilakukan dari kolom **Aksi** di Cek Transfer. **Koreksi Pesanan** hanya untuk Kasir. Untuk transaksi Tunai yang sudah Berhasil, tombol **Batalkan Transaksi** tidak ditampilkan karena transaksi tersebut tidak dapat dibatalkan. |
| Laporan | Gunakan kartu filter periode dan metode, kartu ringkasan KPI dengan tile ikon yang seragam dengan Beranda, tab rincian, tabel, serta tombol Unduh Excel dengan ikon Lucide. Peringatan filter belum diterapkan memakai token amber. |
| Status aktif dan nonaktif | Keterangan **Aktif** memakai hijau `#15803D` dengan titik `#22C55E` dan latar `#ECFDF3`. Keterangan **Nonaktif** memakai merah `#D71920` dengan latar merah lembut dari token yang sama. Status netral seperti Diarsipkan tetap abu-abu. Teks status selalu tertulis. |
| Transaksi baru | Di desktop, taruh katalog di kiri serta keranjang dan pembayaran di kanan dalam satu panel struk. Katalog memakai pencarian berlabel dengan ikon di atas grid kartu; kartu memuat foto, nama, harga tanpa label satuan, dan stok, dan seluruh kartu dapat diketuk untuk membuka formulir item. Tanpa filter jenis produk dan tanpa aksi **+ Tambah**; produk habis berlabel **Stok habis** dan nonaktif. Aksi **Ubah** dan **Hapus** pada keranjang berupa ikon tanpa bingkai atau latar tombol di bawah harga, rata kanan. Di bawah total tampil satu tombol akhir **Konfirmasi Tunai** atau **Simpan Transfer** yang selalu terlihat dan biru solid dengan teks putih (termasuk saat nonaktif) dan baru dapat ditekan setelah keranjang siap serta metode dipilih; dropdown **Metode pembayaran** (opsi **Tunai**/**Transfer**, placeholder **Pilih metode pembayaran**) baru ditampilkan setelah ada produk di keranjang dan disembunyikan saat keranjang kosong; tidak ada panel pembayaran kedua. Setelah simpan berhasil, jangan buka struk: kosongkan keranjang, tetap di halaman Kasir, dan tampilkan toast singkat yang hilang otomatis ±3,5 detik (hijau untuk Tunai berhasil, biru untuk Transfer menunggu konfirmasi). Di layar sempit, gunakan alur satu kolom dua kartu katalog, bilah bawah berisi total dan **Lihat keranjang** yang disembunyikan saat panel keranjang terlihat. |
| Transfer dan pembatalan | Tampilkan status, waktu, dan informasi tindakan secara berurutan. Pakai ikon dan teks untuk membedakan status. Dialog memakai judul tindakan yang spesifik. Tombol konfirmasi pembatalan mengikuti varian merah solid `#D71920`. |
| Laporan dan ekspor | Aksi Unduh Excel mengikuti filter aktif dan memakai ikon Lucide. |

## 7. Batas perubahan dan penerimaan

- Terapkan token warna sebagai sumber tunggal pada frontend. Semua layar Pengelola berbagi satu shell dan tema; jangan menimpa font, kanvas, border, atau palet per halaman. Pertahankan Vue, route, role guard, klien API, dan perhitungan yang sudah ada.
- Perubahan visual tidak mengubah hak akses, perhitungan omzet, status transaksi, atau cara stok bergerak. Fitur yang belum tersedia tetap mengikuti tahap implementasinya.
- Semua layar tampil terang, termasuk ketika perangkat menggunakan pengaturan gelap.
- Tombol ikon hapus filter, **Batal**, aksi hapus baris/tombol teks, dan **Batalkan Transaksi/Transfer** memakai merah `#D71920` yang sama di desktop dan seluler, termasuk pada navigasi Pengelola. Teks dan ikon **Keluar** di dalam menu akun memakai merah `#D71920` tanpa latar solid. Pengecualian: tombol aksi utama di dialog konfirmasi hapus produk memakai biru aksen primer, dengan Batal merah dan kartu putih penuh tanpa strip peringatan.
- Keterangan **Aktif** memakai hijau `#15803D` dengan titik indikator `#22C55E` dan latar `#ECFDF3`; keterangan **Nonaktif** memakai merah `#D71920` dengan latar merah lembut. Status selalu disertai teks.
- Menu akun di sidebar Pengelola dan bagian bawah drawer ponsel untuk kedua peran memakai tombol profil ringkas (avatar inisial, nama, chevron di desktop; avatar saja di ponsel) dan panel identitas yang selalu terbuka ke atas dengan aksi **Keluar** merah; tombol profil tidak memakai kursor tangan. Menu aktif selalu ditandai biru dengan teks putih untuk rute yang sedang dibuka.
- Beranda Pengelola menampilkan grafik area berbasis data API. Beranda Kasir menampilkan informasi sesuai perannya.
- Pada desktop dan layar sempit, judul, filter, tombol, dan label grafik tetap terbaca. Uji navigasi keyboard, fokus, dan keadaan data kosong.
- Gunakan konten, ikon, dan identitas Toko Berkah POS. Arsip referensi menyediakan arah visual untuk struktur dan grafik.
