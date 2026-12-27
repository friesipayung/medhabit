# 04 - Implementation plan

Rencana eksekusi bertahap. Setiap fase punya **kriteria keluar** yang harus dibuktikan dengan
output nyata (test, curl, adb, screenshot), bukan "kode sudah ditulis".
Detail per-fase ditulis ulang menjadi plan kerja (bite-size) sebelum fase itu dimulai.

## Ringkasan fase & dependensi

```
F0 Toolchain + spike Android ─┬─> F1 pkg/domain ─┬─> F2 server ─┬─> F6 sync+caregiver e2e
                              │                  ├─> F3 client backend ─┘
                              │                  └─> F7 admin frontend
                              ├─> F4 mobile UI (butuh F3 untuk data nyata) ─> F4B laporan dokter
                              └─> F5 reminder bridge + share (butuh F1, F0 S2; share dipakai F4B)
F8 CI + deploy (setelah F2, F4, F4B, F7 ada artefak)
```

Paralel yang wajar: F2 dan F3 setelah F1; F5 setelah S2; F7 setelah API admin F2e.

## Definition of Done (semua fase)

- Semua test relevan lulus; build bersih (`go build`, `npm run check`, `npm run build`).
- Ada bukti live yang tercatat di ringkasan fase (curl response, log, `adb`, screenshot path).
- Dokumen yang terdampak diperbarui (`docs/plan`, `docs/api`, `docs/issues/<topik>.md`).
- Tidak ada secret/credential di repo. Tidak ada commit/push tanpa perintah user.
- Tidak menambah scope di luar fase (tunda ke daftar "di luar v1").

---

## Fase 0 - Toolchain + spike Android

**Tujuan:** membuktikan stack jalan sebelum menulis domain/app. Risiko terbesar: pengingat Android.

**Tugas**

1. Pasang toolchain (user-local):
   - Go **1.27.5** (unduh `go1.27.5.linux-amd64.tar.gz` → `~/.local/opt/go`; tambahkan ke PATH).
   - Node **24 LTS** via nvm + pnpm terbaru.
   - JDK **21** (`JAVA_HOME`).
   - Android cmdline-tools: `platform-tools`, `platforms;android-36`, `build-tools;36.0.0`,
     `ndk;29.0.14206865` (atau versi NDK yang didukung template - cek `wails3 doctor`),
     `emulator`, system image `google_apis;x86_64` (host x86_64) / `arm64-v8a`.
   - GTK dev headers untuk Wails CLI & generate bindings:
     `libgtk-4-dev libwebkitgtk-6.0-dev libsoup-3.0-dev pkg-config` (perlu sudo → jalankan manual).
   - `go install github.com/wailsapp/wails/v3/cmd/wails3@v3.0.0` **setelah** GTK headers.
2. Buat skeleton repo di `/home/friendly/Project/medhabit` (README + docs sudah ada):
   `go.mod` module `github.com/friesipayung/medhabit`, `.gitignore`, `scripts/`, `deploy/`.
3. Spike S1–S5 (lihat `01-research.md` §4). Kerjakan di folder `scratch/spikes/` (gitignored) atau
   branch `spike/`; hasil yang dipakai dipindahkan ke kode fase terkait.
4. Catat hasil di `docs/issues/spike-android.md`: versi yang terpasang, perintah yang berhasil,
   error yang muncul, output `wails3 doctor`, bukti notifikasi (logcat + screenshot).
5. Putuskan Q7 (targetSdk/minSdk) berdasarkan hasil.

**File:** `go.mod`, `.gitignore`, `scripts/setup-toolchain.md` (catatan, bukan otomatisasi sudo),
`docs/issues/spike-android.md`.

**Verifikasi (kriteria keluar)**

- `wails3 doctor` tidak merah untuk Go/Node/Android SDK/NDK/JDK.
- S1: APK contoh ter-install & tampil di emulator (`adb shell pm list packages | grep com.wails.app`).
- S2: notifikasi terjadwal muncul (a) saat app di background, (b) setelah app di-swipe dari recents;
  action `taken` menulis file action; (c) reboot emulator → alarm dijadwalkan ulang (cek
  `adb shell dumpsys alarm | grep com.wails.app`).
- S3: DB SQLite dibuat di path `Android.StoragePath()`, tabel terbaca; `SecureSet/Get` roundtrip.
- Catatan izin: `POST_NOTIFICATIONS` dan `SCHEDULE_EXACT_ALARM` grant/revoke + fallback inexact.
- Semua bukti tercatat.

