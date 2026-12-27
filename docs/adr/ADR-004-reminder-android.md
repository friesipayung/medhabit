# ADR-004 - Pengingat obat memakai AlarmManager lokal lewat patch host Android

Status: diterima (rancangan), tergantung spike S2 · Tanggal: 2026-12-22

## Konteks

- `application.Android.Notify` di Wails v3.0.0 hanya posting langsung (delay diabaikan).
- Pengingat obat harus muncul walau app di-swipe-kill; tidak boleh bergantung server.
- Android membatasi background: Doze, `POST_NOTIFICATIONS`, `SCHEDULE_EXACT_ALARM` (denied by
  default Android 14+), alarm hilang saat reboot/force-stop.

## Keputusan

- Rencana alarm (30 hari) dibangun Go (`internal/notify`) memakai `pkg/domain`, dikirim lewat JSON
  `command=reminder_plan` ke `Android.Notify`.
- Patch Java host di `build/android` (di-commit):
  - `WailsBridge.postNotification` cabang perintah;
  - `ReminderScheduler` menyimpan plan + menjadwalkan satu alarm berikutnya;
  - receiver notifikasi + action (`taken` → append file action, `snooze` maks 3×);
  - `BootReceiver` + `TimeChangeReceiver`;
  - manifest izin + `allowBackup=false`.
- Catatan 2026-12-27: `allowBackup=false` sudah dipasang di manifest walau pengingat belum
  dikerjakan, supaya data lokal dan token sesi tidak ikut backup perangkat.
- Aksi dari notifikasi ditulis Java ke `filesDir/reminder-actions.jsonl`; Go membacanya saat
  start/resume (Go tidak hidup saat receiver jalan).
- Go menjalankan catch-up missed deterministik setiap start/resume.
- Fallback: tanpa izin exact alarm → `setAndAllowWhileIdle` (bisa telat); UI memberi penjelasan dan
  tombol ke Settings.
- Tidak menggunakan `USE_EXACT_ALARM` (dibatasi kebijakan Play).
- Alternatif ditolak: plugin pihak ketiga `wails-mobile` (tidak resmi); foreground service (baterai,
  tetap bisa dimatikan); FCM (butuh jaringan + Firebase, ditunda).

## Konsekuensi

- Java host harus dirawat saat upgrade Wails (diff ulang).
- Force-stop tetap menghapus alarm → keterbatasan OS yang harus dijelaskan di UI.
- Perubahan timezone saat app tertutup bisa membuat alarm sementara bergeser; rebuild saat app
  dibuka.
- Wajib bukti emulator: swipe-kill, reboot, revoke izin, snooze 3× (Fase 5).
