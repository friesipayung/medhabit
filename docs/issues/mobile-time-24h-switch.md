# Jam minum 24 jam dan switch pengingat

Tanggal: 2026-12-25

## Gejala

- Baris **Jam minum** menampilkan waktu dua kali: input native `08:00 AM` lalu teks
  `08:00` di sebelahnya. Format 12 jam muncul karena `<input type="time">` mengikuti
  locale perangkat, bukan `lang="id"`.
- Switch **Pengingat stok menipis** di Pengaturan rusak: track hampir tidak terlihat,
  thumb terlalu besar/offset, dan state ON/OFF sulit dibaca.

## Penyebab

- Setiap baris punya `<input type="time">` + `<span class="time-note">` yang mengulang
  nilai 24 jam dari `scheduleSummary`.
- Ada dua definisi `.switch`: `wireframe.css` memakai `::before` (track) + `::after`
  (thumb), sedangkan `app.css` menimpa `.switch` dengan track/background sendiri tetapi
  tidak menghapus `::before`. Keduanya aktif bersamaan.

## Perbaikan

- Tambah `Time24Input.svelte`:
  - input teks 24 jam `HH:MM`, `inputmode="numeric"`, placeholder `HH:MM`;
  - menerima ketikan longgar: `9`, `930`, `0930`, `9:30`, `09:30`;
  - normalisasi saat blur/Enter, revert ke nilai lama bila tidak valid;
  - Enter tidak men-submit form.
- `parseClock24()` di `utils.ts` untuk parsing tersebut.
- `MedicationForm`: hapus `.time-note`; semua baris Jam minum memakai `Time24Input`;
  input melebar mengisi baris, tombol hapus di kanan. Ringkasan pola tetap 24 jam.
- `settings`: field Jam tenang (Mulai/Selesai) memakai `Time24Input`, sehingga
  `21:30`/`06:00` tampil 24 jam tanpa picker AM/PM.
- Hapus blok `.switch` duplikat di `app.css`; pakai definisi kanonik `wireframe.css`
  (track `::before`, thumb `::after`, min-height 44px).

## Verifikasi

- `npm run check` → **0 errors, 45 warnings** (baseline).
- `npm run build` → sukses.
- `go test ./pkg/... ./apps/mobile/... ./services/server/...` → **80 passed / 24 packages**.
- Smoke desktop:
  - Jam minum hanya menampilkan `08:00` untuk tiap baris, tanpa teks duplikat;
  - ketik `930` + Tab → field menjadi `09:30`, ringkasan ikut berubah;
  - ketik `2500` + Tab → revert ke `09:30`;
  - Pengaturan Jam tenang menampilkan `21:30` dan `06:00`;
  - switch stok tampil sebagai pill track + thumb di dalam; klik mengubah ON ↔ OFF.

## Belum diverifikasi

- Tampilan/inset di perangkat Android nyata; host tidak punya Android SDK.
  Perlu build APK lewat CI lalu cek di HP.

## Pembaruan 2026-12-27

- `Time24Input` bukan lagi input teks. Komponen sekarang tombol yang membuka dialog
  pemilih waktu terpusat.
- Dialog punya kolom jam dan menit yang scrollable, pita pilihan tetap di tengah,
  scroll snap, fade di tepi atas dan bawah, serta tombol `Batal` dan `Pilih`.
- Tombol back Android dan Escape menutup dialog. Scroll halaman di belakang dialog dikunci.