**Risiko:** NDK/SDK versi tidak cocok dengan template v3.0.0 (template 35 / dok master 36).
Mitigasi: mulai dari default template (35) supaya S1 lulus; naikkan ke 36 setelah build jalan,
catat perubahan di docs. `applicationId` tetap `com.wails.app`.

---

## Fase 1 - `pkg/domain` (Go murni, TDD)

**Tujuan:** satu-satunya tempat aturan jadwal/adherence/stok. Dipakai client & server.

**File:** `pkg/domain/{enums,schedule,validate,occurrence,adherence,stock,ids}.go`, `pkg/domain/report/` + `*_test.go`.

**Tugas**

1. Enum & tipe: `Pattern`, `TimeLabel`, `LogStatus`, `Schedule`, `TimeSpec`, `Slot`, `Log`,
   `Medication`, `Event`. Tanpa import IO; waktu selalu parameter.
2. `ValidateSchedule(s Schedule) error` untuk 5 pola (lihat 03-data-model §2) + validasi tanggal.
3. `Occurrences(sched, medStart, medEnd, from, to, loc) []Slot`:
   - `daily` × times (weekdays mask per time);
   - `interval` (anchor `start_time`, jam ke-n = start + n×interval; melewati tengah malam);
   - `weekly` (bitmask hari; times dengan weekdays);
   - `monthly_cycle` (anchor `from_start`/`dom`/`end_of_month`; hari intake vs pause; pause tidak
     menghasilkan slot);
   - `prn` tidak menghasilkan slot terjadwal;
   - batas `start_date`/`end_date`, `start_time`, timezone `schedule_timezone`; DST-safe
     (gunakan `time.Date` di location).
4. `OccurrenceKey(slot)` dan `MissedDeadline(slot, tolerance)`; `IsDue`, status taken/late
   berdasarkan `taken_at` vs `scheduled_at` + toleransi.
5. `MissedSlots(sched, med, logs, from, to, now, loc)` → daftar slot lewat deadline tanpa log aktif.
6. `Adherence(slots, logs, from, to, loc) Summary` (7/30 hari, per obat, harian).
7. `StockBalance(txs) decimal` + `CanApply(txs, delta)` (tolak saldo negatif).
8. `DeterministicID(key)` UUIDv5; `NewID()` UUIDv7; `OccurrenceUUID(key)`.
9. Test tabel: tiap pola, batas tanggal, akhir bulan (28/29/30/31), cycle pause, interval lintas
   hari, lebar toleransi, late vs taken, skipped, pending, DST (`America/New_York`) + `Asia/Jakarta`,
   waktu tidak valid, schedule invalid.
10. `BuildReport(patient, meds, logs, events, notes, stock, range, loc, now)`: struktur di
    `docs/design/laporan-dokter.md`; pakai `Adherence` yang sama; hitung `scheduled` hanya
    occurrence jatuh tempo; pisahkan obat PRN, must_finish, berhenti; tanpa catatan privat obat.
    Test: 7/30 hari, tanpa log, semua terlewat, lintas bulan, timezone, dobel dosis, log
    supersede, catatan kosong.

**Verifikasi**

- `go test ./pkg/domain/...` hijau; coverage ≥ 90% (`go test -cover ./pkg/domain`).
- Tidak ada import `database/sql`, `net/http`, `os`, `time.Now` di paket domain.

---

## Fase 2 - Server (Go + PostgreSQL 18)

**Tujuan:** API + DB yang menjadi authoritative untuk auth, sync, caregiver, admin.

**File:** `services/server/...`, `deploy/docker-compose.yml`, `deploy/.env.example`,
`services/server/migrations/`.

### 2a - Skeleton, config, DB

- `cmd/api/main.go`: wiring config env (`APP_PORT`, `APP_PUBLIC_URL`, `DATABASE_URL`,
  `JWT_SECRET`, `RATE_LIMIT_*`), graceful shutdown, `/healthz`, `/readyz`.
- `deploy/docker-compose.yml`: postgres 18 (tuning hemat), api, volume, healthcheck.
- Migrasi goose 00001–00011 sesuai 03-data-model §8; test migrasi terhadap Postgres nyata.
- Repo pgx untuk semua tabel; transaction helper; error mapping.
- Verifikasi: `docker compose up -d postgres`, `go run ./cmd/api`, `curl /readyz` → `{"status":"ready"}`.

