# 01 - Riset

Tanggal: 2026-12-22. Semua fakta platform di bawah dicek ke sumber primer atau source Wails v3.0.0
yang diunduh ke module cache (`go get github.com/wailsapp/wails/v3@v3.0.0`). Yang belum dicek
ditandai **perlu spike**.

Riset pasar Indonesia (kebiasaan pengobatan, caregiver, UI/UX, laporan dokter) dipisah ke
`05-riset-pasar-indonesia.md` (2026-12-23).

## 1. Fakta platform

### Wails

| Fakta | Nilai | Sumber |
|---|---|---|
| Rilis stabil | **v3.0.0**, 26 Okt 2026 | wails.io/blog/wails-v3-released, wails.io/status |
| Mobile (Android/iOS) | **experimental**, di luar kontrak stabil desktop | wails.io/status |
| Go minimum | 1.26+ untuk development | wails.io/status |
| SDK template v3.0.0 | `compileSdk 35`, `targetSdk 35`, `minSdk 21`, ABI `arm64-v8a`, `x86_64` | `internal/commands/build_assets/android/app/build.gradle` |
| Docs master (lebih baru) | API 36, NDK 29.0.x, JDK 21 | `v3/ANDROID.md` master |
| Package JNI | **hardcoded** `com.wails.app` (`Java_com_wails_app_WailsBridge_*`) | `pkg/application/application_android.go`; pengalaman cardVault |
| Android `Notify` | post langsung; field `delay` di docstring **diabaikan** implementasi Java v3.0.0 | `mobile_features_android.go`, `WailsBridge.java` `postNotification` |
| Desktop notification schedule | ada (`notifications.Service.Schedule`) tapi timer in-process, **bukan** untuk Android | docs notifications overview |
| Native API yang berguna | `Android.StoragePath`, `SecureSet/Get/Delete` (EncryptedSharedPreferences), `Notify`, `OpenURL`, `Haptic`, event siklus hidup & `NetworkChanged` | `v3/ANDROID.md`, `mobile_features_android.go` |
| Keterbatasan Android | satu window, tanpa dialog save/dir, tray/menu no-op, asset via `WebViewAssetLoader` | `v3/ANDROID.md` |
| Host project | `build/android/` adalah Gradle project nyata, di-commit; task build hanya menambah overlay + `libwails.so` (tidak regenerate Java) | `internal/commands/build_assets/android/Taskfile.yml` |
| Java host | `MainActivity.java`, `WailsBridge.java`, `WailsJSBridge.java`, `WailsPathHandler.java` (template) | sama |
| Alternatif plugin pihak ketiga | ada `wails-mobile` plugin (notification/workmanager) tapi tidak resmi | pkg.go.dev - **ditolak** untuk fitur kritis |

### Android (yang menentukan desain notifikasi)

| Fakta | Konsekuensi |
|---|---|
| `POST_NOTIFICATIONS` runtime permission (API 33+) | minta izin saat onboarding; cek sebelum plan |
| `AlarmManager` jalan walau proses app mati | penjadwalan reminder pakai ini, bukan goroutine |
| Doze: `setExactAndAllowWhileIdle()` butuh izin `SCHEDULE_EXACT_ALARM`; tanpa izin lempar `SecurityException` di target 31+ | cek `canScheduleExactAlarms()`, fallback `setAndAllowWhileIdle()` (Doze bisa tunda) |
| Android 14+: `SCHEDULE_EXACT_ALARM` **denied by default** untuk install baru | tampilkan penjelasan + tombol ke Settings; selama belum diizinkan pakai inexact |
| `USE_EXACT_ALARM` otomatis tapi Play batasi untuk alarm/timer/kalender | jangan andalkan; pakai `SCHEDULE_EXACT_ALARM` |
| Alarm hilang saat reboot | `BOOT_COMPLETED` receiver (`RECEIVE_BOOT_COMPLETED`) untuk jadwal ulang dari penyimpanan |
| Alarm hilang saat force-stop | batasan OS, tidak bisa diakali; dosis terlewat ditangkap saat app dibuka (catch-up) |
| `ACTION_TIMEZONE_CHANGED` / `ACTION_TIME_CHANGED` masih diterima manifest receiver | simpan ulang; lebih benar rebuild plan saat app dibuka (lihat risiko) |
| Notification action perlu `BroadcastReceiver` + `PendingIntent` | "Sudah minum" / "Tunda" dikerjakan Java, hasilnya dititip ke file untuk dibaca Go |
| `setAlarmClock()` keluar dari Doze tapi status "alarm" | tidak dipakai untuk pengingat obat |

