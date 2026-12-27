# Rencana undangan akun pasien lintas akun

Status: rancangan, belum implementasi · Tanggal: 2026-12-27

Terkait: `docs/adr/ADR-008-undangan-akun.md`, `docs/design/undangan-akun.md`,
`docs/TODO-undangan-akun.md`, `docs/plan/02-architecture.md`, `docs/plan/03-data-model.md`

## 1. Ringkasan

Pemilik profil pasien dapat mengundang akun MedHabit lain untuk membantu mencatat dan
mengecek obat. Akun penerima tetap login dengan akunnya sendiri. Undangan dibuat dari satu
profil pasien, lalu dibagikan sebagai QR atau 6 kode. Penerima memindai QR atau mengetik kode,
melihat izin, lalu menerima atau menolak.

Fitur ini hanya untuk akun yang tersinkron ke server. Mode lokal tetap bisa mencatat obat dan
menambah profil tanpa akun, tetapi tidak bisa membuat atau menerima undangan akun. Tambah
profil tanpa akun tetap ada sebagai opsi sekunder. Aksi utama di halaman Profil pasien adalah
**Undang akun pendamping**.

## 2. Keputusan

1. **Undangan adalah baris `care_links` berstatus `pending`.** Tidak ada tabel undangan baru.
   Saat diterima, baris yang sama menjadi tautan `accepted` dengan `caregiver_id`.
2. **Kode 6 karakter dan token QR menuju undangan yang sama.** Kode memakai alfabet 32 karakter
   tanpa huruf atau angka yang mirip. Token QR adalah 32 byte acak.
3. **Berlaku 15 menit dan sekali pakai.** Diterima, ditolak, dibatalkan, atau kedaluwarsa berarti
   kode tidak bisa dipakai lagi.
4. **Tidak wajib email.** Penerima tidak diketahui sampai kode atau QR dipakai. Email tetap
   opsional dan tidak dipakai di UI v1.
5. **Hanya akun tersinkron.** Mode lokal menampilkan gerbang akun. Tombol tetap terlihat,
   tetapi menjelaskan syaratnya.
6. **Profil tanpa akun tetap ada sebagai opsi sekunder.** Alurnya tidak dihapus. Hanya posisi
   tombol yang berubah.
7. **Data remote tidak dicampur ke SQLite pasien sendiri.** Pasien yang didampingi tampil di
   halaman Pendamping dan memakai endpoint `care` yang sudah ada.
8. **Peran tetap `viewer`, `helper`, `manager`.** Arti dan izinnya mengikuti `docs/plan/02-architecture.md`.

## 3. Alur pengguna

### 3.1 Pemilik membuat undangan

1. Buka Profil pasien.
2. Tekan **Undang akun pendamping**.
3. Pilih peran. Default **Bantu catat minum**.
4. Tekan **Buat undangan**.
5. Layar undangan siap menampilkan QR, kode 6 karakter, masa berlaku, tombol bagikan,
   salin, batalkan, dan selesai.
6. Undangan berstatus `pending` sampai penerima menerima atau menolak.

### 3.2 Penerima menerima undangan

1. Buka Pendamping, lalu **Terima undangan**.
2. Pilih **Scan QR** atau **Masukkan kode**.
3. Sistem menampilkan pratinjau: nama pasien, nama pengundang, hubungan, peran, dan izin.
4. Penerima menekan **Terima undangan** atau **Tolak**.
5. Setelah diterima, pasien muncul di bagian **Saya mendampingi**.

### 3.3 Mode lokal

1. Buka Profil pasien atau Pendamping.
2. Tekan **Undang akun pendamping**.
3. Muncul lembar **Undangan butuh akun**.
4. Pilihan: **Masuk ke akun** atau **Tambah profil tanpa akun**.

## 4. Peran dan izin

| Peran | Label UI | Boleh | Tidak boleh |
|---|---|---|---|
| `viewer` | Hanya melihat | Lihat jadwal, riwayat, catatan, sisa stok, laporan | Catat dosis, ubah obat, ubah stok, undang orang |
| `helper` | Bantu catat minum | Semua izin viewer, catat dosis, tambah catatan | Ubah obat, ubah jadwal, ubah stok, undang orang |
| `manager` | Kelola jadwal obat | Semua izin helper, ubah obat, jadwal, stok | Lihat catatan pribadi obat, undang orang |

