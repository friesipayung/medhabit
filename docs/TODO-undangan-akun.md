# TODO undangan akun pasien

Status: implementasi inti dan UI selesai, verifikasi perangkat belum · Tanggal: 2026-12-27
Ringkasan handover: `docs/handover/README.md`

Acuan: `docs/plan/07-undangan-akun.md`, `docs/design/undangan-akun.md`,
`docs/adr/ADR-008-undangan-akun.md`, `docs/issues/mobile-invite-compact-share.md`

## Fase 0 - Spike dan keputusan teknis

- [ ] Uji `getUserMedia` di WebView Wails v3 Android.
- [ ] Uji `jsQR` untuk frame kamera dan gambar dari galeri.
- [ ] Uji izin kamera Android dan `onPermissionRequest` di host Wails.
- [ ] Uji deep link `medhabit://invite` dari kamera luar.
- [x] Putuskan apakah QR scanner cukup di WebView atau perlu plugin native.
      Keputusan: cukup WebView dengan `jsqr`. `MainActivity` sudah meneruskan izin
      kamera WebView lewat `onPermissionRequest`, belum diuji di perangkat.
- [x] Tulis hasil di `docs/issues/undangan-qr-spike.md`. Isinya status host, bukti
      yang sudah ada, dan langkah uji perangkat.

## Fase 1 - Server data dan hash

- [x] Tambah migrasi `services/server/migrations/00012_care_invite_codes.sql`.
- [x] Tambah kolom `invite_code_hash text NULL` di `care_links`.
- [x] Tambah indeks unik `care_links_invite_code_hash_idx`.
- [x] Tutup semua undangan `pending` lama dengan status `rejected`, isi `decided_at`, dan
      kosongkan hash.
- [x] Tambah env `MEDHABIT_INVITE_PEPPER` minimal 32 byte.
- [x] Ganti `hashInviteCode` menjadi HMAC-SHA256 dengan pepper.
- [x] Tambah generator kode 6 karakter dengan alfabet 32 karakter.
- [x] Tambah generator token QR 32 byte.
- [x] Tambah normalisasi kode: buang spasi dan tanda hubung, ubah ke huruf besar.
- [x] Tambah test unit untuk normalisasi, hash, dan tabrakan.
- [x] Pastikan `go test ./services/server/...` hijau.

## Fase 2 - Server API

- [x] Ubah `CreateInvite` untuk kode 6 karakter, token QR, dan masa berlaku 15 menit.
- [x] Kembalikan `code`, `qr_payload`, dan `expires_at` dari `CreateInvite`.
- [x] Batasi maksimal 3 undangan `pending` per pasien.
- [x] Tambah `ResolveInvite` untuk kode atau token.
- [x] Ubah `AcceptInvite` dan `RejectInvite` untuk kode atau token.
- [x] Tambah endpoint `POST /api/v1/care/invites/resolve`.
- [x] Tambah endpoint `POST /api/v1/care/invites/accept`.
- [x] Tambah endpoint `POST /api/v1/care/invites/reject`.
- [x] Pertahankan alias path lama selama satu rilis bila diperlukan.
- [x] Tambah rate limit create, resolve, accept, dan reject.
- [x] Tambah audit `care.invite.created`, `care.invite.accepted`, `care.invite.rejected`,
      `care.invite.revoked`, dan `care.link.role_changed`.
- [x] Pastikan `incoming` pada `GET /care/invites` mengembalikan array kosong.
- [x] Tambah test integrasi untuk kode valid, kode salah, kode kedaluwarsa, kode terpakai,
      undangan sendiri, tautan ganda, dan rate limit. Test `TestCareIntegration` mencakup
      semuanya termasuk tautan pending ganda. Test middleware `TestLimitInviteAttempt`,
      `TestLimitInviteAttemptIP`, dan `TestLimitInviteCreate` mencakup rate limit.
- [x] Perbarui `docs/api/api-v3.md` setelah implementasi.

## Fase 3 - Klien mobile

- [x] Tambah paket `apps/mobile/internal/careclient`. Keputusan: tidak dibuat paket
      terpisah. Metode ditempatkan di `apps/mobile/internal/app/care.go`.
