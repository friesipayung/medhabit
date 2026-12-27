# Handover MedHabit

Status per 2026-12-27. Dokumen ini adalah pintu masuk handover. Detail teknis ada di file
lain di folder ini dan di dokumen yang sudah ada di repo.

## Ringkasan produk

MedHabit adalah aplikasi pengingat dan pencatat obat offline-first untuk pasien dan
pendamping di Indonesia. Mobile memakai Wails v3, SvelteKit, dan SQLite. Server memakai Go
dan PostgreSQL untuk akun, sinkronisasi, caregiver, dan console admin.

## Status saat ini

- Server produksi `https://medhabit.fhs.my.id` aktif. `GET /healthz` mengembalikan
  `{"data":{"status":"ok"}}`, `/admin` mengembalikan 200, dan route undangan tanpa sesi
  mengembalikan 401.
- Produksi memakai systemd `medhabit-api` yang aktif. Binary ada di
  `/opt/medhabit/bin/medhabit-api` dengan sha256
  `5d613a1a3fb7ed060835ebbbf3544cd6138e19ad6ec6e6bd0d57f0910bd6a67e`.
  Env ada di `/etc/medhabit/api.env`. Migrasi goose terakhir yang tercatat adalah 12.
- Mobile sudah mendukung mode lokal, akun, sinkronisasi multi device, profil pasien, obat,
  stok, dosis, riwayat, catatan, dan undangan akun pendamping lewat QR atau kode 6 karakter.
  Layar laporan dokter belum ada di aplikasi (lihat known-issues).
- APK release terbaru adalah 1.0.15 dari commit `9b13e40`. Workflow Android
  `52136915701` sukses. Asset `medhabit-release.apk` berukuran 49.909.849 B dengan sha256
  `e4b5d7767bf37ecb7edbbb86b7a4899d27cea9eec54de5cf631e01922c625411`.
- Tag `build` menunjuk ke commit rilis 1.0.15 (`9b13e40`); commit dokumen sesudahnya ada
  di `main` tanpa mengubah rilis.
- Pengingat alarm lokal belum aktif.
- Verifikasi perangkat Android nyata untuk lembar bagikan native, QR scanner, deep link,
  dan teks besar belum selesai.

## Mulai dari sini

1. [architecture.md](architecture.md) - komponen, alur data, dan peta repo.
2. [operations.md](operations.md) - build lokal, test, deploy produksi, database, dan env.
3. [mobile-release.md](mobile-release.md) - build APK, signing, versi, dan verifikasi release.
4. [known-issues.md](known-issues.md) - status terverifikasi, belum terverifikasi, risiko, dan
   langkah berikutnya.
5. [docs-map.md](docs-map.md) - indeks dokumen existing dan mana yang harus dibaca.

## Urutan baca yang disarankan

- Produk dan requirement: `README.md`, `docs/plan/README.md`,
  `docs/plan/04-implementation-plan.md`.
- Arsitektur dan keputusan: `docs/plan/02-architecture.md`, `docs/adr/ADR-001` sampai
  `ADR-008`.
- API: `docs/api/api-v3.md`.
- Undangan akun: `docs/plan/07-undangan-akun.md`, `docs/design/undangan-akun.md`,
  `docs/issues/mobile-invite-compact-share.md`.
- Bukti pengujian: `docs/issues/sync-e2e.md` dan file issue lain di `docs/issues/`.

## Checklist handover

- [x] Branch, commit, dan tag release tercatat.
- [x] Status server produksi dan migrasi tercatat.
- [x] Status fitur mobile dan batasannya tercatat.
- [x] Perintah build, test, dan deploy tercatat.
- [x] Proses release APK dan nama secret tercatat.
- [x] Known issues dan item yang belum terverifikasi tercatat.
- [ ] Akses kredensial diserahkan terpisah. Jangan menyalin secret ke repo atau chat.
- [ ] Verifikasi perangkat Android nyata untuk share sheet, QR scanner, deep link, dan teks besar.
- [ ] Pengingat alarm lokal.
- [ ] Backup dan restore database produksi didokumentasikan.

## Aturan kerja yang perlu diteruskan

- Jangan pernah menaruh secret, token, password, atau isi env di repo, chat, atau log.
- Commit, push, dan build APK hanya atas perintah pemilik repo.
- Repo pribadi ada di `friesipayung`. Jangan memakai kredensial git lokal untuk repo organisasi.
- Wording UI memakai Bahasa Indonesia. Hindari em dash dan titik koma.
- Mobile-first. Viewport acuan 360 px. Dashboard dan UI mengikuti alur
  plan, implementasi, review, deploy.
