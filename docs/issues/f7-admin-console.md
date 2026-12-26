# F7 Console admin - progres & bukti (2026-12-25)

## Status fase
- **F7 admin frontend** - selesai: SvelteKit 3 + Svelte 5 runes + Tailwind 4, static adapter (`fallback: spa.html`), base `/admin`, SPA (`ssr=false`, `prerender=false`).
- **Embed ke server Go** - selesai: `services/server/internal/httpapi/adminui.go` (`//go:embed all:adminui/dist`), route `GET /admin` + `GET /admin/{path...}`; fallback SPA untuk rute tanpa ekstensi, 404 untuk aset yang hilang, cache immutable untuk `_app/immutable/*`.
- **Build** - `scripts/build-admin.sh` membangun `apps/admin` lalu menyalin `build/` ke `services/server/internal/httpapi/adminui/dist/`; `deploy/Dockerfile` multi-stage (Node 22 + Go 1.26) melakukan hal yang sama di dalam image.
- **Rate limit** - API umum 120/menit/user (`RATE_LIMIT_API_PER_MINUTE`), sync 60/menit/user (`RATE_LIMIT_SYNC_PER_MINUTE`), login admin 5/menit/IP; admin memakai bucket `admin:<userID>`.

## Halaman
- `/admin/login` - login dua langkah: pertama hanya email, lalu kata sandi (email diringkas + tombol "Ubah"); toggle lihat sandi, fokus otomatis ke kolom sandi setelah email valid, pesan 429/401/403. Endpoint server tetap menerima email + kata sandi sekaligus dan tidak membocorkan apakah email terdaftar.
- `/admin` - ringkasan: 4 kartu agregat (`users_total`, `users_active`, `medications_active`, `sync_pending`), daftar review berbasis scope, feed audit terbaru.
- `/admin/users` - filter cari/status/peran, tabel, drawer detail + identitas, aktif/nonaktifkan dengan alasan wajib (tidak bisa menonaktifkan diri sendiri).
- `/admin/catalog` - tab status, cari, drawer preset (JSON jadwal/metadata), buat draft, ubah, terbitkan, arsipkan; read-only bila scope bukan `catalog`.
- `/admin/audit` - filter aktor/aksi/entitas/rentang tanggal, tabel, drawer snapshot sebelum/sesudah.
- `/admin/jobs` - membaca `/api/v1/admin/jobs`; state kosong menjelaskan worker latar belum tersedia (endpoint placeholder sesuai kontrak).

## Bukti yang dijalankan
- `npm run check` di `apps/admin`: **0 errors, 0 warnings** (svelte-check + TypeScript 7 + `@sveltejs/ts-content-mapper`).
- `npm run build`: sukses; `spa.html`, `logo.svg`, `_app/immutable/*` tersalin ke embed.
- `go build ./...`, `go vet ./...`, `go test ./pkg/domain/... ./services/server/...` dengan Postgres test: **hijau**; test baru `TestAdminUIEmbedRoutes` lulus.
- Smoke lokal (server + Postgres test + browser CDP):
  - `/admin` → redirect `/admin/login`; halaman login tampil; cookie sesi admin disisipkan lewat CDP tanpa mengetik kredensial di browser.
  - Dashboard memuat angka live, menu Pengguna menampilkan tabel + drawer detail, Katalog membuat preset draft lalu menerbitkan dan mengarsipkan lewat UI, Audit menampilkan 4 baris + drawer snapshot JSON, Job menampilkan empty state.
  - Rate limit API: 130 request `/api/v1/admin/stats` → **120×200, 10×429**; sync: 70 request `/api/v1/sync/pull` → **60×200, 10×429**.
  - Mobile 390×844: sidebar off-canvas (x=-295 → 0 saat tombol "Buka navigasi admin" diklik), horizontal overflow **0**.
- Verifikasi HTTP lokal: `/admin` 200 `text/html`, aset `_app/immutable/*.js` 200 `text/javascript` + `Cache-Control: immutable`, aset hilang 404, `/admin/logo.svg` 200 `image/svg+xml`.

## Bukti live produksi (2026-12-25)
- Deploy: binary `medhabit-api` (embed UI admin) di-install ke `/opt/medhabit/bin/medhabit-api`, `systemctl restart medhabit-api`, service `active`, `NRestarts=0`.
- `GET https://medhabit.fhs.my.id/admin` → **200** `text/html`; `GET /admin/_app/immutable/entry/start.*.js` → **200** `text/javascript`, `Cache-Control: public, max-age=31536000, immutable`; aset hilang → **404**; `/` → **302** ke `/admin`; `/healthz` → **200**.
- Browser CDP ke produksi: tanpa sesi diarahkan ke `/admin/login`; setelah cookie sesi admin disisipkan, dashboard menampilkan **1 pengguna**, **0 obat aktif**, **3 catatan audit**; Katalog menampilkan **3 preset** seed (`Metformin`, `Amoxicillin`, `Paracetamol`) status Terbit; Audit menampilkan **3 baris**.
- `docker build -f deploy/Dockerfile -t medhabit-server:local-test .` sukses (multi-stage Node 22 + Go 1.26, UI admin di-embed).
