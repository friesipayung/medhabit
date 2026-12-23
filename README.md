# MedHabit

Status: **planning — belum ada kode.** Semua dokumen rancangan ada di `docs/`.

Rebuild dari nol `pantau-obat` (v2, Go + SvelteKit web) dengan pendekatan mobile:

- **Client**: Wails v3 (Go) + Svelte 5/SvelteKit, target utama Android, offline-first.
- **Server**: Go + PostgreSQL, sinkronisasi, caregiver, super admin.
- **Dua frontend**: app mobile (SvelteKit SPA di dalam Wails) dan console super admin (SvelteKit web).
- **Auth**: email + password dulu; kontrak `identity` + `oidc` disiapkan tapi belum implementasi OIDC.

## Mulai dari sini

1. [`docs/plan/README.md`](docs/plan/README.md) — indeks rencana, keputusan, pertanyaan terbuka
2. [`docs/plan/01-research.md`](docs/plan/01-research.md) — hasil riset + bukti (Wails v3, Android, Go, OIDC)
3. [`docs/plan/02-architecture.md`](docs/plan/02-architecture.md) — arsitektur 2 backend / 2 frontend + sync + auth
4. [`docs/plan/03-data-model.md`](docs/plan/03-data-model.md) — skema server, SQLite client, change log
5. [`docs/plan/04-implementation-plan.md`](docs/plan/04-implementation-plan.md) — fase, tugas, kriteria keluar
6. [`docs/plan/05-riset-pasar-indonesia.md`](docs/plan/05-riset-pasar-indonesia.md) — riset pasar Indonesia: kebiasaan pengobatan, caregiver, UI/UX, laporan dokter
7. [`docs/design/prinsip-ui-ux-indonesia.md`](docs/design/prinsip-ui-ux-indonesia.md) — aturan UI/UX Indonesia
8. [`docs/design/laporan-dokter.md`](docs/design/laporan-dokter.md) — spesifikasi laporan dokter
9. [`docs/api/api-v3.md`](docs/api/api-v3.md) — kontrak endpoint + protokol sync
10. [`docs/adr/`](docs/adr/) — ADR-001..007

Spec produk lama (referensi requirement): `/home/friendly/Project/pantau-obat/docs/trd-v2/TRD-v2.md`.
