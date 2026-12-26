# 05 - Riset pasar Indonesia: UI/UX dan kebiasaan pengobatan

Tanggal riset: 2026-12-23. Sifat: **desk research** sumber publik; belum ada wawancara atau uji
usabilitas langsung. Status: temuan + implikasi untuk rancangan MedHabit.

Batasan: angka di bawah berasal dari studi dengan sampel, tahun, dan daerah berbeda; jangan
dibaca sebagai angka nasional. Beberapa sumber adalah sumber sekunder (berita/ringkasan) dan
ditandai di daftar sumber. Semua temuan yang menentukan keputusan produk ditulis di §9.

## 1. Ringkasan eksekutif

1. **Kepatuhan di rumah adalah perilaku keluarga, bukan hanya perilaku pasien.** Faktor yang
   berulang di studi Indonesia: dukungan keluarga, pengetahuan, komunikasi tenaga kesehatan,
   ketersediaan obat. Alasan paling sering: lupa, sedang bepergian, merasa sudah sembuh. →
   MedHabit butuh peran pengawas/pendamping dan laporan, bukan alarm saja.
2. **Indonesia sudah punya kosakata pengawasan: PMO.** Pengawas Menelan Obat diatur
   PMK No. 67/2016 untuk TB: keluarga, kader, atau tenaga kesehatan mengawasi pasien menelan
   obat, memotivasi, mengingatkan kontrol, dan mengenali efek samping. → pakai istilah "pengawas"
   yang familier; peran `helper` = mencatat dosis yang disaksikan.
3. **Lansia memakai HP, tapi belum memakai aplikasi kesehatan.** Studi 109 lansia di Jakarta:
   87,16% pakai HP, hanya 16% pengguna aplikasi kesehatan; 51% kesulitan belajar aplikasi; 27%
   terganggu penglihatan; 82% diajari anak. → UI besar, istilah lokal, onboarding oleh keluarga,
   tidak wajib akun/email, pendamping bisa mengelola profil lansia/anak.
4. **Anak diobati oleh pengasuh, dan pengasuh sering tidak patuh.** Studi pengasuh anak <5 tahun
   dengan ISPA menemukan 71% pengasuh tidak patuh; studi lain mencatat 44,17% tidak menghabiskan
   antibiotik, 30% mengurangi dosis, 30,8% berbagi obat. → profil terkelola (anak di HP orang tua),
   `must_finish` ditonjolkan, pencatatan oleh pendamping, **tanpa** saran dosis/berat badan.
5. **Titik risiko di RS bukan di rawat inap, tapi saat pulang.** Saat rawat inap obat diberikan
   perawat; begitu pulang/rawat jalan, tanggung jawab pindah ke pasien dan keluarga. Rekonsiliasi
   obat di admisi, transfer, dan pulang justru dipakai untuk menangkap obat yang harus dihentikan,
   dosis berubah, dan duplikasi. → MedHabit untuk rumah/rawat jalan; laporan mengikuti format
   "Daftar Obat" yang dikenali dokter, dengan disclaimer bukan rekam medis resmi.
6. **RS Indonesia sudah digital, tetapi aplikasinya bukan untuk kepatuhan.** Rekam medis elektronik
   wajib (Permenkes 24/2022); 34.463 fasyankes terintegrasi SATUSEHAT (Okt 2025), 3.138 dari 3.239
   RS sudah punya RME. Aplikasi RS (MySiloam, RSPI Mobile, Halo Hermina) berfokus antrean, janji
   temu, invoice, telekonsultasi. → v1 tidak mengejar integrasi API RS; ekspor PDF manual ke dokter.
7. **Pengingat generik sudah jadi layanan publik.** SATUSEHAT Mobile punya pengingat minum obat;
   Mobile JKN punya telehealth dan resep digital. → diferensiasi MedHabit: pengawasan keluarga,
   laporan dokter, profil lansia/anak, dan kerja offline.
8. **Ramadan mengubah jam minum, bukan cuma ganti jam.** Panduan Kemenkes: 2×/hari → sahur dan
   berbuka; 3×/hari → sahur, berbuka, sekitar 23.00; 4×/hari → interval ~4 jam (04.00, 18.00,
   22.00, 01.00). → jadwal harus mudah diubah sementara; "mode Ramadan" ditunda ke v1.1 (Q8).
