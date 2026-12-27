# TODO - Integrasi mobile dengan server

Tanggal: 2026-12-26. Status: core sync, UI akun, dan caregiver remote via undangan sudah
selesai. Sisa verifikasi perangkat Android dan sebagian test UI. Bukti pengujian ada di
`docs/issues/sync-e2e.md`. Ringkasan handover ada di `docs/handover/README.md`.

Tujuan: app mobile MedHabit (Wails v3 + SvelteKit) terhubung ke server produksi
`https://medhabit.fhs.my.id`, tetap offline-first. SQLite lokal tetap sumber UI. Server dipakai
untuk akun, sinkronisasi multi device, caregiver, dan laporan.

Acuan: `docs/plan/04-implementation-plan.md` Fase 3 dan Fase 6, `docs/api/api-v3.md`,
`docs/adr/ADR-002-offline-sync.md`, `docs/adr/ADR-003-auth-oidc.md`, `docs/plan/02-architecture.md`.

## Kondisi sekarang

- [x] Server F1-F2 + F7 console admin berjalan di `https://medhabit.fhs.my.id`.
- [x] Endpoint auth, patients, sync push/pull, caregiver, katalog, admin sudah live dan teruji.
- [x] Mobile lokal berjalan: onboarding, profil pasien, obat, stok, dosis, riwayat, catatan.
- [x] APK Android build via GitHub Actions dengan signing key tetap.
- [x] Mobile sudah punya session, token, outbox, sync engine, dan UI akun.
- [x] Settings mobile menampilkan status akun dan sinkronisasi nyata.
- [x] Caregiver remote sudah dihubungkan ke mobile lewat undangan akun pendamping.

## Batas v1

- OIDC, verifikasi email, push/FCM, realtime sync, dan upload PDF tidak dikerjakan di TODO ini.
- Satu perangkat menyimpan satu akun untuk v1. Logout mengosongkan data akun dari perangkat.

## Keputusan sebelum coding

- [x] Tentukan cara config server: konstanta build mobile `https://medhabit.fhs.my.id`, override
      env `MEDHABIT_SERVER_URL` untuk dev/test. Tolak HTTP selain loopback.
- [x] Buat `device_id` UUIDv7 sekali, simpan di tabel `meta`, dipakai di login dan push.
- [x] Tetapkan pengalaman logout: tolak logout bila outbox masih pending, lalu setelah bersih
      kosongkan data akun dan kembali ke mode lokal atau welcome.
- [x] Tetapkan klaim data lokal. Register baru mengunggah semua data lokal. Login ke akun lama
      harus memerlukan konfirmasi karena data server dan data lokal bisa overlap.
- [x] Tetapkan apakah `dose_event` dikirim client. `missed` saat ini dihitung ulang dari jadwal
      dan log. Jika belum perlu audit, tunda `dose_event`.
- [x] Tetapkan siapa pemilik tulis REST owner. Rekomendasi: semua tulis pemilik dari mobile
      lewat `/sync/push`, bukan REST `/patients` atau `/patients/{id}/notes`.

## Temuan server yang perlu diputuskan atau diperbaiki

- [x] Tulis pemilik lewat REST sudah masuk change feed.
      `services/server/internal/auth/service.go` (`register`, `UpdateMe`) membuat atau mengubah
      `patients` dan `settings` tanpa `syncengine.RecordChange`.
      `services/server/internal/patients/service.go` dan `notes.go` juga mengubah data tanpa
      `RecordChange`. Dampaknya perangkat lain tidak menarik perubahan lewat `/sync/pull`.
      Pilih salah satu: mobile memakai sync untuk semua tulis pemilik, atau server menambah
      change log di endpoint REST tersebut.
- [x] `register` sudah membuat profil diri (`id=user_id`) dan baris `settings` (`id=user_id`).
      Klien local-only harus mengambil `GET /patients` dan `GET /me` setelah register atau login
      untuk mendapatkan baris self, rev, dan settings server. Jangan push self patient atau
      settings dengan `base_rev=0` karena keduanya sudah ada di server.
