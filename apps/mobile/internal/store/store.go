// Package store menyimpan data MedHabit di SQLite lokal perangkat.
package store

import (
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	_ "modernc.org/sqlite"

	"github.com/friesipayung/medhabit/pkg/domain"
)

// ErrNotFound dikembalikan bila baris yang diminta tidak ada atau sudah dihapus.
var ErrNotFound = errors.New("data tidak ditemukan")

const schemaV1 = `
CREATE TABLE IF NOT EXISTS patients (
	id TEXT PRIMARY KEY,
	display_name TEXT NOT NULL,
	birth_date TEXT NOT NULL DEFAULT '',
	sex TEXT NOT NULL DEFAULT '',
	relation TEXT NOT NULL DEFAULT 'self',
	is_self INTEGER NOT NULL DEFAULT 0,
	timezone TEXT NOT NULL DEFAULT 'Asia/Jakarta',
	rev INTEGER NOT NULL DEFAULT 1,
	created_at TEXT NOT NULL,
	updated_at TEXT NOT NULL,
	deleted_at TEXT
);

CREATE TABLE IF NOT EXISTS medications (
	id TEXT PRIMARY KEY,
	patient_id TEXT NOT NULL REFERENCES patients(id) ON DELETE CASCADE,
	name TEXT NOT NULL,
	dose_value TEXT NOT NULL,
	dose_unit TEXT NOT NULL,
	strength_note TEXT NOT NULL DEFAULT '',
	route TEXT NOT NULL DEFAULT '',
	dosage_form TEXT NOT NULL DEFAULT '',
	meal_relation TEXT NOT NULL DEFAULT '',
	as_needed INTEGER NOT NULL DEFAULT 0,
	must_finish INTEGER NOT NULL DEFAULT 0,
	start_date TEXT NOT NULL,
	start_time TEXT NOT NULL DEFAULT '00:00',
	end_date TEXT NOT NULL DEFAULT '',
	notes TEXT NOT NULL DEFAULT '',
	notes_reminder TEXT NOT NULL DEFAULT '',
	color_tag TEXT NOT NULL DEFAULT '',
	qty_per_dose TEXT NOT NULL DEFAULT '1',
	refill_threshold_qty TEXT NOT NULL DEFAULT '',
	refill_reminder INTEGER NOT NULL DEFAULT 0,
	is_active INTEGER NOT NULL DEFAULT 1,
	schedule_json TEXT NOT NULL,
	rev INTEGER NOT NULL DEFAULT 1,
	created_at TEXT NOT NULL,
	updated_at TEXT NOT NULL,
	deleted_at TEXT
);

CREATE INDEX IF NOT EXISTS medications_patient_idx ON medications (patient_id, deleted_at);

CREATE TABLE IF NOT EXISTS medication_logs (
	id TEXT PRIMARY KEY,
	patient_id TEXT NOT NULL REFERENCES patients(id) ON DELETE CASCADE,
	medication_id TEXT NOT NULL REFERENCES medications(id) ON DELETE CASCADE,
	schedule_time_id TEXT NOT NULL DEFAULT '',
	slot_date TEXT NOT NULL,
	scheduled_hour INTEGER NOT NULL DEFAULT 0,
	scheduled_minute INTEGER NOT NULL DEFAULT 0,
	scheduled_at TEXT NOT NULL DEFAULT '',
	status TEXT NOT NULL,
	taken_at TEXT NOT NULL DEFAULT '',
	skipped_reason TEXT NOT NULL DEFAULT '',
	note TEXT NOT NULL DEFAULT '',
	source TEXT NOT NULL DEFAULT 'self',
	recorded_by TEXT NOT NULL DEFAULT '',
	supersedes_id TEXT NOT NULL DEFAULT '',
	created_at TEXT NOT NULL,
	updated_at TEXT NOT NULL,
	deleted_at TEXT
);

CREATE UNIQUE INDEX IF NOT EXISTS medication_logs_occurrence_idx
	ON medication_logs (medication_id, schedule_time_id, slot_date, scheduled_hour, scheduled_minute)
	WHERE deleted_at IS NULL AND schedule_time_id <> '';

CREATE INDEX IF NOT EXISTS medication_logs_patient_date_idx
	ON medication_logs (patient_id, slot_date, deleted_at);

CREATE TABLE IF NOT EXISTS stock_transactions (
	id TEXT PRIMARY KEY,
	patient_id TEXT NOT NULL REFERENCES patients(id) ON DELETE CASCADE,
	medication_id TEXT NOT NULL REFERENCES medications(id) ON DELETE CASCADE,
	kind TEXT NOT NULL,
	delta TEXT NOT NULL,
	reason TEXT NOT NULL DEFAULT '',
	occurred_at TEXT NOT NULL,
	source TEXT NOT NULL DEFAULT 'self',
	recorded_by TEXT NOT NULL DEFAULT '',
	created_at TEXT NOT NULL
);

CREATE INDEX IF NOT EXISTS stock_transactions_med_idx
	ON stock_transactions (medication_id, occurred_at);

CREATE TABLE IF NOT EXISTS patient_notes (
	id TEXT PRIMARY KEY,
	patient_id TEXT NOT NULL REFERENCES patients(id) ON DELETE CASCADE,
	note_date TEXT NOT NULL,
	kind TEXT NOT NULL DEFAULT 'other',
	text TEXT NOT NULL,
	created_at TEXT NOT NULL,
	updated_at TEXT NOT NULL,
	deleted_at TEXT
);

CREATE INDEX IF NOT EXISTS patient_notes_patient_date_idx
	ON patient_notes (patient_id, note_date DESC, deleted_at);

CREATE TABLE IF NOT EXISTS settings (
	id TEXT PRIMARY KEY,
	timezone TEXT NOT NULL DEFAULT 'Asia/Jakarta',
	quiet_start TEXT NOT NULL DEFAULT '21:30',
	quiet_end TEXT NOT NULL DEFAULT '06:00',
	advance_minutes INTEGER NOT NULL DEFAULT 0,
	snooze_minutes TEXT NOT NULL DEFAULT '[5,10,30]',
	refill_reminder INTEGER NOT NULL DEFAULT 1,
	onboarded INTEGER NOT NULL DEFAULT 0,
	active_patient_id TEXT NOT NULL DEFAULT '',
	updated_at TEXT NOT NULL
);
`

