# Detail timeline dosis per hari di Riwayat

Tanggal: 2026-12-27

## Kebutuhan

Baris **Per hari** di layar Riwayat hanya menampilkan persentase. Pengguna perlu melihat obat mana yang sudah diminum, mana yang terlambat, mana yang terlewat, dan mana yang dilewati pada hari tersebut. Detail harus bisa dibuka tanpa meninggalkan halaman Riwayat.

## Perubahan

- `HistoryDoseView` membawa `medicationId`, `name`, `doseText`, `time`, `status`, `takenTime`, `reason`, `note`, dan `prn`.
- `DayAdherenceView` membawa `items` berisi timeline dosis per hari. `items` selalu array, termasuk untuk hari tanpa dosis.
- `historyTimelineItems` menghitung timeline di app layer memakai `domain.Slot` dan `store.Log` dengan aturan klasifikasi yang sama dengan kartu kepatuhan.
- Log koreksi `supersede` dipilih lewat log aktif terbaru per `domain.OccurrenceKey`, sehingga log lama yang sudah dihapus tidak tampil dua kali.
- Pemakaian PRN ditampilkan sebagai item dengan penanda `PRN`.
- Baris **Per hari** menjadi tombol yang membuka bottom sheet timeline.
- Bottom sheet menampilkan jam jadwal, nama obat, dosis, chip status berikon, waktu diminum, alasan dilewati, dan catatan.
- Tombol back Android dan tombol Escape menutup bottom sheet.
- Server tidak perlu diubah karena data dihitung dari data lokal yang sudah ada.

## Verifikasi

- `go test ./...` hasil 84 lulus, 0 gagal.
- `npm run check` mobile hasil 0 error, 60 peringatan.
- `npm run build` frontend mobile sukses.
- `go build` binary mobile sukses.
- Smoke desktop Xvfb:
  - layar Riwayat menampilkan baris **Per hari** dengan chevron.
  - baris **Sabtu, 26 Desember 2026** membuka sheet dengan ringkasan **2 diminum (1 terlambat) · 1 terlewat**.
  - **Paracetamol** tampil sebagai **Terlambat** dengan **Diminum 13:30** dan catatan **Sesudah makan**.
  - **Amoxicillin** tampil sebagai **Diminum** dengan **Diminum 08:00** dan catatan **Sesudah makan**.
  - **Vitamin D** tampil sebagai **Terlewat** dengan **Tidak ada catatan**.
  - hari tanpa dosis menampilkan **Tidak ada dosis terjadwal pada hari ini.**

## Belum diverifikasi

- Uji pada perangkat Android nyata.
- Uji tombol back Android untuk menutup bottom sheet.
- Uji tampilan PRN di UI, cakupan PRN baru diuji lewat unit test.
- Uji sync live data timeline ke server produksi.
