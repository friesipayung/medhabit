package store

import (
	"database/sql"
	"path/filepath"
	"testing"
)

func TestMigrateV1ToV2KeepsData(t *testing.T) {
	path := filepath.Join(t.TempDir(), "v1.db")
	db, err := sql.Open("sqlite", "file:"+path)
	if err != nil {
		t.Fatalf("open v1: %v", err)
	}
	if _, err := db.Exec(schemaV1); err != nil {
		t.Fatalf("schema v1: %v", err)
	}
	if _, err := db.Exec(`PRAGMA user_version = 1`); err != nil {
		t.Fatalf("set version: %v", err)
	}
	if _, err := db.Exec(`INSERT INTO patients (id, display_name, is_self, created_at, updated_at)
		VALUES ('p1', 'Saya', 1, '2026-01-01T00:00:00Z', '2026-01-01T00:00:00Z')`); err != nil {
		t.Fatalf("insert patient: %v", err)
	}
	if _, err := db.Exec(`INSERT INTO patient_notes (id, patient_id, note_date, kind, text, created_at, updated_at)
		VALUES ('n1', 'p1', '2026-01-01', 'symptom', 'Batuk', '2026-01-01T00:00:00Z', '2026-01-01T00:00:00Z')`); err != nil {
		t.Fatalf("insert note: %v", err)
	}
	if _, err := db.Exec(`INSERT INTO settings (id, timezone, updated_at)
		VALUES ('local', 'Asia/Jakarta', '2026-01-01T00:00:00Z')`); err != nil {
		t.Fatalf("insert settings: %v", err)
	}
	if err := db.Close(); err != nil {
		t.Fatalf("close v1: %v", err)
	}

	st, err := Open(path)
	if err != nil {
		t.Fatalf("open v2: %v", err)
	}
	defer st.Close()

	var version int
	if err := st.DB().QueryRow(`PRAGMA user_version`).Scan(&version); err != nil || version != 2 {
		t.Fatalf("versi skema = %d err=%v", version, err)
	}
	var noteRev int
	var noteSource string
	if err := st.DB().QueryRow(`SELECT rev, source FROM patient_notes WHERE id = 'n1'`).Scan(&noteRev, &noteSource); err != nil {
		t.Fatalf("baca catatan: %v", err)
	}
	if noteRev != 1 || noteSource != "self" {
		t.Fatalf("catatan lama berubah: rev=%d source=%s", noteRev, noteSource)
	}
	var settingsRev int
	if err := st.DB().QueryRow(`SELECT rev FROM settings WHERE id = 'local'`).Scan(&settingsRev); err != nil || settingsRev != 1 {
		t.Fatalf("settings rev = %d err=%v", settingsRev, err)
	}
	for _, table := range []string{"meta", "sync_state", "sync_outbox", "sync_conflicts"} {
		var name string
		if err := st.DB().QueryRow(`SELECT name FROM sqlite_master WHERE type = 'table' AND name = ?`, table).Scan(&name); err != nil {
			t.Fatalf("tabel %s tidak ada: %v", table, err)
		}
	}
}
