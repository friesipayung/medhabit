# 03 — Data model

Satu model logis, dua fisik: PostgreSQL di server, SQLite di client. Nama tabel & kolom dibuat
konsisten. Semua ID entity = **UUIDv7** (kecuali ID event deterministik, lihat §6).
Encoding JSON: **snake_case** di API, sync, dan binding Wails.

## 1. Enum

| Enum | Nilai |
|---|---|
| `user_role` | `user`, `admin` |
| `admin_scope` | `users`, `catalog`, `notifications`, `reports` (NULL = penuh) |
| `care_role` | `viewer`, `helper`, `manager` |
| `care_status` | `pending`, `accepted`, `rejected`, `revoked`, `expired` |
| `meal_relation` | `before_meal`, `after_meal`, `with_meal`, `not_related` |
| `pattern` | `daily`, `interval`, `weekly`, `monthly_cycle`, `prn` |
| `time_label` | `morning`, `afternoon`, `evening`, `dawn`, `other` |
| `log_status` | `taken`, `late`, `skipped` (snooze bukan log) |
| `log_source` | `self`, `caregiver` |
| `dose_event_kind` | `missed`, `dose_shift` |
| `stock_kind` | `dose`, `restock`, `adjust`, `expire` |
| `preset_status` | `draft`, `published`, `archived` |
| `sync_op` | `upsert`, `delete`, `append`, `supersede` |
| `sync_entity` | `medication`, `medication_log`, `dose_event`, `stock_tx`, `catalog_item`, `settings`, `care_link`, `care_alert` |

## 2. Agregate `medication` + `schedule`

Satu obat = satu baris `medications` dengan `schedule` JSONB. Alasan: satu unit LWW (`rev` tunggal),
tidak ada schedule yatim, validasi memakai `pkg/domain` yang sama di client & server. (ADR-005)

`schedule` shape:

```json
{
  "pattern": "daily",
  "schedule_timezone": "Asia/Jakarta",
  "tolerance_minutes": 60,
  "start_time": "00:00",
  "times_per_day": 3,
  "interval_hours": 0,
  "interval_min_hours": 0,
  "days_of_week": 0,
  "cycle_intake_days": 0,
  "cycle_pause_days": 0,
  "cycle_anchor": "",
  "cycle_anchor_dom": 0,
  "prn_max_per_day": 0,
  "times": [
    { "id": "uuidv7", "hour": 7, "minute": 0, "label": "morning", "weekdays": 127,
      "dose_override": "", "sort_order": 0 }
  ]
}
```

Aturan validasi (`pkg/domain`):

- `daily`: `times_per_day` 1–24, `len(times)` = `times_per_day`; jam unik.
- `interval`: `interval_hours` 1–168, `len(times)` ≥ 1 (jam pertama mulai; jam lain diturunkan
  searah interval, `times` hanya berisi jam anchor).
- `weekly`: `days_of_week` bitmask 1..127 (Senin=1…Minggu=64), `len(times)` ≥ 1.
- `monthly_cycle`: `cycle_intake_days` 1–365, `cycle_pause_days` 0–365, anchor valid
  (`from_start` | `dom` + `cycle_anchor_dom` 1–31 | `end_of_month`), `len(times)` ≥ 1.
- `prn`: tidak wajib `times`; `prn_max_per_day` 0–24.
- `start_date` wajib ≤ `end_date` (bila ada). `start_time` valid.
- `tolerance_minutes` 0–120. `label` valid. `time_local` unik per (med, jam, weekdays).

## 3. Tabel server (PostgreSQL 18)

Kolom `owner_id` selalu dari sesi, tidak pernah dari payload.

### 3.1 Identitas & sesi

**users**
`id uuid pk`, `display_name text`, `timezone text default 'Asia/Jakarta'`,
`role user_role default 'user'`, `admin_scope text[] null`, `admin_granted_at`, `admin_granted_by`,
`is_active bool default true`, `last_login_at`, `created_at`, `updated_at`, `deleted_at`.
CHECK: `admin_scope IS NULL OR admin_scope <@ ARRAY['users','catalog','notifications','reports']`;
`role='admin' OR admin_scope IS NULL`.