Aturan tambahan:

- Pemilik profil tetap pemilik. Pendamping tidak bisa mengundang pendamping lain.
- Pendamping tidak bisa mengubah profil pasien atau menghapus pasien.
- Catatan pribadi obat (`medications.notes`) tidak pernah dikirim ke pendamping.
- Peran diperiksa di server pada setiap request, bukan hanya di UI.

## 5. Kontrak API usulan

Semua endpoint memakai autentikasi akun yang sudah ada. Semua respons memakai bentuk `data`
yang sama dengan API v3.

### 5.1 Membuat undangan

`POST /api/v1/care/invites`

Request:

```json
{
  "patient_id": "uuid",
  "role": "helper",
  "relation": "Anak"
}
```

Respons:

```json
{
  "id": "uuid",
  "patient_id": "uuid",
  "role": "helper",
  "relation": "Anak",
  "code": "K7M-2QX",
  "qr_payload": "medhabit://invite?token=...",
  "expires_at": "2026-12-27T09:15:00+07:00"
}
```

Aturan:

- Hanya pemilik profil (`patients.account_id = user_id`) yang boleh membuat undangan.
- `role` default `helper`.
- `relation` maksimal 40 karakter.
- Maksimal 3 undangan `pending` per pasien.
- Kode dan token hanya dikembalikan sekali.
- Kode dan token disimpan sebagai hash, bukan nilai asli.

### 5.2 Membaca undangan

`POST /api/v1/care/invites/resolve`

Request:

```json
{
  "code": "K7M-2QX"
}
```

atau

```json
{
  "token": "token-dari-qr"
}
```

Respons:

```json
{
  "invite_id": "uuid",
  "patient_name": "Ibu Sumarni",
  "owner_name": "Sari Wulandari",
  "owner_relation": "Anak",
  "relation": "Anak",
  "role": "helper",
  "expires_at": "2026-12-27T09:15:00+07:00"
}
```

Aturan:

- Hanya untuk pengguna yang sudah login.
- Tidak membocorkan email, nomor telepon, atau data pasien lain.
- Undangan yang sudah dipakai atau kedaluwarsa mengembalikan galat yang jelas.
- Pengguna yang sama dengan pemilik profil ditolak.

### 5.3 Menerima atau menolak

`POST /api/v1/care/invites/accept`

`POST /api/v1/care/invites/reject`

Request sama dengan `resolve`. Respons berupa `care.Link` yang sudah diperbarui.

Aturan:

- Hanya status `pending` yang boleh diproses.
- Wajib memakai transaksi dan `FOR UPDATE`.
- Setelah berhasil, hash kode dan token tetap disimpan agar percobaan ulang
  mengembalikan `INVITE_USED`. Status `accepted` atau `rejected` mencegah pemakaian ulang.
- Jika pasangan pasien dan akun sudah `accepted`, kembalikan konflik.
- Tulis audit `care.invite.accepted` atau `care.invite.rejected`.
- Fanout perubahan `care_link` ke pemilik dan penerima.

### 5.4 Daftar dan pengelolaan

Endpoint yang sudah ada tetap dipakai:

- `GET /api/v1/care/invites` untuk undangan keluar `pending`.
- `GET /api/v1/care/links` untuk tautan yang sudah ada.
- `PATCH /api/v1/care/links/{id}` untuk ubah peran.
- `DELETE /api/v1/care/links/{id}` untuk cabut akses atau batalkan undangan.
- `GET /api/v1/care/patients` untuk daftar pasien yang didampingi.
- `GET /api/v1/care/patients/{id}/overview`
- `GET /api/v1/care/patients/{id}/medications`
- `GET /api/v1/care/patients/{id}/logs`
- `POST /api/v1/care/patients/{id}/logs`
- `GET /api/v1/care/patients/{id}/notes`
- `POST /api/v1/care/patients/{id}/notes`
- `POST /api/v1/care/patients/{id}/stock`

