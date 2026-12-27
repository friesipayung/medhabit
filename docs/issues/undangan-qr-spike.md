# Spike QR undangan di Android

Status: sebagian terverifikasi di host, belum di perangkat nyata · Tanggal: 2026-12-27

## Yang sudah dikerjakan

- Pemindai QR memakai `jsqr` di WebView. Kamera diakses lewat `getUserMedia`.
- `MainActivity` meneruskan izin kamera WebView lewat `onPermissionRequest` dan
  `WEBVIEW_PERMISSION_REQUEST = 7011`.
- Cadangan galeri memakai `<input type="file" accept="image/*">` lalu decode gambar
  ke canvas dan `jsQR` dengan `inversionAttempts: 'attemptBoth'`.
- Deep link `medhabit://invite?token=...` ditangani lewat event Wails
  `app:deeplink`. `AndroidManifest.xml` sudah punya intent filter scheme `medhabit`.
- Frontend mendengarkan `app:deeplink` di `+layout.svelte` lalu membuka
  `/care/accept?token=...`.
- Layar sukses dan layar ditolak sudah tersedia di halaman terima undangan.

## Yang sudah diuji

- `npm run check` dan `npm run build` sukses.
- `go test ./...` mobile sukses.
- E2E API membuktikan kode undangan bisa dibuat, di-resolve, diterima, ditolak,
  dan dipakai ulang menghasilkan `INVITE_USED`.
- Rate limit resolve terbukti: 8 permintaan salah mendapat 404 lalu 429.
- Tautan pending ganda terbukti ditolak 409.
- Preservasi catatan pribadi obat oleh manager terbukti di PostgreSQL.

## Belum terverifikasi

- `getUserMedia` dan `jsQR` di WebView Wails v3 Android nyata.
- Izin kamera Android dan dialog `onPermissionRequest` di perangkat nyata.
- Deep link `medhabit://invite` dari aplikasi kamera atau browser luar.
- Pemindaian QR dari gambar galeri di perangkat nyata.

## Cara uji di perangkat

1. Build APK dari branch kerja.
2. Pasang di HP Android dengan kamera.
3. Buat undangan dari akun pemilik, tampilkan QR.
4. Di akun penerima buka Terima undangan lalu pindai QR.
5. Ulangi dengan memilih QR dari gambar galeri.
6. Buka `medhabit://invite?token=...` dari aplikasi luar dan pastikan halaman
   terima undangan terbuka dengan pratinjau yang benar.
7. Catat hasil dan versi Android di dokumen ini.
