# 02 - Arsitektur

## 1. Prinsip

1. **Local-first**: SQLite di perangkat adalah sumber data untuk UI. Semua aksi (catat dosis, ubah
   obat, stok) bekerja offline; sync menyusul.
2. **Satu domain Go**: `pkg/domain` murni (tanpa DB/HTTP) dipakai app dan server. TypeScript tidak
   pernah menghitung jadwal, occurrence, adherence, atau saldo stok.
3. **Server authoritative** untuk hal yang tidak bisa diputuskan perangkat: identitas, sesi,
   caregiver link, katalog preset, admin, audit, alert caregiver.
4. **Idempoten end-to-end**: setiap mutasi punya UUID; push bisa diulang; event terlewat punya UUID
   deterministik; alarm punya ID occurrence.
5. **Reminder tidak bergantung jaringan** dan tidak bergantung proses Go tetap hidup.

## 2. Diagram sistem

```
┌───────────────────────────── Android / Wails app ─────────────────────────────┐
│  SvelteKit SPA (mobile, 360px)                                               │
│        │ Wails bindings (typed service calls)                                 │
│  ┌─────▼──────────────────── Client backend (Go, embedded) ─────────────────┐│
│  │ Wails services: Auth Dose Medication Stock Catalog Caregiver Sync Notify ││
│  │        │                                                                 ││
│  │  pkg/domain (murni)   SQLite (modernc)   outbox   sync engine             ││
│  └─────┬─────────────────────────┬──────────────┬──────────────────────────┘│
│        │ Android.Notify(json)     │ filesDir     │ HTTPS (bearer)             │
│  ┌─────▼─────────────────────────▼──────────────┴──────────────────────────┐│
│  │ Java host (build/android): MainActivity, WailsBridge, ReminderScheduler  ││
│  │ AlarmManager → ReminderReceiver → Notification; ActionReceiver → file    ││
│  │ BootReceiver / TimeChange → reschedule plan                              ││
│  └──────────────────────────────────────────────────────────────────────────┘│
└───────────────────────────────┬───────────────────────────────────────────────┘
                                │ sync push/pull, auth, caregiver, catalog
┌───────────────────────────────▼─────────────────── Server (Go) ──────────────┐
│ chi HTTP API ── auth (identities, sessions, providers) ── sync ── caregiver  │
│       │ admin (users, catalog, audit, stats) ── catalog ── care alerts       │
│       ▼                                                                      │
│ PostgreSQL 18: users, identities, sessions, devices, patients, medications, │
│ logs, dose_events, stock_transactions, patient_notes, settings, catalog_*,   │
│ care_links, care_alerts, audit_log, sync_changes, sync_mutations,           │
│ user_sync_state                                                              │
└──────────────▲──────────────────────────────────────────────────────────────┘
               │ cookie httpOnly
       ┌───────┴────────────┐
       │ Admin SPA (Svelte) │  dibuild statis, di-embed di binary server
       └────────────────────┘
```

## 3. Struktur repo (satu Go module)

```
medhabit/
  go.mod                      module github.com/friesipayung/medhabit
  go.work?                    tidak perlu (satu module)
  pkg/
    domain/                   murni: jadwal, occurrence, adherence, stok, id
      schedule.go  occurrence.go  adherence.go  stock.go  ids.go  enums.go
      *_test.go
    contract/                 DTO wire: SyncMutation, SyncChange, SyncResult, Auth*, errors
    syncproto/                key/const protokol sync (entity names, ops, cursor)
  apps/
    mobile/                   Wails v3 app (package main)
      main.go  services.go
      internal/
        store/                SQLite: schema.go, migrate.go, repos
        sync/                 outbox.go, engine.go, pull/push, conflicts
        notify/               plan.go, android.go (//go:build android), stub.go, actions.go
        session/              token store (Android secure storage), HTTP client, auth calls
        app/                  wiring, lifecycle hooks, catch-up missed
      frontend/               SvelteKit SPA (adapter-static, ssr=false)
        src/routes/... ; src/lib/... ; bindings/ (generated, gitignored)
      build/android/          Gradle project Wails (di-commit, dipatch Java-nya)
  services/
    server/
      cmd/api/main.go
      cmd/admin-bootstrap/main.go
      internal/
        config/ auth/ catalog/ sync/ care/ admin/ audit/ transport/http/ worker/
        store/postgres/ (repo + migrations/)
      migrations/           goose SQL (symlink ke store/postgres/migrations)
  apps/
    admin/                    SvelteKit admin (desktop-first, adapter-static)
  scripts/                    dev-api.sh, dev-mobile.sh, dev-admin.sh, migrate, seed-admin
  deploy/                     docker-compose.yml (server + postgres), .env.example
  docs/                       plan/, api/, adr/, design/, issues/
```

Kenapa satu module: `pkg/domain` + `pkg/contract` harus identik di kedua backend. Wails hanya
meng-generate bindings dari `apps/mobile`; server tidak terpengaruh.

## 4. Backend client (embedded)

