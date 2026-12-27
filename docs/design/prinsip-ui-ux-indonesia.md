# Prinsip UI/UX Indonesia - MedHabit

Status: rancangan · Tanggal: 2026-12-23 · Dasar: `docs/plan/05-riset-pasar-indonesia.md`

Dokumen ini mengikat wireframe dan implementasi UI mobile. Admin memakai bahasa dan istilah
yang sama, tetapi kepadatan desktop boleh lebih tinggi.

## 1. Prinsip

1. **Obat dulu, aplikasi belakangan.** Layar pertama langsung menjawab: obat apa, jam berapa,
   sudah diminum atau belum. Tidak ada onboarding panjang sebelum dosis pertama tercatat.
2. **Satu layar, satu tindakan utama.** Di kartu dosis hanya ada satu tombol primer:
   **Sudah diminum**. Aksi lain (Lewati, Tunda) sekunder dan tidak tersembunyi.
3. **Bahasa pasien, bukan bahasa rumah sakit.** "Jam minum", "sudah diminum", "terlewat",
   "pendamping", "pengawas". Istilah teknis (adherence, PRN, occurrence) tidak muncul di UI.
4. **Keluarga adalah bagian dari alur.** Profil pasien terkelola dan undangan pendamping
   sederajat dengan fitur pengingat, bukan menu tersembunyi.
5. **Bekerja tanpa internet dan tanpa akun.** Mode lokal penuh; sync dan caregiver menunggu
   saat online. Jangan blokir tombol karena jaringan. Pengecualian: undangan akun memang butuh
   akun tersinkron. Tombol tetap terlihat dan menjelaskan syaratnya, bukan disembunyikan.
6. **Eksplisit sebelum berbagi.** Laporan dokter hanya dibuat setelah pengguna menekan tombol;
   tidak ada unggah/berbagi otomatis.

## 2. Bahasa dan nada

- Bahasa Indonesia baku-ringan; sapa "Anda" untuk umum, "Bapak/Ibu" hanya di pesan sapa.
- Hindari kata Inggris yang tidak perlu: *reminder* → pengingat; *dose* → dosis; *skip* → lewati;
  *snooze* → tunda; *caregiver* → pendamping (di teks UI; kode tetap `caregiver`).
- Label relasi: Orang tua, Anak, Suami/Istri, Saudara, Teman, Kader, Lainnya.
- Peran dibaca manusiakan:
  - `viewer` → **Hanya melihat**
  - `helper` → **Bantu catat minum**
  - `manager` → **Kelola jadwal obat**
  Tambahkan satu kalimat penjelasan di setiap pilihan.
- Label jadwal memakai kebiasaan makan: "Sesudah sarapan", "Sesudah makan siang",
  "Sesudah makan malam", "Sebelum makan", "Saat makan". Jam tetap ditampilkan.
- Istilah "pengawas" boleh muncul untuk konteks TB/pengawasan minum; "pendamping" untuk umum.
- Pesan galat konkret: "Belum tersimpan - coba lagi" bukan "Error 500". Jangan tampilkan kode error.
- Jangan gunakan istilah diagnosis atau klaim medis: tidak ada "Anda terkena…", tidak ada
  kalkulator dosis, tidak ada saran mengubah obat.

## 3. Tiga lapis pengguna

| Lapis | Siapa | Kebutuhan utama |
|---|---|---|
| Mandiri | Pasien dewasa, akun sendiri | Catat dosis cepat, riwayat, laporan ke dokter |
| Terkelola | Anak/lansia; HP dipegang pendamping | Catat untuk pasien lain, lihat hari ini, pengingat berguna |
| Remote | Anak/saudara/teman dengan HP sendiri | Undang/terima tautan, lihat status, catat bila diizinkan |

- Pemilih profil pasien ada di header (nama + relasi). Menambah profil terkelola:
  **Profil pasien → Tambah orang yang dirawat**; tanpa akun/email untuk pasien.
- Tiap data (obat, log, stok, catatan) selalu milik satu profil pasien. UI tidak boleh
  mencampur daftar obat antar profil.

## 4. Layar utama

### 4.1 Hari ini

- Bagian atas: tanggal, nama profil aktif, progres hari (mis. "2 dari 3 diminum").
- Kartu dosis berikutnya paling menonjol: jam besar, nama obat, dosis/kekuatan, aturan makan,
  warna/ikon obat, dan tombol primer **Sudah diminum**.
- Daftar dosis hari ini di bawahnya, urut jam; status dibedakan dengan **ikon + teks + warna**
  (tidak warna saja): Sudah diminum, Terlewat, Dilewati, Ditunda.
- **Lewati** membuka pilihan alasan sederhana (tidak ada obat, efek samping, disuruh dokter,
  lainnya); alasan disimpan dan masuk laporan.
- **Tunda** menampilkan sisa kesempatan tunda (maks 3).
- Banner offline kecil dan tidak menutupi tombol: "Belum tersinkron - 2 perubahan menunggu".
- Kosong: "Belum ada obat hari ini" + satu tombol "Tambah obat".
- Tombol ganti pasien di header bila akun punya >1 profil.

### 4.2 Obat

- Daftar aktif + arsip/obat dihentikan di tab terpisah, supaya obat lama tidak tertukar.
- Tambah/edit bertahap: (1) nama + dosis, (2) aturan pakai (preset "3× sehari sesudah makan"),
  (3) jam, (4) stok. Jangan satu formulir raksasa.
- Obat `must_finish` (antibiotik) menampilkan lencana **Habiskan** dan sisa dosis/kursus.
- Untuk profil terkelola, tampilkan nama pemberi obat ("Dirawat oleh: Ibu Sari") di ringkasan.
- Formulir tidak meminta berat badan/anak untuk hitung dosis. Dosis diisi sesuai resep.