`incoming` pada `GET /care/invites` tidak lagi diisi dari email. Field tetap ada untuk
kompatibilitas, isinya array kosong.

### 5.5 Galat

- `INVITE_NOT_FOUND` untuk kode atau token yang tidak dikenal.
- `INVITE_EXPIRED` untuk undangan lewat 15 menit.
- `INVITE_USED` untuk undangan yang sudah diterima atau ditolak.
- Undangan yang dibatalkan pemilik tidak lagi ditemukan dan mengembalikan
  `INVITE_NOT_FOUND`.
- `INVITE_SELF` untuk pemilik yang mencoba menerima undangannya sendiri.
- `INVITE_ALREADY_LINKED` untuk pasangan pasien dan akun yang sudah terhubung.
- `INVITE_RATE_LIMITED` untuk terlalu banyak percobaan.

Pesan UI tidak menampilkan kode galat. Pesan UI memakai kalimat yang sudah ditetapkan di
`docs/design/undangan-akun.md`.

## 6. Data model

Migrasi baru: `services/server/migrations/00012_care_invite_codes.sql`.

Perubahan `care_links`:

- Tambah `invite_code_hash text NULL`.
- Pakai `invite_token_hash` yang sudah ada untuk token QR.
- `invite_expires_at` sudah ada, isi 15 menit dari waktu server.
- `invite_email` tetap ada dan boleh NULL. Tidak dipakai UI v1.
- Indeks unik baru `care_links_invite_code_hash_idx` pada `invite_code_hash` saat tidak NULL.
- Indeks unik `care_links_invite_token_hash_idx` sudah ada.

Data lama:

- Semua undangan `pending` dari alur 8 karakter ditutup saat migrasi.
- Status diubah menjadi `rejected`, `decided_at` diisi, hash dikosongkan.
- Pengguna perlu membuat undangan baru. Ini disengaja karena format dan masa berlaku berubah.

Hash:

- Kode dan token di-hash dengan HMAC-SHA256 memakai secret server `MEDHABIT_INVITE_PEPPER`.
- Secret minimal 32 byte, disimpan di env server, tidak pernah dicetak.
- Normalisasi kode: buang spasi dan tanda hubung, ubah ke huruf besar.
- Token QR tidak dinormalisasi selain trim.

Audit:

- `care.invite.created`
- `care.invite.accepted`
- `care.invite.rejected`
- `care.invite.revoked`
- `care.link.role_changed`

## 7. Keamanan

1. **Entropi kode.** Alfabet 32 karakter, panjang 6, sekitar 30 bit. Cukup dengan masa berlaku
   15 menit dan rate limit. Jangan memakai 6 digit angka.
2. **Rate limit.** `resolve` dan `accept` maksimal 10 percobaan per menit per pengguna dan
   30 percobaan per menit per IP. `create` maksimal 5 undangan per menit per pengguna.
3. **Hash dengan pepper.** Hash polos SHA-256 terlalu mudah di-brute force jika database bocor.
   Wajib HMAC dengan secret server.
4. **Sekali pakai.** Transaksi mengunci baris, memeriksa status, lalu mengosongkan hash.
5. **Tidak ada kebocoran daftar.** Kode salah dan token salah memberi galat yang sama.
6. **Tidak ada undangan diri sendiri.** Diperiksa saat membuat dan saat menerima.
7. **Tidak ada eskalasi peran.** Peran undangan ditetapkan pemilik. Penerima tidak bisa memilih
   peran atau mengubahnya.
8. **Audit.** Semua perubahan penting dicatat.
9. **QR.** QR hanya membawa token acak. Jangan menaruh nama pasien, email, atau data kesehatan
   di dalam QR.
10. **Deep link.** Jika QR dibuka dari kamera luar, aplikasi hanya boleh membuka halaman
    pratinjau. Penerimaan tetap butuh login dan tombol Terima undangan.

## 8. Mobile

### 8.1 Klien

Tambahkan paket `apps/mobile/internal/careclient` atau perluas klien session yang ada.

Model baru:

- `InviteCreatedView`: id, patient id, role, relation, code, QR payload, expires at.
- `InvitePreviewView`: invite id, patient name, owner name, owner relation, relation, role,
  expires at.