### 4.1 Lapisan

| Lapisan | Tanggung jawab | Tidak boleh |
|---|---|---|
| `internal/store` | SQLite schema/migrasi, repo; transaksi lokal; outbox ditulis se-transaksi dengan perubahan data | memanggil HTTP atau Android API |
| `pkg/domain` | jadwal → occurrence, occurrence key, adherence, saldo stok, ID deterministik, `report` (struktur laporan dokter) | IO, waktu sistem langsung (terima `now`, `loc`) |
| `internal/report` | render PDF A4 + font tertanam dari struktur report; simpan di cache; dipanggil `ReportService` | mengubah angka/hitungan (pakai domain) |
| `internal/sync` | kompres outbox, push, pull, apply change, deteksi konflik, cursor | aturan bisnis jadwal (pakai domain) |
| `internal/notify` | bangun rencana alarm 30 hari, kirim ke bridge Android, baca file action, catch-up missed | mengikat alarm ke server |
| `internal/session` | login/refresh/logout, token di secure storage, HTTP client ke server | menyimpan token di plaintext/SQLite |
| `services.go` | Wails service: orkestrasi + return tipe stabil untuk frontend | logika domain sendiri |
| `internal/app` | wiring, hook start/resume, ticker harian, urutan catch-up | - |

DB path: `Android.StoragePath()/medhabit.db` di Android; `~/.medhabit/medhabit.db` di
desktop dev; override env `MEDHABIT_DB` untuk test. SQLite mode WAL, `foreign_keys=ON`,
`busy_timeout`, `secure_delete=ON`. Satu koneksi writer (mutex/serialized) + pool read.

Waktu: semua perhitungan tanggal memakai `time.Location` pasien (`patients.timezone`; untuk
profil diri default mengikuti `settings.timezone` akun, default `Asia/Jakarta`). `slot_date` =
tanggal lokal pasien; `scheduled_tz` disimpan per slot.

### 4.2 Service yang diekspos ke Svelte

Nama & signature kira-kira (final saat Fase 3; binding Wails menerima struct di `pkg/contract`):

| Service | Method |
|---|---|
| `AuthService` | `Status()`, `Providers()`, `Login(email, password)`, `Register(displayName, email, password)`, `StartLocal()`, `Logout()`, `ChangePassword(old,new)` |
| `ProfileService` | `Get()`, `Update(input)` (nama, timezone akun), `GetSettings()`, `UpdateSettings(input)` |
| `PatientService` | `List()`, `Get(patientID)`, `CreateManaged(input)` (nama, relasi, tgl lahir, jenis kelamin, timezone), `Update(patientID, input)`, `Archive(patientID)` (hanya profil terkelola) |
| `MedicationService` | `List(patientID, includeArchived)`, `Get(patientID,id)`, `Save(patientID,input)`, `Archive(patientID,id)`, `Restore(patientID,id)`, `Delete(patientID,id)` |
| `DoseService` | `Today(patientID,date)`, `MarkTaken(patientID,slot)`, `MarkSkipped(patientID,slot,reason)`, `Correct(patientID,logID,input)`, `Logs(patientID,from,to)`, `Adherence(patientID,from,to)`, `MissedCatchUp()`, `ExportCSV(patientID,from,to)` |
| `StockService` | `Summary(patientID,medID)`, `Restock(patientID,medID,qty)`, `Adjust(patientID,medID,delta,reason)` |
| `NoteService` | `List(patientID,from,to)`, `Save(patientID,input)`, `Delete(patientID,id)` |
| `ReportService` | `Preview(patientID,from,to,options)`, `ExportPDF(patientID,from,to,options)`, `ReportData(patientID,from,to,options)` |
| `CatalogService` | `Search(query)`, `GetPreset(id)`, `SavePrivate(input)`, `ListPrivate()` |
| `CaregiverService` | `Links()`, `CreateInvite(patientID,role,relation,email?)`, `AcceptInvite(code)`, `UpdateRole(linkID,role)`, `Revoke(linkID)`, `Patients()`, `PatientOverview(patientID)`, `PatientMedications(patientID)`, `PatientLogs(patientID,from,to)`, `PatientNotes(patientID,from,to)`, `SaveCareNote(patientID,input)`, `CareLog(patientID,input)`, `CareSaveMedication(patientID,input)`, `Alerts()`, `PatientReportData(patientID,from,to,options)` |
| `SyncService` | `Status()` (mode, cursor, last sync, pending, last error), `SyncNow()`, `Conflicts()`, `DismissConflict(id)` |
| `NotificationService` | `Status()` (izin notif, exact alarm, plan count, next alarm), `Rebuild()`, `Test()`, `OpenSettings()` |
| `AppService` | `Info()`, `Platform()`, `ShareExport(file)`, `OpenExternal(url)` |

`patientID` selalu eksplisit di service data; frontend menyimpan profil aktif sendiri. Profil diri
(`id = user id`) dan profil terkelola memakai bentuk data yang sama. Catatan pribadi obat
(`notes`, `notes_reminder`) tidak pernah keluar ke caregiver; `patient_notes` dibagi terbatas.

