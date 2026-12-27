# ADR-008 - Undangan akun pasien lintas akun

Status: diterima (rancangan) · Tanggal: 2026-12-27

## Konteks

MedHabit sudah punya `care_links` dan endpoint caregiver. Undangan lama memakai kode 8 karakter
yang berlaku sampai diterima, opsional email, dan belum punya QR. Pengguna meminta undangan
lintas akun yang nyaman: pemilik profil mengundang akun MedHabit lain, penerima tetap memakai
akunnya sendiri, dan koneksi bisa memakai scan QR atau 6 kode seperti login perangkat GitHub.

Pengguna juga menetapkan tiga batas produk. Undangan hanya untuk akun yang tersinkron ke server.
Mode lokal tidak bisa memakai undangan. Tambah profil pasien tanpa akun tetap ada, tetapi menjadi
opsi sekunder karena aksi utama di UI adalah mengundang akun.

## Keputusan

- Undangan tetap memakai baris `care_links` berstatus `pending`. Tidak ada tabel undangan baru.
- Setiap undangan membawa dua kredensial sekali pakai: kode 6 karakter dan token QR 32 byte.
  Keduanya menuju baris `care_links` yang sama.
- Kode memakai alfabet 32 karakter tanpa huruf atau angka yang mirip. Format tampilan `XXX-XXX`.
- Masa berlaku 15 menit, dihitung server. Setelah diterima, ditolak, dibatalkan, atau
  kedaluwarsa, kode dan token tidak bisa dipakai lagi.
- Email tidak wajib. Penerima tidak diketahui sampai kode atau QR dipakai. Kolom `invite_email`
  tetap ada dan boleh NULL.
- Hanya akun yang tersinkron ke server yang boleh membuat atau menerima undangan. Mode lokal
  menampilkan gerbang akun, bukan menyembunyikan tombol.
- Tambah profil tanpa akun tetap dipertahankan sebagai aksi sekunder di halaman Profil pasien.
- Data pasien remote tidak dicampur ke SQLite pasien sendiri. UI remote memakai halaman Pendamping
  dan endpoint `care` yang sudah ada.
- Hash kode dan token memakai HMAC-SHA256 dengan secret server. Hash polos SHA-256 ditolak karena
  kode 6 karakter terlalu mudah di-brute force saat database bocor.
- QR scanner memakai WebView `getUserMedia` dan `jsQR`, dengan cadangan input file dan input kode.
  Plugin kamera native tidak dipakai di MVP.

## Alternatif yang ditolak

- **Undangan lewat email saja.** Menambah friksi dan tidak sesuai kebiasaan berbagi kode lewat
  WhatsApp. Email tetap bisa ditambahkan nanti.
- **Kode 8 karakter tanpa masa berlaku.** Terlalu lama hidup dan sulit dibatalkan. Kode 6 karakter
  lebih nyaman diketik, dan masa berlaku 15 menit menutup risiko entropi yang lebih rendah.
- **Tabel undangan terpisah.** `care_links` sudah menjadi sumber kebenaran untuk peran, status,
  dan fanout. Tabel baru menambah duplikasi dan risiko divergensi.
- **Undangan di mode lokal.** Tidak ada server yang bisa memverifikasi akun, peran, atau
  penerimaan. Fitur akan menyesatkan.
- **Menggabungkan pasien remote ke SQLite lokal.** Menambah konflik sync, risiko data salah
  pemilik, dan memperbesar lingkup. Halaman Pendamping sudah cukup untuk v1.
- **Plugin kamera native.** Menambah ketergantungan Android dan memperlambat MVP. WebView dan
  cadangan galeri cukup untuk dipakai lebih dulu.

## Konsekuensi

- Migrasi `00012_care_invite_codes.sql` menambah `invite_code_hash` dan menutup undangan pending
  dari alur lama. Pengguna perlu membuat undangan baru.
- Endpoint `POST /care/invites` berubah bentuk respons. Endpoint `resolve`, `accept`, dan
  `reject` menerima kode atau token.
- Perlu env server `MEDHABIT_INVITE_PEPPER`. Nilai tidak boleh dicetak ke log.
- Perlu rate limit dan audit untuk pembuatan, penerimaan, penolakan, pencabutan, dan perubahan
  peran.
- Perlu halaman mobile baru: Undang akun, Terima undangan, dan Saya mendampingi.
- Perlu spike QR scanner di Wails Android sebelum UI penerima dikunci.
- Dokumen `docs/design/undangan-akun.md`, `docs/plan/07-undangan-akun.md`, dan
  `docs/TODO-undangan-akun.md` menjadi acuan implementasi.
