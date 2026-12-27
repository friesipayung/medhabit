# Ubah waktu diminum setelah mencatat dosis

Tanggal: 2026-12-26

## Kebutuhan

Pengguna sering mencatat dosis yang terlewat beberapa jam setelah benar-benar minum. Setelah menekan **Catat diminum**, waktu yang tersimpan adalah waktu tombol ditekan. Waktu itu perlu bisa dikoreksi ke waktu minum yang sebenarnya. Status **Diminum** atau **Terlambat** harus dihitung ulang dari waktu yang dikoreksi.

## Perubahan

- `DoseActionInput` menerima `takenTime` format `HH:MM`.
- `RecordDose` memakai `takenTime` pada tanggal slot dosis. Tanpa `takenTime`, perilaku lama tetap memakai waktu sekarang.
- Status dihitung ulang dengan toleransi jadwal. Waktu di masa depan dan format jam tidak valid ditolak.
- Koreksi memakai log baru dengan `supersede`, bukan mengubah baris lama. Stok tidak dikurangi dua kali. Catatan lama ikut dipertahankan.
- Menyimpan menit yang sama tidak membuat log koreksi baru.
- `DoseView` membawa `note` agar koreksi waktu tidak menghapus catatan.
- Layar Hari ini menambah tombol **Ubah waktu** pada dosis yang sudah diminum. Sheet ubah waktu memakai `Time24Input` yang membuka dialog pemilih terpusat.
- Label waktu berubah dari **Dicatat** menjadi **Diminum**.
- Server tidak perlu diubah karena payload `taken_at`, `status`, dan operasi `supersede` sudah didukung.

## Verifikasi

- `go test ./...` hasil 83 lulus, 6 dilewati, 0 gagal.
- `npm run check` mobile hasil 0 error, 60 peringatan.
- `npm run build` frontend mobile sukses.
- `go build` binary mobile sukses.
- Smoke desktop Xvfb:
  - baris **Terlambat** menampilkan **Diminum** dan tombol **Ubah waktu**.
  - sheet **Waktu diminum Paracetamol 500** terbuka dengan field 24 jam.
  - hour 08 dan minute 00 dipilih lewat time picker.
  - **Simpan waktu** menutup sheet dan menampilkan toast.
  - baris berubah menjadi badge **Diminum** dengan teks **Diminum 08:00 · sendiri**.
- Bukti SQLite setelah simpan:
  - log lama berstatus `late` diberi `deleted_at`.
  - log baru berstatus `taken`, `taken_at` 08:00, catatan `Sesudah makan` tetap ada.
  - `supersedes_id` menunjuk log lama.

## Belum diverifikasi

- Uji pada perangkat Android nyata.
- Uji sync live setelah koreksi waktu ke server produksi.
