# Operasional MedHabit

Dokumen ini berisi perintah yang terbukti dipakai untuk build, test, deploy, dan cek
produksi. Jangan menyalin nilai secret ke dokumen ini.

## Prasyarat lokal

- Go 1.26.4 atau sesuai `go.mod`.
- Node.js 22 dan npm.
- PostgreSQL untuk test.
- Wails CLI v3.1.0.
- Untuk build desktop atau server mode: `libgtk-4-dev`, `libwebkitgtk-6.0-dev`,
  `libsoup-3.0-dev`, `pkg-config`.
- Untuk Android: JDK 21, Android SDK, platform 36, build-tools 36.0.0, NDK yang dipakai
  workflow.

## Build dan test

```bash
cd /home/friendly/Project/medhabit

# Test Go
go test ./...
go vet ./...

# Frontend mobile
cd apps/mobile/frontend
npm run check
npm run build
cd ../../..

# Build UI admin sebelum build server
./scripts/build-admin.sh

# Build binary server
go build -o bin/medhabit-api ./services/server/cmd/api

# Build binary mobile desktop
cd apps/mobile
go build -o ../../bin/medhabit-mobile .
```

## Menjalankan server lokal

Gunakan database test lokal. Contoh koneksi memakai placeholder, isi dari environment
lokal. Jangan commit nilai asli.

```bash
cd /home/friendly/Project/medhabit

export DATABASE_URL='postgres://USER:PASSWORD@127.0.0.1:55432/medhabit_test?sslmode=disable'
export JWT_SECRET="$(openssl rand -hex 32)"
export MEDHABIT_INVITE_PEPPER="$(openssl rand -hex 32)"
export APP_BIND=127.0.0.1
export APP_PORT=18090
export APP_ENV=development
export RUN_MIGRATIONS=true

./bin/medhabit-api
```

Database test yang dipakai saat pengembangan ada di container `medhabit-test-pg` pada
`127.0.0.1:55432`, database `medhabit_test`. Kredensial tidak dicatat di repo.

## Menjalankan mobile dalam server mode untuk verifikasi UI

```bash
cd /home/friendly/Project/medhabit/apps/mobile

wails3 task build:server

XDG_DATA_HOME=/tmp/medhabit-ui \
MEDHABIT_SERVER_URL=http://127.0.0.1:18090 \
WAILS_SERVER_PORT=18095 \
./bin/medhabit-server
```

Buka `http://127.0.0.1:18095/` di browser. Untuk pengujian mobile, set viewport 360x800.
Xvfb tidak terpasang di host pengembangan, jadi verifikasi UI memakai server mode dan
browser headless.

## Env penting

| Variabel | Fungsi |
|---|---|
| `DATABASE_URL` | Koneksi PostgreSQL server |
| `JWT_SECRET` | Signing access token, minimal 32 karakter acak |
| `MEDHABIT_INVITE_PEPPER` | Pepper HMAC untuk hash kode undangan, minimal 32 byte |
| `APP_BIND` | Alamat bind API. Produksi memakai `127.0.0.1` |
| `APP_PORT` | Port API. Produksi memakai `8090` |
| `APP_ENV` | `development` atau `production` |
| `APP_PUBLIC_URL` | URL publik, produksi `https://medhabit.fhs.my.id` |
| `RUN_MIGRATIONS` | Jalankan migrasi goose saat start |
| `RATE_LIMIT_*` | Batas login, register, sync, dan API |
| `MEDHABIT_SERVER_URL` | Override URL server untuk mobile dev atau test |

## Produksi

Host: `root@43.157.213.127`.

| Item | Nilai |
|---|---|
| URL publik | `https://medhabit.fhs.my.id` |
| Binary | `/opt/medhabit/bin/medhabit-api` |
| Env | `/etc/medhabit/api.env` |
| Service | `medhabit-api` |
| Bind | `127.0.0.1:8090` |
| Database | PostgreSQL, container `pgvector-postgres`, database `medhabit` |
| User database | `app` |
| Migrasi terakhir | goose 12 |
| Sha256 binary saat handover | `5d613a1a3fb7ed060835ebbbf3544cd6138e19ad6ec6e6bd0d57f0910bd6a67e` |

Cek status:

```bash
ssh root@43.157.213.127 'systemctl is-active medhabit-api'
ssh root@43.157.213.127 'systemctl show -p ActiveEnterTimestamp --value medhabit-api'
ssh root@43.157.213.127 'sha256sum /opt/medhabit/bin/medhabit-api'
curl -sS https://medhabit.fhs.my.id/healthz
curl -sS -o /dev/null -w '%{http_code}\n' https://medhabit.fhs.my.id/admin
curl -sS -o /dev/null -w '%{http_code}\n' https://medhabit.fhs.my.id/api/v1/care/invites
```

Hasil yang diharapkan saat handover: service `active`, `/healthz` mengembalikan
`{"data":{"status":"ok"}}`, `/admin` 200, dan route undangan tanpa sesi 401.

Cek migrasi:

```bash
ssh root@43.157.213.127 \
  "docker exec pgvector-postgres psql -U app -d medhabit -Atc \
  'select version_id from goose_db_version where is_applied order by id desc limit 1;'"
```

## Alur deploy server

Belum ada skrip deploy di repo. Alur yang dipakai:

1. Build binary baru dengan UI admin yang sudah di-embed.
2. Kirim binary ke host produksi.
3. Simpan binary lama sebagai cadangan.
4. Ganti `/opt/medhabit/bin/medhabit-api`.
5. Restart `medhabit-api`.
6. Cek `/healthz`, `/admin`, dan route undangan.
7. Cek log service bila ada error.

Contoh pola:

```bash
# Di mesin lokal
./scripts/build-admin.sh
go build -o bin/medhabit-api ./services/server/cmd/api
scp bin/medhabit-api root@43.157.213.127:/opt/medhabit/bin/medhabit-api.new

# Di host produksi
ssh root@43.157.213.127
cp /opt/medhabit/bin/medhabit-api /opt/medhabit/bin/medhabit-api.prev
mv /opt/medhabit/bin/medhabit-api.new /opt/medhabit/bin/medhabit-api
chmod 755 /opt/medhabit/bin/medhabit-api
systemctl restart medhabit-api
systemctl is-active medhabit-api
journalctl -u medhabit-api -n 80 --no-pager
```

Jangan mengubah `/etc/medhabit/api.env` tanpa kebutuhan. File itu berisi `JWT_SECRET` dan
`MEDHABIT_INVITE_PEPPER`. Jangan pernah mencetak isinya ke chat atau log.

## Log dan troubleshooting

```bash
ssh root@43.157.213.127 'journalctl -u medhabit-api -n 120 --no-pager'
ssh root@43.157.213.127 'systemctl status medhabit-api --no-pager'
```

- 403 dari WAF dengan kode 1010 saat memakai `curl` default: pakai User-Agent yang wajar.
- Route undangan tanpa sesi harus 401, bukan 404. 404 berarti route atau build server salah.
- `/admin` 200 tetapi aset gagal: pastikan UI admin sudah di-build sebelum binary dibuat.
- Server gagal start: cek `DATABASE_URL`, `JWT_SECRET`, dan `MEDHABIT_INVITE_PEPPER` di
  environment. Jangan tampilkan nilainya.

## Yang belum ada

- Skrip deploy dan rollback otomatis.
- Dokumentasi backup dan restore PostgreSQL produksi.
- Dokumentasi topologi reverse proxy di host produksi.
