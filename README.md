# MedHabit

Status: **server produksi F1-F2 + F7 console admin aktif di https://medhabit.fhs.my.id. App mobile Wails v3 offline-first sudah mendukung akun, klaim data lokal, outbox, sinkronisasi multi device, profil pasien, obat, stok, dosis, riwayat, catatan, laporan dokter, dan undangan akun pendamping lewat QR atau kode 6 karakter. APK release 1.0.14 terbit lewat GitHub Actions tag `build`. Pengingat alarm lokal belum aktif dan verifikasi perangkat Android nyata untuk share sheet, QR scanner, deep link, dan teks besar belum selesai.**

Rebuild dari nol `pantau-obat` (v2, Go + SvelteKit web) dengan pendekatan mobile:

- **Client**: Wails v3 (Go) + Svelte 5/SvelteKit, target utama Android, offline-first.
- **Server**: Go + PostgreSQL, sinkronisasi, caregiver, super admin.
- **Dua frontend**: app mobile (SvelteKit SPA di dalam Wails) dan console super admin (SvelteKit web, disajikan server Go di `/admin`).
- **Auth**: email + password dulu; kontrak `identity` + `oidc` disiapkan tapi belum implementasi OIDC.

## Mulai dari sini

- [`docs/handover/README.md`](docs/handover/README.md) - pintu masuk handover, status, operasional, release, known issues
- [`docs/plan/README.md`](docs/plan/README.md) - indeks rencana, keputusan, pertanyaan terbuka
- [`docs/plan/01-research.md`](docs/plan/01-research.md) - hasil riset + bukti (Wails v3, Android, Go, OIDC)
- [`docs/plan/02-architecture.md`](docs/plan/02-architecture.md) - arsitektur 2 backend / 2 frontend + sync + auth
- [`docs/plan/03-data-model.md`](docs/plan/03-data-model.md) - skema server, SQLite client, change log
- [`docs/plan/04-implementation-plan.md`](docs/plan/04-implementation-plan.md) - fase, tugas, kriteria keluar
- [`docs/plan/05-riset-pasar-indonesia.md`](docs/plan/05-riset-pasar-indonesia.md) - riset pasar Indonesia: kebiasaan pengobatan, caregiver, UI/UX, laporan dokter
- [`docs/design/prinsip-ui-ux-indonesia.md`](docs/design/prinsip-ui-ux-indonesia.md) - aturan UI/UX Indonesia
- [`docs/design/laporan-dokter.md`](docs/design/laporan-dokter.md) - spesifikasi laporan dokter
- [`docs/design/undangan-akun.md`](docs/design/undangan-akun.md) - alur dan copy undangan akun pendamping
- [`docs/api/api-v3.md`](docs/api/api-v3.md) - kontrak endpoint + protokol sync
- [`docs/adr/`](docs/adr/) - ADR-001..008
- [`docs/TODO-integrasi-server.md`](docs/TODO-integrasi-server.md) - todo integrasi mobile dengan server: session, outbox, sync, klaim data lokal, verifikasi
- [`docs/TODO-undangan-akun.md`](docs/TODO-undangan-akun.md) - todo undangan akun pasien
- [`docs/issues/sync-e2e.md`](docs/issues/sync-e2e.md) - bukti pengujian sync mobile dan server
- [`docs/issues/mobile-invite-compact-share.md`](docs/issues/mobile-invite-compact-share.md) - bukti undangan compact, share native, dan pemilih waktu

Spec produk lama (referensi requirement): `/home/friendly/Project/pantau-obat/docs/trd-v2/TRD-v2.md`.

## Build & jalankan server

Prasyarat: Go **1.26+**, Node.js **22.17+** (dengan npm), PostgreSQL.

```bash
# 1. Bangun UI admin (SvelteKit static) lalu salin ke direktori embed Go.
./scripts/build-admin.sh

# 2. Set environment wajib, lalu jalankan API.
export DATABASE_URL='postgres://user:pass@127.0.0.1:5432/medhabit?sslmode=disable'
export JWT_SECRET="$(openssl rand -hex 32)"
export APP_PORT=8090
go run ./services/server/cmd/api
```

- Console admin: `http://127.0.0.1:8090/admin` (SPA, fallback `spa.html`, aset `_app/immutable/*`). Root `/` redirect **302** ke `/admin`.
- API: `http://127.0.0.1:8090/api/v1`; health: `/healthz`, `/readyz`.
- Buat admin awal: `DATABASE_URL=... ADMIN_PASSWORD=... go run ./services/server/cmd/admin-bootstrap -email admin@example.com -name "Admin"`.
- Seed katalog: `DATABASE_URL=... go run ./services/server/cmd/seed-catalog -file deploy/catalog-seed.json`.

Docker multi-stage (`deploy/Dockerfile`) membangun UI admin lebih dulu, menyalin hasilnya ke embed Go, lalu membangun tiga binary (`medhabit-api`, `admin-bootstrap`, `seed-catalog`):

```bash
docker compose -f deploy/docker-compose.yml up --build
```

## Build & jalankan app mobile (desktop)

Prasyarat Linux: `libgtk-4-dev libwebkitgtk-6.0-dev libsoup-3.0-dev pkg-config`, Go 1.26+, Node 22+, Wails CLI `v3.1.0` (`go install github.com/wailsapp/wails/v3/cmd/wails3@v3.1.0`).

```bash
cd apps/mobile
wails3 generate bindings -ts -i -clean=true
(cd frontend && npm ci && npm run build)
go build -o ../../bin/medhabit-mobile .
../../bin/medhabit-mobile
```

- Data lokal: `~/.local/share/medhabit/medhabit.db` (SQLite, pure Go).
- Akun dan sinkronisasi: buka `Pengaturan` lalu `Akun`. Bisa masuk atau daftar. Data lokal yang sudah ada akan dikonfirmasi lalu diklaim ke akun. Server default `https://medhabit.fhs.my.id`, override dengan `MEDHABIT_SERVER_URL` untuk dev atau test.
- Sinkronisasi berjalan otomatis setelah tulis (debounce 1,5 detik), saat app start, lewat tombol `Sinkronkan sekarang`, dan ticker 60 detik. Konflik rev basi memakai versi server dan tercatat di halaman Akun.
- Build APK Android: workflow `.github/workflows/android.yml` hanya jalan untuk push tag `build` atau `workflow_dispatch` (tidak setiap commit), hasil artifact `medhabit-android-release-apk` + GitHub Release tag `build` (`medhabit-release.apk`). APK ditandatangani dengan key tetap dari secrets. Tanpa secrets, workflow sengaja gagal. Detail: [`docs/handover/mobile-release.md`](docs/handover/mobile-release.md) dan [`docs/issues/mobile-apk-icon-signing.md`](docs/issues/mobile-apk-icon-signing.md).
- Pengingat alarm lokal belum aktif di versi ini.

Catatan: `apps/admin/build/` dan `services/server/internal/httpapi/adminui/dist/*` (kecuali `placeholder.txt`) tidak di-commit; jalankan `./scripts/build-admin.sh` sebelum `go build`/cross-compile. Binary yang sudah dibangun membawa UI admin di dalamnya.