- [x] Endpoint owner `/patients` dan catatan sudah mencatat perubahan ke feed.
- [x] Server membuang `owner_id`, `account_id`, `recorded_by`, `created_by`, `updated_by`, dan
      `received_at` dari snapshot row. Serializer client harus mengabaikan field yang tidak ada.
- [x] `GET /sync/pull` mewajibkan cursor dari `next_seq`. Jangan memakai `seq` tertinggi yang
      dikenal client.

## Fase A - Migrasi SQLite dan outbox

File: `apps/mobile/internal/store/**`, `apps/mobile/internal/app/**`.

- [x] Buat migrasi skema v2 yang additive.
      - Tabel `meta` untuk `device_id`, `mode`, `user_id`, dan metadata sesi lokal.
      - Tabel `sync_state` untuk `user_id`, `cursor`, `last_push_at`, `last_pull_at`, status,
        dan error terakhir.
      - Tabel `sync_outbox`: `id` mutasi, `entity`, `entity_id`, `op`, `base_rev`,
        `payload_json`, `client_at`, `attempts`, `next_attempt_at`, `created_at`.
      - Tabel `sync_conflicts`: `id`, `mutation_id`, `entity`, `entity_id`,
        `server_row_json`, `message`, `resolved_at`.
      - Tambah `patient_notes.rev`, `patient_notes.source`, `patient_notes.recorded_by`.
      - Tambah `medication_logs.scheduled_tz`.
      - Tambah `settings.rev`.
      - Tambah tabel `dose_events` hanya bila keputusan `dose_event` disetujui.
- [x] `settings.id` lokal saat ini `'local'`. Saat klaim akun, remap ke `user_id` dan samakan
      rev dengan baris server.
- [x] Buat helper enqueue yang menulis data dan mutasi outbox dalam satu transaksi SQLite.
      Jangan ada tulis data tanpa outbox saat mode connected.
- [x] Terapkan helper ke semua tulis lokal:
      `Onboard`, `SavePatient`, `DeletePatient`, `SaveSettings`, `SaveMedication`,
      `SetMedicationActive`, `DeleteMedication`, `AddStock`, `RecordDose`, `consumeStock`,
      `SaveNote`, `DeleteNote`.
- [x] Kompres outbox sesuai `docs/plan/02-architecture.md` §6.4:
      upsert beruntun entity sama jadi satu mutasi terakhir, append tidak dikompres, create lalu
      delete sebelum terkirim dibuang.
- [x] Urutkan outbox parent sebelum child: `patient`, `medication`, `medication_log`, `stock_tx`,
      `patient_note`.
- [x] Buat serializer entity ke payload API:
      `patient`, `patient_note`, `medication` termasuk `schedule`, `medication_log`,
      `stock_tx`, `settings`. Cocokkan nama field snake_case dengan `docs/api/api-v3.md`.
- [x] Buat apply hasil pull ke store: upsert, delete, append, supersede, duplicate, dan update
      `rev`, `deleted_at`, `source`, `recorded_by`, `updated_at` dari row server.
- [x] Tambah test migrasi v2 dari DB v1 yang sudah berisi data.

## Fase B - Session dan auth

File baru: `apps/mobile/internal/session/**`. Wiring: `apps/mobile/internal/app/**`,
`apps/mobile/service.go`.

- [x] HTTP client dengan base URL, timeout, envelope `{data}`/`{error}`, dan pemetaan kode error.
- [ ] `GET /api/v1/auth/providers` untuk merender provider login. v1 hanya password.
- [x] `POST /api/v1/auth/register`, `POST /api/v1/auth/login` dengan
      `device:{id,name,platform}`, `POST /api/v1/auth/refresh`, `POST /api/v1/auth/logout`.
