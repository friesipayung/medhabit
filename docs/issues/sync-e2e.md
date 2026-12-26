# Sync E2E - bukti integrasi mobile dengan server

Tanggal: 2026-12-26. Lingkungan: Postgres 17 sementara di `127.0.0.1:55432`
(`medhabit_test`), API lokal `127.0.0.1:18090`, binary mobile desktop dari working tree
`ac61bba` dengan perubahan belum di-commit.

## Perintah dan hasil

- `go test ./...` tanpa database: 80 passed in 26 packages.
- `TEST_DATABASE_URL=... go test ./...`: 86 passed in 26 packages.
- `TEST_DATABASE_URL=... go test ./services/server/internal/syncengine ./services/server/internal/auth ./services/server/internal/patients`:
  6 passed in 3 packages. Test baru `TestRestWritesReachChangeFeed` memastikan register,
  create/update/archive patient, create/update/delete note, dan `PATCH /me` masuk change feed.
- `MEDHABIT_INTEGRATION_URL=http://127.0.0.1:18090 go test ./apps/mobile/internal/app -run TestSyncClaimAndConflictLive -v`:
  1 passed.
- `go vet ./apps/mobile/... ./services/server/...`: tidak ada isu.
- `gofmt -l apps/mobile services/server`: kosong.
- `npm run check`: 0 errors, 54 warnings.
- `npm run build`: sukses.

## Skenario yang lulus di test live

- Perangkat satu membuat data lokal: profil diri, anak, obat, stok 10, catatan, dan log dosis.
- Register akun baru. Profil diri di-remap ke `user_id`, profil anak tetap UUID lokal.
- Semua data lokal diklaim ke server. Stok perangkat dua menjadi 9 setelah dosis.
- Login ulang ke akun yang sama tidak mengantre ulang data.
- Perangkat dua login dan menarik data: 2 pasien, 1 obat, 1 catatan, riwayat dosis, stok 9.
- Koreksi dosis menjadi `skipped` dengan alasan `Mual` tersinkron sebagai supersede.
- Logout ditolak saat outbox masih pending.
- Dua perangkat mengubah obat yang sama. Perangkat kedua mendapat konflik rev basi, data
  server menang, dan konflik tercatat.
- Logout membersihkan data akun dari perangkat dan membuat ulang profil lokal baru.

## Bukti UI desktop headless

- Xvfb `:99`, window 430x920, data dir terisolasi `/tmp/medhabit-smoke-data`.
- Layar sambutan menampilkan tombol `Masuk` dan `Daftar` di bawah tombol mulai lokal.
- Halaman `/account?mode=register` terbuka dengan mode Daftar aktif.
- Setelah data lokal diisi, submit form menampilkan bottom sheet `Pakai data lokal?`
  dengan tombol `Batal` dan `Lanjut`.
- Temuan awal: tombol sheet terpotong karena kelas `.fixed-actions` membawa
  `transform: translateX(-50%)`. Diperbaiki dengan kelas `.sheet-actions`, lalu
  diverifikasi ulang lewat screenshot.

## Belum diverifikasi

- Smoke ke server produksi `https://medhabit.fhs.my.id` dengan akun sekali pakai.
- Android nyata: airplane mode, restart app, sesi tetap ada, refresh token dicabut.
- Banner global pending/konflik di semua halaman.
- Daftar provider auth dari `GET /api/v1/auth/providers`.
- Caregiver, katalog preset, laporan PDF, dan `dose_event`.
- `sync_pending` di dashboard admin masih placeholder `0`.
