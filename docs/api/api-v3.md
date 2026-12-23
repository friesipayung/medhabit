# API v3 — kontrak

Base: `/api/v1`. JSON, snake_case. Envelope sukses `{"data": ...}`, error
`{"error": {"code": "...", "message": "...", "details": {...}}}`.
Auth mobile: `Authorization: Bearer <access-jwt>`. Auth admin: cookie `po_admin_access`.
Semua waktu ISO-8601 dengan offset (`2026-12-22T10:00:00+07:00`).

Kode error: `VALIDATION`, `UNAUTHENTICATED`, `FORBIDDEN`, `NOT_FOUND`, `CONFLICT`,
`RATE_LIMITED`, `SYNC_CONFLICT`, `SYNC_RETRYABLE`, `INTERNAL`.

## 1. Health

- `GET /healthz` → `{"data":{"status":"ok"}}`
- `GET /readyz` → `{"data":{"status":"ready","database":"ok"}}` atau 503.

## 2. Auth & akun

| Method | Path | Auth | Isi |
|---|---|---|---|
| POST | `/auth/register` | — | `{display_name, email, password}` → 201 `{user, access_token, refresh_token, expires_in}` |
| POST | `/auth/login` | — | `{email, password, device:{id,name,platform}}` → `{user, access_token, refresh_token, expires_in}` |
| POST | `/auth/refresh` | — | `{refresh_token}` → token baru (rotasi); 401 bila reuse/kedaluwarsa |
| POST | `/auth/logout` | bearer/refresh | `{refresh_token}` → 204 |
| GET | `/auth/providers` | — | `[{id,type,name,start_url?}]` |
| GET | `/me` | bearer | user + settings ringkas |
| PATCH | `/me` | bearer | `{display_name?, timezone?}` |
| POST | `/me/password` | bearer | `{current_password, new_password}` → revoke sesi lain |

Aturan: password minimal 8 karakter; email divalidasi & disimpan citext; login gagal selalu
`UNAUTHENTICATED` dengan pesan generik; register email duplikat `CONFLICT`.
Rate limit: login 5/menit/IP, register 3/jam/email, API umum 120/menit/user.
`auth/providers` v1: `[{"id":"password","type":"password","name":"Email & kata sandi"}]`.
Provider OIDC nanti menambah entri `{"id":"oidc:<x>","type":"oidc","start_url":"/api/v1/auth/oidc/<x>/start"}`.

## 3. Sync

### 3.1 Push

`POST /sync/push` — bearer. Maks 100 mutasi per request.

```json
{
  "device_id": "0190...",
  "mutations": [{
    "id": "m-0190...",
    "entity": "medication",
    "op": "upsert",
    "entity_id": "0190...",
    "base_rev": 2,
    "client_at": "2026-12-22T09:00:00+07:00",
    "payload": { "name": "Amoxicillin", "dose_value": 500, "dose_unit": "mg",
                 "route": "oral", "start_date": "2026-12-20", "start_time": "00:00",
                 "schedule": { "pattern": "daily", "times_per_day": 3,
                   "schedule_timezone": "Asia/Jakarta", "tolerance_minutes": 60,
                   "times": [
                     {"id":"t1","hour":7,"minute":0,"label":"morning","weekdays":127},
                     {"id":"t2","hour":13,"minute":0,"label":"afternoon","weekdays":127},
                     {"id":"t3","hour":19,"minute":0,"label":"evening","weekdays":127}
                   ] } }
  }]
}
```

`op`:
- `upsert` — mutable entity (medication, catalog_item, settings). Insert bila `base_rev=0` dan
  belum ada; update bila `base_rev = rev` sekarang.
- `delete` — soft delete, syarat rev sama.
- `append` — log, dose_event, stock_tx (id unik; sudah ada → duplicate).
- `supersede` — khusus `medication_log` koreksi: payload berisi log baru dengan `supersedes_id`;
  server soft-delete target + insert baru dalam satu transaksi.

Response 200:

