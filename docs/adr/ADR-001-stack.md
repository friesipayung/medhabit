# ADR-001 - Stack client: Wails v3 + Svelte + Go, target Android

Status: diterima (rancangan) · Tanggal: 2026-12-22

## Konteks

Butuh rebuild mobile-first dari app web `pantau-obat` v2. User meminta Wails v3, Svelte, Go
terbaru, dua backend (client + server), dua frontend (client mobile + super admin).

## Keputusan

- Client: **Wails v3.0.0** (pin), Go **1.27.5**, frontend **Svelte 5 + SvelteKit** (adapter-static,
  SPA, `ssr=false`), UI mobile-first.
- Server: Go 1.27.5, chi v5, pgx v5, PostgreSQL 18, goose.
- Admin: SvelteKit static, di-embed di binary server.
- Satu Go module; `pkg/domain` + `pkg/contract` dipakai bersama.

Catatan 2026-12-27: yang berjalan sekarang Wails v3.1.0, Go 1.26.4, dan server memakai
`net/http` ServeMux (bukan chi). `pkg/contract` tidak pernah dibuat, `pkg/domain` dipakai
bersama oleh client dan server.

## Alasan

- Satu bahasa untuk dua backend → domain jadwal/adherence dipakai client & server tanpa duplikasi JS.
- Wails v3.0.0 sudah stabil di desktop; Android tersedia (experimental) dan cukup untuk satu app
  dengan satu window + WebView.
- Tidak ada localhost server di Android (asset via WebViewAssetLoader) → lebih aman.

## Konsekuensi / risiko

- Mobile Wails experimental → pin versi, spike Fase 0, build desktop Linux untuk dev.
- `applicationId`/`namespace` harus tetap `com.wails.app` (JNI hardcoded).
- `wails3 generate bindings` butuh GTK di host.
- targetSdk template v3.0.0 = 35; Play 2026 mungkin butuh 36 → naikkan setelah S1 lulus.