### 2b - Auth & akun

- Migrasi users/identities/sessions/devices.
- Argon2id PHC encoder/verifier; rate limit middleware.
- Endpoint: `register`, `login`, `refresh`, `logout`, `providers`, `me` (GET/PATCH),
  `me/password`; `register` membuat profil diri di transaksi yang sama. Detail di
  `docs/api/api-v3.md` §2.
- JWT access (HS256, 15m) + refresh opaque (30d, rotasi, reuse detection).
- CLI `cmd/admin-bootstrap` (email, password, name, scope).
- Test: register/login/refresh/reuse/logout/password-change/rate-limit; email case-insensitive;
  admin bootstrap.
- Verifikasi live: alur curl register→login→me→refresh→logout dengan cookie/header.

### 2c - Sync engine

- Endpoint `POST /sync/push`, `GET /sync/pull`; `sync_changes`, `sync_mutations`,
  `user_sync_state`.
- Apply per mutasi: idempotent, validasi contract + domain, ownership akun + `patient_id`
  (diri/terkelola), conflict, duplicate, supersede (log), stock negative guard.
- Entity baru: `patient` (sync milik akun; profil diri tidak bisa dihapus) dan `patient_note`;
  semua data klinis wajib `patient_id`.
- Change log snapshot penuh; `care_link`/`care_alert` server → client; error `error` retryable.
- Test: push replay idempotent; conflict rev; duplicate log occurrence; supersede (delete old +
  insert new); PRN multiple; cursor order; pull pagination; isolation antar user DAN antar profil
  pasien; patient_id milik akun lain ditolak; patient_note sync.
- Verifikasi live: curl push 3 mutasi, pull sejak 0, push ulang → `duplicate`; cek row DB.

### 2d - Caregiver

- `care_links` per `patient_id` (profil diri atau terkelola): invite + kode 6 karakter atau QR;
  accept/reject/revoke; update role; daftar tautan. Akun pengelola profil terkelola otomatis
  caregiver tanpa link.
- Endpoint pasien: list patients, overview 7/30 hari (pakai `pkg/domain`), medications, logs,
  patient_notes, report-data.
- Tulis `helper` (log + patient_notes) dan `manager` (medication/stock + notes) lewat server;
  rev++ & change log; `source='caregiver'`, `recorded_by` diisi server.
- Matriks test izin: viewer tak bisa tulis; helper boleh log/notes saja; manager boleh
  med/stok/notes; non-caregiver 404/403; `medications.notes` pribadi & audit tidak tersedia;
  akun pengelola profil terkelola boleh mengundang akun lain; caregiver tidak bisa mengundang
  atau mengubah profil.
- Alert missed streak → `care_alerts` (dibuat setelah apply/pull); endpoint `GET /care/alerts`,
  mark read.
- `GET /care/patients/{id}/report-data` memakai `domain.BuildReport`; projection tanpa catatan
  pribadi obat; `include_notes` memilih catatan pasien; envelope error sama.
- Verifikasi live: curl invite (patient_id) → accept → overview → helper log → manager edit →
  catatan → report-data.

### 2e - Admin

- Sesi admin cookie httpOnly (`POST /admin/login`, `POST /admin/logout`, middleware cookie).
- Endpoint: `GET /admin/stats`, users list/detail/activate/deactivate, presets list/create/update/
  publish/archive, audit list (filter), (placeholder jobs).
- Scope enforcement (`users`, `catalog`, `reports`, `notifications`); admin tak pernah baca isi
  obat individual.
- Audit log untuk setiap aksi admin (before/after, reason).
- Seed preset contoh (file JSON + CLI `cmd/seed-catalog` atau migrasi data).
- Test scope & audit; verifikasi curl dengan user admin dari bootstrap.

### 2f - Katalog feed

- `GET /catalog/presets?updated_since=` (published saja), `GET /catalog/presets/{id}`.
- Test cache feed.

### 2g - Profil pasien & catatan

- Endpoint `/patients` (GET/POST/PATCH/DELETE) sesuai `docs/api/api-v3.md` §2.1; profil diri
  dibuat saat register, tidak bisa diarsipkan.