- `CarePatientView`: id, name, relation, owner name, owner relation, role, today taken,
  today total, missed 7, medication names, low stock count.

Metode service:

- `CreateCareInvite`
- `ResolveCareInvite`
- `AcceptCareInvite`
- `RejectCareInvite`
- `ListCareInvites`
- `ListCarePatients`
- `CarePatientOverview`
- `CarePatientMedications`
- `CarePatientLogs`
- `CarePatientNotes`
- `CreateCareLog`
- `CreateCareNote`
- `AddCareStock`

State:

- `care.outgoingInvites`
- `care.patients`
- `care.loading`
- `care.error`
- `care.lastSync`

Data remote tidak ditulis ke tabel pasien lokal. Cukup di memori selama sesi. Jika aplikasi
ditutup, data diambil ulang dari server.

### 8.2 Layar

- `routes/patients/+page.svelte`
  - Tombol primer **Undang akun pendamping**.
  - Tombol sekunder **Tambah profil tanpa akun**.
  - Lencana **Mode lokal** atau **Tersinkron**.
  - Lembar **Undangan butuh akun**.
- `routes/care/invite/+page.svelte`
  - Pilih peran.
  - Undangan siap dengan QR, kode, bagikan, salin, batalkan, dan selesai.
  - Kartu peran dengan judul dan subjudul satu baris, chip Dipilih di kanan atas.
- `routes/care/accept/+page.svelte`
  - Pilihan scan QR atau masukkan kode.
  - Pratinjau undangan.
  - Terima, tolak, sukses.
- `routes/care/+page.svelte`
  - Daftar **Saya mendampingi**.
  - Ringkasan pasien, dosis hari ini, sisa stok, catatan.
  - Aksi sesuai peran.
- Komponen:
  - `InviteCodeInput.svelte`
  - `QRScanner.svelte`
  - `InviteGate.svelte`
  - `RolePicker.svelte`

### 8.3 QR scanner

Rencana utama: WebView Android memakai `getUserMedia` dan `jsQR` yang dibundel di frontend.
Cadangan: input file dengan `capture="environment"`, lalu decode gambar yang sama. Tidak ada
plugin kamera native di MVP. Perlu spike untuk izin kamera WebView dan `onPermissionRequest`.

Jika kamera tidak tersedia atau izin ditolak, tampilkan tombol **Masukkan kode**. Jangan
membuat alur buntu.

## 9. UX dan copy

- Aksi utama di Profil pasien: **Undang akun pendamping**.
- Aksi sekunder: **Tambah profil tanpa akun**.
- Judul undangan siap: **Undangan siap**.
- Kode ditampilkan `XXX-XXX` dengan font monospace.
- Masa berlaku: **Berlaku 15 menit**.
- Peringatan: **Belum ada akses sampai diterima**.
- Tombol bagikan: **Bagikan**.
- Tombol salin: **Salin**.
- Tombol batalkan: **Batalkan** dengan gaya danger, outline dan latar merah muda.
- Tombol selesai: **Selesai**.
- Bagikan membawa gambar QR, teks, dan URL undangan.
- Gerbang lokal: **Undangan butuh akun**.
- Semua copy mengikuti `docs/design/undangan-akun.md` dan tidak memakai em dash atau titik koma.

## 10. Fase implementasi

### Fase 0 - Spike QR dan deep link

- Uji `getUserMedia` di WebView Wails Android.
- Uji `jsQR` pada frame kamera dan gambar dari galeri.
- Uji izin kamera Android dan `onPermissionRequest`.
- Uji deep link `medhabit://invite` dari kamera luar.
- Tulis hasil di `docs/issues/undangan-qr-spike.md`.

### Fase 1 - Server data dan hash

- Migrasi `00012_care_invite_codes.sql`.
- Tambah `invite_code_hash`, indeks unik, dan penutupan undangan lama.
- Ganti hash kode menjadi HMAC-SHA256 dengan `MEDHABIT_INVITE_PEPPER`.
- Tambah generator kode 6 karakter dan token QR 32 byte.
- Tambah test unit untuk normalisasi, hash, dan tabrakan.

