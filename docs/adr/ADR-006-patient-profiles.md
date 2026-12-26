# ADR-006 - Profil pasien terkelola + caregiver diperluas

Status: diterima (rancangan) · Tanggal: 2026-12-23

## Konteks

Riset pasar Indonesia (docs/plan/05-riset-pasar-indonesia.md): pengasuh anak dan keluarga lansia
memegang HP dan memberi obat; PMO (PMK 67/2016) sudah memakai keluarga/kader untuk mengawasi
pasien menelan obat; dukungan keluarga berulang kali berhubungan dengan kepatuhan. Rancangan
sebelumnya menganggap setiap pasien = satu user dengan HP sendiri. Anak kecil dan banyak lansia
tidak punya HP/akun sendiri, sehingga tidak bisa dilayani model itu.

## Keputusan

- Tambah entitas `patients` (profil pasien). Setiap akun punya satu profil diri
  (`is_self=true`, `id = users.id`) dan boleh punya profil terkelola (anak, orang tua, anggota
  keluarga lain; `id` UUIDv7, `account_id` = akun pengelola).
- Semua data klinis (medications, logs, dose_events, stock, patient_notes) membawa `patient_id`
  selain `owner_id` (akun). `owner_id` tetap akun untuk feed sync; `patient_id` adalah subjek.
- `care_links` menunjuk ke `patient_id`, bukan akun pasien. Pemilik akun pasien dapat
  mengundang akun lain dengan role viewer/helper/manager. Untuk profil terkelola, akun pengelola
  adalah caregiver utama; ia dapat mengundang pendamping lain (mis. pasangan, saudara).
- Relasi disimpan di `relation` (self/child/parent/spouse/sibling/friend/cadre/other), label
  Indonesia di UI.
- `patient_notes` (keluhan/efek samping/pertanyaan) milik pasien, terlihat caregiver berizin;
  `medications.notes` tetap privat dan tidak pernah dikembalikan ke caregiver.
- Claim mode lokal: profil diri (`id = owner_id` lokal) di-remap ke user ID server; profil
  terkelola mempertahankan UUID dan hanya `account_id`/`owner_id` yang di-remap.

## Alternatif yang ditolak

- **Beberapa akun per anak/lansia** - butuh email/HP sendiri; tidak realistis untuk balita/lansia.
- **Satu akun dengan banyak "workspace" tanpa entitas pasien** - log/obat tercampur, laporan dan
  izin tidak bisa dipisah.
- **Caregiver hanya bisa membaca** - kebutuhan PMO/pengasuh adalah mencatat dosis; butuh helper.
- **Data pasien disalin ke feed caregiver** - memperbesar kebocoran; caregiver membaca lewat
  REST berizin, data lokal milik akun pemilik.

## Konsekuensi

- Semua query/repo dan service memfilter `patient_id`; service Wails menerima `patientID`.
- Sync: entity baru `patient`, `patient_note`; feed tetap per akun; caregiver menulis via server.
- Laporan, kelola obat, dan stok berlaku per profil pasien.
- Test wajib: isolasi antar profil, izin lintas akun, remap claim, caregiver akses hanya pasien
  yang ditautkan.
