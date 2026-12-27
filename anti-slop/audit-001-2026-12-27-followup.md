# Laporan lanjutan audit anti-slop 001: MedHabit

- Tanggal: 2026-12-27
- Audit: `anti-slop/audit-001-2026-12-27.md`
- Nomor yang dikerjakan: 1, 2, 3, 4, 5, 6 (semua)
- Mode: AFTER, lalu pemilik memerintahkan "Go implement"
- Di-commit 2026-12-27: `388afcd` dan `9b13e40`, pushed ke `main`, APK rilis 1.0.15 dari
  tag `build` di `9b13e40` (workflow 52136915701)

## Hasil per temuan

| # | Aturan | Bukti sebelum | Perubahan | Bukti sesudah |
|---|--------|---------------|-----------|----------------|
| 1 | R-37 | `apps/admin/DESIGN.md` tidak ada | Tambah `apps/admin/DESIGN.md`: Design Read, dial 1/1/1, alasan palet, tipografi, radius, bayangan, glass, latar, state, fokus | File 2134 byte; `ls apps/admin/DESIGN.md` ada |
| 2 | R-38 | `account/+page.svelte:189` tulis mati "Server: medhabit.fhs.my.id"; app menampilkan domain produksi walau `MEDHABIT_SERVER_URL=http://127.0.0.1:18090` | `Bootstrap.ServerURL` (`apps/mobile/internal/app/models.go`), diisi `a.sess.BaseURL()` (`service.go`); halaman akun menampilkan host dari nilai itu, disembunyikan bila kosong | Layar `/account` sesudah rebuild: "Server: 127.0.0.1:18090", `hasOld: false` |
| 3 | R-10 | `grep -c backdrop-filter apps/admin/src/app.css` = 10 baris, 6 selektor | Hapus blur dari `.sidebar`, `.topbar`, `.login-card`, dan kelas `.glass` yang tidak terpakai; sisakan dua scrim (`.drawer-overlay`, `.sidebar-scrim`) | `grep -c backdrop-filter` = 2; computed login card `backdropFilter: none`, `backgroundColor: rgb(17, 20, 28)` |
| 4 | R-01 | `body::before` dua radial gradient teal | Hapus blok `body::before` | `getComputedStyle(document.body,'::before').content == 'none'`, `backgroundImage: none`; `grep -c radial-gradient` = 0 |
| 5 | R-31 komentar | 17 banner `/* ─── ... ─── */` di admin, 25 banner `/* ---- ... ---- */` + header kotak di wireframe dan tokens | Ubah tiap banner jadi label polos satu baris (`/* Buttons */`), header kotak jadi satu baris keterangan file | `grep -c '─' apps/admin/src/app.css` = 0; banner wireframe dan tokens = 0 |
| 6 | R-31 komentar | `pkg/domain/occurrence.go:60-66` blok 6 baris | Padatkan jadi 2 baris, kontrak tetap (start/end, MedicationID) | `sed -n '60,61p'` dua baris |

## Berkas yang berubah

- `apps/admin/DESIGN.md` (baru)
- `apps/admin/src/app.css` (blok latar, glass, banner komentar)
- `apps/mobile/frontend/src/routes/account/+page.svelte` (label server)
- `apps/mobile/frontend/src/tokens.css`, `apps/mobile/frontend/src/wireframe.css` (komentar)
- `apps/mobile/internal/app/models.go`, `apps/mobile/internal/app/service.go` (ServerURL)
- `pkg/domain/occurrence.go` (komentar)
- `anti-slop/audit-001-2026-12-27.md`, `anti-slop/audit-001-2026-12-27-followup.md`

Bindings Wails di-generate ulang dengan `wails3 generate bindings -ts -i -clean=true`
(folder bindings tidak dilacak git).

## Verifikasi

```
go build ./pkg/... ./services/... ./apps/mobile/internal/...   -> sukses
go test ./pkg/... ./services/... ./apps/mobile/internal/...    -> 94 test lulus, 22 paket
npm --prefix apps/mobile/frontend run check                    -> 0 error, 72 warning
npm --prefix apps/mobile/frontend run build                    -> sukses
./scripts/build-admin.sh                                       -> sukses, dist admin tersalin
npm --prefix apps/admin run check                              -> 0 error, 0 warning
go build -o bin/medhabit-api ./services/server/cmd/api         -> sukses
cd apps/mobile && go build -o bin/medhabit-server -tags server -> sukses
```