9. **WhatsApp adalah kanal berbagi utama.** Indikasi survei 2026: 92,7% pengguna internet 16+
   memakai WhatsApp per bulan (DataReportal/GWI; sumber sekunder). → undangan caregiver lewat kode
   yang dibagikan via WhatsApp, bukan wajib email; laporan dokter dibagikan sebagai PDF.
10. **Konsekuensi rancangan** ada di dokumen turunan: profil pasien terkelola (ADR-006), laporan
    dokter (ADR-007), prinsip UI/UX (`docs/design/prinsip-ui-ux-indonesia.md`), dan spesifikasi
    laporan (`docs/design/laporan-dokter.md`).

## 2. Peta layanan

### 2.1 Rumah sakit rujukan (contoh, bukan peringkat resmi)

- **Negeri:** RSCM (rujukan nasional, tipe A, >700 dokter, >2.000 perawat, akreditasi JCI),
  RSAB Harapan Kita (pusat KIA, KARS Paripurna), RSJPD Harapan Kita (jantung), RSPAD Gatot
  Soebroto, RSHS Bandung, RSUP Dr. Soetomo, RSUP Sardjito, RSUP Adam Malik, RSUP Sanglah.
- **Swasta:** Siloam Hospitals (41 RS per 2024; MRCCC Semanggi), RS Pondok Indah Group (RSPI
  Pondok Indah / Puri Indah / Bintaro; digitalisasi RME penuh), Mayapada Healthcare, Eka Hospital,
  Hermina Hospitals (jaringan ibu & anak + umum), RS Premier Jatinegara, Medistra.
- Angka kapasitas di atas dari publikasi pihak ketiga; bukan pengganti data resmi Kemenkes.

### 2.2 Alur yang relevan untuk MedHabit

- **Rawat jalan:** daftar (online/aplikasi/antrean) → poli → pemeriksaan/resep elektronik →
  farmasi → pasien pulang membawa obat + instruksi. Di sini pasien/keluarga yang menjalankan
  pengobatan di rumah.
- **Rawat inap:** obat diberikan perawat; tersimpan di rekam medis/MAR rumah sakit.
  MedHabit **bukan** pengganti pencatatan perawat.
- **Pulang / transisi:** pasien menerima "obat pulang", ada obat lama yang harus dihentikan,
  dosis berubah, resep baru, jadwal kontrol. MedHabit mulai berguna di sini.
- **Rawat jalan kronis (hipertensi, diabetes, TB):** kunjungan ulang bulanan; obat diambil di
  apotek/BPJS/Prolanis; kepatuhan di rumah menentukan kontrol. PMO dipakai untuk TB.

### 2.3 Aplikasi RS yang ada

- **MySiloam:** janji temu, telekonsultasi, pembayaran, riwayat kesehatan keluarga (termasuk
  anak), antrean tunggal (satu nomor untuk pendaftaran, apotek, kasir).
- **RSPI Mobile:** portal pasien, antrean real-time, riwayat janji, invoice rawat jalan.
- **Halo Hermina:** info RS terdekat, jadwal dokter, emergency call, janji temu, self check-in,
  artikel. Ulasan Play menyebut jadwal dokter tidak selalu terbarui (anekdot, bukan studi).
- **Pelayanan nasional:** SATUSEHAT Mobile (RME, vaksinasi, KIA, pengingat minum obat, cek
  kesehatan gratis), Mobile JKN (antrean FKTP, telehealth, resep digital), Halodoc, Alodokter,
  Aido.
- Pelajaran UX: pasien mengharapkan **status yang jelas** (antrean, jadwal, langkah berikutnya),
  bukan istilah teknis. MedHabit mengambil prinsip itu untuk kartu dosis dan laporan.

## 3. Kebiasaan dan hambatan kepatuhan

### 3.1 Dewasa / penyakit kronis

- Studi di Indonesia melaporkan alasan tidak minum obat: **lupa (66%)**, tidak membawa obat saat
  bepergian (44%), berhenti karena merasa lebih baik (34%), tidak nyaman/mengalami efek samping.
