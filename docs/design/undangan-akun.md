# Undangan akun pendamping

Status: rancangan · Tanggal: 2026-12-27 · Terkait: `docs/plan/07-undangan-akun.md`, `docs/adr/ADR-008-undangan-akun.md`

Dokumen ini mengikat wireframe dan implementasi UI undangan lintas akun MedHabit.
Tujuannya: pemilik profil mengundang akun MedHabit lain untuk membantu mencatat dan
mengecek obat. Akun penerima tetap memakai akunnya sendiri.

## 1. Istilah

- **Profil lokal**: profil pasien yang hanya ada di perangkat, tanpa akun dan tanpa sinkron.
- **Profil tersinkron**: profil pasien yang tersimpan di akun MedHabit dan server.
- **Akun pendamping**: akun MedHabit lain yang menerima undangan untuk satu profil pasien.
- **Undangan akun**: tautan `care_links` berstatus `pending` yang dibuat pemilik profil.
- **Kode undangan**: 6 karakter huruf dan angka, ditampilkan sebagai `XXX-XXX`.
- **Token QR**: token acak sekali pakai yang dibawa QR. Kode dan token menuju undangan yang sama.

## 2. Prinsip

1. **Akun dulu untuk berbagi.** Undangan akun adalah aksi utama di halaman Profil pasien.
   Tambah profil tanpa akun tetap ada sebagai opsi sekunder.
2. **Tanpa akun tersinkron, undangan tidak aktif.** Tombol tetap terlihat, tetapi membuka
   penjelasan dan ajakan masuk. Jangan sembunyikan fitur tanpa alasan.
3. **Dua cara, satu undangan.** QR dan 6 kode menuju undangan yang sama. Penerima bisa memilih
   cara yang paling nyaman.
4. **Sekali pakai dan singkat.** Kode dan QR berlaku 15 menit. Setelah diterima, ditolak, atau
   dibatalkan, kode tidak bisa dipakai lagi.
5. **Jelas sebelum menerima.** Penerima melihat nama pasien, nama pengundang, hubungan, peran,
   dan izin sebelum menekan Terima undangan.
6. **Peran dibaca manusia.** `viewer` menjadi Hanya melihat, `helper` menjadi Bantu catat minum,
   `manager` menjadi Kelola jadwal obat. Setiap pilihan punya satu kalimat penjelasan.
7. **Data remote tidak dicampur.** Pasien yang didampingi tampil di halaman Pendamping, bukan
   dicampur ke profil lokal atau SQLite pasien sendiri. Data remote butuh internet.

## 3. Alur pemilik profil

### 3.1 Masuk dari Profil pasien

1. Pemilik membuka **Profil pasien**.
2. Di bawah daftar profil ada dua aksi:
   - **Undang akun pendamping** (primer, lebar penuh).
   - **Tambah profil tanpa akun** (sekunder, garis).
3. Jika akun belum tersinkron, tombol primer membuka lembar **Undangan butuh akun**.
   Lembar menjelaskan: "Undangan akun memerlukan sinkronisasi. Masuk ke akun agar profil
   bisa diundang. Tanpa akun, kamu tetap bisa menambah profil lokal."
4. Jika akun sudah tersinkron, tombol primer membuka halaman **Undang akun**.

### 3.2 Pilih izin

Halaman **Undang akun** menampilkan profil yang akan diundang, lalu tiga pilihan peran.
Default: **Bantu catat minum**. Pilihan disimpan di undangan, bukan di profil.
Setiap kartu peran menampilkan ikon, judul satu baris, dan subjudul satu baris. Chip
**Dipilih** berada di kanan atas kartu yang aktif.

- **Hanya melihat**: boleh melihat jadwal, riwayat, catatan, dan sisa stok. Tidak bisa mencatat.
- **Bantu catat minum**: boleh mencatat dosis dan menambah catatan. Tidak bisa mengubah obat,
  jadwal, atau stok.
- **Kelola jadwal obat**: boleh mengubah obat, jadwal, dan stok. Tetap tidak bisa melihat
  catatan pribadi obat.

Tombol utama: **Buat undangan**.

### 3.3 Undangan siap

