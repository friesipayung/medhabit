# ADR-003 — Auth provider-agnostic; OIDC disiapkan, belum diimplementasi

Status: diterima (rancangan) · Tanggal: 2026-12-22

## Konteks

User ingin dukungan OpenID Connect "nanti", tapi v1 belum perlu. Jangan sampai menambah OIDC nanti
mengubah tabel user, sesi, dan UI login.

## Keputusan

- Pisahkan **users** (akun aplikasi) dan **identities** (metode login):
  `identities(user_id, provider, subject, email, email_verified, password_hash?)`, unique
  `(provider, subject)`.
- v1 hanya provider `password` (Argon2id PHC, subject = email lowercase).
- `GET /api/v1/auth/providers` publik; client login merender provider dari daftar ini.
- Interface registry `auth.Provider` di server; handler per provider; tidak ada import OIDC di v1.
- Sesi tetap sesi aplikasi: mobile = JWT access 15m + refresh opaque 30d (rotasi, reuse detection,
  secure storage); admin = cookie httpOnly.
- Rencana OIDC: Authorization Code + PKCE server-side, `identities` diisi `provider=oidc:<id>`,
  `subject=iss|sub`; mobile = buka system browser lalu exchange handoff code (polling) — tidak
  butuh deep-link di v1-OIDC.

## Konsekuensi

- Menambah OIDC = tambah provider + route `/auth/oidc/*` + entri di `auth/providers`; tabel user,
  sesi, sync, dan UI login tidak berubah struktural.
- Email verification belum ada di v1; kolom `email_verified` default false untuk password.
- Perlu logout/ganti password memutus sesi identity manapun milik user.
