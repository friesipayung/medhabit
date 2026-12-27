# Release Mobile Android

## Status release saat handover

| Item | Nilai |
|---|---|
| Versi | 1.0.14 |
| Commit | `24e62ea` |
| Workflow run | `52107045611` |
| Asset | `medhabit-release.apk` |
| Ukuran | 49.909.945 B |
| Sha256 | `5a2b25e517740deee58cb02f327b3394fc72f033e4f407292aadc0b7775198bd` |
| URL | `https://github.com/friesipayung/medhabit/releases/download/build/medhabit-release.apk` |
| Package | `com.wails.app` |
| Nama tampilan | MedHabit |
| ABI | arm64-v8a dan x86_64 |
| Mode | release |

## Workflow

Workflow ada di `.github/workflows/android.yml`.

Trigger:

- Push tag `build`.
- `workflow_dispatch`.

Versi diambil dari nomor run:

- `versionName`: `1.0.${{ github.run_number }}`
- `versionCode`: `${{ github.run_number }}`

Konstanta `Version` di `apps/mobile/internal/app/core.go` mengikuti `versionName` rilis
terakhir; naikkan nilainya bersama rilis.

Langkah utama:

1. Checkout.
2. Setup Go, Node 22, dan Java 21.
3. Install dependensi GTK, WebKit, dan Wails CLI v3.1.0.
4. Install Android SDK platform 36, build-tools 36.0.0, platform-tools, dan NDK.
5. Install dependensi frontend dan generate binding Wails.
6. Build shared library arm64 dan x86_64.
7. Siapkan signing key dari secret GitHub.
8. Build release APK.
9. Verifikasi APK dengan `apksigner`.
10. Upload artifact `medhabit-android-release-apk`.
11. Publish GitHub Release tag `build` dengan asset `medhabit-release.apk`.

## Secret yang dibutuhkan

Workflow sengaja gagal bila secret berikut kosong:

- `ANDROID_KEYSTORE_BASE64`
- `ANDROID_KEYSTORE_PASSWORD`
- `ANDROID_KEY_ALIAS`
- `ANDROID_KEY_PASSWORD`

Jangan menyalin nilai secret ke repo, chat, atau log. Akses ke GitHub Actions secrets
harus diserahkan terpisah.

## Membuat release baru

```bash
cd /home/friendly/Project/medhabit

# Pastikan perubahan sudah di-commit dan di-push ke main
git status
git push git@github.com:friesipayung/medhabit.git main

# Pindahkan tag build ke commit terbaru
git tag -f build HEAD
git push --force git@github.com:friesipayung/medhabit.git refs/tags/build

# Pantau workflow
gh run list --workflow android.yml --limit 3
gh run watch <RUN_ID> --exit-status
```

Remote `origin` memakai HTTPS dan tidak punya scope `workflow` untuk push. Push ke repo
pribadi memakai remote SSH `git@github.com:friesipayung/medhabit.git`.

## Verifikasi APK

```bash
cd /home/friendly/.hermes/cache/scratch
rm -f medhabit-release.apk
gh release download build --repo friesipayung/medhabit \
  --pattern medhabit-release.apk --clobber
stat -c '%s' medhabit-release.apk
sha256sum medhabit-release.apk

unzip -p medhabit-release.apk AndroidManifest.xml \
  | strings -el | grep -E '^1\.0\.' | head -2
```

Frontend tidak muncul sebagai asset terpisah di APK. Frontend dibundel ke dalam
`libwails.so`. Untuk mengecek string UI tertentu, pakai:

```bash
unzip -p medhabit-release.apk lib/arm64-v8a/libwails.so \
  | strings | grep -E 'teks yang dicari'
```

## Catatan signing dan update

- APK ditandatangani dengan signing key tetap dari GitHub Actions secrets.
- Bila perangkat masih terpasang APK dengan signature berbeda, uninstall sekali sebelum
  install APK release baru.
- Setelah signature sama, update bisa dilakukan tanpa uninstall.

## Verifikasi UI lokal

Untuk mengecek halaman sebelum release:

```bash
cd /home/friendly/Project/medhabit/apps/mobile
wails3 task build:server

XDG_DATA_HOME=/tmp/medhabit-ui \
MEDHABIT_SERVER_URL=http://127.0.0.1:18090 \
WAILS_SERVER_PORT=18095 \
./bin/medhabit-server
```

Buka `http://127.0.0.1:18095/` di browser. Viewport acuan 360x800. Xvfb tidak tersedia di
host pengembangan, jadi verifikasi memakai server mode dan browser headless.

## Masalah yang diketahui

- Release tag `build` masih menyimpan asset lama `medhabit-debug.apk` di samping
  `medhabit-release.apk`.
- Workflow masih memakai action versi yang memicu peringatan Node 20 deprecated.
- Lembar bagikan native, QR scanner, deep link, dan tampilan teks besar belum diuji di
  perangkat Android nyata.