- Studi n=144 pasien hipertensi di Denpasar (Mei 2026, MMAS-8): 65,3% patuh, 34,7% tidak patuh.
  Yang tetap berhubungan setelah analisis multivariat: dukungan keluarga, ketersediaan obat,
  komunikasi tenaga kesehatan, sikap terhadap pengobatan.
- Tinjauan sistematis faktor kepatuhan hipertensi: pengetahuan, pendidikan, motivasi, dan
  dukungan keluarga muncul paling sering; ditambah pekerjaan, jarak ke layanan, peran tenaga
  kesehatan, persepsi penyakit.
- Implikasi: jangan hanya mengingatkan; bantu pasien **membawa obat** (stok, rencana perjalanan),
  **memahami berhenti bukan karena merasa sembuh**, dan **libatkan keluarga**.

### 3.2 Lansia / polifarmasi

- Studi kualitatif lansia hipertensi dengan ≥5 obat di Yogyakarta: yang membantu kepatuhan antara
  lain fungsi fisik/kognitif baik, bantuan keluarga dan teknologi, jam makan teratur, regimen
  sederhana, label mudah dibaca, komunikasi baik dengan peresep. Hambatan: penurunan fisik/kognitif,
  jam makan tidak teratur, tablet harus dibelah, obat tidak ditanggung, regimen berubah, kemasan
  sulit disobek. Keluarga kadang menyiapkan obat sebelum diminum.
- Studi n=62 pasien multimorbiditas/polifarmasi rawat jalan RS Paru Dr. H. A. Rotinsulu Bandung:
  dukungan sosial berkorelasi lemah–signifikan dengan kepatuhan (ρ=0,380; p=0,002).
- Edukasi terhadap family caregiver meningkatkan pengetahuan polifarmasi (studi kuasi-eksperimen;
  kenaikan 32,5%; pengaruh edukasi 74,3%).
- Implikasi: **"pill box"/porsi siap minum** lebih cocok daripada istilah medis; tampilkan jam
  makan; ukuran teks besar; dukungan keluarga sebagai fitur, bukan catatan kaki.

### 3.3 Anak

- Pengasuh (orang tua/kerabat) menentukan pemberian antibiotik pada anak <5 tahun dengan ISPA.
  Studi JMPF UGM: 71% pengasuh tidak patuh (dosis/frekuensi/waktu); kesalahan pengetahuan: berhenti
  saat tampak sembuh, anggapan antibiotik selalu setelah makan.
- Studi anak 5–13 tahun di Bulak Banteng, Surabaya: 44,17% tidak menghabiskan antibiotik,
  11,7% menggandakan dosis, 30% mengurangi dosis, 30,8% berbagi antibiotik.
- Implikasi: profil anak dikelola pendamping; `must_finish` harus terlihat; jangan beri kalkulator
  dosis; untuk anak sekolah, dosis siang perlu pengingat ke orang tua/pengasuh.

### 3.4 TB dan PMO

- PMK No. 67/2016: PMO adalah orang dipercaya (keluarga, kader, tenaga kesehatan) yang memantau
  pasien TB minum obat teratur; perannya: mengawasi menelan obat, memberi motivasi, mengingatkan
  periksa dahak, mengenali efek samping.
- Pengobatan TB minimal 6 bulan; riset di Gonenggati Donngala: peran PMO berhubungan signifikan
  dengan kepatuhan (p=0,012); efek samping paling dominan (arah negatif).
- Implikasi: ini model `helper` yang sudah tervalidasi di Indonesia - **pengawas bisa mencatat
  dosis yang disaksikan**, tanpa mengambil alih akun pasien.

### 3.5 Ramadan

- Kemenkes: jumlah laju minum berubah. OD → sahur atau berbuka; BD → sahur & berbuka; TD → sahur,
  berbuka, sekitar 23.00 (pertimbangkan ganti obat/regimen bersama dokter); QD → 04.00, 18.00,
  22.00, 01.00. Obat sebelum/sesudah makan digeser ke 30 menit sebelum/sesudah sahur atau berbuka.
  Insulin/obat diabetes perlu penyesuaian dosis oleh dokter.
