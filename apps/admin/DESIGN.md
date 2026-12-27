# MedHabit Admin: Design Read

Konsol operasional untuk pemilik layanan: melihat agregat, mengelola pengguna, katalog,
audit, dan job. Bukan landing page, bukan aplikasi pasien.

Dial: ENERGY 1, RHYTHM 1, MOTION 1.

## Alasan keputusan

- Palet: latar `#07080c` dan satu aksen teal `#2dd4bf`. Alasan: konsol dibaca lama di
  ruang redup, permukaan gelap menurunkan kelelahan mata dan teal menandai satu-satunya
  aksi utama.
- Tema gelap tetap, tanpa toggle. Alasan: ini alat ops yang dipakai di meja kerja, sama
  seperti terminal, dan tidak ada permintaan mode terang. Semua warna diuji pada latar
  gelap (rasio teks terendah 5.19).
- Tipografi: Inter untuk semua teks, JetBrains Mono hanya untuk angka, ID, dan waktu.
  Alasan: digit tabular mencegah kolom angka bergeser, tabel adalah isi utama konsol.
- Kerapatan: ukuran dasar 14px, baris tabel rapat. Alasan: satu layar harus memuat
  lusinan baris sebelum operator menggulir.
- Radius: kontrol 8px, kartu 12-16px, pill hanya untuk badge status dan segmented tab.
  Alasan: radius menandai jenis elemen, pill dipakai untuk penanda yang bukan tombol.
- Bayangan: hanya drawer, kartu login, dan lapisan yang benar-benar mengambang. Alasan:
  tabel dan kartu datar tidak perlu tampak terangkat.
- Glass: `backdrop-filter` hanya pada dua scrim (overlay drawer dan scrim sidebar), supaya
  latar di belakang panel yang terbuka tetap terbaca sebagai lapisan. Tidak dipakai di
  sidebar, topbar, atau kartu.
- Latar: tanpa gradient, tanpa glow. Alasan: satu-satunya gradien yang tersisa adalah
  shimmer kerangka muat (`.skeleton`), yang menandakan data sedang diambil.
- Ikon: Lucide, ukuran 16-18px, selalu `aria-hidden` kecuali ikon tombol yang diberi
  `aria-label`.
- State: setiap daftar punya kerangka muat, kotak galat dengan "Coba lagi", dan pesan
  kosong yang menyebut langkah berikutnya.
- Fokus: outline 2px `--color-accent` di `:focus-visible`; input menambah border aksen dan
  cincin lembut.

## Batas

- Konsol ini tidak menampilkan data obat individual pengguna. Ringkasan hanya agregat.
- Semua aksi mutasi wajib beralasan dan tercatat di audit log halaman Audit.