- [x] Access JWT disimpan di memori. Refresh token di secure storage Android, fallback file
      mode 600 di desktop dev. Jangan simpan token di SQLite, log, atau chat.
- [x] Refresh otomatis saat 401 sekali. Refresh gagal, reuse, atau logout memaksa sesi lokal
      keluar dan menampilkan pesan.
- [x] `GET /api/v1/me` untuk profil dan settings ringkas. `PATCH /api/v1/me` hanya untuk data
      akun yang tidak perlu change log, atau ganti dengan sync push sesuai keputusan temuan server.
- [x] Method Wails: `AuthStatus`, `Login`, `Register`, `StartLocal`, `Logout`, `SyncNow`.
- [x] Saat app start, baca sesi. Tanpa sesi tetap jalankan mode lokal.
- [x] Saat register, buat akun server lalu jalankan klaim data lokal dalam satu transaksi lokal.
- [x] Saat login, ambil profil dan settings server dulu, tampilkan konfirmasi klaim, lalu
      gabungkan data lokal sesuai keputusan klaim.
- [ ] Test login, register, refresh, reuse, logout, token hilang, server mati, dan kembali online.

## Fase C - Klaim data lokal

- [x] Mode lokal membuat profil diri dengan id sementara. Saat register atau login, ganti id
      profil diri dan semua `patient_id` data diri ke `user_id` server.
- [x] Profil terkelola mempertahankan UUID lokal.
- [x] Dalam satu transaksi: pindahkan `medications`, `medication_logs`, `stock_transactions`,
      `patient_notes`, dan `settings.active_patient_id` ke id baru, lalu hapus row patients lama.
- [x] Setelah `GET /patients`, pakai rev self server sebagai `base_rev` untuk update profil diri.
      Jangan membuat self patient dengan `base_rev=0`.
- [x] Enqueue semua data lokal dengan `base_rev=0` untuk insert data klinis. Untuk self patient
      dan settings yang sudah ada di server, pakai `base_rev=rev` server.
- [x] Push parent `patient` lebih dulu, lalu medication, log, stock, note. Periksa hasil per item.
- [x] Test: data lokal 2 obat, 1 log, 1 stok, 1 catatan, 1 profil anak, lalu register baru.
      Semua entity harus ada di server dengan patient_id yang benar.
- [x] Test: login ke akun yang sudah punya data server tidak menimpa data lokal tanpa
      konfirmasi dan tidak membuat duplikat.

## Fase D - Sync engine

File baru: `apps/mobile/internal/sync/**`.

- [x] `POST /api/v1/sync/push` batch maksimal 100 mutasi, baca hasil per item.
- [x] `GET /api/v1/sync/pull?since=<cursor>&limit=200`, ulangi sampai `has_more=false`.
- [x] Simpan cursor dari `next_seq`, bukan dari seq tertinggi.
- [x] Push hasil `applied`: update rev lokal, tandai mutasi terkirim, catat seq jika perlu.
- [x] Push hasil `conflict`: terapkan row server, buang mutasi entity itu, tulis
      `sync_conflicts`, tampilkan pesan "perubahan diganti versi server".
- [x] Push hasil `duplicate`: terapkan row server, buang mutasi.
- [x] Push hasil `error`: bila retryable, simpan dan backoff 5s, 1m, 5m. Bila
      `VALIDATION` non-retryable, tampilkan konflik yang perlu perhatian, jangan loop.
- [x] Pull: apply semua change dalam satu transaksi lokal. Server menang untuk entity yang
      punya outbox. Append-only dicoba push ulang dengan idempotensi.
- [x] Pull `delete` menerapkan tombstone dan membuang edit lokal, lalu tampilkan pemberitahuan.
- [ ] Terapkan `care_link` dan `care_alert` sebagai data read-only untuk fase caregiver.
- [x] Trigger sync: app start, setelah tulis dengan debounce 1,5 detik, tombol manual, dan
      ticker 60 detik.