- Implikasi: ubah jadwal temporary tanpa mengubah riwayat; teks "sahur"/"berbuka" tersedia;
  **jangan auto-menyesuaikan dosis**; mode Ramadan bantu, tapi jangan blokir v1 (Q8).

## 4. Pengawasan oleh caregiver

- PMO keluarga: penelitian di Denpasar Barat menunjukkan peran nyata (mengawasi menelan, motivasi,
  ingatkan dahak, rujuk bila efek samping berat), tetapi belum optimal karena pengetahuan dan
  stigma. → aplikasi harus memberi **daftar tugas yang jelas**, bukan dasbor penuh angka.
- Tiga model yang perlu didukung:
  1. **Pasien mandiri** - punya akun sendiri; caregiver remote ditambahkan via undangan.
  2. **Pasien terkelola** - anak/lansia tanpa HP sendiri; akun orang tua/anak mengelola profil
     mereka, bisa inline lokal.
  3. **Remote caregiver** - akun berbeda, tautan `viewer`/`helper`/`manager`.
- Relasi: orang tua, anak, suami/istri, saudara, teman, kader, lain-lain. Label ini dipakai di
  undangan, laporan, dan catatan (bukan sekadar data administratif).
- Kebutuhan caregiver: kabar hari ini, "belum diminum", riwayat terlewat, catat minum yang
  disaksikan, catatan efek samping, ekspor laporan bila perlu dibawa ke dokter.

## 5. UI/UX: temuan untuk lansia, anak, dan keluarga

- **Lansia:** n=109 lansia Jakarta: 87,16% pakai HP; 16% pengguna aplikasi kesehatan; 53% mencari
  informasi kesehatan online; 51% kesulitan belajar aplikasi; 27% gangguan penglihatan; 25%
  butuh bantuan orang lain; 82% belajar dari anak; 19% belajar sendiri. Hambatan lain (studi
  kualitatif): takut teknologi, keterbatasan penglihatan/motor, jangkauan internet, kurang
  dukungan sosial.
- **Kanal:** WhatsApp dan YouTube jadi sumber utama informasi kesehatan lansia; mereka minta
  bantuan langsung/keluarga dan aplikasi ramah lansia. → onboarding bisa dipandu keluarga;
  pengingat tidak bergantung pada aplikasi lain.
- **Anak:** keputusan dan tindakan ada di pengasuh, bukan pasien. Aplikasi harus terlihat
  masuk akal bagi orang tua yang sibuk: mencatat semudah menekan satu tombol; jangan meminta
  banyak data; `must_finish` jelas; pengingat ke HP pengasuh.
- **Privasi:** data obat dan keluhan adalah data kesehatan. Indonesia punya UU No. 27/2022
  tentang Pelindungan Data Pribadi; ekspor harus tindakan eksplisit. Catatan pribadi pasien
  (mis. `notes` dan `notes_reminder`) tetap tidak dibagikan ke caregiver; catatan yang
  dimaksudkan untuk dibagikan ("catatan pasien") dipisah.

## 6. Laporan untuk dokter dan transisi rawat

- Rekonsiliasi obat di RS dilakukan saat admisi, transfer, dan pulang untuk mencegah obat tidak
  diberikan, duplikasi, dosis salah, interaksi; melibatkan keluarga pasien dan daftar obat pasien.
  Standar pelayanan kefarmasian menyebut `pelayanan kefarmasian di rumah` (home pharmacy care)
  untuk pasien pulang yang berisiko terputus terapi dan tidak patuh.
- Masalah khas setelah pulang: perubahan obat tidak dipahami, resep baru belum diambil, obat lama
  masih diminum, jadwal kontrol tidak diketahui, gejala diperburuk dianggap normal.
- Yang dicari dokter saat kontrol: **daftar obat sekarang** (nama, dosis, frekuensi, waktu, mulai,
  waktu berhenti), perubahan penting, **kepatuhan** (berapa dosis terlewat, kapan), keluhan/efek
  samping, stok/obat habis, pertanyaan yang ingin disampaikan.