**identities**
`id uuid pk`, `user_id uuid fk`, `provider text` (`'password'` | `'oidc:<issuer>'`),
`subject text`, `email citext`, `email_verified bool`, `password_hash text null` (hanya password),
`created_at`, `updated_at`.
UNIQUE `(provider, subject)`; UNIQUE `(provider, email)`; index `(user_id)`.

**sessions**
`id uuid pk`, `user_id`, `client text` (`mobile`|`admin`), `device_id uuid null`,
`refresh_hash bytea/text unique`, `refresh_expires_at`, `rotated_from uuid null`, `revoked_at`,
`created_at`, `last_used_at`.
Index `(user_id, revoked_at)`, `(refresh_hash)`.

**devices**
`id uuid pk` (dari client), `user_id`, `name text`, `platform text`, `last_seen_at`, `created_at`.
UNIQUE `(user_id, id)`.

**rate_limit** (opsional kalau in-memory tidak cukup) — tidak wajib v1.

### 3.2 Data pengguna (disinkronkan)

**medications**
`id uuid pk`, `owner_id uuid fk`, `name text`, `dose_value numeric(12,3) > 0`, `dose_unit text`,
`strength_note text`, `route text`, `dosage_form text`, `meal_relation meal_relation`,
`as_needed bool`, `must_finish bool`, `start_date date`, `start_time time`, `end_date date null`,
`notes text`, `notes_reminder text`, `color_tag text`, `qty_per_dose numeric(12,3) default 1`,
`refill_threshold_qty numeric(12,3) null`, `refill_reminder bool default false`,
`is_active bool default true`, `schedule jsonb not null`, `rev int not null default 1`,
`created_by uuid`, `updated_by uuid`,
`created_at`, `updated_at`, `deleted_at`.
UNIQUE parsial: `(owner_id, lower(name), dose_value, dose_unit)` WHERE `deleted_at IS NULL`.
Index `(owner_id, deleted_at)`, `(owner_id, is_active)`.
CHECK: `schedule` divalidasi di Go (`domain.ValidateSchedule`), bukan CHECK SQL.

**medication_logs** (append-only; koreksi = supersede)
`id uuid pk`, `owner_id`, `medication_id`, `schedule_time_id uuid null` (null = PRN),
`slot_date date null`, `scheduled_hour smallint null`, `scheduled_minute smallint null`,
`scheduled_tz text null`, `scheduled_at timestamptz null`,
`status log_status`, `taken_at timestamptz null`, `skipped_reason text null`, `note text null`,
`source log_source default 'self'`, `recorded_by uuid`, `supersedes_id uuid null`,
`created_at`, `updated_at`, `received_at timestamptz default now()`, `deleted_at`.
UNIQUE parsial: `(medication_id, schedule_time_id, slot_date, scheduled_hour, scheduled_minute)`
WHERE `deleted_at IS NULL AND schedule_time_id IS NOT NULL` (occurrence key).
Index `(owner_id, slot_date)`, `(medication_id, taken_at)`.

Waktu logis klien (`taken_at`, `created_at`) **tidak** ditimpa waktu terima server; `received_at`
hanya audit kapan server menerima. Aturan sama untuk `dose_events` dan `stock_transactions`
(tambahkan `received_at timestamptz default now()` di kedua tabel).

**dose_events**
`id uuid pk`, `owner_id`, `medication_id`, `schedule_time_id null`, `slot_date date`,
`kind dose_event_kind`, `event_key text`, `payload jsonb`, `created_at`,
`received_at timestamptz default now()`.
UNIQUE `(event_key)`. `event_key` contoh: `missed|med|timeid|2026-12-22|07|00`;
`dose_shift|med|rev|...`.

**stock_transactions**
`id uuid pk`, `owner_id`, `medication_id`, `kind stock_kind`, `delta numeric(12,3)`,
`reason text null`, `occurred_at timestamptz`, `source log_source`, `recorded_by uuid`,
`created_at`, `received_at timestamptz default now()`.
Saldo tidak disimpan; `current_qty = SUM(delta)` per medication. Index `(medication_id, occurred_at)`.