### Fase 2 - Server API

- Ubah `CreateInvite` untuk kode 6 karakter, token QR, dan masa berlaku 15 menit.
- Tambah `ResolveInvite`.
- Ubah `AcceptInvite` dan `RejectInvite` untuk menerima kode atau token.
- Tambah rate limit.
- Tambah audit.
- Perbarui test integrasi `care`.
- Perbarui `docs/api/api-v3.md` setelah implementasi.

### Fase 3 - Klien mobile

- Tambah `careclient` dan model view.
- Tambah state `care`.
- Tambah metode service dan binding.
- Tambah test unit untuk normalisasi kode dan pemetaan respons.

### Fase 4 - UI pemilik

- Perbarui halaman Profil pasien.
- Tambah halaman Undang akun.
- Tambah lembar Undangan butuh akun.
- Tambah halaman undangan siap dengan QR dan kode.
- Tambah aksi bagikan, salin, dan batalkan.
- Perbarui halaman Pendamping untuk undangan keluar.

### Fase 5 - UI penerima

- Tambah halaman Terima undangan.
- Tambah input kode 6 karakter.
- Tambah scanner QR dan cadangan galeri.
- Tambah pratinjau, terima, tolak, dan sukses.
- Tambah gerbang akun untuk mode lokal.

### Fase 6 - UI pendamping remote

- Tambah halaman Saya mendampingi.
- Tampilkan progres hari ini, sisa stok, catatan, dan riwayat terlewat.
- Tambah aksi Catat minum untuk helper dan manager.
- Tambah aksi Kelola obat untuk manager.
- Tampilkan pesan offline yang jelas.

### Fase 7 - Verifikasi dan rilis

- `go test ./...`
- `npm run check`
- `npm run build`
- `go build`
- Uji server dengan PostgreSQL nyata.
- Uji UI di Xvfb untuk 360 px dan teks besar.
- Uji QR di perangkat Android nyata.
- Perbarui dokumen dan TODO.
- Commit dan build APK hanya atas perintah.

## 11. Kriteria selesai

- Akun tersinkron bisa membuat undangan, melihat QR dan kode 6 karakter, lalu membatalkan.
- Akun lain bisa memindai QR atau mengetik kode, melihat pratinjau, lalu menerima atau menolak.
- Undangan berlaku 15 menit, sekali pakai, dan terkena rate limit.
- Akun mode lokal tidak bisa membuat atau menerima undangan dan melihat penjelasan yang jelas.
- Tambah profil tanpa akun tetap berfungsi sebagai opsi sekunder.
- Peran dan izin diperiksa di server.
- Pendamping remote bisa melihat dosis hari ini, sisa stok, catatan, dan mencatat sesuai peran.
- Catatan pribadi obat tidak pernah terkirim ke pendamping.
- Audit tercatat.
- Test hijau dan dokumen terdampak diperbarui.

## 12. Risiko

- **QR scanner WebView.** Belum terbukti di Wails Android. Mitigasi: spike dulu, sediakan
  cadangan galeri dan input kode.
- **Deep link dari kamera luar.** Bisa berbeda antar perangkat. Mitigasi: scanner dalam aplikasi
  menjadi jalur utama.
- **Kode 30 bit.** Mitigasi: masa berlaku 15 menit, rate limit, HMAC pepper, galat generik.
- **Data remote saat offline.** Mitigasi: pesan jelas dan tidak mencampur data remote ke SQLite.
- **Banyak undangan pending.** Mitigasi: batas 3 per pasien dan daftar yang mudah dibatalkan.
- **Tabrakan kode.** Mitigasi: indeks unik dan coba ulang maksimal 5 kali.
- **Jam perangkat berbeda.** Mitigasi: masa berlaku dihitung server, klien memakai `expires_at`.

## 13. Di luar lingkup v1

- Undangan lewat email.
- Tautan publik permanen.
- Undangan ke banyak akun sekaligus.
- Transfer kepemilikan profil.
- Cache offline penuh untuk pasien remote.
- Push notification untuk undangan.
- Integrasi SATUSEHAT atau FHIR.