- [x] Tambah model `InviteCreatedView`, `InvitePreviewView`, dan `CarePatientView`.
      Nama aktual: `CareInviteCreated`, `CareInvitePreview`, `CarePatientView` di
      `apps/mobile/internal/app/care_models.go`.
- [x] Tambah metode `CreateCareInvite`, `ResolveCareInvite`, `AcceptCareInvite`,
      `RejectCareInvite`, `ListCareInvites`, dan `ListCarePatients`.
- [x] Tambah metode `CarePatientOverview`, `CarePatientMedications`, `CarePatientLogs`,
      `CarePatientNotes`, `CreateCareLog`, `CreateCareNote`, dan `AddCareStock`.
- [x] Tambah state `care` di `apps/mobile/frontend/src/lib/state.svelte.ts`. Keputusan:
      state halaman disimpan lokal di komponen masing-masing, tidak ada state global.
- [x] Tambah test unit untuk normalisasi kode dan pemetaan respons. Normalisasi kode
      diuji di `services/server/internal/care/invite_test.go`. Pemetaan respons diuji
      di `apps/mobile/internal/app/care_test.go`.
- [x] Pastikan data remote tidak ditulis ke SQLite pasien lokal.

## Fase 4 - UI pemilik

- [x] Ubah `apps/mobile/frontend/src/routes/patients/+page.svelte`.
- [x] Jadikan **Undang akun pendamping** tombol primer.
- [x] Jadikan **Tambah profil tanpa akun** tombol sekunder.
- [x] Tambah lencana **Mode lokal** atau **Tersinkron**. Bentuknya pemberitahuan mode
      lokal di halaman Profil pasien.
- [x] Tambah lembar **Undangan butuh akun**. Bentuknya gerbang akun di halaman
      Pendamping dan Terima undangan.
- [x] Tambah halaman `routes/invite/+page.svelte`. Path aktual: `routes/care/invite/+page.svelte`.
- [x] Tambah pemilih peran dengan default `helper`.
- [x] Tambah layar undangan siap dengan QR dan kode 6 karakter.
- [x] Tambah tombol **Bagikan**, **Salin**, **Batalkan**, dan **Selesai**.
      Berbagi memakai lembar bagikan sistem dan membawa QR PNG, teks, serta URL undangan.
      Tombol Batalkan memakai gaya danger dengan outline dan latar merah muda.
- [x] Padatkan layar undangan siap supaya QR, kode, hint, dan masa berlaku muat tanpa scroll.
- [x] Tampilkan kartu peran dengan judul satu baris dan subjudul satu baris.
      Chip Dipilih ditempatkan di kanan atas kartu aktif.
- [x] Tambah bagikan native Android lewat `ShareInvite(text, url, imageBase64)` dan `FileProvider`.
- [x] Tambah timer sisa berlaku 15 menit.
- [x] Perbarui halaman Pendamping untuk daftar undangan keluar.

## Fase 5 - UI penerima

- [x] Tambah halaman `routes/invite/accept/+page.svelte`. Path aktual:
      `routes/care/accept/+page.svelte`.
- [x] Tambah pilihan **Scan QR** dan **Masukkan kode**.
- [x] Tambah komponen `InviteCodeInput.svelte`. Input kode dipakai di halaman terima undangan.
- [x] Tambah komponen `QRScanner.svelte`. Pemindai kamera dan galeri dipakai di halaman
      terima undangan.
- [x] Tambah cadangan **Pilih dari galeri**.
- [x] Tambah pratinjau undangan sebelum menerima.
- [x] Tambah tombol **Terima undangan** dan **Tolak**.
- [x] Tambah layar sukses dan layar ditolak. Setelah diterima atau ditolak, halaman
      menampilkan kartu hasil dengan tombol kembali ke Pendamping.
- [x] Tambah gerbang akun untuk mode lokal.
- [x] Tambah penanganan izin kamera ditolak.

## Fase 6 - UI pendamping remote

- [x] Tambah halaman `routes/care/+page.svelte`.
- [x] Tampilkan daftar **Saya mendampingi**.
- [x] Tampilkan progres hari ini dan jumlah terlewat 7 hari.
- [x] Tampilkan sisa stok dan penanda perlu isi ulang.
- [x] Tampilkan catatan pasien yang dibagikan.
- [x] Tambah aksi **Catat minum** untuk helper dan manager.
- [x] Tambah aksi **Kelola obat** untuk manager. Manager bisa mengubah nama, dosis,
      satuan, jam minum, status aktif, dan menambah stok.