Uji jalan (server mode 18095, API 18090, DB test):

- Onboarding, `/today`, `/settings`, `/account` terbuka; label server menampilkan
  127.0.0.1:18090.
- Halaman login admin: computed `::before` kosong, kartu login solid, tanpa galat.
- Tangkapan layar login admin diperiksa: tata letak tetap wajar, tidak ada elemen hilang.
- Server dimatikan setelah verifikasi.

## Batu Delivery Gate ulang

- Hard Gate: R-37 PASS (dokumen admin ada), R-38 PASS (label dari Bootstrap), sisanya
  tidak berubah dari audit pertama (R-02, R-03, R-17, R-18, R-23..R-28, R-32..R-36,
  R-39, R-40 PASS).
- Purpose-Gate: R-01 PASS (gradient admin 0), R-10 PASS (blur 2 selektor, keduanya scrim
  overlay), R-04, R-06, R-08, R-09, R-12, R-13, R-14, R-19, R-22 PASS.
- Liveliness: dial admin sekarang tertulis (1/1/1) dan konsisten dengan UI.
- Craftsmanship: R-31 PASS (alasan tertulis di DESIGN.md admin, komentar dekoratif hilang).

## Perbaikan lanjutan (2026-12-27, setelah "Apa ada yang kurang")

- Tambah test `apps/mobile/internal/app/bootstrap_test.go`: `Bootstrap.ServerURL` dari env dan
  nilai bawaan produksi.
- Hapus kode mati: `HasAccessToken`, `hasStoredRefresh` di `apps/mobile/internal/session/session.go`;
  `archivedAt` dan `var _ = errors.Is` di `services/server/internal/care/read.go`; import `errors`.
- Drift dokumen: `docs/handover/architecture.md` (ServeMux, hapus baris `pkg/contract` dan
  `pkg/syncproto`; folder kosongnya dihapus), catatan di ADR-001 dan docs/plan/README,
  `apps/mobile/internal/app/core.go` `Version` jadi "1.0.14", catatan di mobile-release.md,
  manifest `allowBackup="false"` dan catatan di ADR-004.
- Ketemu saat verifikasi: handover README mengklaim aplikasi punya laporan dokter, padahal
  tidak ada layar maupun method Go untuk itu. Klaim dikoreksi dan dicatat di known-issues.

## Verifikasi klik lanjutan

Mobile, 360x800, server mode, DB lokal kosong:

1. `/meds/new` 4 langkah: Metformin 500 mg 1 tablet, Harian, 08:00 -> simpan -> detail obat
   tampil, toast "Obat ditambahkan."
2. `/today`: dosis 08:00 berstatus Terlewat -> "Catat diminum" -> progres 1 dari 1 (100%),
   label "Diminum 23:07".
3. `/history`: kepatuhan 14 hari 100%, 1/1 dosis, grafik per hari Min 27 100%.
4. `/notes`: "Tulis catatan baru" -> isi "Pusing ringan setelah sarapan" -> tampil di daftar,
   toast "Catatan ditambahkan."
5. Daftar akun di `/account` tidak diklik karena butuh mengetik kata sandi ke form.

Admin, 1280x900, sesi lewat cookie:

1. `/admin/users` -> baris User Uji -> Detail -> "Nonaktifkan akun" tanpa alasan ditolak
   (`toggleActive` memeriksa `actionReason`), lalu dengan alasan "Akun uji coba audit anti-slop"
   berhasil (panel berubah jadi "Aktifkan akun").
2. `/admin/audit`: tercatat aksi `user.deactivate` dengan alasan tersebut.
3. `/admin/jobs`, `/admin/catalog`, `/admin/audit` dibuka, tanpa error console.

Belum diklik: buat/terima undangan lewat UI (butuh sesi akun), kamera QR, ekspor laporan
(fitur belum ada di aplikasi).

Sisa data di DB test: `uji-antislop@medhabit.test` (nonaktif), admin `audit@medhabit.test`
dan `audit2@medhabit.test`.

## Sisa

- Belum diklik: buat/terima undangan lewat UI, kamera QR.
- Fitur laporan dokter dan ekspor PDF belum ada di aplikasi mobile (dicatat di known-issues).
- Observasi lama tidak diubah: border input admin rasio 1.48 (R-25 hanya mengatur teks),
  server mode tanpa fallback SPA.
- Sudah di-commit dan di-push; rilis 1.0.15 ada di tag `build`.
