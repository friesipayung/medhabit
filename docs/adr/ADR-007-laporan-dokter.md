# ADR-007 — Laporan dokter sebagai PDF lokal

Status: diterima (rancangan) · Tanggal: 2026-12-23

## Konteks

Riset pasar: setelah pulang rawat inap/rawat jalan, tanggung jawab obat pindah ke pasien dan
keluarga; rekonsiliasi obat saat pulang adalah praktik penting, dan masalah khas meliputi perubahan
obat yang tidak dipahami serta obat lama yang masih diminum. Aplikasi RS berfokus antrean/janji,
bukan kepatuhan. Pengguna butuh sesuatu yang bisa dibawa/dikirim ke dokter saat kontrol. Sistem
RS memakai RME/SATUSEHAT; tidak ada integrasi API yang realistis di v1.

## Keputusan

- Laporan "untuk dokter" = **PDF A4 1–2 halaman, Bahasa Indonesia**, dibuat dari data lokal untuk
  pasien mandiri/terkelola; pendamping remote mengambil `report-data` JSON berizin lalu merender
  PDF yang sama di perangkatnya.
- Isi: daftar obat, kepatuhan + hitungan dosis, pola jam terlewat, catatan keluhan/efek samping,
  stok/isi ulang, obat yang dihentikan, disclaimer "bukan rekam medis resmi", identitas opsional
  tanggal lahir/jenis kelamin, baris kosong No. RM. Spesifikasi di `docs/design/laporan-dokter.md`.
- Generator data: `pkg/domain/report` (murni, tanpa IO); renderer PDF di app. File dibagikan
  lewat Android share sheet (`AppService.ShareExport` + host patch FileProvider); tidak ada
  unggah otomatis.
- Privasi: `medications.notes` privat dikecualikan; `patient_notes` (keluhan) masuk hanya bila
  pengguna mencentang; pendamping tidak pernah bisa menyertakan catatan pribadi. Pengguna melihat
  preview sebelum berbagi.
- Tidak ada integrasi SATUSEHAT/FHIR/RME RS di v1; nama aplikasi tidak boleh diklaim sebagai
  sistem pada rekam medis.

## Alternatif yang ditolak

- **PDF di server** — butuh unggah data dan internet; melanggar prinsip offline-first; tidak
  menjamin template sama dengan perangkat.
- **Link publik ke laporan** — tautan berisi data kesehatan; butuh auth/hosting dan risiko
  kebocoran; v1 tidak.
- **Excel/CSV untuk dokter** — dokter Indonesia membaca ringkasan cetak/PDF; CSV tetap ada untuk
  riwayat tapi bukan format utama dokter.
- **Meniru format resume medis RS** — melebihi kewenangan dan berisiko dianggap klaim rekam medis.

## Konsekuensi

- Fase baru F4B (laporan dokter) sebelum Fase 5; verifikasi PDF nyata, preview, privasi, share.
- Endpoint `GET /care/patients/{id}/report-data?from&to` dengan permission matrix.
- Pilih library PDF Go yang mendukung/menyematkan font lokal; uji halaman A4 dan teks Indonesia.
- Tambahkan `patient_notes` ke model data, sync, API, dan test.