### 4.3 Catatan pasien

- Tombol cepat **Catat keluhan/efek samping** di layar pasien atau hari ini.
- Kategori: Keluhan, Efek samping, Pertanyaan untuk dokter, Lainnya; tanggal + teks singkat.
- Catat siapa penulisnya: pasien atau pendamping + relasi.
- Catatan ini terlihat oleh pendamping berizin dan masuk laporan dokter. `notes` pribadi obat
  tetap privat.

### 4.4 Laporan

- Halaman laporan: ringkasan 7/30 hari, grafik sederhana, obat paling terlewat, catatan.
- Tombol **Laporan untuk dokter** membuka preview A4 (lihat `docs/design/laporan-dokter.md`),
  pilihan periode, dan opsi "Sertakan catatan".
- Preview wajib menampilkan apa yang akan dibagikan; tombol **Bagikan PDF** memanggil share
  sheet Android (WhatsApp/print/simpan). Tidak ada kirim otomatis.
- Filename: `MedHabit-Laporan-<nama>-<YYYY-MM-DD>.pdf`.

### 4.5 Pendamping

- Layar daftar pasien pendamping: kartu per pasien, status hari ini ("1 dari 2 diminum"),
  jumlah terlewat 7 hari, tombol **Catat minum** (helper ke atas).
- Detail pasien: ringkasan 7/30 hari (angka + kalimat), dosis hari ini, riwayat terlewat,
  catatan, laporan.
- Undangan akun: tampilkan QR dan 6 kode di layar yang sama, berlaku 15 menit, sekali pakai.
  Tombol **Bagikan via WhatsApp** memakai teks siap kirim. Sebelum menerima, jelaskan izin
  yang akan diberikan.
- Aksi utama di Profil pasien adalah **Undang akun pendamping**. Tambah profil tanpa akun
  tetap ada sebagai opsi sekunder.
- Izin ditampilkan sebagai kalimat, mis. "Bantu catat minum - boleh mencatat dosis, tidak bisa
  mengubah obat."
- Mode lokal tidak bisa membuat atau menerima undangan. Tombol tetap terlihat dan membuka
  penjelasan yang mengarah ke masuk akun.

## 5. Aksesibilitas (lansia & layar kecil)

- Body text dasar **≥ 16 px**; angka jam/utama 20–24 px; nama obat minimal 18 px.
- Mode **Teks besar** di Pengaturan (skala 1,3–1,5×) dan hormati ukuran font sistem bila
  memungkinkan; jangan memotong teks dengan ellipsis untuk informasi penting.
- Target sentuh **≥ 48 dp**; jarak antar tombol ≥ 8 dp; tombol primer selebar layar.
- Kontras WCAG AA (4,5:1 teks biasa); jangan mengandalkan warna saja untuk status dosis.
- Satu form field per baris; label selalu terlihat (bukan placeholder-only); error di bawah field.
- Ikon Lucide disertai label teks untuk aksi penting. Tidak ada swipe-only untuk hapus/lewati.
- Layar 360 px dan teks 200% harus tetap bisa menekan tombol tanpa scroll horizontal.
- Kunci aksi destruktif (hapus obat, cabut pendamping) dengan konfirmasi jelas.
- Notifikasi: teks Indonesia; dua aksi maksimal ("Sudah diminum", "Tunda 10 menit"); sertakan
  nama pasien untuk profil terkelola. Sediakan preferensi "sembunyikan nama obat di layar kunci".

## 6. Pengingat

- Pesan contoh: "Waktunya minum obat, Bapak Surya - Amoxicillin 500 mg, 1 tablet, sesudah makan."
- Untuk harus-habiskan: tambahkan "Habiskan sampai hari ke-5."
- Jam sunyi dan tunda mengikuti pengaturan; jangan melebihi 3× tunda per dosis.
- Izin notifikasi/exact alarm dijelaskan dengan bahasa alasan, bukan jargon.

## 7. Wireframe wajib (satu file HTML per halaman)

Folder `docs/design/wireframes/`; viewport 360 px; interaktif; review user sebelum komponen nyata.

1. `01-welcome.html` - masuk/daftar/mode lokal.
2. `02-hari-ini.html` - profil aktif, dosis berikutnya, daftar status.
3. `03-obat-tambah.html` - form bertahap + preset jadwal.
4. `04-obat-detail.html` - detail, stok, riwayat, arsip.
5. `05-riwayat.html` - kalender/timeline + koreksi.
6. `06-catatan.html` - tambah/lihat catatan keluhan.
7. `07-laporan-dokter.html` - pilih periode, preview A4, tombol berbagi.
8. `08-pendamping.html` - undangan, kode, izin, daftar pasien.
9. `09-pasien.html` - kelolas profil (diri + terkelola).
10. `10-pengaturan.html` - teks besar, notifikasi, sync, mode lokal.
11. `11-undangan-buat.html` - pilih peran, QR, 6 kode, bagikan, batalkan.
12. `12-undangan-terima.html` - scan QR, masukkan kode, pratinjau, terima, tolak.
13. `13-pendamping.html` - Saya mendampingi, progres, stok, catat minum, ringkasan.

## 8. Anti-pola yang dilarang

- Form login/email wajib sebelum bisa mencatat obat pertama.
- Teks kecil (<14 px) untuk dosis/jam; tombol ikon tanpa label untuk aksi utama.
- Beberapa tombol primer bersaing di satu kartu.
- Istilah Inggris/medis di teks utama; angka kepatuhan tanpa penjelasan.
- Laporan terkirim otomatis; data pasien terlihat lintas profil tanpa izin.
- Menyembunyikan opsi Lewati atau alasan efek samping.
- Notifikasi yang membuka aplikasi ke halaman error saat offline.