Semua method mengembalikan struct yang bisa di-JSON (binding Wails .js + JSDoc). Frontend tidak
memanggil SQLite/HTTP langsung.

### 4.3 Alur tulis lokal

```
UI → Wails service → tx SQLite:
   1. validasi domain
   2. upsert/append baris lokal (tandai rev lokal / id baru)
   3. enqueue outbox (mutasi; kompres per entity)
   4. tulis change lokal yang perlu (event, stock_tx)
 → rebuild reminder plan (bila jadwal/obat berubah)
 → SyncService mencoba flush (jika online & login)
 → emit event ke UI ("data:changed", "sync:state")
```

### 4.4 Mode lokal (tanpa akun)

- `StartLocal()` membuat akun lokal (`owner_id` UUIDv7) + baris `patients` diri (`id=owner_id`,
  `is_self=true`), `sync_state.mode='local'`. Profil terkelola (anak/lansia) boleh dibuat dan
  dipakai offline; layar caregiver remote terkunci dengan penjelasan.
- Saat `Register`/`Login` pertama: server memberi `user_id`; transaksi lokal mengganti `owner_id`
  semua tabel ke `user_id`, `patients.account_id` dan profil diri (`id` serta `patient_id` data
  diri) ke `user_id`; profil terkelola mempertahankan UUID-nya. Mode=`connected`, lalu outbox
  diisi `upsert` base_rev=0 (parent `patient` sebelum data klinis) untuk semua entity. Server tidak
  memakai `owner_id` dari payload, selalu dari sesi. UUID entity lain dipertahankan.
- `Logout`: hanya bila semua outbox kosong atau user mengonfirmasi taruh data lokal di "profil
  lokal"? Aturan v1: logout menolak bila pending; setelah sync bersih, data lokal dihapus/diarsipkan
  dan app kembali ke layar welcome. (Perlu keputusan UX di Fase 3.)

## 5. Backend server

Paket & tanggung jawab:

| Paket | Tanggung jawab |
|---|---|
| `internal/auth` | password (Argon2id), JWT access, refresh opaque + rotasi + reuse detection, `Provider` registry, route `/auth/*`, `/me` |
| `internal/sync` | `push` (idempotent, validasi, apply per entity, change log), `pull`, changes feed, conflict result |
| `internal/patient` | profil pasien (diri/terkelola), catatan pasien, `report-data` JSON lewat `pkg/domain/report`, izin kepemilikan akun |
| `internal/care` | invite/link per `patient_id`, izin per request (`viewer/helper/manager`), dashboard pasien via domain, tulis atas nama pasien, `care_alerts`, report-data berizin |
| `internal/catalog` | preset publik, cache feed untuk client |
| `internal/admin` | user list/aktivasi, kurasi preset (status transition), stats agregat, audit |
| `internal/transport/http` | chi router, middleware auth (bearer/cookie), rate limit, request ID, envelope error |
| `internal/store/postgres` | pgx pool, repo, migrasi goose (`Npgsql`? tidak - SQL murni) |
| `internal/worker` | v1: belum ada worker wajib. Placeholder untuk email/push/retensi |

Konvensi API ada di `docs/api/api-v3.md`: prefiks `/api/v1`, JSON envelope
`{"data":...} / {"error":{"code","message","details"}}`, semua error punya kode stabil.

### 5.1 Envelope & error kode (minimum)

`VALIDATION`, `UNAUTHENTICATED`, `FORBIDDEN`, `NOT_FOUND`, `CONFLICT`, `RATE_LIMITED`,
`SYNC_CONFLICT`, `SYNC_RETRYABLE`, `INTERNAL`.

### 5.2 Health

`GET /healthz` (proses hidup), `GET /readyz` (cek DB `SELECT 1`). Dipakai deploy & CI.

## 6. Protokol sync

Detail payload di `docs/api/api-v3.md` bagian 3.

### 6.1 Entitas yang disinkronkan

| Entity | Sifat | Konflik |
|---|---|---|
| `medication` (agregate termasuk schedule + times) | mutable, `rev` | `base_rev` tidak cocok → conflict, server menang |
| `catalog_item` (katalog pribadi) | mutable, `rev` | sama |
| `patients` (profil pasien; termasuk terkelola) | mutable, `rev` | sama |
| `patient_note` (catatan keluhan/efek samping/pertanyaan) | mutable, `rev` | sama |
| `settings` | mutable, `rev`, id = user_id | sama |
| `medication_log` | append-only (+ koreksi = supersede) | id sama = duplicate; occurrence aktif lain = duplicate existing |
| `dose_event` (`missed`, `dose_shift`) | append-only | id sama = duplicate |
| `stock_tx` | append-only | id sama = duplicate |
| `care_link` | server → client saja | push ditolak `FORBIDDEN` |
| `care_alert` | server → client (caregiver) | push ditolak |