```json
{ "data": { "results": [
  {"id":"m-...","status":"applied","row":{...},"seq":101},
  {"id":"m-...","status":"conflict","row":{...rev terbaru...},"seq":null,
   "error":{"code":"SYNC_CONFLICT","message":"rev basi"}},
  {"id":"m-...","status":"duplicate","row":{...existing...},"seq":null},
  {"id":"m-...","status":"error","row":null,
   "error":{"code":"SYNC_RETRYABLE","message":"parent belum ada"}}
] } }
```

- `applied` | `conflict` | `duplicate` | `error`.
- Replay mutation id yang sama → hasil tersimpan, tanpa apply ulang.
- Payload tidak memuat `owner_id`; server selalu memakai user dari token.

### 3.2 Pull

`GET /sync/pull?since=0&limit=200` — bearer. `since` = seq terakhir yang sudah dimiliki client.

```json
{ "data": {
  "changes": [
    {"seq": 101, "entity": "medication", "entity_id": "0190...", "op": "upsert",
     "rev": 3, "row": { ...state lengkap... }},
    {"seq": 102, "entity": "medication_log", "entity_id": "0190...", "op": "append",
     "rev": null, "row": { ... }}
  ],
  "next_seq": 102,
  "has_more": false
}}
```

- Urut ketat `seq`. `limit` default 200, maks 500. `row` = snapshot penuh; untuk delete, `row`
  menyertakan `deleted_at`.
- `supersede` menghasilkan dua change: delete target lalu append row baru.
- Client wajib memakai `next_seq` (bukan `seq` tertinggi yang dia kenali).

### 3.3 Entity & field

Lihat `03-data-model.md`. Contoh payload entity:

`medication` — semua kolom medications (03 §3.2) termasuk `schedule`. `rev` dan timestamp diisi
server, client tidak mengirim `rev`/`created_at`/`updated_at`/`deleted_at` (kecuali delete
mengirim `base_rev`).

`medication_log` (append) — `{medication_id, schedule_time_id?, slot_date, scheduled_hour,
scheduled_minute, scheduled_tz, scheduled_at?, status, taken_at?, skipped_reason?, note?,
source?, recorded_by?, created_at}`. ID = mutation entity_id. Server mengisi `owner_id`,
`created_at` jika kosong. Untuk `supersede`, `payload.supersedes_id` wajib.

`dose_event` (append) — `{medication_id, schedule_time_id?, slot_date, kind, event_key, payload}`.
ID deterministik (`uuidv5`) bila dibuat client.

`stock_tx` (append) — `{medication_id, kind, delta, reason?, occurred_at}`. Server menolak (error
non-retryable `VALIDATION`) bila saldo jadi negatif.

`catalog_item` — mirip medication tanpa log; `{name, generic_name, dose_value, dose_unit, route,
dosage_form, strength_note, default_schedule?}`.

`settings` — `{timezone, quiet_start?, quiet_end?, advance_minutes, snooze_minutes, refill_reminder,
payload}`. `entity_id` = user id; server memaksa id = user id.

`care_link` / `care_alert` — hanya muncul di pull; push → `FORBIDDEN`.

### 3.4 Kode response

- 200 walau ada result `conflict`/`duplicate`/`error` per mutasi (status per item).
- 401 token invalid; 400 payload batch invalid; 409 tidak dipakai di sync (konflik = field status).

## 4. Caregiver

