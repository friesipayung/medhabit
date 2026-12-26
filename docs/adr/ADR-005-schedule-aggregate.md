# ADR-005 - Jadwal disimpan sebagai agregate JSON pada `medications`

Status: diterima (rancangan) · Tanggal: 2026-12-22

## Konteks

v2 menormalkan jadwal ke `medication_frequency` (1:1) + `medication_times` (n). Di v3 data harus
disinkronkan offline antar perangkat dengan konflik yang sederhana. Validasi jadwal sudah jadi
fungsi murni di `pkg/domain`.

## Keputusan

- Satu obat = satu agregate `medications` dengan kolom `schedule jsonb` (pola + parameter + array
  `times`). Validasi lewat `domain.ValidateSchedule`, bukan CHECK SQL.
- Unit LWW = satu `rev` per obat. Times tidak punya `rev` sendiri.
- Occurrence/log tetap mengidentifikasi jam lewat `schedule_time_id` (ID di dalam `times`).

## Alasan

- Sync per-agregate: tidak ada parent-child rev yang bisa setengah tersinkron (jadwal baru tanpa
  jam, jam yatim, dll).
- Validasi jadwal bergantung pada kombinasi field; JSON + validator Go lebih ekspresif daripada
  CHECK SQL.
- Client dan server memakai validator yang sama.

## Konsekuensi

- Query SQL untuk "dosis hari ini" tidak dilakukan di DB; dihitung Go dengan `domain.Occurrences`
  (cocok untuk skala ratusan user; nanti bisa ditambah materialized view bila perlu).
- Perubahan field wajib disertai migrasi JSON + versi skema (`schedule.version` bila nanti perlu).
- Test domain wajib ketat karena tidak ada proteksi CHECK DB untuk pola.
