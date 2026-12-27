# Form obat multi-step + state back

Tanggal: 2026-12-25

## Masalah

- Form tambah/ubah obat saat ini satu halaman panjang. Di layar HP, pengguna harus
  menggulir jauh dan sulit tahu bagian mana yang belum diisi.
- Tombol back Android saat berada di form menutup aplikasi, bukan kembali ke langkah
  sebelumnya atau ke daftar obat.
- Isian yang sudah diketik hilang bila pengguna keluar dari form.

## Prinsip UX mobile

1. **Satu langkah = satu keputusan.** Pengguna tidak melihat semua field sekaligus.
2. **Progres terlihat.** Stepper 4 langkah + label "Langkah N dari 4".
3. **Aksi utama di bawah.** Tombol `Lanjut` / `Simpan obat` dan `Kembali` berada di
   area tetap (fixed) yang menghormati safe-area bawah.
4. **Back punya hierarki.** Sheet terbuka → tutup sheet; langkah > 1 → langkah
   sebelumnya; langkah 1 → keluar form ke halaman asal. Back tidak boleh menutup app
   saat masih ada state yang bisa dituju.
5. **Draft otomatis.** Setiap perubahan disimpan ke `localStorage` per pasien/obat.
   Draft dipulihkan saat form dibuka lagi dan dihapus setelah simpan berhasil.
6. **Validasi per langkah.** Pesan error muncul di langkah yang bermasalah; pengguna
   tidak dipaksa kembali ke langkah 1 untuk memperbaiki field langkah 3.

## Langkah form

| Langkah | Judul | Isi |
|---|---|---|
| 1 | Nama & dosis | Nama obat, kekuatan/keterangan, bentuk obat, dosis, satuan |
| 2 | Aturan pakai | Pola jadwal, hari mingguan, interval, siklus, batas PRN, hubungan makan, habiskan obat |
| 3 | Jam minum | Jam minum/jam jangkar dengan pemilih waktu terpusat dan daftar angka scrollable, tanggal mulai, tanggal akhir, toleransi terlambat |
| 4 | Stok & catatan | Stok awal (khusus tambah obat baru), jumlah per dosis, ambang stok, pengingat stok, catatan pribadi, catatan pengingat |

Untuk pola `prn`, langkah 3 tidak menampilkan jam; tampil penjelasan bahwa obat
dipakai sesuai kebutuhan.

## State back

- `lib/back.ts` menyimpan stack handler back. Handler paling atas dipanggil lebih dulu.
- `AppShell` tombol back memanggil `handleBack()`; bila handler mengembalikan `true`,
  navigasi link dibatalkan.
- `MedicationForm` mendaftarkan handler:
  1. sheet satuan terbuka → tutup sheet;
  2. `step > 0` → `step -= 1`, scroll ke atas;
  3. `step === 0` → `goto(backPath)`.
- Android native: `MainActivity` memakai `OnBackPressedDispatcher` (bukan hanya
  `onBackPressed` yang deprecated) lalu memanggil `window.__medhabitHandleBack()`.
  Bila JS mengembalikan `true`, activity tidak ditutup. Bila `false`, fallback ke
  `webView.goBack()` atau `finish()`.
- `app.html` menyediakan bridge `window.__medhabitHandleBack`; root layout memasang
  handler global ke `handleBack`.

## Draft

- Key: `medhabit.medicationDraft.v1:<patientId>:<medicationId|new>`.
- Isi: semua field form + `schedule` + `step` + `version`.
- Simpan otomatis lewat `$effect` setelah draft siap. Efek pertama setelah mount/reset
  dilewati supaya membuka form tanpa mengubah apa pun tidak meninggalkan draft kosong.
- Saat mount: baca draft, merge dengan default, tampilkan notice "Draft sebelumnya
  dipulihkan" + tombol "Mulai baru".
- Setelah `SaveMedication` sukses: hapus draft.
- Draft tidak masuk database dan tidak dikirim ke server.

## File yang diubah

- `apps/mobile/frontend/src/lib/components/MedicationForm.svelte` - pecah jadi 4
  langkah, validasi per langkah, draft, handler back.
- `apps/mobile/frontend/src/lib/back.ts` - registry handler back.
- `apps/mobile/frontend/src/lib/components/AppShell.svelte` - tombol back memakai
  `handleBack()`, prop `fixedActions`.
- `apps/mobile/frontend/src/routes/meds/new/+page.svelte` dan
  `apps/mobile/frontend/src/routes/meds/[id]/edit/+page.svelte` - kirim
  `fixedActions`.
- `apps/mobile/frontend/src/routes/+layout.svelte` - pasang handler global back.
- `apps/mobile/frontend/src/app.html` - bridge `__medhabitHandleBack`.
- `apps/mobile/build/android/app/src/main/java/com/wails/app/MainActivity.java` -
  `OnBackPressedDispatcher` + panggil bridge JS.
- `docs/plan/README.md` - indeks dokumen ini.

## Verifikasi

- `npm run check` → 0 error.
- `npm run build` → sukses.
- `go test ./pkg/... ./apps/mobile/... ./services/server/...` → hijau.
- Smoke desktop:
  - form menampilkan stepper 4 langkah;
  - `Lanjut` memvalidasi dan pindah langkah;
  - `Kembali`/back kembali satu langkah, bukan keluar;
  - draft terisi, keluar form, buka lagi → isian pulih;
  - simpan berhasil → draft terhapus dan pindah ke detail obat.
- Android: build APK lewat CI lalu cek tombol back fisik di HP; host tidak punya
  Android SDK/emulator.

## Di luar lingkup

- Perubahan format tanggal native (`type="date"`).
- Pengingat/alarm Android dan sinkronisasi akun.