`catalog_preset` bukan bagian changes feed; endpoint terpisah `GET /catalog/presets?updated_since=`.
`users`, `identities`, `sessions`, `devices` diatur REST (bukan sync).

### 6.2 Push

`POST /api/v1/sync/push`:

```json
{
  "device_id": "019...v7",
  "mutations": [{
    "id": "mutation-uuidv7",
    "entity": "medication",
    "op": "upsert",            // upsert | delete | append | supersede
    "entity_id": "019...v7",
    "base_rev": 3,
    "client_at": "2026-12-22T10:00:00+07:00",
    "payload": { ... }
  }]
}
```

Prosedur server per mutasi (satu transaksi, savepoint):

1. `INSERT INTO sync_mutations(id, user_id, device_id) ON CONFLICT DO NOTHING`. Jika sudah ada →
   kembalikan hasil tersimpan (idempotent, tanpa apply ulang).
2. Validasi entity dikenal, payload valid (`pkg/contract` + `pkg/domain`), kepemilikan.
3. `append`: id sudah ada → `duplicate` (kembalikan row existing). `supersede`: target harus aktif
   milik user; soft-delete target, insert baru; hasil `applied`.
4. `upsert`: `base_rev` harus = `rev` sekarang (atau 0 untuk insert baru). Bukan → `conflict` +
   row terkini. Cocok → `rev++`, tulis baris, catat caller (`self`/`caregiver`).
5. `delete`: seperti upsert + set `deleted_at`.
6. Untuk setiap perubahan yang sukses: `user_sync_state.last_seq++`, insert `sync_changes`.
7. Simpan hasil mutasi (applied/conflict/duplicate) untuk replay idempotent.

Response: `{ "results": [ {"id","status","row":{...}|null,"seq":123|null,"error":...} ] }`.
`status ∈ applied|conflict|duplicate|error`. Error non-konflik (e.g. parent belum ada) →
`error` retryable; client menahan outbox dan mencoba lagi. Urutan outbox per entity dipertahankan
(parent sebelum child).

### 6.3 Pull

`GET /api/v1/sync/pull?since=<seq>&limit=200` →

```json
{ "changes": [ {"seq": 101, "entity": "medication", "entity_id": "...", "op": "upsert",
                "rev": 4, "row": { ...lengkap state setelah perubahan... } } ],
  "next_seq": 101, "has_more": false }
```

- Client menerapkan `changes` dalam satu transaksi lokal, lalu set cursor = `next_seq`.
- `row` berisi state utuh setelah perubahan (termasuk `deleted_at`). Untuk `supersede`, ada dua
  change: delete target dan upsert row baru; client harus menerima keduanya.
- Perubahan yang dibuat sendiri ikut muncul di feed; client yang sudah punya versi itu hanya
  meng-update `rev`/cursor (no-op).
- Urutan ketat per `seq`. Cursor disimpan per user (`sync_state.cursor`).

### 6.4 Aturan resolusi di client

| Keadaan | Aksi |
|---|---|
| push `conflict` (mutable) | terapkan row server ke lokal; buang mutasi outbox entity itu; catat `sync_conflicts` + notifikasi UI "perubahan diganti versi server" |
| push `duplicate` | pakai row server; buang mutasi |
| pull change untuk entity yang masih punya mutasi outbox | server menang (sama seperti conflict), kecuali append-only: coba push ulang (idempotent) |
| pull `delete` untuk entity yang sedang diedit lokal | server menang: edit lokal dibuang, tombstone diterapkan, user dapat pesan |
| `error` retryable | tetap di outbox, backoff 5s→1m→5m, tampilkan status pending |

**Kompres outbox**: `upsert` beruntun untuk entity sama → hanya yang terakhir (pakai `base_rev`
server terakhir yang diketahui). `append` tidak dikompres. `create` lalu `delete` sebelum pernah
terkirim → dua-duanya dibuang. `create` lalu `upsert` → satu insert.

### 6.5 Kapan sync jalan

- App start/resume (jika connected), setelah mutasi lokal (debounce ~1s), manual "Sinkronkan",
  foreground ticker 60s saat layar aktif. Tidak ada long-poll/push di v1.
- Retry exponential backoff; bila offline, tidak error berisik (indikator "Belum tersinkron").

### 6.6 Caregiver menulis ke data pasien

- `helper`: `POST /care/patients/{id}/logs` dan `POST/PATCH /care/patients/{id}/notes` → dilayani
  langsung server (bukan sync pasien). Server menulis baris dengan `source='caregiver'`,
  `recorded_by`, `patient_id` + change log untuk akun pemilik pasien; perangkat pasien menariknya
  via pull.
- `manager`: `POST/PATCH /care/patients/{id}/medications`, `/stock/...`, `/notes` → server `rev++`
  + change.
- Konflik: log pasien & caregiver untuk slot sama → partial unique occurrence index; pemenang =
  yang lebih dulu diterima server; yang kedua mendapat duplicate existing.