### Go dan tooling host

- Go stable terbaru: **1.27.5** (8 Des 2026) - go.dev/dl. Host sekarang: `go1.26.4` → perlu upgrade.
- Node host: v22.23.2, pnpm 11.17.0. Wails v3 meminta Node 24 (skill/pengalaman) → perlu upgrade.
- Wails CLI: `go install github.com/wailsapp/wails/v3/cmd/wails3@v3.0.0`, **setelah** pasang
  `libgtk-4-dev libwebkitgtk-6.0-dev libsoup-3.0-dev pkg-config` (CLI di-link ke GTK).
- `wails3 generate bindings` meng-compile host (GTK) - di CI harus ada GTK dev headers atau
  bindings di-commit dan dependency generate dilepas.

### OIDC (untuk kesiapan, belum diimplementasi)

- Library Go: `github.com/coreos/go-oidc/v3` + `golang.org/x/oauth2` (Authorization Code + PKCE).
- Pola aman untuk mobile: login di **system browser** (server-side flow), lalu aplikasi dapat sesi
  lewat handoff code yang di-poll dari server - tidak butuh integrasi deep-link. Ini penting karena
  Wails Android belum menyediakan penanganan deep-link siap pakai (**perlu spike** kalau mau dipakai).
- Karena v1 belum OIDC, yang disiapkan hanya: model `identities`, endpoint `/auth/providers`,
  interface `auth.Provider`, dan kolom `provider` - lihat ADR-003.

## 2. Inventory spec lama (pantau-obat v2)

Sumber: `docs/trd-v2/TRD-v2.md`, `docs/design-v2/*`, `apidoc/` (79 request), `design/` (8 halaman
user + 7 halaman admin).

**Dibawa utuh (requirement produk):**

- Persona: pasien, caregiver (`viewer`/`helper`/`manager`), admin (`admin_scope`).
- 5 pola frekuensi: `daily`, `interval`, `weekly`, `monthly_cycle`, `prn`; penyimpanan = aturan + jam,
  bukan baris per hari; occurrence key `(medication, schedule_time, slot_date, jam, menit)`.
- Log dosis: `taken`/`late` (toleransi 60 menit, bisa diatur 0–120), `skipped`, snooze maks 3×.
- Stok: `initial`/`dose`/`restock`/`adjust`/`expire`, ambang refill, estimasi habis.
- Katalog: preset publik (admin) vs katalog pribadi user; template.
- Caregiver: undangan, accept/reject/revoke, tiga tingkat izin, eskalasi 3 missed berturut-turut.
- Admin: kelola user, kurasi preset (`draft → published → archived`), statistik agregat, audit log,
  scope `users|catalog|notifications|reports`; admin tidak boleh baca isi obat pasien.
- NFR: p95 API baca <200ms/tulis <300ms, WCAG AA, target sentuh 44px, Argon2id
  (m=64MiB, t=3, p=2), rate limit login 5/menit/IP, register 3/jam/email, API umum 120/menit.

**Diubah untuk v3 (alasan ada di ADR):**

