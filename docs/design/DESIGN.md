# DESIGN.md: MedHabit

Arah visual resmi untuk wireframe dan implementasi MedHabit.

Design Read: aplikasi pendamping obat untuk keluarga Indonesia (lansia, anak, pendamping), dengan bahasa visual tenang dan kontras tinggi, dial ENERGY 1 / RHYTHM 1 / MOTION 1.

## Identitas

- Nama: MedHabit.
- Audiens: pasien lanjut usia, anak, dan pendamping keluarga di Indonesia. Banyak yang membuka aplikasi sambil memegang obat atau di ruang tunggu.
- Suasana: tenang, jelas, terpercaya, tidak dingin. Bahasa Indonesia untuk semua copy, termasuk status database yang diterjemahkan di layar.
- Prinsip: satu layar satu fokus. Dosis berikutnya atau ringkasan hari ini harus menjadi elemen paling menonjol, sisanya mendukung.

## Logo

- Ditetapkan pemilik produk pada 2026-12-26: delapan kelopak kuning keemasan dengan kapsul hijau tua berisi hijau sage dan krem di tengah.
- File: `docs/design/wireframes/assets/logo.svg`.
- Mark dipakai di sapaan, appbar, dan hub. Nama produk tetap ditulis sebagai teks di sebelah mark.
- Hijau dan kuning pada logo adalah identitas merek, bukan status berhasil. Warna status UI tetap khusus untuk status dosis.

## Warna

- Netral: kertas hangat `--background`, kartu `--card`, tinta `--foreground`. Alasan: latar hangat mengurangi silau di layar ponsel dan mudah dibaca lansia.
- Aksen utama: teal `--primary` untuk tombol utama, tautan, dan fokus. Alasan: tenang, masih kuat di kontras, tidak memakai biru generik.
- Status semantik: `--ok`, `--warn`, `--err`, `--info`, `--na`, `--private` hanya untuk menandai keadaan, bukan dekorasi. Alasan: keselamatan obat butuh pembedaan status yang konsisten.
- Dot obat memakai satu warna `--primary`. Warna dot tidak mengodekan jenis obat.
- Grafik memakai `--chart-1`, `--warn`, dan `--err` untuk batang yang baik, sedang, dan buruk. Tidak ada palet grafik tambahan.

## Tipografi

- Sans: Inter. Alasan: x-height tinggi dan bentuk angka jelas untuk mata 45 tahun ke atas; satu keluarga font untuk semua copy.
- Mono: JetBrains Mono hanya untuk jam, tanggal pendek, dan kode undangan. Alasan: digit tabular mencegah jam bergeser dan kode 8 karakter mudah dibaca satu per satu. Bukan untuk judul besar atau hiasan terminal.
- Skala: body 1rem, judul halaman 1.5rem, label 0.93rem, bantuan 0.83rem. `--ui-scale` mengikuti saklar Teks besar.
- Tidak ada huruf kapital dengan letter-spacing lebar untuk label dekoratif.

## Ikon

- Lucide dipakai konsisten karena stroke seragam dan bentuknya umum dikenal.
- Setiap ikon aksi penting punya teks atau `aria-label`. Ikon dekoratif `aria-hidden`.
- Ikon relevan dengan isi: pil untuk obat, kalender untuk jadwal, jam untuk dosis, pengguna untuk pendamping. Tidak ada sparkle, star, magic, robot, atau orb.

## Dials dan lever

- ENERGY 1: permukaan tenang, satu aksen teal, tanpa gerbang visual yang berisik.
- RHYTHM 1: susunan konsisten dan prediktif; semua layar memakai appbar, konten, dan navigasi bawah yang sama.
- MOTION 1: gerak hanya untuk umpan balik singkat (tekan, buka sheet, toast); `prefers-reduced-motion` mematikan gerak.
- Focal point: setiap layar punya satu fokus. Sapaan: kartu dosis contoh. Hari ini: dosis berikutnya. Laporan: ringkasan kepatuhan. Obat: daftar obat dan stok menipis.
- Whitespace: jarak dipakai untuk memisahkan kelompok tugas, bukan sisa tata letak.
- Identity motif: bunga delapan kelopak dengan kapsul sage-krem, diulang hanya pada mark merek.
- Elevated layers: hanya sheet, kertas laporan A4, toast, dan bingkai perangkat wireframe yang memakai bayangan. Tombol, kartu, baris, dan input datar.
- Glassmorphism: tidak dipakai. Permukaan solid lebih terbaca di bawah sinar matahari.
- Latar dekoratif: tidak ada grid atau glow. Latar bersih dengan kontras yang diukur.

## Bentuk, bayangan, dan gerak

- Radius memiliki hierarki: kontrol `--radius-md`, kartu `--radius-xl`, sheet atas `1.65rem`, chip kecil. Tidak semua elemen pill.
- Bayangan menandai lapisan yang benar-benar mengambang; daftar kartu tidak memakai bayangan default.
- Tidak ada gradien dekoratif. Gradien hanya pada `<select>` untuk indikator panah fungsional.
- Animasi hanya 150-240ms untuk buka/tutup dan status; tidak ada parallax atau animasi loop.

## Copy dan penempatan teks

- Satu layar cukup satu tombol info (`info-btn`) untuk penjelasan yang jarang dibaca. Jangan menumpuk ikon info di setiap field atau label.
- Aturan yang sering dipakai tetap tampil inline dalam satu baris, bukan disembunyikan di lembar penjelasan: status, ambang stok, akibat tindakan.
- Pindahkan ke lembar penjelasan hanya definisi hitungan, aturan sinkronisasi, atau kebijakan privasi yang panjang. Jangan mengulang pernyataan privasi yang sama di banyak tempat pada satu layar.
- Placeholder memberi contoh singkat; `help` di bawah field hanya untuk instruksi yang mengubah cara mengisi. Nama pasien tidak diulang di header halaman bila sudah ada di appbar.

## Data, state, dan verifikasi

- Semua angka dan nama di wireframe adalah data contoh. Footer setiap layar menyebut "Data contoh untuk wireframe". Di produk nyata angka diganti data pasien.
- Setiap layar data wajib punya state kosong, memuat, dan gagal. Wireframe menyediakan pratinjau state lewat `?state=loading` dan `?state=error`, serta tombol state di review dock.
- Kontras teks diukur dengan rumus WCAG di kedua tema. Target WCAG 1.4.11 untuk batas kontrol dan fokus minimal 3:1.
- Target sentuh minimal 44px, default 48px.
- Verifikasi dilakukan di 360px dan 320px, tema terang dan gelap, teks 200%, dan keyboard. Bukti klik dicatat di laporan audit.