- [x] Retry otomatis ketika offline. Jangan menampilkan error berisik. Tampilkan status
      "Belum tersinkron" dan jumlah pending.
- [x] Batas: jangan push saat mode lokal. Jangan pull sebelum klaim akun selesai.
- [ ] Test dengan httptest server asli atau fake yang setia: push, pull, duplicate, conflict,
      supersede, stock negatif ditolak, cursor, pagination, 401 refresh, 429, server down.
- [x] Test integrasi dengan Postgres test dan dua store SQLite untuk dua device.

## Fase E - UI akun dan status sync

File: `apps/mobile/frontend/src/routes/+page.svelte`, `routes/settings/+page.svelte`,
`routes/+layout.svelte`, `lib/state.svelte.ts`, `lib/api.ts`, `lib/components/AppShell.svelte`.

- [x] Welcome: tombol `Masuk`, `Daftar akun`, dan `Mulai tanpa akun`.
- [ ] Form login dan register memakai daftar provider dari server. Email, kata sandi, nama.
      Validasi dan pesan error berbahasa Indonesia.
- [x] Dialog konfirmasi klaim data lokal: jelaskan data akan diunggah ke akun.
- [x] Settings bagian Akun: nama, email, mode, status server, tombol `Sinkronkan sekarang`,
      pending count, terakhir sync, error terakhir, daftar konflik, logout.
- [ ] Banner global saat ada pending atau konflik. Tidak memblokir aksi lokal.
- [x] Sheet atau halaman daftar konflik: entity, waktu, pesan, tombol tutup.
- [x] Ganti teks settings "Tidak ada data yang dikirim ke server" menjadi status nyata.
- [x] Logout menolak bila pending, menampilkan penjelasan, lalu membersihkan data setelah bersih.
- [ ] Pastikan semua halaman mobile tetap responsif 360px, safe area, dan nyaman dengan keyboard.
- [x] Regenerate bindings Wails dan perbarui tipe di `lib/api.ts`.
- [ ] Test UI: mode lokal, login, register, pending, conflict, logout, server mati.

## Fase F - Verifikasi dan bukti

- [x] `go test ./pkg/... ./apps/mobile/... ./services/server/...` hijau.
- [x] `go vet ./...` dan `gofmt -l` bersih.
- [x] `npm run check` dan `npm run build` mobile hijau.
- [x] Test integrasi otomatis: dua store SQLite dan handler server nyata.
- [ ] Smoke live ke `https://medhabit.fhs.my.id` dengan akun sekali pakai. Catat status code
      dan path bukti, tanpa token. Bersihkan user, data, dan sesi smoke.
- [x] Skenario wajib:
      - Device A offline buat obat dan log. Online, push. Device B login dan pull.
      - Dua device edit obat sama. Server menang, device kalah mendapat konflik.
      - Dua device mencatat slot sama. Satu duplicate.
      - Koreksi log supersede tersinkron.
      - Local-only register dan klaim data. ID sama, profil diri remap.
      - Profil terkelola anak tersinkron dengan patient_id tetap.
      - Logout ditolak saat pending, lalu berhasil setelah sync.
      - Akun B tidak bisa membaca data akun A.
- [ ] Test Android: airplane mode, buat data, nyalakan, sync. Restart app, sesi tetap ada.
      Cabut refresh token, app meminta login ulang.
- [x] Catat hasil di `docs/issues/sync-e2e.md`.

## Fase G - Setelah core sync

- [ ] Caregiver: undangan, accept, daftar pasien, overview, izin viewer/helper/manager, alerts.
- [ ] Katalog preset: `GET /catalog/presets`, cache read-only, integrasi ke form obat.
- [ ] Laporan dokter memakai data lokal atau `report-data` caregiver.
- [ ] Update `docs/api/api-v3.md` bila ada perubahan kontrak.
- [x] Update README: status server, status app, cara login, cara sync.