**settings** (per user, 1 baris)
`id uuid pk` (= user_id), `timezone text`, `quiet_start time null`, `quiet_end time null`,
`advance_minutes int default 0`, `snooze_minutes jsonb default [5,10,30]`,
`refill_reminder bool default true`, `payload jsonb`, `rev int`, `updated_at`.

**catalog_items** (katalog pribadi user, disinkronkan)
`id uuid pk`, `owner_id`, `name text`, `generic_name text`, `dose_value`, `dose_unit`, `route`,
`dosage_form`, `strength_note`, `default_schedule jsonb null`, `rev int`, `created_at`,
`updated_at`, `deleted_at`.
UNIQUE parsial `(owner_id, lower(name))` WHERE `deleted_at IS NULL`.

**catalog_presets** (global, admin)
`id uuid pk`, `status preset_status`, `name`, `generic_name`, `rxterm`, `atc`, `dose_value`,
`dose_unit`, `route`, `dosage_form`, `strength_note`, `default_schedule jsonb null`, `extra_meta jsonb`,
`created_by`, `updated_by`, `created_at`, `updated_at`, `published_at`, `archived_at`.
Index `(status, updated_at)`. Search: trigram/ILIKE (v1 cukup `ILIKE`).

### 3.3 Caregiver & alert

**care_links**
`id uuid pk`, `owner_id` (pasien), `caregiver_id uuid null` (null sebelum accept),
`invite_email citext null`, `relation text`, `role care_role default 'viewer'`,
`status care_status default 'pending'`, `invited_by uuid`, `invite_token_hash text null`,
`invite_expires_at timestamptz null`, `decided_at null`, `created_at`, `updated_at`, `deleted_at`.
UNIQUE parsial: satu relasi aktif per pasangan `(owner_id, caregiver_id)` WHERE status='accepted';
satu undangan pending per `(owner_id, lower(invite_email))`; UNIQUE `invite_token_hash`.
CHECK `caregiver_id IS NULL OR owner_id <> caregiver_id`.
Setiap perubahan `care_link` ditulis ke `sync_changes` milik **pasien dan caregiver** (read mirror
di kedua perangkat).

**care_alerts**
`id uuid pk`, `owner_id` (pasien), `care_link_id`, `caregiver_id`, `kind text` (`missed_streak`),
`payload jsonb` (jumlah, med ids), `created_at`, `read_at timestamptz null`.
Index `(caregiver_id, read_at)`.

### 3.4 Audit & sync

**audit_logs**
`id uuid pk`, `actor_id uuid`, `actor_role text` (disalin saat aksi), `action text`,
`entity_type text`, `entity_id uuid null`, `patient_id uuid null` (bila relevan), `reason text null`,
`before_state jsonb null`, `after_state jsonb null`, `created_at`.
Index `(actor_id, created_at)`, `(patient_id, created_at)`.

**user_sync_state**
`user_id uuid pk`, `last_seq bigint not null default 0`.

**sync_changes**
`user_id uuid`, `seq bigint`, `entity sync_entity`, `entity_id uuid`, `op sync_op`, `rev int null`,
`row jsonb not null`, `created_at`. PK `(user_id, seq)`. Index `(user_id, seq)`.
Retensi: partisi/trim > 90 hari opsional (v1 belum).

**sync_mutations**
`id uuid pk` (client mutation id), `user_id`, `device_id`, `result jsonb`, `created_at`.
Untuk idempotensi replay. Index `(created_at)` untuk prune.

**migrations**: goose, folder `services/server/migrations`.

## 4. Tabel SQLite client

Cermin data yang di-sync + tabel lokal. Kolom owner_id disesuaikan saat klaim akun.

**meta** — `key text pk`, `value text` (mode, owner_id, device_id, last_catchup_at, last_sync_at).

**settings** — sama seperti server (id=owner_id).

**medications**, **medication_logs**, **dose_events**, **stock_transactions**, **catalog_items** —
kolom sama seperti server (tanpa constraint FK ketat lintas sync; tetap aktifkan FK lokal), JSON
`schedule` disimpan TEXT. Tambahan: `local_dirty int default 0` tidak perlu — keberadaan outbox =
kotor.

