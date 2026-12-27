# Form obat multi-step, draft, dan back Android

Tanggal: 2026-12-25

## Gejala

- Form tambah/ubah obat berupa satu halaman panjang; di HP pengguna harus
  menggulir untuk melihat semua field.
- Tombol back Android di form menutup aplikasi.
- Isian hilang bila form ditinggalkan.

## Perubahan

- `MedicationForm.svelte` dipecah menjadi 4 langkah: Nama & dosis, Aturan pakai,
  Jam minum, Stok & catatan.
- Stepper memakai komponen CSS wireframe; setiap langkah menampilkan validasi
  sendiri dan tombol `Lanjut` / `Kembali` tetap di bawah.
- Draft disimpan ke `localStorage` dengan key per pasien/obat, dipulihkan saat
  form dibuka, dan dihapus setelah `SaveMedication` sukses.
- Efek penyimpanan pertama setelah mount/reset dilewati: membuka form tanpa
  mengubah apa pun tidak membuat draft kosong.
- `lib/back.ts` mendaftarkan stack handler; `AppShell` meneruskan tombol back ke
  handler tersebut. Di form urutannya: tutup sheet satuan → langkah sebelumnya →
  kembali ke daftar/detail.
- `MainActivity.java` memakai `OnBackPressedDispatcher`; back hardware memanggil
  `window.__medhabitHandleBack()` lebih dulu sebelum fallback `webView.goBack()`
  atau `finish()`.

## Verifikasi

- `npm run check` → 0 error, 48 warning.
- `npm run build` → sukses.
- Smoke desktop (Xvfb, WebKitGTK): form tampil 4 langkah; `Lanjut` membawa ke
  langkah 2/3/4; `Kembali` kembali ke langkah sebelumnya tanpa menutup aplikasi;
  app bar back di langkah 2 kembali ke langkah 1; app bar back di langkah 1
  kembali ke detail obat.
- Draft yang diubah tampil lagi saat form dibuka ulang dengan notice
  "Draft sebelumnya dipulihkan."; setelah `Mulai baru` draft hilang dan tidak
  muncul pada pembukaan berikutnya.
- Form baru dengan nama Amoxicillin tersimpan; DB berisi
  `01a2ad97-8d39-7b95-8157-4144474e25b2 / Amoxicillin / 1 / tablet`; localStorage
  hanya berisi `medhabit.theme` setelah simpan.
- `MainActivity.java` belum dikompilasi di host ini karena tidak ada Android SDK;
  kompilasi Java baru terjadi di GitHub Actions saat build APK berikutnya.

## Perbaikan lanjutan

- Langkah 2 tidak lagi menampilkan jam dari `scheduleSummary`; teks bantuan hanya
  menjelaskan pola dan menyebut jam diatur di langkah berikutnya.
- `Time24Input` diganti dari input teks menjadi tombol pemicu dialog picker
  jam 00–23 dan menit 00–59. Dialog terpusat, punya pita pilihan tetap di tengah,
  daftar angka scrollable dengan scroll snap, preview format 24 jam, tombol `Batal`
  dan `Pilih`, serta dukungan tombol back/Escape untuk menutup dialog.
- Form tambah obat menambahkan field `Stok awal` di langkah 4. Setelah obat
  tersimpan, `AddStock` dipanggil dengan `kind: restock`, `amount`, dan
  `reason: Stok awal`. Field tidak tampil saat mengubah obat karena stok diubah
  melalui halaman detail.

Verifikasi lanjutan:
- Smoke desktop: langkah 2 menampilkan `Diminum setiap hari. Jam diatur di langkah
  berikutnya.`; picker jam terbuka, memilih `06` mengubah preview menjadi `06:00`,
  dan `Pilih` mengubah field menjadi `06:00`.
- Save `Test Stok` dengan stok awal `10` menghasilkan detail `10 tablet` dan
  transaksi `restock +10 / Stok awal` di SQLite.
- `npm run check`: 0 error, 48 warning; `npm run build`: sukses.