- Endpoint `/patients/{id}/notes` (list/save/delete) untuk pemilik; caregiver lewat `/care`.
- Validasi `patient_id` di semua mutasi sync dan REST; isolasi akun+profil.
- Test: buat profil terkelola, isolasi data antar profil, akses akun lain 404, arsip profil
  terkelola, catatan pasien lintas profil, caregiver tidak bisa membaca catatan pribadi obat.
- Verifikasi live: curl daftar → buat profil anak → tambah obat dengan patient_id anak →
  ambil `/patients` → notes.

**Verifikasi Fase 2 keseluruhan**
- `go test ./services/server/...` hijau (unit + integrasi Postgres).
- `go vet ./...`, `gofmt -l`.
- Koleksi curl/httptest atau file `docs/api/examples/*.sh` menjalankan alur utama dan output
  disimpan sebagai bukti.

---

## Fase 3 - Client backend (Go embedded, SQLite)

**Tujuan:** semua kemampuan offline + sync + sesi + plan reminder. Tanpa Android-specific dulu.

**File:** `apps/mobile/internal/{store,sync,notify,session,app}/`, `apps/mobile/services.go`,
`apps/mobile/main.go`.

**Tugas**

1. `store`: buka DB (path per platform), pragma (WAL, FK, busy_timeout, secure_delete), migrasi
   SQLite v1, repo semua tabel (03-data-model §4, termasuk `patients`/`patient_notes`), transaksi
   helper. Test pakai file temp/in-memory.
2. `session`: HTTP client ke server (`APP_PUBLIC_URL`/config), register/login/refresh/logout,
   access JWT in-memory, refresh token via `Android.SecureSet/Get` (stub file di desktop dev),
   device id UUIDv7 di `meta`, header `Authorization`.
3. Service inti (logika di `pkg/domain`):
   - settings & profil akun; profil diri + terkelola (`PatientService`); `StartLocal()` membuat
     profil diri; klaim akun → remap owner_id/profil diri (`patient_id` data diri) + enqueue semua
     upsert, parent `patient` sebelum data klinis.
   - medication CRUD + arsip (soft delete) + validasi schedule per `patient_id`; catalog private;
     preset cache.
   - today (`DoseService.Today`) = occurrences hari ini + status log per `patient_id`;
     `MarkTaken` (taken/late dihitung domain, waktu perangkat), `MarkSkipped`, koreksi
     (supersede), log query, adherence, CSV export; catatan pasien CRUD (`NoteService`).
   - stok: restock/adjust, saldo turunan, cegah negatif; append `stock_tx` (dose tx dibuat saat
     MarkTaken).
   - setiap tulis: data + outbox dalam satu transaksi; kompres outbox (aturan 02 §6.4).
4. `sync`: status, push batch (max 100, urut), pull pagination, apply dalam transaksi, cursor,
   conflict handling, `sync_conflicts`, retry backoff, trigger (after write, resume, manual,
   foreground ticker 60s). Test dengan `httptest` memakai handler server asli atau fake yang setia.
5. `notify`: `BuildPlan(now, horizon=30 days)` → `[]Alarm` (pakai domain; advance_minutes; jam sunyi;
   belum ada log; tidak masuk jam sunyi); `ProcessActions(lines)`; `CatchUpMissed(now)` (id
   deterministik). Test unit.
6. Wails service wiring (`services.go`), return type di `pkg/contract`; `wails3 generate bindings`
   (setelah `go build .` jalan).
7. Test: SQLite repo, service, sync conformance (offline → online, dua instance DB berbeda
   terhadap server nyata di Fase 6), notify plan.

**Verifikasi**
- `go test ./apps/mobile/internal/... ./pkg/...` hijau.
- `go build .` (apps/mobile) jalan di desktop Linux (GTK headers terpasang).
- `wails3 generate bindings` sukses; `frontend/bindings` ter-generate (gitignored).
- Skenario headless (Go test/harness): buat obat daily 3×, today menampilkan 3 slot, MarkTaken →
  log + stock_tx + adherence berubah; matikan server → tetap jalan; nyalakan → push/pull bersih.

---

## Fase 4 - Mobile UI (SvelteKit SPA di Wails)

**Tujuan:** app yang bisa dipakai: welcome → login/mode lokal → hari ini → obat → riwayat →
caregiver → pengaturan.

**File:** `apps/mobile/frontend/**`, `apps/admin` belum.

**Tugas**