- Semua izin dicek per request dari `care_links` status=accepted dan `patient_id`; role dipakai
  pada handler, bukan UI. Non-caregiver mendapat 404 (bukan 403) agar tidak membocorkan pasien.
- Caregiver tidak bisa mengubah `patients` (profil) atau mengundang caregiver; itu hak akun
  pengelola pasien.

## 7. Auth dan kesiapan OIDC

### 7.1 Model

```
users(id, display_name, timezone, role, admin_scope, is_active, ...)
  1 ── n identities(id, user_id, provider, subject, email, email_verified, password_hash?)
  1 ── n sessions(id, user_id, client=mobile|admin, device_id?, refresh_hash, expires_at, rotated_from, revoked_at)
```

- Provider v1: `password` (subject = lowercase email, password_hash Argon2id PHC).
- OIDC nanti: provider = `oidc:<issuer-id>`, subject = `iss` + `|` + `sub`; email ditimpa dari
  claim terverifikasi; password_hash NULL. Satu orang bisa punya beberapa identity.
- `GET /api/v1/auth/providers` (publik) mengembalikan provider aktif:
  `[{"id":"password","type":"password","name":"Email & kata sandi"}]`. Saat OIDC diaktifkan,
  array bertambah `{"id":"oidc:google","type":"oidc","name":"Google","start_url":"/api/v1/auth/oidc/google/start"}`.
- Frontend login merender daftar provider; tombol password = form, tombol oidc = buka
  `start_url` di browser sistem lalu tunggu handoff (polling `POST /auth/oidc/exchange`).
  Kontrak ini ditulis sekarang walau handler OIDC belum ada.

### 7.2 Token

| Token | Bentuk | Umur | Penyimpanan |
|---|---|---|---|
| Access (mobile) | JWT HS256 (`sub`, `sid`, `exp`, `iat`) | 15 menit | memory; boleh secure storage untuk resume |
| Refresh (mobile) | opaque 32 byte base64url | 30 hari, rotasi tiap refresh | `Android.SecureSet("refresh_token", ...)` |
| Admin | cookie `po_admin_access` (JWT) + `po_admin_refresh` httpOnly/Secure/SameSite=Lax | 15m / 7 hari | browser |

- Refresh: hash SHA-256 di `sessions`; rotation membuat session row baru (`rotated_from`).
  Token yang sudah dirotasi dipakai lagi → revoke rantai (pencurian).
- Logout: revoke session. Ganti password: revoke semua sesi user kecuali sesi saat ini (atau semua).
- Argon2id: m=64MiB, t=3, p=2 (sesuai TRD lama; TRD v2 menulis p=4 di AC - pakai p=2? Lihat
  catatan: NFR v2 p=2, AC p=4. Tetapkan **p=2** dan perbaiki AC saat dokumen final; atau ikuti AC
  p=4? Pilih p=2 sesuai NFR/OWASP-ish. Catat di open question.)
- Rate limit: login 5/menit/IP, register 3/jam/email, API umum 120/menit/user; in-memory token bucket
  cukup untuk 1 instance; di belakang proxy percaya `X-Forwarded-For` hanya dari proxy tepercaya.
- Admin bootstrap: CLI `admin-bootstrap --email --password --name --scope`; role admin tidak ada
  endpoint pemberian.

### 7.3 Rencana OIDC (nanti, tidak di v1)

- Server: `oauth2.Config` + `oidc.Provider`; flow Authorization Code + PKCE; callback server
  `/auth/oidc/{provider}/callback`, lalu set handoff code sekali pakai (TTL 2 menit) untuk mobile.
- Mobile: `Android.OpenURL(start_url)`; setelah callback, user kembali ke app (tombol "Selesai"
  atau app polling) → `POST /auth/oidc/exchange` → sesi normal (JWT+refresh).
- Admin: flow redirect biasa dengan cookie sesi.
- Yang harus ada di v1 supaya ini murah: tabel `identities`, registry provider, endpoint providers,
  kolom `provider` di identity + UI login dinamis. Tidak ada dependensi OIDC yang perlu di-import.

## 8. Pasien, caregiver, dan laporan

### 8.1 Profil pasien

- Satu akun memiliki **satu profil diri** (`patients.is_self=true`, `id=user_id`) dan **0..n profil
  terkelola** (anak, orang tua, anggota keluarga lain) dengan `id=UUIDv7`, `account_id=akun
  pengelola`. Semua data klinis membawa `patient_id`.
- Akun pengelola profil terkelola adalah caregiver utama secara implisit (tanpa baris
  `care_links`); ia bisa mengundang akun lain (mis. pasangan/saudara) sebagai viewer/helper/manager.
- Remote caregiver (akun lain) ditautkan ke `patient_id` lewat `care_links`. Satu pasien bisa
  punya beberapa caregiver. Relasi (`child`, `parent`, `spouse`, `sibling`, `friend`, `cadre`,
  `other`) disimpan di `care_links.relation` dan tampil di UI/laporan.
- Akun pengelola bisa mengarsipkan profil terkelola (soft delete); profil diri tidak bisa.

