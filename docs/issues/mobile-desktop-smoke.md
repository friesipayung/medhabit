# Smoke test app mobile Wails v3 di desktop

Tanggal: 2026-12-25. Lingkungan: binary Linux `go build ./apps/mobile`, WebKitGTK 2.52.6 + GTK 4.14.5, dijalankan di Xvfb 480x1000 (`-screen 0 480x1000x24 -ac`) dengan `WEBKIT_DISABLE_COMPOSITING_MODE=1 WEBKIT_DISABLE_DMABUF_RENDERER=1` dan `XDG_DATA_HOME` terpisah.

## Bug yang ditemukan & diperbaiki

`SELECT ... deleted_at` lalu `Scan` ke `string` gagal saat kolom NULL:

```
sql: Scan error on column index 10, name "deleted_at": converting NULL to string is unsupported
```

Gejalanya: window hitam + ikon broken image karena `Bootstrap` gagal dan layout masuk state fatal. Perbaikan: scan `deleted_at` ke `sql.NullString` lalu set `DeletedAt = ns.String` di `scanPatient`, `scanMedication`, `scanLog`, `scanNote` (`apps/mobile/internal/store`).

## Alur yang terbukti live (data dummy di DB SQLite sementara)

| Langkah | Bukti |
|---|---|
| Onboarding "Ibu Sari" | patient self dibuat, masuk `/today` |
| Tambah obat Metformin 500 mg, harian 08:00 | baris `medications` + `schedule_json` UUIDv7 |
| Stok masuk 30 tablet + catatan | `stock_transactions` restock 30, saldo 30 |
| Catat dosis 08:00 jam 15:52 | log `late`, stok berkurang jadi 29, Today 1/1 100% |
| Riwayat 14 hari | total 100%, 1 diminum / 1 terlambat, bar per hari |
| Catatan gejala | baris `patient_notes` symptom |
| Tambah profil anak "Budi" | 2 patients, `relation=child` |
| Tema gelap | `data-theme=dark` langsung, halaman tetap terbaca |

`go test ./pkg/... ./apps/mobile/... ./services/server/...` → 80 lulus, 24 paket.

## Belum terverifikasi

- APK Android: workflow `.github/workflows/android.yml` sudah dibuat tapi belum pernah jalan (repo masih private; Android SDK/NDK tidak ada di host).
- Pengingat alarm Android dan sinkronisasi akun.
- Proses Xvfb butuh ~40 detik sebelum WebKit selesai load pertama; jangan buru-buru menyimpulkan blank.