const schemaV2 = `
ALTER TABLE patient_notes ADD COLUMN rev INTEGER NOT NULL DEFAULT 1;
ALTER TABLE patient_notes ADD COLUMN source TEXT NOT NULL DEFAULT 'self';
ALTER TABLE patient_notes ADD COLUMN recorded_by TEXT NOT NULL DEFAULT '';
ALTER TABLE settings ADD COLUMN rev INTEGER NOT NULL DEFAULT 1;
ALTER TABLE medication_logs ADD COLUMN scheduled_tz TEXT NOT NULL DEFAULT '';

CREATE TABLE IF NOT EXISTS meta (
	key TEXT PRIMARY KEY,
	value TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS sync_state (
	user_id TEXT PRIMARY KEY,
	cursor INTEGER NOT NULL DEFAULT 0,
	last_push_at TEXT NOT NULL DEFAULT '',
	last_pull_at TEXT NOT NULL DEFAULT '',
	last_error TEXT NOT NULL DEFAULT '',
	connected INTEGER NOT NULL DEFAULT 0,
	updated_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS sync_outbox (
	id TEXT PRIMARY KEY,
	entity TEXT NOT NULL,
	entity_id TEXT NOT NULL,
	op TEXT NOT NULL,
	base_rev INTEGER NOT NULL DEFAULT 0,
	payload_json TEXT NOT NULL,
	client_at TEXT NOT NULL,
	attempts INTEGER NOT NULL DEFAULT 0,
	next_attempt_at TEXT NOT NULL DEFAULT '',
	created_at TEXT NOT NULL
);

CREATE INDEX IF NOT EXISTS sync_outbox_order_idx ON sync_outbox (created_at);

CREATE TABLE IF NOT EXISTS sync_conflicts (
	id TEXT PRIMARY KEY,
	mutation_id TEXT NOT NULL DEFAULT '',
	entity TEXT NOT NULL,
	entity_id TEXT NOT NULL,
	server_row_json TEXT NOT NULL DEFAULT '',
	message TEXT NOT NULL DEFAULT '',
	created_at TEXT NOT NULL,
	resolved_at TEXT NOT NULL DEFAULT ''
);
`