### 8.2 Izin

| Role | Baca | Tulis log | Tulis `patient_notes` | Tulis obat/stok | Catatan pribadi obat/audit |
|---|---|---|---|---|---|
| viewer | ya (ringkasan, obat, log, notes) | tidak | tidak | tidak | tidak |
| helper | ya | ya (taken/late/skipped/koreksi) | ya | tidak | tidak |
| manager | ya | ya | ya | ya (tambah/ubah/arsip obat, jam, restock/koreksi stok) | tidak |

- `medications.notes` dan `notes_reminder` tidak pernah masuk respons caregiver (`projection` di
  server). `patient_notes` adalah catatan yang memang untuk dibagikan.
- Undangan: `POST /care/invites {patient_id, relation, role}` membuat `care_link` status `pending`
  + token QR acak; kode 6 karakter dan token QR dikembalikan ke pengundang untuk dibagikan.
  Keduanya berlaku 15 menit dan sekali pakai. Di UI ada tombol "Bagikan via WhatsApp" berisi teks kode.
- Penerima: login dengan akunnya sendiri, lalu scan QR atau memasukkan 6 kode di mobile
  (`AcceptInvite`). Undangan hanya untuk akun tersinkron.
- Semua endpoint caregiver memverifikasi link `accepted` dan `patient_id` tiap request.
- Dashboard caregiver di mobile: daftar pasien → ringkasan 7/30 hari → obat & status hari ini →
  timeline log → catatan → laporan. Dihitung server dengan `pkg/domain` dari data pasien yang
  sudah tersinkron. Remote caregiver online; pasien terkelola di akun sendiri tetap offline-first.
- Alert: server mengevaluasi `dose_event missed` berturut-turut (default 3) setelah pull/apply, lalu
  membuat `care_alerts` untuk caregiver (in-app). Email/push menyusul; admin melihat job/retry nanti.

### 8.3 Laporan dokter

- `ReportService` (pemilik akun, lokal) dan `GET /care/patients/{id}/report-data` (caregiver)
  memakai builder murni `pkg/domain/report`; renderer PDF hanya di app. Spesifikasi isi:
  `docs/design/laporan-dokter.md`.
- Pembuatan wajib lewat preview + aksi eksplisit; laporan tidak diunggah/dikirim otomatis.
- Viewer boleh melihat/menyimpan report-data; helper/manager sama; catatan pribadi obat dikecualikan
  untuk semua caregiver. `patient_notes` disertakan hanya dengan opsi yang dipilih pengunduh.

### 8.4 Batas tanggung jawab

- Caregiver tidak dapat mengelola profil, mengundang caregiver, mengubah akun, atau melihat audit.
- MedHabit tidak memberi diagnosis/interaksi/penyesuaian dosis; laporan adalah catatan mandiri.

## 9. Notifikasi lokal (Android)

### 9.1 Bentuk rencana alarm

Go membangun rencana (maks 30 hari ke depan) dari jadwal lokal dan mengirim sekali
`application.Android.Notify(<json>)`:

```json
{
  "command": "reminder_plan",
  "generated_at": 1799999999,
  "alarms": [
    { "id": "occ-<hash>", "at_ms": 1790000000000, "slot": {
        "medication_id": "...", "schedule_time_id": "...", "slot_date": "2026-12-23",
        "hour": 7, "minute": 0 },
      "title": "Amoxicillin 500 mg", "body": "Dosis 07:00",
      "actions": [
        { "id": "taken", "label": "Sudah minum" },
        { "id": "snooze", "label": "Tunda 10 mnt", "minutes": 10 }
      ] }
  ]
}
```

Java (`ReminderScheduler`) menyimpan daftar ke SharedPreferences, membatalkan alarm lama, menjadwalkan
**satu** alarm berikutnya (AlarmManager), dan saat alarm jalan menyiapkan alarm berikutnya. Ini
menghindari ratusan alarm terdaftar. Plan 30 hari membuat app yang tidak dibuka berminggu-minggu tetap
ingat; rebuild saat resume menggeser horizon.

### 9.2 Patch host Java (di `build/android`, di-commit)

| File | Isi |
|---|---|
| `WailsBridge.java` | cabang di `postNotification(json)`: `command=reminder_plan` → scheduler; `command=open_exact_alarm_settings` → buka Settings; selain itu perilaku lama |
| `ReminderScheduler.java` | simpan plan, jadwalkan satu alarm berikutnya, `canScheduleExactAlarms()` + fallback, PendingIntent per occurrence |
| `ReminderReceiver.java` | posting notifikasi (channel `doses`, importance high) + tombol aksi; jadwalkan alarm berikutnya |
| `ReminderActionReceiver.java` | `taken` → append baris ke `filesDir/reminder-actions.jsonl`; `snooze` → hitung per occurrence (maks 3), jadwalkan ulang +10 mnt, append baris; update notification |
| `BootReceiver.java` | `BOOT_COMPLETED` → jadwal ulang alarm pertama dari plan |
| `TimeChangeReceiver.java` | `TIME_SET`/`TIMEZONE_CHANGED` → jadwal ulang dari plan (catatan: waktu lokal bisa bergeser; rebuild penuh saat app dibuka) |
| `AndroidManifest.xml` | `POST_NOTIFICATIONS`, `SCHEDULE_EXACT_ALARM`, `RECEIVE_BOOT_COMPLETED`, receiver + intent-filter, channel dibuat runtime |