Halaman **Undang akun pendamping** dibuat compact supaya seluruh isi muat tanpa scroll:

- Judul: "Undang akun pendamping".
- Sub: "Bagikan kode atau QR. Berlaku 15 menit."
- Satu kartu berisi QR 172 px, kode 6 karakter, hint "Pindai QR atau masukkan kode.",
  dan chip masa berlaku "Kedaluwarsa".
- Kode ditampilkan dengan huruf besar dan tanda hubung, misalnya `K7M-2QX`.
- Tombol utama: **Bagikan**, **Salin**, **Batalkan**, dan **Selesai**.
- **Bagikan** membuka lembar bagikan sistem dan membawa gambar QR, teks, serta URL undangan.
  Di Android, gambar QR dikirim lewat `Intent.ACTION_SEND` dan `FileProvider`.
- **Batalkan** memakai gaya danger dengan outline dan latar merah muda supaya tetap
  terbaca dan tidak menyatu dengan latar halaman. Tombol ini meminta konfirmasi sebelum
  mencabut undangan.

Pesan yang dibagikan:

> Halo, saya mengundang Anda menjadi pendamping Ibu Sumarni di MedHabit.
>
> Pindai QR di gambar atau masukkan kode K7M-2QX.
> Buka MedHabit, pilih Pendamping lalu Terima undangan.
> Berlaku sampai 14:30.

URL undangan ikut dikirim sebagai `medhabit://invite?token=...`.

Jangan menaruh kode di grup umum. Jika salah orang, batalkan lalu buat undangan baru.

### 3.4 Mengelola undangan

Halaman **Pendamping** menampilkan:

- Undangan keluar yang belum diterima, dengan kode, sisa waktu, tombol bagikan, salin, batalkan, dan selesai.
- Pendamping yang sudah terhubung, dengan peran, tombol ubah izin, dan cabut akses.
- Daftar pasien yang didampingi oleh akun ini.

## 4. Alur penerima undangan

### 4.1 Masuk dari halaman Pendamping

Penerima membuka **Pendamping**, lalu memilih **Terima undangan**. Halaman **Terima undangan**
menawarkan dua cara:

- **Scan QR** (kamera).
- **Masukkan kode** (6 karakter).

Jika akun belum tersinkron, tampilkan lembar **Undangan butuh akun** yang sama.

### 4.2 Scan QR

Layar kamera menampilkan bingkai panduan dan teks "Arahkan kamera ke QR undangan".
Ada tombol **Pilih dari galeri** sebagai cadangan dan tombol **Tutup**. Jika izin kamera
ditolak, tampilkan penjelasan singkat dan arahkan ke **Masukkan kode**.

### 4.3 Masukkan kode

- Satu kolom besar, huruf besar, font monospace.
- Tanda hubung boleh diketik atau dilewati.
- Spasi dan huruf kecil dirapikan otomatis.
- Tombol **Lanjut** aktif setelah 6 karakter.
- Contoh bantuan: "Contoh: K7M-2QX".

Galat:

- Kode tidak ditemukan: "Kode tidak ditemukan. Periksa lagi atau minta kode baru."
- Kode kedaluwarsa: "Kode sudah kedaluwarsa. Minta kode baru ke pemilik profil."
- Sudah terhubung: "Akun ini sudah terhubung dengan pasien tersebut."

### 4.4 Pratinjau undangan

Sebelum menerima, tampilkan kartu:

- "Anda diundang untuk membantu"
- Nama pasien, misalnya **Ibu Sumarni**.
- "Diundang oleh Sari Wulandari (Anak)".
- Peran dan satu kalimat izin.
- Ringkasan izin: melihat jadwal, mencatat minum, melihat sisa stok, menambah catatan.
- Kalimat: "Anda tidak bisa mengubah obat atau mengundang orang lain."
- Tombol **Terima undangan** (primer) dan **Tolak** (sekunder).

Setelah diterima:

- Judul: "Terhubung".
- Pesan: "Ibu Sumarni sekarang ada di daftar Saya mendampingi."
- Tombol **Buka ringkasan** dan **Selesai**.

Setelah ditolak:

