# F2 Server — progres & bukti (2026-12-25)

## Status fase
- **2a Skeleton/config/DB** — selesai; 11 migrasi goose, Postgres existing (`pgvector-postgres`, DB `medhabit`).
- **2b Auth & akun** — selesai; termasuk `cmd/admin-bootstrap`.
- **2c Sync engine** — selesai: push/pull, idempotensi mutasi, conflict rev, duplicate, supersede log, stock guard; entity patient, patient_note, medication, medication_log, dose_event, stock_tx, catalog_item, settings.
- **2g Profil pasien & catatan** — selesai untuk endpoint pemilik (`/patients`, `/patients/{id}/notes`).
- **2d Caregiver, 2e Admin, 2f Katalog feed** — belum.
- **Android build** — ditetapkan lewat GitHub Actions; scaffold client F3/F4 belum dibuat.

## Deploy
- Produksi: `root@43.157.213.127`, `https://medhabit.fhs.my.id`.
- Binary `/opt/medhabit/bin/medhabit-api`, systemd `medhabit-api.service`, listen `127.0.0.1:8090`.
- Reverse proxy Caddy + TLS Let's Encrypt; origin hanya menerima koneksi Cloudflare.
- Migrasi saat startup: Goose versi **11**.

## Test yang dijalankan
- `go build ./...`, `gofmt -w services` bersih.
- Test auth/rate-limit dengan `TEST_DATABASE_URL` ke Postgres lokal `medhabit_test` — lulus, termasuk admin bootstrap.
- Test integrasi `syncengine`: pull awal, push batch, urutan seq, duplicate occurrence, supersede dua change, replay idempoten, conflict rev, stock negatif ditolak, isolasi akun — lulus.
- Smoke live auth (register/login/me/refresh/reuse/password/logout) — lulus; 2 user smoke dihapus.
- Smoke live sync: 4 mutasi batch, pagination pull, log append → duplicate → supersede, replay, conflict, stock guard, dose_event, katalog, tolak hapus profil diri, isolasi akun lain — lulus; 4 user smoke dihapus.
- Smoke live pasien: list → buat anak → get → patch → validasi invalid → arsip → profil diri ditolak → isolasi akun lain 404 — lulus; 1 user smoke dihapus.
- Smoke live catatan: list kosong → buat → validasi → patch → conflict base_rev → filter tanggal → delete → isolasi akun lain 404 — lulus; 2 user smoke dihapus.
- Jumlah user produksi setelah cleanup: **0**.

## Endpoint live terbukti
- `GET /healthz`, `GET /readyz`, `GET /api/v1/auth/providers`
- `POST /api/v1/auth/{register,login,refresh,logout}`
- `GET/PATCH /api/v1/me`, `POST /api/v1/me/password`
- `GET/POST /api/v1/patients`, `GET/PATCH/DELETE /api/v1/patients/{id}`
- `GET/POST /api/v1/patients/{id}/notes`, `PATCH/DELETE /api/v1/patients/{id}/notes/{noteId}`
- `POST /api/v1/sync/push`, `GET /api/v1/sync/pull?since=&limit=`

## Catatan
- Penghapusan profil dan catatan memakai soft delete (`deleted_at`), rev bertambah.
- Update catatan memakai `base_rev`; rev basi → `409 CONFLICT`.
- Pasien & catatan belum menulis ke `sync_changes`; akan dihubungkan saat 2c.
- Repo GitHub masih private: API tanpa kredensial menjawab 404 dan token `gh` invalid.
  Visibilitas perlu diubah manual (Settings → General → Change visibility) atau re-auth
  `gh auth login -h github.com`; setelah publik, workflow GitHub Actions untuk Android
  dapat dipakai.