| Method | Path | Izin | Isi |
|---|---|---|---|
| POST | `/care/invites` | pasien (semua user) | `{email?, relation, role}` → `{id, code, expires_at}` |
| GET | `/care/invites` | semua | undangan keluar (pasien) + masuk (calon caregiver) |
| POST | `/care/invites/{code}/accept` | calon caregiver | → link accepted |
| POST | `/care/invites/{code}/reject` | calon caregiver | → rejected |
| GET | `/care/links` | semua | links milik/terkait user |
| PATCH | `/care/links/{id}` | pasien | `{role}` (viewer/helper/manager) |
| DELETE | `/care/links/{id}` | pasien | revoke |
| GET | `/care/patients` | caregiver | daftar pasien (ringkasan 7/30 hari) |
| GET | `/care/patients/{id}/overview?range=7d|30d` | caregiver | adherence + status hari ini |
| GET | `/care/patients/{id}/medications` | caregiver | daftar obat (tanpa notes pribadi? — notes disembunyikan) |
| GET | `/care/patients/{id}/logs?from&to` | caregiver | timeline log |
| POST | `/care/patients/{id}/logs` | helper, manager | `{medication_id, schedule_time_id?, slot_date, hour?, minute?, status, taken_at?, skipped_reason?, note?, supersedes_id?}` |
| POST | `/care/patients/{id}/medications` | manager | payload medication (sama sync) → rev++ + change |
| PATCH | `/care/patients/{id}/medications/{medId}` | manager | payload medication + `base_rev` |
| POST | `/care/patients/{id}/stock` | manager | `{medication_id, kind: restock|adjust|expire, delta, reason}` |
| GET | `/care/alerts?unread=1` | caregiver | `care_alerts` |
| POST | `/care/alerts/{id}/read` | caregiver | mark read |

Matriks izin final di test; viewer → 403 untuk semua tulis; non-caregiver → 404 (bukan 403, agar
tidak membocorkan keberadaan pasien). `notes` dan `notes_reminder` pasien tidak dikembalikan ke
caregiver pada endpoint `/care/patients/{id}/medications` (projection).

## 5. Katalog

- `GET /catalog/presets?updated_since=<iso>` — publik/login? (perlu login) → daftar preset
  `status=published` yang berubah setelah waktu tsb (cache client).
- `GET /catalog/presets/{id}` — detail published.
- Pencarian preset di client memakai cache; server bisa `?q=` untuk admin.

## 6. Admin (cookie)

Login: `POST /admin/login {email,password}` → set cookie httpOnly `po_admin_access` +
`po_admin_refresh`; `POST /admin/logout`.
Semua endpoint di bawah butuh `role=admin` + scope cocok (403 bila tidak; `admin_scope NULL` = penuh).

| Method | Path | Scope | Isi |
|---|---|---|---|
| GET | `/admin/stats` | reports | `{users_total, users_active, medications_active, sync_pending?}` agregat saja |
| GET | `/admin/users?search&status&role&page` | users | daftar user (tanpa isi obat) |
| GET | `/admin/users/{id}` | users | detail user + identity ringkas |
| PATCH | `/admin/users/{id}` | users | `{is_active, reason}` → audit |
| GET | `/admin/catalog/presets?status&q&page` | catalog | list |
| POST | `/admin/catalog/presets` | catalog | buat draft |
| PATCH | `/admin/catalog/presets/{id}` | catalog | ubah draft/published (reason) |
| POST | `/admin/catalog/presets/{id}/publish` | catalog | draft→published |
| POST | `/admin/catalog/presets/{id}/archive` | catalog | →archived |
| GET | `/admin/audit?actor&action&entity&from&to` | reports/users | audit log |
| GET | `/admin/jobs` | notifications | placeholder (v1 kosong atau belum ada) |

Admin tidak punya endpoint untuk membaca `medications`/`medication_logs` individual. Semua aksi
tulis admin wajib `reason` dan menulis audit (`actor_role` disalin saat aksi).

## 7. Contoh alur (untuk test live)

```bash
B=http://localhost:8080/api/v1
# register
curl -s -X POST $B/auth/register -H 'content-type: application/json' \
  -d '{"display_name":"Budi","email":"budi@example.com","password":"rahasia123"}'
# login
TOKEN=$(curl -s -X POST $B/auth/login -H 'content-type: application/json' \
  -d '{"email":"budi@example.com","password":"rahasia123"}' | jq -r .data.access_token)
# push medication
curl -s -X POST $B/sync/push -H "authorization: Bearer $TOKEN" -H 'content-type: application/json' \
  -d '{"device_id":"dev-1","mutations":[{"id":"m-1","entity":"medication","op":"upsert","entity_id":"med-1","base_rev":0,"client_at":"2026-12-22T09:00:00+07:00","payload":{...}}]}'
# pull
curl -s "$B/sync/pull?since=0&limit=200" -H "authorization: Bearer $TOKEN"
```
