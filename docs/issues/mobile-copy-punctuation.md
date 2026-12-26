# Copy UI tanpa em dash dan titik koma

## Permintaan

Semua wording tidak boleh memakai em dash atau titik koma. Ikon APK harus tetap
tampil di menu Android. Build APK harus bisa di-update tanpa uninstall.

## Perubahan copy

- Em dash U+2014 diganti dengan `-` atau `·` di seluruh teks repo yang bisa
  diedit, termasuk copy aplikasi mobile, console admin, pesan error server,
  README, workflow, dan dokumen.
- Copy UI memakai pemisah `·` untuk informasi seperti `WIB · Asia/Jakarta`.
- Placeholder kosong memakai `-`.
- Titik koma di copy UI dihapus. Contoh: `Opsional. Harus lebih dari 0.` dan
  `Tidak ada jam tetap. Catat saat diminum di layar Hari ini.`
- Pesan error server yang tampil di UI juga diubah menjadi dua kalimat.
- Entitas HTML `&amp;` bukan tanda baca dan tidak diubah.

## Verifikasi

- Pencarian em dash U+2014 di source mobile, admin, server, docs, README, dan
  workflow menghasilkan 0.
- Sisa em dash di hasil build mobile dan admin berasal dari string error
  internal library Svelte, bukan copy aplikasi.
- `npm run check` mobile: 0 error. Admin: 0 error.
- `npm run build` mobile dan admin: sukses.
- `go test ./pkg/... ./apps/mobile/... ./services/server/...`: 80 lulus di 24
  paket.

## Terkait

- Ikon launcher dan signing APK: `docs/issues/mobile-apk-icon-signing.md`.