- Karena RS memakai RME/SATUSEHAT dan resume medis resmi, laporan MedHabit harus:
  - berbahasa Indonesia, 1–2 halaman A4, bisa dicetak hitam-putih;
  - menyebut periode dan "dibuat mandiri oleh pasien/keluarga";
  - **bukan** rekam medis resmi; tidak mengklaim diagnosis;
  - tidak mengirim otomatis ke siapa pun.

## 7. Ekosistem & kompetitor

- Pengingat obat sudah ada di SATUSEHAT Mobile (plus RME, KIA, vaksinasi) dan aplikasi lain.
  Ruang kosongnya: pengawasan keluarga yang terstruktur (PMO), profil anak/lansia tanpa HP,
  dan laporan yang bisa dibawa ke dokter.
- Aplikasi RS fokus antrean/janji/teleconsult, bukan kepatuhan rumah. Integrasi ke RME RS tidak
  ada di v1 (tidak ada API publik yang bisa dipakai tanpa kerja sama RS).
- Peluang bahasa: "pendamping"/"pengawas" sudah dikenali; "kepatuhan" lebih dimengerti daripada
  "adherence".

## 8. Dampak ke desain (ringkas)

- Home = dosis berikutnya, tombol besar "Sudah diminum", status terlewat jelas.
- Pengelolaan pasien: satu akun memegang profil diri + profil terkelola (anak/lansia); undangan
  caregiver lewat kode yang dikirim via WhatsApp; label relasi.
- Dashboard pendamping: per pasien, status hari ini + 7/30 hari, catat minum, catatan, laporan.
- Catatan pasien (keluhan/efek samping/pertanyaan) sebagai entitas sendiri; terlihat pendamping.
- Laporan dokter: PDF A4 lokal, preview, pilih periode, sertakan catatan (opsional), tanpa unggah
  otomatis. Spesifikasi di `docs/design/laporan-dokter.md`.
- Jadwal: preset "3× sehari (setelah makan)" memakai jangkar makan Indonesia, bukan menit
  generik; jadwal Ramadan bisa diubah sementara.
- Admin tetap Bahasa Indonesia; tidak membaca isi obat pasien.

## 9. Keputusan yang diambil dari riset

| # | Temuan | Keputusan | Dokumen |
|---|---|---|---|
| 1 | keluarga/PMO menentukan kepatuhan | profil pasien + caregiver diperluas; helper bisa mencatat dosis disaksikan | ADR-006, 03-data-model, 02-architecture |
| 2 | lansia/anak tanpa HP sendiri | akun memiliki beberapa profil pasien (`patients`, `is_self`, terkelola) | ADR-006 |
| 3 | keluhan/efek samping bagian laporan | tabel `patient_notes` (symptom/side_effect/question/other), terlihat caregiver | 03-data-model |
| 4 | dokter butuh daftar obat + kepatuhan | laporan PDF dokter, lokal, tanpa internet | ADR-007, `docs/design/laporan-dokter.md` |
| 5 | lansia: penglihatan & belajar aplikasi | teks besar, tombol 48dp, istilah Indonesia, onboarding oleh keluarga, mode lokal | `docs/design/prinsip-ui-ux-indonesia.md` |
| 6 | anak: pengasuh yang memberi obat | profil terkelola + `must_finish` + catatan pengasuh; tanpa saran dosis | ADR-006, UI |
| 7 | RS: rawat inap bukan scope | MedHabit = rumah/rawat jalan/pasca-pulang; tidak menyaingi MAR RS | 02-architecture §15 |
| 8 | SATUSEHAT Mobile sudah punya pengingat | diferensiasi: pengawasan + laporan + offline; bukan klaim integrasi RME | 05 §7 |
| 9 | Ramadan butuh jadwal berbeda | jadwal bisa diedit; mode Ramadan ditunda v1.1 | Q8 |
| 10 | WhatsApp dominan | undangan via kode + bagikan teks WA; laporan via PDF share | API, UI |

## 10. Yang belum divalidasi (riset lanjutan)

- Wawancara 5–8 lansia/pendamping dan 3–5 dokter/kader (Jakarta + kota lain) untuk menguji
  istilah, urutan kartu, dan isi laporan.
