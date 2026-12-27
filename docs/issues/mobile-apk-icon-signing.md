# Logo APK dan update tanpa uninstall

Catatan: workflow sekarang memakai `android:assemble:apk:release` dan menerbitkan
`medhabit-release.apk`. Bagian di bawah adalah riwayat perbaikan awal saat workflow masih
memakai debug APK. Status release terbaru ada di `docs/handover/mobile-release.md`.

## Gejala

- Ikon MedHabit di menu launcher Android masih memakai ikon bawaan template Wails.
- APK hasil workflow baru tidak bisa dipasang sebagai update. Android menolak
  dengan `INSTALL_FAILED_UPDATE_INCOMPATIBLE` karena sertifikat signing berbeda
  dari APK yang sudah terpasang.
- `versionCode` selalu `1`, sehingga build berikutnya tidak punya nomor versi
  yang naik.

## Penyebab

- Workflow hanya menjalankan `assembleDebug`. Build debug memakai
  `~/.android/debug.keystore` yang dibuat otomatis oleh Gradle di runner.
  Runner GitHub Actions selalu baru, jadi debug keystore dan sertifikatnya
  berbeda pada tiap run.
- Resource `mipmap-*` masih berisi ikon template Wails dan belum ada
  `mipmap-anydpi-v26` untuk adaptive icon.

## Perbaikan

### Ikon launcher

- `scripts/generate-android-icons.py` merender logo bunga delapan kelopak
  dengan kapsul sage-krem dari `logo-mark.svg` untuk semua density.
- Foreground adaptive icon berukuran 108dp dengan logo di dalam safe zone 66dp.
  Background memakai warna krem `#FEF8ED` lewat `@color/ic_launcher_background`.
- `res/mipmap-anydpi-v26/ic_launcher.xml` dan `ic_launcher_round.xml` menunjuk
  foreground baru. PNG lama tetap ada sebagai fallback.
- `AndroidManifest.xml` sudah memakai `android:icon="@mipmap/ic_launcher"` dan
  `android:roundIcon="@mipmap/ic_launcher_round"`, jadi tidak perlu diubah.

### Signing tetap

- `app/build.gradle` membaca `ANDROID_KEYSTORE_FILE`,
  `ANDROID_KEYSTORE_PASSWORD`, `ANDROID_KEY_ALIAS`, dan `ANDROID_KEY_PASSWORD`.
  Bila keystore tersedia, build debug ditandatangani dengan signing config yang
  sama dengan release.
- `versionCode` diambil dari `APP_VERSION_CODE` dan `versionName` dari
  `APP_VERSION_NAME`. Workflow mengisi keduanya dari `github.run_number`.
- Workflow menjalankan `Prepare stable signing key` sebelum build. Step ini
  menggagalkan build dengan pesan jelas bila salah satu dari empat secrets
  belum diatur. Ini sengaja, supaya tidak ada APK baru yang terbit dengan key
  acak.
- Setelah build, `apksigner verify --print-certs` mencetak SHA-256 sertifikat
  ke log. Bandingkan nilai ini antar-run untuk memastikan key tidak berubah.

## Menyiapkan secrets

Jalankan dari root repo setelah `gh auth login`:

```bash
./scripts/setup-android-signing.sh
```

Script membuat `~/.config/medhabit/android-signing.p12` beserta password acak
di `~/.config/medhabit/android-signing.pass` (keduanya mode 600, tidak masuk
repo), lalu menyimpan empat secrets:

- `ANDROID_KEYSTORE_BASE64`
- `ANDROID_KEYSTORE_PASSWORD`
- `ANDROID_KEY_ALIAS`
- `ANDROID_KEY_PASSWORD`

Secret bisa juga diisi manual lewat GitHub Settings, tetapi nilainya tidak boleh
ditulis ke chat, issue, atau file repo.

## Update tanpa uninstall

Karena APK lama ditandatangani dengan debug key acak runner, versi yang sudah
terpasang perlu di-uninstall **sekali** sebelum memasang APK bertanda tangan
tetap. Setelah itu, APK dengan `versionCode` lebih besar dan sertifikat sama
bisa dipasang sebagai update biasa tanpa menghapus data aplikasi.

## Verifikasi

- Ikon 108px sampai 432px sudah diperiksa secara visual. Logo bunga dan
  kapsul terbaca dan berada di tengah.
- XML adaptive icon dan YAML workflow lolos parse.
- Keystore PKCS12 hasil script bisa dibaca ulang oleh `keytool`.
- Run GitHub Actions `51930223703` (run #4) selesai `success`. Step
  `Prepare stable signing key`, `Assemble debug APK`, `Verify APK (debug)`,
  upload artifact, dan publish release semuanya sukses.
- Asset release `build`: `medhabit-debug.apk` 49.810.809 B, SHA-256
  `52dc6a417f0df98ce785a54780854208bcddf5fa9e96033050d37d435745ea85`,
  versi `1.0.4` dengan versionCode `4`.
- Log `apksigner` mencatat Signer #1 `CN=MedHabit Debug` dengan SHA-256
  `62edfd449794c0d34745f0c2fa69b92946f01691cbe6540143429c6acd10159d`.
  Nilai ini sama dengan fingerprint keystore lokal, jadi build berikutnya
  memakai sertifikat yang sama.
- Isi APK memuat `res/mipmap-anydpi-v26/ic_launcher.xml`,
  `ic_launcher_round.xml`, dan foreground semua density.
- Belum diuji pasang dan update langsung di HP karena tidak ada device di host.
  Verifikasi device tetap perlu dilakukan sekali setelah uninstall APK lama.
