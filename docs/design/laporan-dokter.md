# Laporan untuk dokter — spesifikasi

Status: rancangan · Tanggal: 2026-12-23 · Dasar: `docs/plan/05-riset-pasar-indonesia.md` dan ADR-007.

Tujuan: satu berkas PDF A4 (1–2 halaman) yang dibuat pasien/pendamping dari data MedHabit untuk
dibawa atau dikirim ke dokter saat kontrol. **Bukan** rekam medis resmi, bukan resume medis RS,
dan tidak menggantikan pemeriksaan. Tidak ada diagnosis atau saran terapi.

## 1. Aturan produk

- Dibuat **lokal** dari data SQLite pasien; tidak butuh internet untuk pasien mandiri/terkelola.
- Pendamping remote memakai `GET /care/patients/{id}/report-data?from&to` lalu merender di
  perangkatnya dengan template yang sama.
- Tidak ada unggah otomatis, tidak ada email otomatis. Pengguna menekan **Bagikan PDF** setelah
  melihat preview.
- Bahasa Indonesia. Nama pasien dari `patients.display_name`; tanggal lahir dan jenis kelamin
  opsional (tampil bila diisi). Tidak meminta NIK/No. BPJS di v1. Sediakan baris kosong
  "No. RM: ____" untuk diisi dokter bila perlu.
- Hanya data periode yang dipilih (7/14/30 hari atau rentang kustom) + daftar obat aktif dan
  obat yang berhenti pada periode tersebut.
- Catatan obat pribadi (`medications.notes`, `notes_reminder`) **tidak** masuk laporan kecuali
  pemilik mencentang "Sertakan catatan pribadi obat". Pendamping remote tidak pernah mendapat
  catatan pribadi. `patient_notes` (keluhan/efek samping/pertanyaan) selalu boleh disertakan
  dengan centang.
- Setiap halaman memuat footer: "Dibuat mandiri oleh pasien/pendamping melalui MedHabit. Bukan
  rekam medis resmi." + waktu pembuatan + periode + nama pasien + nomor halaman.

## 2. Susunan halaman

### Header

- Judul: **Laporan Kepatuhan Minum Obat**
- Nama pasien, tanggal lahir (usia), jenis kelamin (bila ada)
- Periode: `DD Mon YYYY – DD Mon YYYY` (jumlah hari)
- Dibuat: tanggal/jam + zona waktu; "Dibuat oleh: [nama] (Pasien / Orang tua / Anak / …)"
- "No. RM: ____" (baris kosong)

### 1. Ringkasan kepatuhan

- Persentase kepatuhan periode: **X%** = (dosis diminum + terlambat) / dosis terjadwal yang
  sudah jatuh tempo. Bulatkan ke persen terdekat.
- Jumlah: terjadwal, diminum tepat waktu, diminum terlambat, dilewati (dengan alasan bila ada),
  terlewat (tidak dicatat). Tulis catatan kaki definisi: "Dosis yang belum jatuh tempo dan dosis
  di luar periode tidak dihitung."