0. Wireframe HTML interaktif per halaman dalam satu folder `docs/design/wireframes/` (user mobile
   360px + admin), sesuai konvensi proyek - review user dulu sebelum komponen nyata. Daftar
   halaman wajib ada di `docs/design/prinsip-ui-ux-indonesia.md` §7.
1. Scaffold SvelteKit (Svelte 5, adapter-static, `ssr=false`, `prerender`, alias `#lib` sesuai
   skill) atau ikuti template Wails v3 + Svelte; pastikan `frontend/dist` ada untuk embed.
2. Design tokens (teal oklch shadcn-ish) di satu `app.css`; komponen dasar `src/lib/ui`; ikon
   inline Lucide (tanpa CDN); font lokal.
3. Shell mobile: header, bottom nav 4, safe-area; breakpoint ≥ 768px pindah sidebar.
4. Halaman & alur:
   - welcome (akun / tanpa akun), login, register (provider-driven; form password).
   - pasien: pemilih/pengelola profil diri + terkelola (nama, relasi, tgl lahir, jenis kelamin,
     timezone); header menampilkan profil aktif.
   - hari-ini: progres, kartu dosis (warna obat, jam, obat, dosis), aksi Sudah minum / Lewati
     (alasan) / Tunda (info); status missed; empty state; banner pending sync.
   - obat: list + arsip; tambah/edit dengan pemilih pola (daily/interval/weekly/monthly_cycle/prn),
     editor jam (label), stok awal/qty per dosis/ambang; pilih preset/template.
   - obat/[id]: detail, jadwal, stok + restock, riwayat, arsip/aktifkan.
   - riwayat: timeline/kalender, bagan 7 hari, koreksi log (dialog).
   - catatan: daftar catatan keluhan/efek samping/pertanyaan + penulis; form singkat.
   - laporan: adherence 7/30, obat paling terlewat, export CSV/share; tautan ke F4B.
   - pendamping: tautan, undang (patient_id + role + relation) dengan kode + bagikan WA, terima
     kode, daftar pasien, ringkasan pasien, log/obat/catatan pasien sesuai izin, alerts.
   - pengaturan: profil akun, timezone, mode teks besar, izin notifikasi/exact alarm, status
     sync + tombol sinkron, status pending/konflik, mode lokal/akun, logout, info app.
5. State: `$state` stores; event Wails `data:changed` / `sync:state`; loading/error/toast.
6. Offline UX: banner pending, tombol sync manual, tidak memblokir aksi; konflik tampil di
   pengaturan dengan penjelasan.
7. Aksesibilitas: label form, error terhubung input, target ≥48dp, teks dasar ≥16px, kontras
   AA, fokus terlihat, mode teks besar, status tidak hanya warna. Ikuti
   `docs/design/prinsip-ui-ux-indonesia.md`.

**Verifikasi**
- `npm run check` dan `npm run build` bersih; tidak ada error konsol di dev.
- Playwright/browser terhadap dev server (atau build preview) untuk alur utama pada viewport 360px
  dan 1280px; uji zoom teks 200% tidak overflow; screenshot tiap halaman disimpan di
  `docs/design/screens/`.
- Android emulator: install APK debug, buka app, register/login (server Fase 2 jalan di
  `10.0.2.2`), buat obat, catat minum, cek data muncul di DB server setelah sync.

---

## Fase 4B - Laporan dokter + catatan pasien

**Tujuan:** pasien/pendamping bisa membuat, memeriksa, dan membagikan PDF laporan untuk dokter
tanpa internet. Spesifikasi: `docs/design/laporan-dokter.md`; keputusan: ADR-007.

**File:** `pkg/domain/report/`, `apps/mobile/internal/report/` (PDF + template),
`apps/mobile/frontend` halaman laporan, `services/server/internal/patient` (report-data).

**Tugas**

1. `pkg/domain/report`: `BuildReport` (mulai di F1) + test lengkap; tanpa IO.
2. Renderer PDF/HTML A4 di app: font lokal tertanam, tabel, footer tiap halaman, filename
   `MedHabit-Laporan-<nama>-<YYYY-MM-DD>.pdf`; 1–2 halaman; aman hitam-putih. Pilih library PDF Go
   yang mendukung font tertanam; catat di `docs/issues/` bila ada masalah.
3. `ReportService` di app: pemilik (diri/terkelola) memakai data lokal; remote caregiver memanggil
   `PatientReportData` (report-data API) lalu render dengan template sama. Opsi `include_notes`
   dan `include_private_med_notes` (hanya pemilik; caregiver selalu tidak boleh).
