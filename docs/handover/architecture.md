# Arsitektur MedHabit

Dokumen ini merangkum bentuk sistem yang berjalan. Detail keputusan ada di
`docs/plan/02-architecture.md` dan `docs/adr/`.

## Stack

| Area | Teknologi |
|---|---|
| Bahasa | Go 1.26.4 |
| Mobile | Wails v3.1.0, Svelte 5, SvelteKit SPA, SQLite `modernc.org/sqlite` |
| Server | Go, chi v5, pgx v5, PostgreSQL 18 |
| Admin | SvelteKit static, di-embed di binary server, disajikan di `/admin` |
| Auth | Email dan password, Argon2id, access JWT 15 menit, refresh token opaque 30 hari |
| Sync | Outbox push, per-user `seq` pull, LWW `rev` untuk data mutable |
| Migrasi | goose, migrasi server terakhir 12 |
| CI | GitHub Actions untuk APK Android |

## Komponen

### Mobile

- `apps/mobile` berisi host Wails, service Go, store SQLite, session, sync, dan care client.
- `apps/mobile/frontend` berisi SPA SvelteKit. SQLite lokal adalah sumber kebenaran UI.
- Mode lokal tetap bisa dipakai tanpa akun. Saat register atau login, data lokal bisa
  diklaim ke akun.
- Tulis lokal masuk outbox. Sync berjalan saat app start, setelah tulis dengan debounce,
  lewat tombol manual, dan ticker 60 detik.
- Remote caregiver memakai data server. Data pasien remote tidak ditulis ke SQLite pasien
  lokal.

### Server

- `services/server/cmd/api` adalah entry point API.
- `services/server/internal/httpapi` berisi routing dan handler.
- `services/server/internal/auth`, `patients`, `care`, `catalog`, `syncengine`, `admin`
  memisahkan domain utama.
- `services/server/migrations` berisi migrasi goose.
- `services/server/internal/httpapi/adminui` menyimpan hasil build UI admin yang di-embed.
- Endpoint health ada di `/healthz` dan `/readyz`. API berada di `/api/v1`.

### Console admin

- Source di `apps/admin`.
- Build static disalin ke `services/server/internal/httpapi/adminui/dist` lewat
  `./scripts/build-admin.sh`.
- Binary server menyajikan console di `/admin` dengan fallback SPA.

## Alur data utama

### Simpan data di mobile

1. UI memanggil service Go di `apps/mobile/service.go`.
2. Service menulis SQLite lokal.
3. Jika mode connected, perubahan masuk `sync_outbox` dalam transaksi yang sama.
4. Sync worker mengirim batch ke `POST /api/v1/sync/push`.
5. Server menerapkan perubahan, mencatat change feed, dan mengembalikan hasil per item.
6. Client menarik perubahan perangkat lain lewat `GET /api/v1/sync/pull`.

### Undangan akun pendamping

1. Pemilik profil membuka halaman `care/invite`.
2. Server membuat undangan pending dengan kode 6 karakter dan token QR. Masa berlaku 15
   menit. Hash kode memakai HMAC dengan `MEDHABIT_INVITE_PEPPER`.
3. Pemilik membagikan QR, kode, atau pesan lewat lembar bagikan native.
4. Penerima memindai QR atau memasukkan kode di halaman terima undangan.
5. Server me-resolve undangan, lalu accept atau reject mencatat `care_links` dan audit.
6. Pemilik bisa mencabut undangan atau mengubah peran.

### Sync dan auth

- Access token disimpan di memori. Refresh token disimpan di secure storage Android atau
  file mode 600 di desktop dev.
- Refresh otomatis dilakukan sekali saat 401. Refresh gagal memaksa sesi keluar.
- Konflik rev basi memakai versi server dan dicatat di `sync_conflicts`.
- Server tetap authoritative untuk identitas, caregiver link, katalog preset, dan admin.

## Peta repo

| Path | Isi |
|---|---|
| `apps/mobile` | host Wails, service Go, store SQLite, sync, care client |
| `apps/mobile/frontend` | SPA mobile SvelteKit |
| `apps/mobile/build` | konfigurasi dan artefak build Android |
| `apps/admin` | source console admin |
| `services/server` | API Go, migrasi, dan UI admin ter-embed |
| `pkg/domain` | aturan domain murni, dipakai client dan server |
| `pkg/contract` | kontrak data bersama |
| `pkg/syncproto` | tipe protokol sync |
| `deploy` | Dockerfile, docker compose, seed katalog, contoh env |
| `scripts` | build admin, ikon Android, setup signing |
| `docs` | rencana, desain, API, ADR, issue, TODO, handover |

## File yang sering dicari

| Kebutuhan | Lihat |
|---|---|
| Entry point API | `services/server/cmd/api/main.go` |
| Routing HTTP | `services/server/internal/httpapi` |
| Migrasi server | `services/server/migrations` |
| Service mobile | `apps/mobile/service.go` |
| Store SQLite | `apps/mobile/internal/store` |
| Sync engine | `apps/mobile/internal/sync` |
| Undangan di mobile | `apps/mobile/internal/app/care.go` |
| Undangan di server | `services/server/internal/care` |
| UI undangan | `apps/mobile/frontend/src/routes/care/invite` |
| Halaman terima undangan | `apps/mobile/frontend/src/routes/care/accept` |
| Komponen pemilih waktu | `apps/mobile/frontend/src/lib/components/Time24Input.svelte` |
| Share native Android | `apps/mobile/internal/app/share*.go` dan `WailsBridge.java` |

## Batas v1

- OIDC belum diimplementasi. Tabel `identities` dan kontrak provider sudah disiapkan.
- Verifikasi email, push/FCM, realtime sync, dan upload PDF belum ada.
- Satu perangkat menyimpan satu akun untuk v1.
- Pengingat alarm lokal belum aktif.