- Uji usabilitas: lansia 60+ mencatat dosis tanpa bantuan; pendamping menambah profil anak < 2
  menit; dokter memahami laporan < 60 detik. Catat di `docs/issues/`.
- Validasi ukuran teks default dan mode teks besar pada layar 5–6 inci; uji di perangkat RAM 2–3 GB.
- Data jumlah & komposisi pengguna aplikasi pengingat obat Indonesia belum dikumpulkan di riset ini.
- Semua angka studi adalah sampel terbatas; jangan dipakai sebagai klaim di materi pemasaran.

## 11. Sumber (diakses 2026-12-23)

1. APJII, Survei Penetrasi Internet 2026 (235,2 juta pengguna; 81,72%; smartphone 84,31%) -
   https://survei.apjii.or.id/uploads/1790827973204-Survei-Penetrasi-Internet-dan-Perilaku-Penggunaan-Internet-2026.pdf ;
   ringkasan: https://teknologi.bisnis.com/read/20260522/101/1975680/penetrasi-internet-indonesia-2026-tembus-2352-juta-jiwa-laju-pertumbuhan-melambat
2. Statistik WhatsApp 2026 (92,7% pengguna internet 16+, sumber sekunder mengutip
   DataReportal/GWI Q2 2026) - https://upgraded.id/jumlah-pengguna-whatsapp-di-indonesia
3. S. Yasmin, *Adopsi Teknologi Digital oleh Lansia* (kualitatif; WhatsApp & YouTube; hambatan) -
   https://journal.lppm-unasman.ac.id/index.php/mitzal/article/download/6046/pdf
4. *Digital divide: Knowledge, attitudes and practices … Indonesian older adults* (n=109, Jakarta
   2020; 87,16% HP; 16% aplikasi kesehatan; 51% sulit belajar; 27% gangguan penglihatan; 82%
   diajari anak) - https://journal.gerontechnology.org/archives/268217b6fa664d9c9d4220308c17ec77.pdf
5. Studi kepatuhan antibiotik oleh pengasuh anak <5 tahun (ISPA; 71% tidak patuh) -
   https://journal.ugm.ac.id/jmpf/article/download/33730/pdf
6. Studi penggunaan antibiotik anak 5–13 tahun, Bulak Banteng Surabaya (44,17% tidak habiskan;
   30% kurangi dosis; 30,8% berbagi) - https://e-journal.unair.ac.id/JFK/article/view/73775
7. Kemenkes, materi edukasi antibiotik (habiskan obat; kejadian lupa setelah sembuh) -
   https://kemkes.go.id/app_asset/file_content_download/1711943289660a2e791aeec3.37924850.pdf
8. Kemenkes: Penggunaan Obat Pada Saat Puasa -
   https://upk.kemkes.go.id/new/penggunaan-obat-pada-saat-puasa ;
   https://keslan.kemkes.go.id/view_artikel/206/penggunaan-obat-saat-puasa ;
   penyesuaian insulin: https://keslan.kemkes.go.id/view_artikel/1224/penyesuaian-dosis-insulin-bagi-diabetesi-ketika-berpuasa
9. Permenkes No. 24/2022 tentang Rekam Medis (RME wajib) -
   https://keslan.kemkes.go.id/unduhan/fileunduhan_1662611251_882318.pdf ;
   artikel: https://keslan.kemkes.go.id/view_artikel/2714/rekam-medis-elektronik-tujuan-dan-manfaatnya
10. BKPK Kemenkes (27 Okt 2025: 34.463 fasyankes terintegrasi SATUSEHAT; 3.138/3.239 RS RME;
    495 RS belum lengkap 6 layanan inti) -
    https://www.badankebijakan.kemkes.go.id/wajib-integrasi-satu-sehat-kemenkes-desak-percepatan-rme-di-fasyankes
11. SATUSEHAT Mobile (deskripsi aplikasi, termasuk pengingat minum obat) -
    https://play.google.com/store/apps/details?hl=id&id=com.telkom.tracencare
12. Mobile JKN: panduan layanan + telehealth/resep digital (2026) -
    https://bpjs-kesehatan.go.id/user-manual-mobile-jkn/pelayanan%20jkn.html ;
    https://kabar24.bisnis.com/read/20260120/243/1945583/konsultasi-dokter-online-lewat-mobile-jkn-ini-tata-cara-resmi-dan-keuntungannya
