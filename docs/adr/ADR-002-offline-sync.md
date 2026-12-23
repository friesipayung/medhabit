# ADR-002 — Offline-first dengan outbox dan change feed per user

Status: diterima (rancangan) · Tanggal: 2026-12-22

## Konteks

Pasien harus tetap bisa mencatat obat tanpa sinyal; caregiver di server butuh data akurat;
satu user bisa punya beberapa perangkat; server tidak boleh jadi syarat pengingat.

## Keputusan

- SQLite lokal = sumber UI. Setiap tulis lokal + outbox dalam satu transaksi.
- Push: batch mutasi ber-UUID; server idempotent lewat `sync_mutations`; hasil per item
  (`applied`/`conflict`/`duplicate`/`error`).
- Pull: `sync_changes` per user dengan `seq` monoton; cursor client = `next_seq`.
- Mutable entity (`medication`, `catalog_item`, `settings`) memakai `rev` + `base_rev`; konflik →
  **server menang**, client mengganti lokal + catat konflik.
- Append-only (`medication_log`, `dose_event`, `stock_tx`): insert idempotent; tanpa update.
  Koreksi = `supersede` (soft-delete target + insert baru).
- Event turunan `missed` memakai UUIDv5 deterministik → aman dihitung client/server.
- Stok turunan SUM transaksi; server menolak delta yang membuat saldo negatif.
- Tidak ada push realtime di v1; sync saat start/resume, setelah tulis, manual, ticker 60s.

## Alternatif yang ditolak

- **Server-authoritative penuh**: gagal saat offline; reminder bergantung server.
- **CRDT penuh (Automerge/Yjs)**: berat, tidak perlu untuk data medis berbentuk entitas + log.
- **Merge manual per konflik**: UX buruk; LWW + pesan jelas cukup untuk v1.

## Konsekuensi

- Outbox harus dikompres; urutan parent-sebelum-child.
- UI wajib punya indikator pending/konflik.
- Perlu test conformance dua device + server nyata (Fase 6).
