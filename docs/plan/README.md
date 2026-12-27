# Rencana MedHabit - indeks

Tanggal riset: 2026-12-22. Status: **implementasi inti berjalan. Dokumen ini menjadi indeks rencana dan keputusan. Status handover ada di `docs/handover/README.md`.**
Repo lama: `/home/friendly/Project/pantau-obat` @ `4f714fe` (dipakai sebagai sumber requirement).

Catatan 2026-12-27: versi dan router aktual adalah Wails v3.1.0, Go 1.26.4, dan `net/http`
ServeMux. Tabel di bawah adalah keputusan rencana awal; status aktual ada di
`docs/handover/architecture.md`.

## Ringkasan arah

| Area | Keputusan |
|---|---|
| Client | Wails v3.0.0 + Svelte 5 / SvelteKit (SPA) + Go 1.27.5, target Android |
| Backend client | Embeb di app: SQLite (`modernc.org/sqlite`), domain, sync outbox, notifikasi lokal |
| Backend server | Go 1.27.5 + PostgreSQL 18 + pgx v5 + chi v5; sync, caregiver, admin, auth |
| Frontend client | Satu SPA mobile-first (360px), bottom nav |
| Frontend admin | SvelteKit desktop-first, di-embed di binary server |
| Auth v1 | Email + password, Argon2id, access JWT 15m + refresh opaque 30d |
| OIDC | Belum di v1. Tabel `identities` + `GET /auth/providers` + interface `auth.Provider` disiapkan |
| Reminder | AlarmManager lokal via patch Java host Android (tidak bergantung server) |
| Sync | Local-first: outbox push + per-user `seq` pull, LWW `rev` untuk data mutable, append-only untuk log/event/stok |
| Kode bersama | Satu Go module; `pkg/domain` dipakai client dan server (jadwal, occurrence, adherence, stok, report) |
| Pengguna | Pasien mandiri, pasien terkelola (anak/lansia di HP pendamping), caregiver remote, dokter (penerima laporan) |
| Laporan dokter | PDF A4 lokal dari data pasien/pendamping; tanpa unggah otomatis; bukan rekam medis resmi |

## Dokumen

| # | Dokumen | Isi |
|---|---|---|
| - | [../handover/README.md](../handover/README.md) | Pintu masuk handover, status, operasional, release, known issues |
| 01 | [01-research.md](01-research.md) | Fakta terverifikasi, batasan platform, inventory spec lama, spike yang harus dilakukan |
| 02 | [02-architecture.md](02-architecture.md) | Komponen, struktur repo, arsitektur client/server, sync, auth/OIDC, notifikasi, caregiver, admin |
| 03 | [03-data-model.md](03-data-model.md) | Tabel server, SQLite client, change log, occurrence key, enum |
| 04 | [04-implementation-plan.md](04-implementation-plan.md) | Fase 0–8 (termasuk 4B laporan dokter), tugas, file, verifikasi |
| 05 | [05-riset-pasar-indonesia.md](05-riset-pasar-indonesia.md) | Riset pasar Indonesia: kebiasaan pengobatan, caregiver, UI/UX, laporan dokter |
| 06 | [06-form-obat-multistep.md](06-form-obat-multistep.md) | Form obat multi-step, draft per langkah, dan state back Android |
| 07 | [07-undangan-akun.md](07-undangan-akun.md) | Undangan lintas akun: 6 kode, QR, peran, server, mobile, dan fase |
| - | [../design/prinsip-ui-ux-indonesia.md](../design/prinsip-ui-ux-indonesia.md) | Aturan UI/UX Indonesia yang mengikat wireframe/implementasi |
| - | [../design/undangan-akun.md](../design/undangan-akun.md) | Alur, copy, dan aturan UX undangan akun pendamping |
| - | [../design/laporan-dokter.md](../design/laporan-dokter.md) | Spesifikasi isi, data, privasi, dan ekspor laporan dokter |
| - | [../api/api-v3.md](../api/api-v3.md) | Endpoint + bentuk payload sync |
| - | [../adr/](../adr/) | ADR-001 stack, 002 sync, 003 auth/OIDC, 004 reminder Android, 005 jadwal agregat, 006 profil pasien, 007 laporan dokter, 008 undangan akun |
| - | [../TODO-integrasi-server.md](../TODO-integrasi-server.md) | TODO integrasi mobile dengan server: session, outbox, sync, klaim data lokal, verifikasi |
| - | [../issues/sync-e2e.md](../issues/sync-e2e.md) | Bukti pengujian sync mobile dan server |