| v2 | v3 | Alasan |
|---|---|---|
| Web app + backend pusat, notifikasi dijadwalkan worker server | App mobile offline-first, reminder lokal AlarmManager | app tetap berguna tanpa sinyal; notifikasi jam minum tidak bergantung server hidup |
| Satu backend (server) | Dua backend: Go embedded (client) + Go server | data lokal, sync, caregiver tetap di server |
| Jadwal dinormalisasi (`medication_frequency` + `medication_times`) | Satu agregate `medications` + `schedule` JSONB | sync per-agregate dengan `rev` tunggal; validasi lewat `pkg/domain`, bukan CHECK DB |
| `current_qty` + `balance_after` di trigger | Stok turunan = SUM(`stock_transactions`) | tidak bisa divergen antar perangkat |
| `users.password_hash` satu tabel | `users` + `identities` + `providers` | OIDC nanti tinggal tambah identity |
| Login sesi cookie (web) | Mobile: JWT access 15m + refresh opaque 30d di secure storage; admin: cookie httpOnly | sesuai platform |
| Notifikasi in-app/webpush/telegram/email | v1 lokal Android; email/push server nanti | scope v1 |
| `medication_logs` boleh update? koreksi = soft-delete + insert | sama, ditambah `supersedes_id`; append-only di sync | audit tetap utuh |
| Foto resep object storage | tunda v1.1 | scope |

## 3. Batasan yang membentuk arsitektur

1. **Reminder harus hidup tanpa server** → jadwal dan log disimpan lokal, alarm di OS.
2. **Go proses bisa dibunuh Android** → tindakan dari notifikasi ditulis Java ke file; Go menerapkan
   saat app aktif, lalu catch-up missed dose dihitung dari aturan (deterministik).
3. **Mobile Wails experimental** → pin versi, build desktop untuk dev cepat, CI emulator smoke test.
4. **JNI package tidak boleh diganti** → `applicationId`/`namespace` tetap `com.wails.app`; nama
   terlihat diubah lewat `strings.xml`.
5. **Beberapa perangkat untuk satu user** → sync harus idempotent, konflik terdefinisi, tidak ada
   penghitung saldo yang di-share.
6. **Data kesehatan** → tidak ada analytics pihak ketiga; token di secure storage; admin tidak
   membaca isi obat; audit untuk akses caregiver.

## 4. Spike wajib sebelum coding skala besar (Fase 0)

| ID | Pertanyaan | Bukti sukses |
|---|---|---|
| S1 | Toolchain: Go 1.27.5 + Node 24 + Wails CLI v3.0.0 + Android SDK/NDK benar-benar build APK dan run di emulator | `wails3 task android:run` menampilkan app contoh di emulator |
| S2 | Patch `build/android` untuk pengingat: `WailsBridge.postNotification` menerima JSON plan → `AlarmManager` → `ReminderReceiver` posting notifikasi; action receiver menulis file | Notifikasi muncul saat app di-swipe-kill; file action terbaca Go setelah app dibuka |
| S3 | SQLite `modernc.org/sqlite` + secure storage di Android dalam Wails app | DB dibuka di `Android.StoragePath()`; `SecureSet/Get` roundtrip |
| S4 | Perilaku izin: `POST_NOTIFICATIONS`, `SCHEDULE_EXACT_ALARM` (grant + revoke), fallback inexact | Catatan perilaku di API 33–36 + kode izinnya |
| S5 | (kalau Q2 diputuskan) mode desktop Linux untuk dev cepat | `wails3 dev` jalan, binding ter-generate |

S2 adalah risiko terbesar proyek; kalau S2 gagal, rencana cadangan: pakai FCM/server push atau
foreground service (baterai boros, kurang bisa diandalkan) - putuskan setelah hasil spike.

## 5. Referensi

- Wails v3 released: https://wails.io/blog/wails-v3-released
- Wails status/roadmap: https://wails.io/status
- Android guide: https://v3.wails.io/guides/mobile/android ; `v3/ANDROID.md` di repo Wails
- Go releases: https://go.dev/dl/
- Android alarms: https://developer.android.com/develop/background-work/services/alarms
- Wails source v3.0.0: `github.com/wailsapp/wails/v3@v3.0.0` (module cache lokal)
- Spec lama: `/home/friendly/Project/pantau-obat/docs/trd-v2/TRD-v2.md`