- [x] Sembunyikan aksi catat untuk viewer.
- [x] Tampilkan pesan offline yang jelas. Halaman Pendamping dan detail pasien
      menampilkan pemberitahuan saat koneksi putus.
- [x] Pastikan catatan pribadi obat tidak pernah tampil.

## Fase 7 - Verifikasi dan rilis

- [x] `go test ./...`
- [x] `npm run check` di `apps/mobile/frontend`
- [x] `npm run build` di `apps/mobile/frontend`
- [x] `go build` untuk aplikasi mobile. `go build .` di `apps/mobile` sukses.
- [x] Uji server dengan PostgreSQL nyata.
- [x] Uji UI 360 px lewat server mode dan browser headless. Xvfb tidak tersedia.
- [ ] Uji teks besar.
- [ ] Uji QR di perangkat Android nyata.
- [ ] Uji lembar bagikan native Android di perangkat nyata.
- [ ] Uji alur lokal, akun, dan offline.
- [x] Perbarui `docs/design/undangan-akun.md`, `docs/plan/07-undangan-akun.md`, dan
      `docs/TODO-undangan-akun.md`.
- [x] Commit dan push hanya atas perintah.
- [x] Build APK hanya atas perintah.

## Bukti verifikasi

- Server: `go test ./...` hijau, termasuk `TestCareIntegration` dengan PostgreSQL.
- Rate limit: test middleware `TestLimitInviteAttempt`, `TestLimitInviteAttemptIP`,
  dan `TestLimitInviteCreate` hijau. E2E resolve salah juga menghasilkan 404 lalu 429.
- Tautan ganda: test integrasi dan E2E HTTP membuktikan undangan pending kedua
  untuk email yang sama mendapat 409.
- Mobile Go: `go test ./...` 6 passed in 8 packages, `go build .` sukses.
- Frontend: `npm run check` 0 error, 72 warning, `npm run build` sukses.
- E2E API: buat undangan, resolve, accept, reject, tautan, peran, catat minum,
  stok, catatan, dan audit sudah diuji. Kode terpakai mengembalikan `INVITE_USED`.
- Manager: PATCH obat 200, POST stok 201, dan catatan pribadi obat tetap ada di
  PostgreSQL setelah diubah manager.
- Audit: `care.invite.created`, `care.invite.accepted`, `care.invite.rejected`,
  `care.invite.revoked`, dan `care.link.role_changed` tercatat.
- UI 360x800: halaman undangan compact muat tanpa scroll, tombol bawah berakhir di 574 px.
  Kartu peran setinggi 59 px dengan judul dan subjudul satu baris.
- UI 360x800: tombol Batalkan memakai `btn-danger`, latar merah muda dan outline merah,
  sehingga tetap terlihat di atas latar halaman.
- UI 360x800: pemilih waktu berupa dialog terpusat, pita pilihan tetap di tengah saat
  daftar jam dan menit digulir, scroll snap aktif. Pilihan 08:00 berubah menjadi 13:25
  setelah daftar digulir dan ringkasan ikut berubah.
- Share: payload native membawa QR PNG 10.914 B, teks, dan URL undangan. Lembar bagikan
  Android belum diuji di perangkat nyata.

## Definition of done

- Undangan akun bisa dibuat, dibagikan, dipindai, diterima, ditolak, dan dibatalkan.
- Kode 6 karakter dan QR menuju undangan yang sama.
- Kode berlaku 15 menit, sekali pakai, dan terkena rate limit.
- Mode lokal tidak bisa memakai undangan dan melihat penjelasan.
- Tambah profil tanpa akun tetap berfungsi sebagai opsi sekunder.
- Peran dan izin diperiksa di server.
- Pendamping remote bisa melihat dosis, sisa stok, catatan, dan mencatat sesuai peran.
- Catatan pribadi obat tidak pernah terkirim.
- Audit tercatat.
- Test hijau, dokumen diperbarui, dan bukti verifikasi tersedia.