**catalog_presets_cache** — `id text pk`, `status text`, `row text json`, `updated_at text`.
Sumber: bundled seed JSON (v1, supaya katalog jalan offline) + feed server.

**care_links_cache** — `id text pk`, `owner_id`, `caregiver_id`, `invite_email`, `relation`, `role`,
`status`, `created_at`, `updated_at`, `row json`. Read-only mirror; perubahan lewat REST.

**care_alerts_cache** — `id text pk`, `kind`, `payload json`, `created_at`, `read_at`.

**outbox**
`id text pk` (mutation uuid), `entity text`, `op text`, `entity_id text`, `base_rev int`,
`payload text` (json), `client_at text`, `attempts int default 0`, `next_retry_at text null`,
`last_error text null`, `created_at text`. Index `(entity, entity_id)`, `(next_retry_at)`.

**sync_state** — `user_id text pk`, `cursor int`, `last_pull_at`, `last_push_at`, `last_error`.

**sync_conflicts** — `id text pk`, `entity`, `entity_id`, `local_payload text`, `server_row text`,
`reason text`, `created_at`, `dismissed_at null`.

**dose_reminder_state** — `occurrence_key text pk`, `medication_id`, `schedule_time_id`,
`slot_date`, `scheduled_hour int`, `scheduled_minute int`, `snooze_count int default 0`,
`last_action_at text`.

**Index lokal penting**
- `medication_logs` UNIQUE occurrence aktif (partial).
- `dose_events` UNIQUE `event_key`.
- `outbox` index entity/entity_id untuk kompres.

## 5. Perhitungan (bukan tabel)

- **Occurrence** dihasilkan `domain.Occurrences(schedule, med dates, from, to, loc) []Slot` sebagai
  fungsi murni. Tidak ada tabel slot.
- **Occurrence key** = `<medication_id>|<schedule_time_id>|<slot_date>|<hour>|<minute>`.
- **Adherence(range)** = f(occurrences, logs): dosis terjadwal dibanding taken+late; skipped &
  missed dihitung tidak patuh; pending (masa depan) tidak dihitung; hari dalam jeda siklus/ di luar
  rentang terapi tidak dihitung; PRN tidak masuk adherence tetap. Rumus detail ditulis di
  `pkg/domain/adherence.go` + test.
- **Status nanti** (dosis lewat jam tanpa log) → `missed` event, deterministik. Batas "lewat" =
  scheduled + tolerance_minutes.
- **Stok** = SUM(`stock_transactions.delta`); restock menambah; `dose` mengurangi `qty_per_dose`.
  Saldo tidak boleh negatif → validasi domain sebelum append; server menolak append yang membuat
  saldo negatif (hitung ulang dalam transaksi).

## 6. ID deterministik

- Semua entity baru: UUIDv7 (sortable waktu), dibuat di client.
- Event turunan (missed, dose_shift) memakai UUIDv5 dengan namespace tetap:
  `uuidv5(NAMESPACE, "missed|<medication_id>|<schedule_time_id>|<slot_date>|<hh>|<mm>")`.
  Client dan server menghitung hal yang sama → idempotent satu baris.
- Mutation id outbox = UUIDv7.

## 7. Data yang tidak disinkronkan

| Data | Tempat |
|---|---|
| `users`, `identities`, `sessions`, `devices` | server; client simpan profil + token |
| `care_links`, `care_alerts`, katalog preset | server; client cache read-only |
| audit, sync_mutations | server |
| `outbox`, `sync_state`, `dose_reminder_state`, `meta` | client |
| file action notifikasi | menjadi baris `medication_log`/state setelah diproses |

## 8. Skema migrasi awal (urutan)

Server (goose):
1. `00001_extensions` — citext, pgcrypto? (UUIDv7 dibuat Go, bukan DB; cukup citext).
2. `00002_users_identities_sessions`
3. `00003_catalog_presets`
4. `00004_medications_settings`
5. `00005_logs_events_stock`
6. `00006_catalog_items`
7. `00007_care_links_alerts`
8. `00008_audit`
9. `00009_sync`

Client (SQLite): satu file `schema_v1.sql` + mekanisme `PRAGMA user_version` / tabel `meta`.