### 9.3 Sisi Go

- `internal/notify/plan.go`: dari state lokal (meds, settings, dose_reminder_state, log) hasilkan
  alarm untuk occurrence yang belum lewat dan belum ada log, `at` absolut UTC ms; hormati
  `advance_minutes` (0–120, geser maju), jam sunyi (lewati/dorong ke akhir jam sunyi), toleransi.
- `actions.go`: saat app start/resume, baca `reminder-actions.jsonl` (path
  `Android.StoragePath()+"/reminder-actions.jsonl"`), proses baris berurutan (taken → validasi slot
  & `MarkTaken` dengan waktu action; snooze → tambah `dose_reminder_state`), lalu truncate file.
  Baris tidak valid dibuang dengan log.
- Catch-up missed: setiap start/resume, `domain.MissedSlots` untuk jendela sejak `last_catchup_at`
  (default maks 7 hari) → insert `dose_event missed` id deterministik; lalu rebuild plan.
- Izin: `NotificationService.Status()` cek izin via bridge (atau asumsi + permintaan saat
  `Rebuild`), UI menampilkan CTA izin notifikasi & exact alarm.
- Test: unit test untuk plan generator (pure, tanpa Android); integrasi Android diuji manual/adb di
  Fase 5.

### 9.4 Yang tidak dilakukan (v1)

- FCM/server push; ringkasan harian; email; quiet-hours per channel; notification dari server.
- Sinkronisasi langsung dari receiver (Go tidak hidup); semua lewat file.

## 10. Frontend client (mobile)

- SvelteKit + Svelte 5, adapter-static, `ssr=false`, satu app; router berbasis file.
- Layout shell: header ringkas + bottom nav 4 item; breakpoint lebar (tablet/desktop dev) pindah ke
  sidebar (TRD J1). Target sentuh ≥ 44px, kontras WCAG AA, safe-area inset dari
  `application.Screens`/CSS env.
- Halaman (wireframe HTML interaktif satu file per halaman di `docs/design/wireframes/`):
  - `welcome` (pilih akun / mulai tanpa akun / login / register)
  - `login`, `register` (provider-driven, email+password v1)
  - `hari-ini` (today per profil aktif: slot -> taken/skip/snooze, progres hari, alert missed,
    banner pending sync)
  - `pasien` (pemilih/daftar profil; kelola profil diri + terkelola: nama, relasi, tgl lahir,
    jenis kelamin, timezone)
  - `obat` (list, filter, arsip), `obat/[id]` (detail + riwayat + stok), `obat/baru` / edit
    (form bertahap: info → pola frekuensi → jam → stok; template/preset)
  - `riwayat` (kalender/timeline + bagan mingguan, koreksi log)
  - `catatan` (keluhan / efek samping / pertanyaan; siapa penulis)
  - `laporan` (adherence 7/30, obat paling terlewat, export CSV, preview + **Laporan untuk
    dokter** PDF)
  - `pendamping` (tautan, undangan kode + bagikan WA, terima kode, daftar pasien, ringkasan,
    log/obat/catatan pasien sesuai izin, alerts, report-data)
  - `pengaturan` (profil akun, timezone, teks besar, izin notifikasi/exact alarm, sync status,
    logout, mode lokal)
- State: store Svelte 5 (`$state`/`$derived`) + subscribe event Wails `data:changed`,
  `sync:state`. Tanpa data fetching langsung ke server dari Svelte.
- Offline: banner "Offline - perubahan menunggu" + jumlah pending; tidak memblokir aksi.
- Aksesibilitas & bahasa mengikuti `docs/design/prinsip-ui-ux-indonesia.md`: teks dasar ≥16 px,
  tombol ≥48 dp, mode teks besar, status pakai ikon+teks+warna, istilah Indonesia.
- i18n: `id-ID` saja, tapi semua teks lewat objek kamus (siap tambah locale). Format waktu pakai
  locale `id-ID` + timezone user.
- Desain: token shadcn-ish dari wireframe v2 (aksen teal, oklch), komponen di `src/lib/ui`
  (`Button`, `Card`, `Sheet`, `Field`, `Badge`, `Toast`, `EmptyState`, icon inline Lucide).
  Jangan bawa komponen dari app admin; admin punya shell sendiri.

## 11. Frontend admin (desktop-first)

- SvelteKit + adapter-static → `apps/admin/build`, di-embed ke server (`go:embed`) dan dilayani di
  `/admin`; dev Vite port terpisah memanggil API server (CORS di dev saja).