4. UI: pilih periode 7/14/30/kustom; centang "Sertakan catatan" (+ "catatan pribadi obat" hanya
   pemilik); preview A4; tombol **Bagikan PDF** (share sheet di Fase 5; sementara simpan ke cache +
   tampilkan path); teks "Bukan rekam medis resmi".
5. Simpan PDF di cache app (bukan SQLite); timpa saat ekspor baru; hapus saat logout/arsip profil
   dan app start; tidak masuk backup (`allowBackup=false`).
6. Test: angka laporan = `Adherence`; occurrence belum jatuh tempo tidak dihitung; PRN & must_finish;
   periode lintas bulan; timezone; catatan kosong; privasi (catatan pribadi tidak pernah muncul
   untuk caregiver); PDF 1–2 halaman; filename.

**Verifikasi (bukti wajib)**

- Headless/desktop: buat data uji (3 obat, log, 1 catatan) → PDF tersimpan; `pdftotext` (atau
  viewer) memuat judul, periode, angka, disclaimer; halaman ≤2; font tertanam (cek `pdffonts`).
- Android emulator: preview tampil; tombol buat PDF menghasilkan file; airplane mode → tetap
  berhasil; file dapat dibuka dari path cache.
- Caregiver live: report-data via curl tidak memuat `medications.notes`; viewer/helper/manager
  sesuai matriks; non-caregiver 404.
- Screenshot preview + path PDF dicatat di `docs/issues/laporan-dokter.md`.

**Risiko:** library PDF tidak mendukung tabel/Unicode → pilih library yang terbukti; fallback
render HTML A4 + print WebView hanya bila PDF gagal total (catat). Jangan kirim laporan tanpa
preview.

---

## Fase 5 - Android reminder bridge

**Tujuan:** pengingat yang benar-benar muncul saat app mati, aksi tercatat.

**File:** `apps/mobile/internal/notify/{plan,android,stub,actions}.go`,
`apps/mobile/build/android/**`.

**Tugas**

1. Pindahkan hasil spike S2 ke file produksi:
   - `ReminderScheduler`, `ReminderReceiver`, `ReminderActionReceiver`, `BootReceiver`,
     `TimeChangeReceiver`; channel `doses` (importance high); icon kecil valid.
   - `WailsBridge.postNotification` cabang `command=reminder_plan`, `command=open_exact_alarm_settings`,
     dan `command=share_file` (ACTION_SEND via FileProvider; path di cache yang diizinkan);
     perilaku lama dipertahankan.
   - Manifest: `POST_NOTIFICATIONS`, `SCHEDULE_EXACT_ALARM`, `RECEIVE_BOOT_COMPLETED`, receiver,
     FileProvider + `res/xml/file_paths.xml` untuk cache laporan; `allowBackup="false"`; label
     "MedHabit" di `strings.xml`.
2. Go:
   - `notify_android.go` (build tag android) memanggil `application.Android.Notify(json)`;
     `stub.go` untuk desktop/test (log + no-op/fake).
   - `Rebuild()` dipicu setelah: start, resume, CRUD obat, settings berubah, pull sync, aksi
     notifikasi diproses; ticker 10 menit cek ganti tanggal/horizon.
   - `ProcessActions` saat start/resume; `CatchUpMissed` (jendela default 7 hari / sejak
     `last_catchup_at`).
   - snooze: Java batasi 3× per occurrence; Go mencatat state.
3. UI Pengaturan: status izin (notifikasi, exact alarm), tombol minta izin/buka Settings,
   tes notifikasi, info keterbatasan (force-stop/reboot).
4. Test: unit plan (quiet hours, advance, lazy), action parser; manual Android test.

**Verifikasi (bukti wajib)**
- Dosis 1 menit ke depan → notifikasi muncul saat layar kunci, saat app di background, dan setelah
  app di-swipe dari recents.
