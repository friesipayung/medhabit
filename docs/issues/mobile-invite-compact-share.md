# Undangan compact, share native, dan pemilih waktu terpusat

Tanggal: 2026-12-27

## Perubahan

### Halaman undangan compact

- Kartu QR, kode, hint, dan masa berlaku digabung menjadi satu kartu.
- QR tampil 172 px dengan latar putih.
- Kode memakai format `XXX-XXX` dan huruf besar.
- Hint menjadi `Pindai QR atau masukkan kode.`
- Chip masa berlaku menjadi `Kedaluwarsa`.
- Tombol menjadi `Bagikan`, `Salin`, `Batalkan`, dan `Selesai` dalam grid 2x2.
- Tombol `Batalkan` memakai gaya danger dengan outline dan latar merah muda, bukan tombol
  transparan yang menyatu dengan latar halaman.

### Kartu peran satu baris

- Setiap kartu peran menampilkan ikon, judul satu baris, dan subjudul satu baris.
- Chip `Dipilih` berada di kanan atas kartu aktif.
- `careRoleDesc` dipendekkan agar tidak membungkus ke baris kedua.
- CSS memakai `white-space: nowrap` dan ellipsis sebagai jaring pengaman.

### Share native

- Tambah `ShareInvite(text, url, imageBase64)` di service mobile.
- Android memakai `Intent.ACTION_SEND` lewat `application.Android.Share`.
- Gambar QR dikirim sebagai PNG base64, ditulis ke cache, lalu dibagikan lewat
  `FileProvider`.
- Payload membawa teks, URL undangan, dan gambar QR.
- Fallback tetap memakai Web Share API dengan file QR, lalu salin pesan.

### Pemilih waktu terpusat

- `Time24Input` sekarang membuka dialog terpusat, bukan bottom sheet.
- Kolom jam dan menit scrollable dengan scroll snap.
- Pita pilihan tetap di tengah. Nilai terpilih dihitung dari posisi scroll.
- Fade di tepi atas dan bawah menandai batas daftar.
- Handle bottom sheet dihapus agar tampil sebagai dialog.
- Tombol back Android dan Escape menutup dialog.
- Scroll halaman di belakang dialog dikunci.

## Verifikasi

- `npm run check` di `apps/mobile/frontend`: 0 error, 72 warning.
- `go test ./apps/mobile/...`: 6 passed in 8 packages.
- `GOOS=android GOARCH=arm64 go test -c`: kompilasi lolos.
- Browser 360x800:
  - halaman undangan `scrollHeight 800`, tombol bawah berakhir di 574 px.
  - kartu peran setinggi 59 px, judul 21 px, subjudul 16 px, tanpa overflow.
  - dialog pemilih berada di tengah, pusat 408 px dari viewport 800 px.
  - pita pilihan tetap di 442 px saat daftar jam dan menit digulir.
  - pilihan berubah dari 08:00 menjadi 13:25 dan ringkasan ikut berubah.
  - daftar jam dan menit memakai `scroll-snap-type: y mandatory`.
- Payload share: gambar QR PNG 10.914 B, teks, dan URL undangan.

## Belum diverifikasi

- Lembar bagikan native Android di perangkat nyata.
- `FileProvider` dan pembacaan gambar oleh aplikasi tujuan di perangkat nyata.
- Tampilan pemilih waktu di perangkat Android nyata.
- Uji teks besar 200%.