## Keputusan yang sudah diambil

1. **Mobile-first dengan Wails v3**, tetap bisa build desktop Linux untuk dev. Wails mobile masih
   experimental - version pin `v3.0.0`, semua risiko platform di-spike dulu di Fase 0.
2. **Satu Go module** (`github.com/friesipayung/medhabit`): `pkg/domain` (murni, tanpa IO)
   dipakai app client dan server. Tidak ada perhitungan jadwal/adherence di TypeScript.
3. **Offline-first**. SQLite lokal adalah sumber kebenaran UI; server menerima mutasi lewat outbox.
   Server tetap authoritative untuk identitas, caregiver link, katalog preset, admin.
4. **Jadwal disimpan sebagai aturan**, per obat sebagai satu agregate (`medications.schedule` JSONB):
   pola + jam. Bukan baris per hari. Idempotensi log lewat occurrence key.
5. **Auth provider-agnostic**: `users` (akun aplikasi) dipisah dari `identities` (metode login).
   OIDC nanti = tambah identity provider, bukan rombak user.
6. **Reminder langsung dari perangkat**. Server tidak jadwalkan notifikasi dosis di v1.
   `Android.Notify` Wails tidak punya penjadwalan → patch Java host (AlarmManager + receiver).
7. **Stok = turunan** (sum `stock_transactions`), bukan kolom saldo yang bisa divergen.
8. **Mode lokal tanpa akun** didukung; data bisa diklaim ke akun saat register/login (lihat sync).
9. **Admin** pakai akun yang sama, `role=admin` + `admin_scope`, hanya lewat seed CLI. Sesi web cookie.
10. **Profil pasien terkelola** (`patients`): satu akun punya profil diri (`id=user_id`) + 0..n
    profil anak/lansia; data klinis memakai `patient_id`; caregiver remote ditautkan ke
    `patient_id`; `patient_notes` dibagi, `medications.notes` tetap privat. (ADR-006)
11. **Laporan dokter** = PDF A4 lokal dari `pkg/domain/report`; preview + aksi eksplisit; PDF
    dibagikan lewat share sheet; tidak ada integrasi SATUSEHAT/FHIR di v1. (ADR-007)
12. **UI/UX Indonesia**: teks besar, bahasa lokal, mode lokal tanpa akun, status tidak hanya
    warna. Undangan caregiver memakai 6 kode atau QR, berlaku 15 menit, dan dibagikan manual.
    (prinsip UI/UX)
13. **Undangan akun hanya untuk akun tersinkron.** Pemilik profil mengundang akun MedHabit lain
    lewat QR atau 6 kode. Tambah profil tanpa akun tetap ada sebagai opsi sekunder. (ADR-008)

## Pertanyaan terbuka (tidak memblokir Fase 0–1)

| # | Pertanyaan | Default usulan |
|---|---|---|
| Q1 | Nama produk/app di Android + nama repo GitHub | **diputuskan: `MedHabit`, repo `medhabit` di `friesipayung`** |
| Q2 | Apakah v1 wajib mode tanpa akun (local-only)? | Ya, murah karena sync sudah idempotent |
| Q3 | Preset katalog v1: dibundel statis atau server? | Server (admin kurasi), client cache read-only |
| Q4 | Foto resep (v2 punya) masuk v1? | Tunda v1.1 (butuh storage + izin kamera) |
| Q5 | Email caregiver/password reset di v1? | Tunda. Undangan akun memakai QR atau 6 kode yang dibagikan manual, tanpa email wajib |
| Q6 | Server push (FCM) / ringkasan harian? | Tunda v0.2; tidak menghalangi reminder lokal |
| Q7 | Target Android minimum | minSdk 26, targetSdk 36 (Play 2026); verifikasi template v3.0.0 |
| Q8 | Mode Ramadan (jadwal alternatif sementara sahur/berbuka) masuk v1? | Tunda v1.1; v1 cukup edit jadwal manual; jangan auto-ubah dosis |
| Q9 | Identitas & catatan privat di laporan dokter | Nama + tgl lahir/jenis kelamin opsional; No. RM kosong; `medications.notes` hanya jika pemilik mencentang; caregiver tidak pernah |

## Yang tidak dikerjakan pada fase rencana ini

Dokumen ini awalnya ditulis sebelum scaffold. Implementasi sudah berjalan. Status terkini,
cara build, dan known issues ada di `docs/handover/`.