- Tap "Sudah minum" → buka app → log tercatat dengan waktu action (cek `today` + DB).
- Tap "Tunda" 3× → alarm +10 mnt; ke-4 tidak dijadwalkan.
- `adb shell dumpsys alarm | grep -A3 com.wails.app` menunjukkan alarm exact/inexact sesuai izin.
- Reboot emulator → alarm dijadwalkan ulang.
- Revoke exact alarm → rebuild → fallback inexact jalan tanpa crash.
- `adb shell dumpsys notification --noredact | grep` nampilkan notifikasi channel `doses`.
- Screenshot notifikasi + logcat tersimpan di `docs/issues/reminder-android.md`.
- PDF laporan F4B dapat dibagikan: share sheet muncul, pilih "Simpan ke Files" (atau aplikasi
  pesan) dan file terbuka; tidak ada unggahan otomatis.

---

## Fase 6 - Sync + caregiver end-to-end

**Tujuan:** membuktikan dua perangkat/user + server bekerja nyata, termasuk profil terkelola,
catatan pasien, dan report-data.

**Tugas**
- Jalankan Postgres + server (docker compose) dan dua klien (dua DB path headless atau emulator +
  desktop dev).
- Skenario wajib:
  1. Device A offline buat obat + log; online → push; Device B (login sama) pull → melihat data.
  2. Konflik: A & B edit obat yang sama → B menang (rev lebih awal diterima server), A dapat
     conflict dan terselesaikan (server row tampil, pesan).
  3. Log slot sama dari dua perangkat → satu row, satunya `duplicate`.
  4. Koreksi log (`supersede`) tersinkron.
  5. Caregiver: undang → accept → overview 7/30 → helper log → pasien pull melihat; viewer ditolak
     saat tulis; manager edit obat → pasien pull rev baru; alert 3 missed muncul untuk caregiver.
  6. Local-only → register → klaim data → server punya semua entity dengan ID sama; profil diri
     ter-remap, profil terkelola tetap UUID.
  7. Profil terkelola: akun A buat profil anak → obat/log anak → undang akun B helper → B lihat
     dan catat minum anak → A pull melihat (`source=caregiver`); B tidak bisa ubah profil.
  8. Isolasi: akun B tidak bisa membaca profil diri akun A; data `patient_id` anak tidak muncul di
     laporan pasien diri.
  9. Catatan + laporan: A buat patient_note; B viewer bisa baca, tidak bisa tulis; helper bisa
     tulis; report-data B tidak memuat notes pribadi obat; PDF F4B untuk A dan B sama isinya
     (selain actor).
- Catat hasil (curl + log) di `docs/issues/sync-e2e.md`.

**Verifikasi:** semua skenario lulus otomatis bila memungkinkan (test integrasi Go yang
menjalankan handler server + dua store SQLite), plus bukti manual untuk caregiver flow.

---

## Fase 7 - Admin frontend

**Tugas**
- SvelteKit static (Svelte 5, Tailwind 4) di `apps/admin`; shell desktop-first (referensi
  TeamoRouter console: stat cards, drawer, tabs, search debounce, toast, dark glassy); responsif
  tablet.
- Halaman: login (cookie), dashboard stats, users (list/filter/detail/aktif-nonaktif + alasan),
  katalog preset (list/editor/publish/archive), audit log (filter), placeholder jobs.
- Build admin → embed di server (`//go:embed`), path `/admin`; dev Vite proxy ke API.
- Test: Playwright/browser CDP terhadap server live; cek 401 → login, aksi tulis → audit row,
  scope admin terbatas tidak melihat menu terlarang; screenshot halaman.

**Verifikasi**
- `apps/admin` `npm run check && npm run build` hijau.
- Server hasil `docker compose up --build` melayani `/admin` dan login admin dari CLI berhasil.
- Bukti screenshot + curl audit.

---

## Fase 8 - CI, packaging, deploy

**Tugas**
1. CI GitHub Actions:
   - `server`: `go test ./services/server/... ./pkg/...` dengan service Postgres 18.
   - `android`: ikuti checklist `wails-v3-android-ci`:
     - apt GTK/WebKit dev headers **sebelum** install Wails CLI;
     - Go 1.27.x, Node 24, JDK 21, `android-actions/setup-android@v4`, NDK, platform 36;
     - `CI=true`; hapus `prompt:` di `android:install:deps` (atau task fork);
     - `wails3 generate bindings` butuh GTK (ada) atau bindings di-commit;
     - `wails3 task android:build GOOS=android ARCH=arm64` lalu
       `android:compile:go:shared ARCH=amd64` (fat), `android:assemble:apk BIN_DIR=build`;
     - `abiFilters` cocok; `-extldflags=-Wl,-z,max-page-size=16384` (16KB);
     - emulator install test; upload artifact/release prerelease.
   - `admin`: build & publish artifact (di-embed server image).