// Store membungkus koneksi SQLite.
type Store struct {
	db   *sql.DB
	path string
}

// Open membuka atau membuat basis data SQLite lalu menjalankan migrasi skema.
func Open(path string) (*Store, error) {
	if path == "" {
		return nil, errors.New("path basis data kosong")
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return nil, fmt.Errorf("siapkan direktori data: %w", err)
	}
	dsn := "file:" + path + "?_pragma=busy_timeout(5000)&_pragma=foreign_keys(1)&_pragma=journal_mode(WAL)"
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("buka basis data: %w", err)
	}
	db.SetMaxOpenConns(1)
	if err := db.Ping(); err != nil {
		db.Close()
		return nil, fmt.Errorf("ping basis data: %w", err)
	}
	s := &Store{db: db, path: path}
	if err := s.migrate(); err != nil {
		db.Close()
		return nil, err
	}
	_ = os.Chmod(path, 0o600)
	return s, nil
}

// Close menutup koneksi basis data.
func (s *Store) Close() error {
	if s == nil || s.db == nil {
		return nil
	}
	return s.db.Close()
}

// Path mengembalikan lokasi berkas basis data.
func (s *Store) Path() string { return s.path }

// DB mengembalikan koneksi mentah untuk pemanggil internal.
func (s *Store) DB() *sql.DB { return s.db }

func (s *Store) migrate() error {
	var version int
	if err := s.db.QueryRow(`PRAGMA user_version`).Scan(&version); err != nil {
		return fmt.Errorf("baca versi skema: %w", err)
	}
	run := func(version int, sqlText string) error {
		if _, err := s.db.Exec(sqlText); err != nil {
			return fmt.Errorf("migrasi skema v%d: %w", version, err)
		}
		if _, err := s.db.Exec(fmt.Sprintf(`PRAGMA user_version = %d`, version)); err != nil {
			return fmt.Errorf("simpan versi skema v%d: %w", version, err)
		}
		return nil
	}
	if version < 1 {
		if err := run(1, schemaV1); err != nil {
			return err
		}
		version = 1
	}
	if version < 2 {
		if err := run(2, schemaV2); err != nil {
			return err
		}
	}
	return nil
}

// Now mengembalikan waktu sekarang dalam UTC dengan format penyimpanan.
func Now() string { return time.Now().UTC().Format(time.RFC3339Nano) }

// newUUID membuat ID UUIDv7 untuk row baru.
func newUUID() string { return domain.NewID() }

// ParseTime membaca timestamp RFC3339 dari basis data.
func ParseTime(v string) time.Time {
	if v == "" {
		return time.Time{}
	}
	if t, err := time.Parse(time.RFC3339Nano, v); err == nil {
		return t
	}
	if t, err := time.Parse(time.RFC3339, v); err == nil {
		return t
	}
	return time.Time{}
}

// Bool ke integer SQLite.
func Bool(b bool) int {
	if b {
		return 1
	}
	return 0
}

// NullTime mengubah string opsional menjadi *time.Time.
func NullTime(v string) *time.Time {
	if v == "" {
		return nil
	}
	t := ParseTime(v)
	if t.IsZero() {
		return nil
	}
	return &t
}