- Auth cookie httpOnly; semua panggilan `/api/v1/admin/*`; 401 → kembali ke login.
- Shell mengikuti referensi console TeamoRouter (stat cards, drawer, tabs, search debounce, toast,
  tema gelap glassy) dan wireframe v2 `pantau-obat/design/admin`.
- Halaman: login, dashboard (stat agregat), users (search/filter, detail, aktif/nonaktif), katalog
  preset (list, detail/editor, draft→published→archived), audit log (filter actor/action/entity),
  notifications/jobs (placeholder sampai worker ada; v1 bisa disembunyikan), stats ringkas.
- Semua aksi tulis menampilkan konfirmasi + alasan (audit reason wajib untuk aksi sensitif).

## 12. Keamanan & privasi

- Password Argon2id; konstan waktu untuk email tidak dikenal (hash dummy).
- Token tidak di localStorage; secure storage Android (EncryptedSharedPreferences) untuk refresh.
- Admin tidak bisa membaca isi obat pasien lewat `/admin/*` (hanya agregat + user metadata); audit
  mencatat semua aksi admin.
- Caregiver: tiap request cek link + role; `medications.notes`/`notes_reminder` privat dan audit
  log tidak pernah keluar ke caregiver (projection di server). `patient_notes` dibagi sesuai izin.
- Laporan dokter: dibuat lokal setelah preview + aksi eksplisit pengguna; tidak ada unggah/kirim
  otomatis; pendamping tidak bisa menyertakan catatan pribadi obat. Data kesehatan adalah data
  pribadi sensitif (UU No. 27/2022 tentang Pelindungan Data Pribadi) - minta persetujuan eksplisit
  sebelum berbagi berkas.
- DB SQLite lokal tidak dienkripsi di v1 (sandbox OS + `secure_delete`); catat sebagai risiko, opsi
  SQLCipher/field encryption nanti.
- `allowBackup` Android: set `false` (data kesehatan) - ubah manifest template.
- HTTPS wajib di produksi; server tidak boleh log nama obat atau payload sync (log hanya entity id +
  ukuran).
- Retensi & hapus akun: v1 minimal `deleted_at` soft delete (30 hari purge) untuk user; script purge
  manual; backup harian Postgres (deploy compose + cron) retensi 30 hari.

## 13. Deployment & CI

- Server: `deploy/docker-compose.yml` (postgres:18, server, volume, env), migrasi saat start atau
  job terpisah; healthcheck `/readyz`. Admin static di-embed server.
- Mobile: GitHub Actions (lihat `wails-v3-android-ci`): pasang GTK dev headers dulu (untuk Wails CLI &
  generate bindings), Go 1.27.x, Node 24, `android-actions/setup-android`, NDK, JDK 21,
  `CI=true`, `wails3 task android:install:deps YES=true`, `build`, `android:compile:go:shared`
  per arch, `android:assemble:apk BIN_DIR=build`, emulator install test, 16KB page alignment flag,
  release APK/AAB. `abiFilters` harus cocok dengan arch yang dibangun.
- Pin Wails `v3.0.0`; jangan pakai `@latest` di CI.
- Dev lokal: `wails3 dev` (desktop Linux/GTK) untuk UI cepat; `wails3 task android:run:device` untuk
  device; `wails3 generate bindings` wajib sebelum `npm run check`.

## 14. Failure mode yang harus ditangani

| Kondisi | Perilaku |
|---|---|
| App dibunuh OS setelah alarm dijadwalkan | alarm tetap jalan (AlarmManager); action ditulis file; dibaca saat app dibuka |
| Force-stop pengguna | alarm hilang; catch-up missed saat app dibuka; beri tahu user di Pengaturan |
| Reboot | BootReceiver jadwal ulang plan |
| Beda timezone setelah ganti | plan dibangun ulang saat app dibuka; alarm lama mungkin bergeser sementara - catat di Pengaturan |
| Offline lama | semua lokal; outbox menumpuk; sync nanti; ui pending count |
| Server down/5xx | sync retry backoff; data lokal tetap |
| Conflict edit obat dua perangkat | server menang; lokal diganti; pesan jelas |
| Caregiver manager edit saat pasien offline | server rev++ ; pasien pull saat online; jika pasien juga edit lokal → conflict |
| Token kedaluwarsa saat offline | tetap bisa pakai lokal; refresh dicoba saat online; bila refresh gagal → re-login, data tidak dihapus |
| SQLite rusak | re-init? minimal export/backup belum v1; log error; pertimbangkan `VACUUM INTO` backup file di Fase 3 |

## 15. Di luar v1

Integrasi SATUSEHAT/FHIR/RME RS, API portal RS, MAR rawat inap, foto resep, FCM/push,
email/telegram, ringkasan harian, impor katalog KFA/BPOM, PWA/web app pasien (selain app), iOS,
enkripsi SQLite, multi-bahasa, sync realtime. Kandidat v1.1: mode Ramadan (jadwal alternatif
sementara), backup lokal, PDF server-side. Lihat Q8/Q9 di `docs/plan/README.md`.