- Judul: "Undangan ditolak".
- Pesan: "Ibu Sumarni tidak ditambahkan. Pemilik profil bisa mengirim undangan baru."

## 5. Halaman Saya mendampingi

Halaman **Pendamping** memiliki bagian **Saya mendampingi**. Setiap pasien menjadi kartu:

- Nama pasien dan hubungan.
- Nama pengundang dan hubungannya.
- Peran dengan ikon dan teks.
- Progres hari ini, misalnya "1 dari 3 diminum".
- Jumlah terlewat 7 hari.
- Daftar obat yang terlihat.
- Ringkasan stok, misalnya "2 obat perlu isi ulang".
- Tombol **Catat minum** untuk helper dan manager.
- Tombol **Lihat ringkasan** untuk semua peran.

Kartu viewer tidak menampilkan tombol Catat minum. Kartu manager membuka halaman
ringkasan yang menampilkan tombol **Ubah** per obat dan **Stok** untuk menambah stok.

Ringkasan pasien berisi:

- Dosis hari ini dan statusnya.
- Sisa stok per obat, dengan penanda "perlu isi ulang" bila menipis.
- Catatan pasien yang dibagikan.
- Riwayat terlewat.
- Tombol aksi sesuai peran.

Data remote diambil dari server. Saat offline, tampilkan:

> Data pasien yang didampingi membutuhkan internet. Perubahan yang belum terkirim akan
> dicoba lagi setelah tersambung.

## 6. Mode lokal

Mode lokal tetap bisa mencatat obat, menambah profil, dan memakai pengingat. Undangan akun
tidak aktif. UI wajib:

- Menampilkan lencana **Mode lokal** di halaman Profil pasien dan Pendamping.
- Menampilkan tombol **Undang akun pendamping** sebagai aksi primer.
- Membuka lembar **Undangan butuh akun** saat tombol ditekan.
- Menyediakan tombol **Masuk ke akun** dan **Tambah profil tanpa akun** di lembar tersebut.

Lembar **Undangan butuh akun**:

- Judul: "Undangan butuh akun".
- Isi: "Undangan akun memerlukan sinkronisasi. Masuk ke akun agar profil bisa diundang.
  Tanpa akun, kamu tetap bisa menambah profil lokal."
- Tombol primer: **Masuk ke akun**.
- Tombol sekunder: **Tambah profil tanpa akun**.
- Tombol tutup.

## 7. Aksesibilitas

- Target sentuh minimal 48 dp.
- Kode undangan memakai font monospace minimal 24 px, jarak huruf lebar.
- QR tampil 172 px di layar undangan siap. Gambar QR yang dibagikan memakai ukuran asli dan selalu punya latar putih.
- Jangan hanya mengandalkan warna untuk status terhubung atau menunggu.
- Layar kamera punya teks alternatif dan tombol tutup yang jelas.
- Semua tombol penting punya label teks, bukan ikon saja.
- Teks besar 200% tidak boleh membuat tombol terpotong atau scroll horizontal.

## 8. Batas dan penolakan

- Tidak ada undangan lewat email di v1. Email boleh ditambahkan nanti tanpa mengubah kode.
- Tidak ada tautan publik permanen. Kode dan QR selalu singkat dan sekali pakai.
- Tidak ada akses tanpa penerimaan. Selama `pending`, penerima belum bisa membaca data pasien.
- Tidak ada catatan pribadi obat di data pendamping, termasuk manager.
- Tidak ada undangan untuk akun sendiri.
- Tidak ada penerimaan ganda untuk pasangan pasien dan akun yang sama.
- Tidak ada penggabungan data remote ke SQLite pasien sendiri di v1.

## 9. Peta wireframe

- `09-pasien.html`: aksi utama undang akun, aksi sekunder tambah profil tanpa akun, lencana mode.
- `11-undangan-buat.html`: pilih peran, undangan siap, QR, kode, bagikan, batalkan.
- `12-undangan-terima.html`: scan QR, masukkan kode, pratinjau, terima, tolak, sukses.
- `13-pendamping.html`: daftar Saya mendampingi, progres, stok, catat minum, ringkasan.
- `08-pendamping.html`: halaman lama untuk daftar pendamping. Alur undangan baru di 11 dan 12.