13. Dinas Kesehatan Kota Depok: peran PMO TB (mengacu PMK No. 67/2016) -
    https://dinkes.depok.go.id/User/DetailArtikel/apa-peran-pengawas-menelan-obat-pmo-tuberkulosis-paru ;
    Dinkes Semarang: https://dinkes.semarangkota.go.id/content/post/115
14. Studi peran PMO keluarga & tenaga kesehatan, Puskesmas I Denpasar Barat -
    https://doi.org/10.24843/ach.2018.v05.i01.p06
15. Studi faktor kepatuhan TB (PMO p=0,012; efek samping dominan), Donngala -
    https://journal.universitaspahlawan.ac.id/index.php/prepotif/article/download/56281/34602/205826
16. Studi kepatuhan antihipertensi Denpasar 2026 (n=144; 34,7% tidak patuh; dukungan keluarga
    dkk.) - https://teewanjournal.com/index.php/juragan/article/download/4008/2771/27504
17. Tinjauan sistematis faktor kepatuhan hipertensi -
    https://journal.universitaspahlawan.ac.id/index.php/jkt/article/view/22046
18. Studi determinan kepatuhan antihipertensi (66% lupa; 44% tidak bawa obat; 34% berhenti saat
    merasa lebih baik) - https://journal.umgo.ac.id/index.php/Zaitun/article/download/6165/2878
19. *Beliefs of seniors regarding medication adherence* (Yogyakarta; ≥5 obat; facilitator/barrier) -
    https://www.dovepress.com/what-do-seniors-believe-about-medication-adherence-a-qualitative-study-peer-reviewed-fulltext-article-PPA
20. Studi dukungan sosial & kepatuhan polifarmasi, RS Paru Rotinsulu Bandung (n=62; ρ=0,380) -
    https://repo.poltekkesbandung.ac.id/id/eprint/19001/
21. Edukasi caregiver polifarmasi lansia (pengetahuan +32,5%) -
    https://doi.org/10.12928/pharmaciana.v8i1.7944
22. Standar pelayanan kefarmasian (rekonsiliasi obat, home pharmacy care, prioritas pediatrik/
    geriatrik/polifarmasi/antibiotik) -
    https://keslan.kemkes.go.id/unduhan/fileunduhan_1658481068_836996.pdf
23. E-rekonsiliasi obat (admisi, transfer, pulang), RSD K.R.M.T. Wongsonegoro -
    https://persi.or.id/wp-content/uploads/2025/10/RSD-KRMT-Wongsonegoro-KELOMPOK-BUDAYA-KERJA-FIBRAT.pdf
24. Transitional care & masalah obat setelah pulang (contoh RS swasta) -
    https://incahospital.co.id/transitional-care
25. Daftar RS (RSCM, RSPI, Siloam, Mayapada, Eka, Hermina; bukan peringkat resmi) -
    https://goodstats.id/article/5-rumah-sakit-terbesar-dan-terbaik-di-indonesia-2025-s43fn ;
    https://listaaj.com/blog/top-10-best-hospitals-in-indonesia
26. Aplikasi RS: MySiloam (telekonsultasi, pendaftaran, riwayat keluarga) -
    https://siloamhospitals.com/teleconsultation-step ;
    RSPI Mobile - https://play.google.com/store/apps/details?hl=id&id=id.co.rspondokindah ;
    Halo Hermina - https://play.google.com/store/apps/details?hl=id&id=com.megahmuliamandiritama.bluespider.hermina ;
    Siloam digital (Liputan6) - https://liputan6.com/bisnis/read/5378202/beri-kenyamanan-ke-pasien-siloam-tingkatkan-investasi-digital
27. RSAB Harapan Kita (KIA, KARS Paripurna) - https://hellosehat.com/sehat/rumah-sakit/rumah-sakit-terbesar-di-indonesia
28. UU No. 27/2022 tentang Pelindungan Data Pribadi (rujukan regulasi; teks resmi
    peraturan.go.id) - disebut sebagai konteks privasi, bukan kutipan pasal.