- Tren per minggu (4 bar atau tabel kecil) dan **jam terlewat yang paling sering** (mis. "paling
  sering terlewat: 13.00 — 4 kali").
- Kalimat netral: "Persentase ini dihitung otomatis dari catatan pasien/pendamping; dosis yang
  tidak dicatat dihitung terlewat." Jangan memberi penilaian "patuh/tidak patuh" sebagai vonis.

### 2. Daftar obat

Tabel per obat; urutan: obat aktif dulu, lalu yang berhenti pada periode.

| Kolom | Sumber |
|---|---|
| Nama obat | `medications.name` |
| Dosis & kekuatan | `dose_value`, `dose_unit`, `strength_note` |
| Bentuk/rute | `dosage_form`, `route` |
| Aturan pakai | frekuensi dari `schedule` (mis. "3× sehari") + label jam ("sesudah makan") |
| Jam | daftar jam `times` |
| Mulai / berhenti | `start_date`, `end_date` (berhenti = `end_date` atau arsip) |
| Status | Aktif / Dihentikan / Habiskan (untuk `must_finish`) |
| Catatan dokter dari resep | `strength_note` atau catatan pribadi hanya bila dicentang |

- Untuk `prn`: tulis "Sesuai kebutuhan (maks N kali sehari)" di luar tabel kepatuhan.
- Untuk `must_finish`: tampilkan **WAJIB DIHABISKAN** dan bila ada `end_date` → "rencana selesai
  DD Mon YYYY".
- Jangan mengarang indikasi/diagnosis. Bila field indikasi belum ada, kosongkan.

### 3. Kepatuhan per obat

Tabel: nama obat | % periode | diminum | terlambat | dilewati | terlewat | jam paling sering
terlewat. Sertakan jumlah dosis, bukan hanya persen.
Obat PRN: dilaporkan sebagai jumlah konsumsi, bukan persen.

### 4. Catatan keluhan & efek samping

Daftar `patient_notes` periode ini: tanggal, kategori (Keluhan / Efek samping / Pertanyaan /
Lainnya), isi singkat, penulis ("Ibu Sari, orang tua" atau "Pasien"). Urut tanggal.
Jangan meringkas atau mengubah teks catatan pengguna. Sertakan jumlah total catatan.
Bila kosong: "Tidak ada keluhan/efek samping yang dicatat pada periode ini."

### 5. Stok dan kebutuhan isi ulang

Per obat aktif yang punya stok: sisa (`SUM stock_transactions`), ambang isi ulang
(`refill_threshold_qty`), status "Perlu isi ulang" bila saldo ≤ ambang.
Jangan mencetak tanggal perkiraan habis bila belum dihitung oleh domain; sebut "perlu isi ulang"
saja.

### 6. Obat yang berubah / dihentikan pada periode

Daftar obat dengan `end_date` dalam periode atau diarsipkan; tampilkan "Dihentikan" dan tanggal.
Bila data perubahan sebelum periode tidak tersedia, beri catatan: "Perubahan sebelum periode ini
tidak direkonstruksi." Jangan mengklaim urutan perubahan yang tidak tersimpan.

### Footer

- "Sumber data: catatan mandiri pasien/pendamping. Bukan rekam medis resmi."
- MedHabit versi, waktu dibuat, nomor halaman.
- Nama file: `MedHabit-Laporan-<nama>-<YYYY-MM-DD>.pdf`.

## 3. Bentuk data (report-data)

`pkg/domain/report` menghasilkan struktur ini dari data mentah (tanpa IO); server mengirimkan
struktur ini, client merender ke PDF/HTML. Tipe tanggal = string ISO-8601; angka = integer/string
desimal.

```json
{
  "patient": {
    "id": "019...", "display_name": "Surya", "birth_date": "1950-05-01",
    "sex": "male", "age_years": 75
  },
  "period": { "from": "2026-11-24", "to": "2026-12-23", "days": 30,
              "timezone": "Asia/Jakarta" },
  "generated": { "at": "2026-12-23T10:00:00+07:00", "by": "Pasien", "actor_id": "019..." },
  "summary": {
    "adherence_pct": 82, "scheduled": 28, "taken_on_time": 21, "taken_late": 2,
    "skipped": 0, "missed": 5, "prn_taken": 2,
    "weekly_adherence": [{"from": "2026-11-24", "to": "2026-11-30", "pct": 100}],
    "most_missed_hours": [{"hour": 13, "count": 4}]
  },
  "medications": [
    { "id": "019...", "name": "Amlodipine", "dose_value": "5", "dose_unit": "mg",
      "strength_note": "", "route": "oral", "dosage_form": "tablet",
      "meal_relation": "after_meal", "frequency_text": "1× sehari",
      "times_text": ["07:00"], "start_date": "2026-10-01", "end_date": null,
      "status": "active", "must_finish": false, "is_prn": false,
      "private_note_included": false }
  ],
  "adherence_by_medication": [
    { "medication_id": "019...", "name": "Amlodipine", "pct": 82,
      "scheduled": 28, "taken_on_time": 21, "taken_late": 2, "skipped": 0,
      "missed": 5, "worst_hours": [{"hour": 13, "count": 4}] }
  ],
  "notes": [
    { "id": "019...", "date": "2026-12-02", "kind": "side_effect",
      "text": "pusing ringan setelah minum", "author": "Pasien",
      "author_kind": "self" }
  ],
  "stock": [
    { "medication_id": "019...", "name": "Amlodipine", "current_qty": "10",
      "unit": "tablet", "threshold_qty": "5", "refill_needed": false }
  ],
  "stopped_medications": [
    { "id": "019...", "name": "Captopril", "end_date": "2026-12-01",
      "reason": "dihentikan" }
  ],
  "privacy": {
    "includes_private_med_notes": false,
    "includes_patient_notes": true,
    "generated_locally": true
  }
}
```

Aturan: `actor_id` tidak dicetak (hanya untuk audit/ototranslasi); jangan kirim `notes` privat obat
ke pendamping remote. `latest` yang belum jatuh tempo tidak masuk hitungan. Data fiktif di atas
hanya contoh bentuk.

## 4. Alur ekspor

1. Pengguna memilih pasien (profil aktif) → **Laporan → Laporan untuk dokter**.
2. Pilih periode (7/14/30/kustom), centang "Sertakan catatan" dan opsional "Sertakan catatan
   pribadi obat" (hanya pemilik profil).
3. Preview HTML A4 (ukuran halaman, font lokal, hitam-putih aman).
4. Tekan **Bagikan PDF** → PDF dibuat di cache aplikasi → Android share sheet (WhatsApp, print,
   simpan ke Drive); bila share belum tersedia, tampilkan tombol "Simpan/Print" lewat host.
5. Berkas tidak diunggah otomatis; pengguna dapat menghapus cache lewat Pengaturan (v1: file
   cache ditimpa setiap ekspor, dibersihkan saat app start; tidak masuk backup).
6. Pendamping remote: pilih pasien → Laporan → API `report-data` → render template → share.

Kesalahan umum: PDF gagal dibuat → pesan "Laporan belum bisa dibuat" + log lokal, data tidak
hilang; jangan menawarkan kirim teks laporan tanpa preview.

## 5. Uji yang wajib

- Domain `Report`: periode 7/30, tanpa log, semua terlewat, obat PRN, `must_finish`, dosis di luar
  periode (start_date/end_date), lintas bulan, zona waktu `Asia/Jakarta`, sebelum/sesudah tengah
  malam, obat berhenti, catatan kosong. `scheduled` = jumlah occurrence jatuh tempo; belum jatuh
  tempo tidak dihitung.
- PDF: 1–2 halaman A4, teks tidak terpotong, font tertanam, terbaca saat dicetak hitam-putih,
  nama file benar, prepend "CONTOH" pada data uji? Tidak — data uji tidak boleh dikira pasien nyata.
- Privasi: pendamping viewer/helper/manager tidak bisa memaksa `private_note_included`; endpoint
  `report-data` menolak akses tanpa link; catatan pribadi tidak muncul.
- Live: buat data mock di SQLite, buat PDF, buka dengan viewer PDF, kirim ke share sheet emulator.