2. `deploy/docker-compose.yml` final: server + postgres 18 + volume + healthcheck + env example;
   dokumentasi backup/restore; migrasi saat start atau job.
3. Release checklist: keystore env (tidak di repo), versionCode/Name, targetSdk 36, label/icon,
   APK/AAB, changelog.
4. README final: cara dev (desktop), cara android, cara server, akun bootstrap.

**Verifikasi**
- CI hijau dari branch; artifact APK terpasang di emulator (job emulator).
- `docker compose up` di host bersih → `/readyz` ok, `/admin` login ok.
- Semua dokumen sinkron dengan kode.

---

## Matriks test

| Layer | Tool | Contoh |
|---|---|---|
| Domain | `go test` table-driven | 5 pola, DST, adherence, stok, id deterministik |
| Server | `go test` + httptest + Postgres (docker) | auth, sync idempotent/conflict, izin caregiver, scope admin |
| Client store/service | `go test` + SQLite file temp | tulis+outbox satu transaksi, kompres, klaim akun |
| Sync | Go integrasi (handler asli + 2 store) | offline→online, conflict, duplicate, supersede |
| Notify plan | `go test` pure | advance, quiet, horizon, miss catch-up |
| Notify native | manual/adb di emulator | app killed, reboot, action, snooze, exact→inexact |
| Mobile UI | `npm run check`, Playwright viewport 360/1280 | alur utama, offline banner, zoom 200% |
| Laporan/PDF | Go test + file PDF nyata | angka adherence, privasi, 1–2 halaman A4, font tertanam |
| Profil pasien | Go test + httptest/Postgres | isolasi antar profil, izin pemilik/caregiver, remap klaim |
| Android app | `wails3 task android:run`, adb | install, register, sync, reminder |
| Admin UI | Playwright/CDP ke server live | login, users, catalog, audit |
| Deploy | docker compose + curl | `/readyz`, `/admin`, sync |

## Risk register

| Risiko | Dampak | Mitigasi / pemicu |
|---|---|---|
| Wails mobile experimental (v3.0.0) | bug API/jalan di device | pin versi; S1–S3 di Fase 0; build desktop untuk dev; hindari API eksotis |
| S2 (patch alarm) gagal | reminder tidak bisa diandalkan | rencana cadangan FCM/server push; putuskan setelah spike sebelum Fase 5 |
| Exact alarm ditolak/Play policy | pengingat telat | minta izin dengan penjelasan; fallback inexact; jangan pakai `USE_EXACT_ALARM` |
| Proses Go mati sebelum action diproses | log telat | file action + catch-up saat resume; uji swipe-kill |
| Konflik sync membingungkan | data terlihat hilang | server menang + pesan jelas + `sync_conflicts`; uji skenario Fase 6 |
| targetSdk 36 vs template 35 | build/Play gagal | S1 dulu dengan 35; naikkan & catat perubahan; verifikasi `wails3 doctor` |
| Token/JWT salah konfigurasi | keamanan | test refresh reuse; JWT secret wajib env; tidak ada default dev di prod |
| Satu module + Wails bindings | generate bindings butuh GTK | pasang GTK; CI ikut; bindings gitignored |
| Scope creep (foto, push, email, iOS) | v1 tidak selesai | daftar "di luar v1" ditegakkan di tiap review fase |
| `patient_id` terlewat di query | data bocor antar profil | repo/service wajib parameter patientID; test isolasi 2g/6 |
| PDF/font Indonesia gagal di Android | laporan tidak bisa dibagikan | uji library + font di 4B sebelum fitur lain; fallback HTML/print; catat |
| Share FileProvider ditolak | tidak bisa kirim WA | uji emulator F5; alternatif: simpan via file Wails/share lain |

## Pertanyaan yang perlu dijawab sebelum Fase 1/3

- Q1 nama app/repo final; Q2 mode lokal wajib; Q3 preset sumber; Q4 foto resep; Q5 email; Q6 push;
  Q7 minSdk/targetSdk; Q8 mode Ramadan v1 vs v1.1; Q9 identitas & catatan privat di laporan
  dokter. Default di `docs/plan/README.md` dipakai bila user tidak menjawab.
- Argon2id parallelism: dokumen v2 bertentangan (AC p=4, NFR p=2) → pakai **p=2**.
