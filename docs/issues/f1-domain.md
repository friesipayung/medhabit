# F1 — pkg/domain: bukti dan catatan

Tanggal: 2026-12-25 · Status: selesai (kode belum di-commit; menunggu perintah user).

## Lingkup yang selesai

- `pkg/domain/enums.go`, `types.go`, `errors.go`, `ids.go`
- `pkg/domain/schedule.go`, `validate.go`
- `pkg/domain/occurrence.go` (`Occurrences`, `OccurrenceKey`, `MissedDeadline`)
- `pkg/domain/adherence.go` (`Adherence`, `AdherenceByMedication`, `ComputeRatio`, `ClassifySlot`)
- `pkg/domain/query.go` (`IsDue`, `TakenStatus`, `MissedSlots`, `LatestLogs`, `AdherenceByDay`, `Event`)
- `pkg/domain/stock.go` (`StockBalance`, `CanApply`, `ApplyStock`)
- `pkg/domain/report` (`BuildReport`, struktur laporan sesuai `docs/design/laporan-dokter.md`)
- Test tabel/skenario untuk lima pola, batas tanggal terapi, akhir bulan 28/29/30/31,
  pause siklus, interval lintas hari, DST `America/New_York` + `Asia/Jakarta`, waktu
  tidak valid, schedule invalid, logs supersede/soft-delete, stok negatif, laporan 7 hari,
  PRN, obat berhenti, catatan kosong, dan privasi catatan pribadi.

## Bukti

```
$ go test ./pkg/domain/... -coverprofile=/tmp/all.cover
semua test lulus di 2 paket (domain + report).

$ go tool cover -func=/tmp/all.cover | tail -1
total: (statements) 95.7%

$ go test ./pkg/domain/report -coverprofile=/tmp/report.cover
seluruh test paket report lulus; total statements 97.0%

$ search_files database/sql|net/http|time.Now|"os" di pkg/domain
0 hasil

$ go vet ./...
bersih; gofmt -l . kosong
```

File profil coverage tersimpan di `/tmp/all.cover` dan `/tmp/report.cover` pada sesi
2026-12-25; angka di atas diambil dari `go tool cover -func` pada file tersebut.

Status live yang dicek read-only di server 43.157.213.127 (2026-12-25): Ubuntu 24.04.5,
1.9 GiB RAM, 11 GiB bebas di `/`, Docker + Caddy aktif, Postgres 18 (`pgvector-postgres`)
listen di 5433, dan subdomain `*.fhs.my.id` sudah dilayani Caddy.


## Keputusan implementasi yang perlu diingat

1. **Tanggal obat adalah DATE, bukan instant.** `start_date`/`end_date` memakai Y/M/D
   pada lokasinya sendiri; tidak digeser oleh `schedule_timezone`. Rentang laporan
   (`from`/`to`) tetap dibaca sebagai tanggal lokal di `loc`.
2. **Status late adalah aturan tulis.** `TakenStatus(slot, takenAt, tolerance)` mengembalikan
   `late` hanya jika `takenAt > scheduled_at + tolerance`; tepat di deadline masih `taken`.
   `Adherence` memercayai `log.status` yang tersimpan dan tidak menghitung ulang dari
   `taken_at`.
3. **Adherence memakai jam terjadwal, bukan toleransi.** Dosis dianggap jatuh tempo saat
   `scheduled_at <= now`; dosis yang belum jatuh tempo adalah `pending` dan dikeluarkan
   dari penyebut. `MissedSlots` memakai `scheduled_at + tolerance` untuk daftar "lewat
   deadline tanpa log".
4. **Occurrence key lima bagian**: `medication_id|schedule_time_id|slot_date|hh|mm` (UTC
   date string `YYYY-MM-DD`), idempotent lintas client/server.
5. **Interval memakai waktu berjalan** (`anchor + n × interval_hours`), sehingga melewati
   tengah malam dan DST tanpa mengulang/menggeser slot; label lokal dapat bergeser sesuai
   offset DST.
6. **Log aktif**: `deleted_at` diabaikan; bila ada beberapa baris untuk key yang sama,
   `created_at` terbaru menang (seri: id lebih besar).
7. **PRN tidak menghasilkan occurrence terjadwal**; jumlah konsumsi dihitung dari log
   `taken`/`late` yang aktif.
8. **Laporan**: `private_note` hanya disalin bila `IncludePrivateMedNotes` benar; pemanggil
   server untuk pendamping remote wajib `false`. `patient_notes` hanya disertakan bila
   `IncludePatientNotes`. Ringkasan `scheduled` = due (pending dikeluarkan), persentase
   dibulatkan ke persen terdekat, `adherence_pct`/`pct` bernilai `null` bila belum ada
   dosis yang diputuskan.
9. **BuildReport** menerima `BuildInput` (patient, meds, logs, events, notes, stock,
   range, loc, now, opsi). Tidak ada IO dan tidak membaca jam sistem.

## Belum / catatan lingkungan

- F0 Android belum dikerjakan: Android SDK/NDK/JDK belum terverifikasi di host ini
  (`ANDROID_HOME` kosong; `adb` ada). Go terpasang 1.26.4, bukan 1.27.5; Wails v3.1.0 ada.
- F2 server belum dibuat. Server target sudah dicek read-only:
  - SSH `root@43.157.213.127` berhasil (`VM-0-14-ubuntu`, Ubuntu 24.04.5 LTS, x86_64).
  - RAM 1.9 GiB (available ±755 MiB), disk `/` 40 GiB dengan 11 GiB bebas.
  - Docker ada; container berjalan antara lain `pgvector-postgres` (Postgres 18, port host
    5433), `9router`, `ntfy`, `passbolt`, `gatus`.
  - Caddy aktif, listen 80/443, Caddyfile sudah punya banyak subdomain `*.fhs.my.id`.
  - Go/psql/nginx/docker-compose tidak ada di server; API nanti dikompilasi lokal
    (cross-compile linux/amd64) atau pasang Go. Postgres dapat memakai container yang ada
    dengan database terpisah, atau container baru di `deploy/docker-compose.yml`.
- Belum ada hostname MedHabit yang dibuat di DNS/Caddy; perlu keputusan user
  (mis. `medhabit.fhs.my.id`) sebelum deploy F2.
- Tidak ada commit/push pada fase ini; working tree berisi file baru yang belum
  di-commit.

## Langkah berikut

1. F2a: skeleton server (`cmd/api`, config env, `/healthz`, `/readyz`), migrasi goose
   00001–00011, repo pgx, docker-compose.
2. Verifikasi live dengan Postgres nyata, lalu siapkan deploy ke server di atas.
