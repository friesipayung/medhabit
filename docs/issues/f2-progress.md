# F2 Server - progres & bukti (2026-12-25)

## Status fase
- **2a Skeleton/config/DB** - selesai; 11 migrasi goose, Postgres existing (`pgvector-postgres`, DB `medhabit`).
- **2b Auth & akun** - selesai; termasuk `cmd/admin-bootstrap`.
- **2c Sync engine** - selesai: push/pull, idempotensi mutasi, conflict rev, duplicate, supersede log, stock guard; entity patient, patient_note, medication, medication_log, dose_event, stock_tx, catalog_item, settings.
- **2g Profil pasien & catatan** - selesai untuk endpoint pemilik (`/patients`, `/patients/{id}/notes`).
- **2d Caregiver** - selesai: undangan kode 8 karakter, accept/reject/revoke, role viewer/helper/manager, overview, baca/tulis log, catatan, obat, stok, report-data, alert missed_streak; privasi catatan obat pribadi ditegakkan.
- **2e Admin** - selesai: login cookie httpOnly `po_admin_access`/`po_admin_refresh`, scope `users/catalog/notifications/reports`, stats, users (deactivate + reason), katalog CRUD/publish/archive, audit, jobs, `cmd/admin-bootstrap`.
- **2f Katalog feed** - selesai: `GET /catalog/presets` hanya published, `cmd/seed-catalog` idempoten; **3 preset** ter-seed di produksi.
- **Deploy artifacts** - `deploy/Dockerfile`, `deploy/docker-compose.yml`, `deploy/.env.example`, `deploy/catalog-seed.json`; image Docker berhasil dibangun lokal.
- **Android build** - ditetapkan lewat GitHub Actions; scaffold client F3/F4 belum dibuat.

## Deploy
- Produksi: `root@43.157.213.127`, `https://medhabit.fhs.my.id`.
- Binary `/opt/medhabit/bin/medhabit-api`, systemd `medhabit-api.service`, listen `127.0.0.1:8090`.
- Reverse proxy Caddy + TLS Let's Encrypt; origin hanya menerima koneksi Cloudflare.
- Migrasi saat startup: Goose versi **11**.

## Test yang dijalankan
- `go build ./...`, `gofmt -w services` bersih.
- Test auth/rate-limit dengan `TEST_DATABASE_URL` ke Postgres lokal `medhabit_test` - lulus, termasuk admin bootstrap.
- Test integrasi `syncengine`: pull awal, push batch, urutan seq, duplicate occurrence, supersede dua change, replay idempoten, conflict rev, stock negatif ditolak, isolasi akun - lulus.
- Smoke live auth (register/login/me/refresh/reuse/password/logout) - lulus; 2 user smoke dihapus.
- Smoke live sync: 4 mutasi batch, pagination pull, log append → duplicate → supersede, replay, conflict, stock guard, dose_event, katalog, tolak hapus profil diri, isolasi akun lain - lulus; 4 user smoke dihapus.
- Smoke live pasien: list → buat anak → get → patch → validasi invalid → arsip → profil diri ditolak → isolasi akun lain 404 - lulus; 1 user smoke dihapus.
- Smoke live catatan: list kosong → buat → validasi → patch → conflict base_rev → filter tanggal → delete → isolasi akun lain 404 - lulus; 2 user smoke dihapus.
- Test integrasi `care`: `TestCareIntegration` lulus (owner, caregiver, izin viewer/helper/manager, log, catatan, report-data, non-caregiver 404).
- Test integrasi `admin`: `TestAdminIntegration` lulus (admin login, katalog create/publish/archive, users deactivate, audit).
- Smoke live caregiver + admin + katalog (produksi): **ADMIN_STATS_OK, ADMIN_NO_COOKIE_401, ADMIN_USER_DEACTIVATE_OK, ADMIN_CATALOG_OK, CARE_SMOKE_PASS, ADMIN_LOGOUT_OK** - seluruh pemeriksaan lulus; semua user smoke, preset smoke, dan sesi admin smoke dibersihkan.
- Jumlah user produksi setelah cleanup: **1** (admin `admin@medhabit.fhs.my.id`), preset katalog **3**, obat **0**.

## Endpoint live terbukti
- `GET /healthz`, `GET /readyz`, `GET /api/v1/auth/providers`
- `POST /api/v1/auth/{register,login,refresh,logout}`
- `GET/PATCH /api/v1/me`, `POST /api/v1/me/password`
- `GET/POST /api/v1/patients`, `GET/PATCH/DELETE /api/v1/patients/{id}`
- `GET/POST /api/v1/patients/{id}/notes`, `PATCH/DELETE /api/v1/patients/{id}/notes/{noteId}`
- `POST /api/v1/sync/push`, `GET /api/v1/sync/pull?since=&limit=`
- `POST/GET /api/v1/care/invites`, `POST /api/v1/care/invites/{code}/{accept,reject}`, `GET /api/v1/care/links`, `PATCH/DELETE /api/v1/care/links/{id}`
- `GET /api/v1/care/patients`, `GET /api/v1/care/patients/{id}/overview|medications|logs|notes|report-data|alerts`
- `POST /api/v1/care/patients/{id}/{logs,notes,medications,stock}`, `PATCH /api/v1/care/patients/{id}/{medications,notes}/{childId}`
- `GET /api/v1/care/alerts?unread=1`, `POST /api/v1/care/alerts/{id}/read`
- `POST /api/v1/admin/{login,logout,refresh}`, `GET /api/v1/admin/stats`, `GET/PATCH /api/v1/admin/users/{id}`, `/api/v1/admin/catalog/presets`, `/api/v1/admin/audit`, `/api/v1/admin/jobs`
- `GET /api/v1/catalog/presets`, `GET /api/v1/catalog/presets/{id}`

## Catatan
- Penghapusan profil dan catatan memakai soft delete (`deleted_at`), rev bertambah.
- Update catatan memakai `base_rev`; rev basi → `409 CONFLICT`.
- Pasien & catatan belum menulis ke `sync_changes`; akan dihubungkan saat 2c.
- Repo GitHub masih private: API tanpa kredensial menjawab 404 dan token `gh` invalid.
  Visibilitas perlu diubah manual (Settings → General → Change visibility) atau re-auth
  `gh auth login -h github.com`; setelah publik, workflow GitHub Actions untuk Android
  dapat dipakai.
