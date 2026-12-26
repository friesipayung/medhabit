# Sheet tidak full-width dan ringkasan Riwayat terlalu rapat

## Gejala
- Bottom sheet (mis. "Profil pasien") muncul sebagai panel sempit di tengah;
  bottom nav masih mengintip di kiri dan kanan.
- Di halaman Riwayat, meter kepatuhan menempel ke baris angka `100%` dan teks
  penjelas, sehingga blok ringkasan terasa padat.
- Kartu "Per hari" tampak terpotong di tepi bawah layar karena tinggi daftar
  melewati viewport; ini bukan clipping permanen, konten bisa digulir.

## Penyebab
- `app.css` mengubah `.sheet-backdrop` menjadi `display: grid` tanpa
  `grid-template-columns`. Kolom implisit mengikuti lebar konten sheet, sehingga
  `width: min(100%, 520px)` pada `.sheet` dihitung terhadap kolom yang menyusut,
  bukan lebar viewport.
- `.day-progress` dan `.meter` berada langsung di dalam `.card` tanpa wrapper
  ber-gap; meter jadi menempel ke teks.

## Perbaikan
- `.sheet-backdrop` kembali memakai flex `align-items: flex-end;
  justify-content: center`, dan `.sheet` memakai `width: 100%; max-width: 520px`.
  Padding bawah sheet ditambah menjadi `1.25rem + var(--safe-bottom)`.
- Ringkasan Riwayat dibungkus `.summary` flex-column dengan gap `0.7rem`;
  `.day-progress` boleh wrap dengan badge tetap rata kanan.

## Verifikasi
- Smoke desktop 430px dan 360px: sheet "Profil pasien" menempel tepi kiri-kanan,
  bottom nav tertutup penuh, tombol "Kelola profil pasien" utuh.
- Smoke Riwayat 360px: badge `1 dari 3 dosis` tetap satu baris dengan `33%`,
  meter berjarak dari teks, kartu "Per hari" bisa digulir sampai baris terakhir
  (`Sab, 12`) terlihat utuh di atas bottom nav.
- `npm run check`: 0 error, 48 warning; `npm run build`: sukses.
