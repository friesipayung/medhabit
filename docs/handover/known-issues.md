# Known Issues dan Langkah Berikutnya

Status per 2026-12-27.

## Sudah terverifikasi

- Produksi `https://medhabit.fhs.my.id` aktif.
- `GET /healthz` mengembalikan `{"data":{"status":"ok"}}`.
- `/admin` mengembalikan 200.
- `GET /api/v1/care/invites` tanpa sesi mengembalikan 401.
- Service `medhabit-api` aktif. Binary produksi sha256
  `5d613a1a3fb7ed060835ebbbf3544cd6138e19ad6ec6e6bd0d57f0910bd6a67e`.
- Migrasi goose terakhir di produksi adalah 12.
- APK release 1.0.15 terbit dari workflow `52136915701` (commit `9b13e40`).
- UI 360x800 halaman undangan:
  - halaman compact muat tanpa scroll.
  - kartu peran memakai judul dan subjudul dua baris.
  - chip `Dipilih` ada di kanan atas kartu aktif.
  - tombol `Batalkan` memakai gaya danger dengan outline dan latar merah muda.
- Pemilih waktu berupa dialog terpusat dengan daftar jam dan menit scrollable.
- Payload share native membawa QR PNG, teks, dan URL undangan.
- Test Go dan check frontend hijau pada putaran terakhir.

## Belum terverifikasi di perangkat Android nyata

- Lembar bagikan native `Intent.ACTION_SEND` dengan QR PNG lewat `FileProvider`.
- Pembacaan gambar QR oleh aplikasi tujuan.
- QR scanner memakai `getUserMedia` dan `jsQR`.
- Izin kamera dan `onPermissionRequest` di host Wails.
- Deep link `medhabit://invite`.
- Tampilan pemilih waktu di perangkat.
- Teks besar 200%.
- Perilaku keyboard saat dialog waktu terbuka.
- Update APK tanpa uninstall setelah signature sama.

## Belum dikerjakan atau belum terdokumentasi

- Layar laporan dokter dan ekspor PDF di aplikasi mobile belum ada. Server hanya punya
  `GET /api/v1/care/patients/{id}/report-data` untuk pendamping; spesifikasi rancangan ada
  di `docs/design/laporan-dokter.md`.
- Pengingat alarm lokal belum aktif.
- Skrip deploy dan rollback server belum ada di repo.
- Backup dan restore PostgreSQL produksi belum terdokumentasi.
- Topologi reverse proxy di host produksi belum terdokumentasi.
- Asset lama `medhabit-debug.apk` masih ada di release tag `build`.
- Workflow Android masih memicu peringatan Node 20 deprecated dari action lama.
- OIDC, verifikasi email, push/FCM, realtime sync, dan upload PDF belum ada.
- Satu perangkat masih menyimpan satu akun untuk v1.
- Sebagian checklist di `docs/TODO-integrasi-server.md` masih terbuka untuk test UI dan
  verifikasi Android.
- Verifikasi perangkat untuk laporan dokter dan share PDF belum tercatat di handover ini.
- Spec produk lama ada di `/home/friendly/Project/pantau-obat/docs/trd-v2/TRD-v2.md` dan
  belum disalin ke repo ini.

## Risiko yang perlu diperhatikan

- `JWT_SECRET` dan `MEDHABIT_INVITE_PEPPER` ada di `/etc/medhabit/api.env` di produksi.
  Jangan mencetak isi file atau menyalinnya ke repo.
- Signing key Android ada di GitHub Actions secrets. Tanpa secret, workflow sengaja gagal.
- Rotasi `MEDHABIT_INVITE_PEPPER` akan membuat kode undangan pending lama tidak bisa
  di-resolve. Lakukan hanya saat tidak ada undangan pending atau saat sedang cutover.
- Database produksi dipakai bersama container `pgvector-postgres`. Pastikan perubahan
  skema memakai migrasi goose.
- Release tag `build` ditimpa setiap build. Asset lama bisa tertinggal bila tidak dibersihkan.

## Langkah berikutnya yang disarankan

1. Install APK 1.0.15 di perangkat Android nyata. Uji share sheet, QR scanner, deep link,
   pemilih waktu, dan teks besar. Catat hasil di `docs/issues/`.
2. Tambah skrip deploy dan rollback server. Tambah dokumentasi backup dan restore database.
3. Dokumentasikan topologi reverse proxy produksi.
4. Bersihkan asset `medhabit-debug.apk` dari release tag `build`.
5. Perbarui action GitHub yang masih memicu peringatan Node 20.
6. Implementasi pengingat alarm lokal.
7. Selesaikan checklist test UI di `docs/TODO-integrasi-server.md` yang masih terbuka.
8. Setelah stabilitas cukup, pertimbangkan OIDC, verifikasi email, dan push/FCM.

## Checklist serah terima akses

- [ ] Akses SSH host produksi.
- [ ] Akses file `/etc/medhabit/api.env` atau proses serah terima secret yang setara.
- [ ] Akses PostgreSQL produksi.
- [ ] Akses GitHub repo `friesipayung/medhabit`.
- [ ] Akses GitHub Actions secrets untuk signing Android.
- [ ] Akses signing keystore dan password-nya.
- [ ] Akses console admin produksi.

Semua item di atas harus diserahkan lewat kanal aman. Jangan menaruh nilainya di repo,
chat, atau dokumen ini.
