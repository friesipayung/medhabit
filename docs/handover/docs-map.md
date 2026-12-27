# Indeks Dokumen MedHabit

Gunakan tabel ini untuk mencari dokumen yang relevan. Status menunjukkan peran dokumen,
bukan status implementasi fitur.

## Dokumen utama

| Dokumen | Isi | Status |
|---|---|---|
| `README.md` | Ringkasan produk, status, cara build, dan link dokumen | Diperbarui untuk handover |
| `docs/handover/README.md` | Pintu masuk handover | Baru |
| `docs/handover/architecture.md` | Arsitektur dan peta repo | Baru |
| `docs/handover/operations.md` | Build, test, deploy, database, dan env | Baru |
| `docs/handover/mobile-release.md` | Release APK, signing, versi, dan verifikasi | Baru |
| `docs/handover/known-issues.md` | Status terverifikasi, belum terverifikasi, risiko, dan next steps | Baru |
| `docs/handover/docs-map.md` | Indeks dokumen ini | Baru |

## Rencana dan keputusan

| Dokumen | Isi |
|---|---|
| `docs/plan/README.md` | Indeks rencana dan keputusan produk |
| `docs/plan/01-research.md` | Riset teknologi dan bukti awal |
| `docs/plan/02-architecture.md` | Arsitektur client, server, sync, auth, dan admin |
| `docs/plan/03-data-model.md` | Skema server, SQLite, dan change log |
| `docs/plan/04-implementation-plan.md` | Fase 0 sampai 8 dan kriteria keluar |
| `docs/plan/05-riset-pasar-indonesia.md` | Riset pasar dan kebiasaan pengguna |
| `docs/plan/06-form-obat-multistep.md` | Form obat multi-step, draft, dan back Android |
| `docs/plan/07-undangan-akun.md` | Undangan lintas akun, kode 6 karakter, QR, peran, dan fase |
| `docs/adr/ADR-001-stack.md` | Keputusan stack |
| `docs/adr/ADR-002-offline-sync.md` | Keputusan offline sync |
| `docs/adr/ADR-003-auth-oidc.md` | Keputusan auth dan kesiapan OIDC |
| `docs/adr/ADR-004-reminder-android.md` | Keputusan reminder Android |
| `docs/adr/ADR-005-schedule-aggregate.md` | Keputusan jadwal agregat |
| `docs/adr/ADR-006-patient-profiles.md` | Keputusan profil pasien |
| `docs/adr/ADR-007-laporan-dokter.md` | Keputusan laporan dokter |
| `docs/adr/ADR-008-undangan-akun.md` | Keputusan undangan akun |

## Desain dan API

| Dokumen | Isi |
|---|---|
| `docs/api/api-v3.md` | Kontrak endpoint dan protokol sync |
| `docs/design/DESIGN.md` | Sistem desain dan komponen UI |
| `docs/design/prinsip-ui-ux-indonesia.md` | Aturan UI/UX Indonesia yang mengikat |
| `docs/design/undangan-akun.md` | Alur, copy, dan aturan UX undangan |
| `docs/design/laporan-dokter.md` | Spesifikasi laporan dokter |
| `docs/design/wireframes/` | Wireframe HTML interaktif per halaman |

## TODO dan bukti

| Dokumen | Isi | Catatan |
|---|---|---|
| `docs/TODO-integrasi-server.md` | Integrasi mobile dengan server, session, outbox, sync, klaim data | Sebagian checklist test UI masih terbuka |
| `docs/TODO-undangan-akun.md` | Implementasi undangan akun | Inti dan UI selesai, verifikasi perangkat belum |
| `docs/issues/sync-e2e.md` | Bukti pengujian sync mobile dan server | Bukti utama sync |
| `docs/issues/f1-domain.md` | Catatan fase domain | Riwayat implementasi |
| `docs/issues/f2-progress.md` | Catatan progres server | Riwayat implementasi |
| `docs/issues/f7-admin-console.md` | Catatan console admin | Riwayat implementasi |
| `docs/issues/mobile-invite-compact-share.md` | Undangan compact, share native, pemilih waktu | Bukti UI 360 px dan item belum diuji |
| `docs/issues/undangan-qr-spike.md` | Spike QR dan deep link | Status verifikasi perangkat |
| `docs/issues/mobile-apk-icon-signing.md` | Ikon APK dan signing | Riwayat signing, status terbaru di handover |
| `docs/issues/mobile-copy-punctuation.md` | Aturan copy dan tanda baca | Referensi wording |
| `docs/issues/mobile-desktop-smoke.md` | Smoke desktop | Bukti lama |
| `docs/issues/mobile-edit-dose-time.md` | Ubah waktu dosis | Implementasi dan bukti |
| `docs/issues/mobile-history-timeline.md` | Timeline riwayat | Implementasi dan bukti |
| `docs/issues/mobile-layout-sheet-history.md` | Layout sheet dan riwayat | Implementasi dan bukti |
| `docs/issues/mobile-multistep-back.md` | Back dan draft multi-step | Implementasi dan bukti |
| `docs/issues/mobile-time-24h-switch.md` | Format waktu 24 jam | Implementasi dan bukti |
| `docs/issues/mobile-android-insets-unit-picker.md` | Insets Android dan unit picker | Implementasi dan bukti |

## Urutan baca untuk orang baru

1. `README.md`.
2. `docs/handover/README.md`.
3. `docs/handover/architecture.md`.
4. `docs/plan/README.md` dan `docs/plan/02-architecture.md`.
5. `docs/adr/ADR-002-offline-sync.md` dan `docs/adr/ADR-008-undangan-akun.md`.
6. `docs/api/api-v3.md`.
7. `docs/handover/operations.md`.
8. `docs/handover/mobile-release.md`.
9. `docs/handover/known-issues.md`.

## Catatan dokumen

- `docs/plan/04-implementation-plan.md` adalah rencana awal. Status implementasi terkini
  ada di handover dan TODO.
- `docs/plan/README.md` adalah indeks keputusan produk. Beberapa bagian statusnya sudah
  diperbarui untuk handover.
- File di `docs/issues/` adalah catatan implementasi dan bukti. Tanggal dan status di
  dalamnya mengikuti saat dokumen ditulis.
