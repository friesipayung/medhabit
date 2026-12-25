# Safe-area Android dan pemilih satuan obat

Tanggal: 2026-12-25

## Gejala

- Di HP Android, status bar (jam, ikon notifikasi, baterai) menimpa header `.appbar`: avatar, judul, dan tombol pengaturan tertutup.
- Field **Satuan** pada form tambah/ubah obat memakai `<input list="dose-units">`. Android menampilkan datalist sebagai dialog saran bawaan yang polos dan sulit dibaca.

## Penyebab

- App berjalan edge-to-edge (`targetSdk 36`). CSS sebelumnya hanya memakai
  `env(safe-area-inset-bottom)`; tidak ada inset atas untuk `.appbar`.
- WebView Android tidak konsisten mengisi `env(safe-area-inset-top)`.
- Datalist native tidak bisa di-style dan tampil sebagai dialog OS.

## Perbaikan

### 1. Inset aman dari native ke CSS

- `MainActivity`:
  - `WindowCompat.setDecorFitsSystemWindows(window, false)` + status/navigation bar transparan.
  - Listener `setOnApplyWindowInsetsListener` pada `R.id.main_container` menghitung inset
    `systemBars() | displayCutout()` (API 30+) atau `getSystemWindowInset*()` + `DisplayCutout`
    (API 26–29), lalu mengirim CSS px ke WebView lewat `evaluateJavascript`.
  - Insets dikirim ulang saat halaman selesai dimuat dan saat konfigurasi berubah.
- `app.html` mendefinisikan `window.__medhabitApplySafeArea(top, right, bottom, left)` yang
  menulis `--safe-top/right/bottom/left` ke `document.documentElement`.
- `app.css`:
  - default `--safe-*` dari `env(safe-area-inset-*)` (desktop/iOS tetap 0);
  - `.appbar` memakai `padding-top: calc(0.65rem + var(--safe-top))`;
  - `.welcome`, `.fatal`, `.page`, `.page.no-nav`, `.page.has-fixed-actions`, `.app-foot`
    memakai `--safe-top`/`--safe-bottom`.
- Semua `env(safe-area-inset-bottom, 0px)` di mobile diganti `var(--safe-bottom)`.
- `WailsJSBridge.setStatusBar(style)` + `theme.svelte.ts` menyinkronkan warna ikon status bar
  dengan tema terang/gelap.

### 2. Pemilih satuan kustom

- `MedicationForm.svelte`: datalist diganti tombol `.unit-trigger` yang membuka bottom sheet
  `.sheet-backdrop` + `.sheet` (pola yang sama dengan sheet profil pasien).
- Enam opsi kartu 2 kolom: Tablet, Kapsul, mL, Tetes, Sachet, Unit — masing-masing dengan
  judul, keterangan, dan tanda centang untuk opsi terpilih.
- Tersedia input **Satuan lain** (opsional) + tombol **Pakai**. Escape, tombol tutup, dan
  scrim menutup sheet. Nilai disimpan tetap `tablet/kapsul/ml/tetes/sachet/unit` atau teks
  kustom apa adanya.

## Verifikasi

- `npm run check` → **0 errors, 45 warnings** (baseline warning tidak bertambah).
- `npm run build` → sukses.
- `go build -o /tmp/medhabit-mobile-test ./apps/mobile` → sukses.
- `go test ./pkg/... ./apps/mobile/... ./services/server/...` → **80 passed / 24 packages**.
- `actionlint .github/workflows/android.yml` → OK.
- Smoke desktop (Xvfb `:99`):
  - form Tambah obat menampilkan Satuan **Tablet** dan membuka sheet 6 opsi;
  - pilih **Kapsul** → sheet tertutup, field menampilkan **Kapsul**;
  - isi **Satuan lain** "sendok takar" → **Pakai** → field menampilkan **sendok takar**;
  - Escape menutup sheet.
- **Belum diverifikasi di perangkat/emulator Android**: host tidak memiliki Android SDK.
  Build APK dan tampilan inset nyata harus diverifikasi lewat GitHub Actions + HP.

## Catatan

- Nilai inset diambil dari `systemBars() | displayCutout()`; HP tanpa notch tetap mendapat
  tinggi status bar yang benar, sehingga padding tidak di-hardcode.
- `--safe-left`/`--safe-right` sudah dikirim native tetapi belum dipakai untuk offset konten
  landscape; header utama sudah aman.
