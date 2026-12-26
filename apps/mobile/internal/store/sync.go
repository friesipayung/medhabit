package store

import (
	"database/sql"
	"errors"
	"time"
)

// OutboxMutation adalah satu mutasi yang menunggu dikirim ke server.
type OutboxMutation struct {
	ID            string
	Entity        string
	EntityID      string
	Op            string
	BaseRev       int
	PayloadJSON   string
	ClientAt      string
	Attempts      int
	NextAttemptAt string
	CreatedAt     string
}

// SyncState menyimpan posisi dan status sinkronisasi satu akun.
type SyncState struct {
	UserID     string
	Cursor     int64
	LastPushAt string
	LastPullAt string
	LastError  string
	Connected  bool
	UpdatedAt  string
}

// Conflict adalah mutasi yang diganti versi server.
type Conflict struct {
	ID            string `json:"id"`
	MutationID    string `json:"mutationId"`
	Entity        string `json:"entity"`
	EntityID      string `json:"entityId"`
	ServerRowJSON string `json:"serverRowJson"`
	Message       string `json:"message"`
	CreatedAt     string `json:"createdAt"`
	ResolvedAt    string `json:"resolvedAt"`
}

// GetMeta membaca nilai meta. Nilai kosong berarti belum ada.
func (s *Store) GetMeta(key string) (string, error) {
	var value string
	err := s.db.QueryRow(`SELECT value FROM meta WHERE key = ?`, key).Scan(&value)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	return value, err
}

// SetMeta menyimpan nilai meta.
func (s *Store) SetMeta(key, value string) error {
	_, err := s.db.Exec(`INSERT INTO meta (key, value) VALUES (?, ?)
		ON CONFLICT(key) DO UPDATE SET value = excluded.value`, key, value)
	return err
}

// DeleteMeta menghapus nilai meta.
func (s *Store) DeleteMeta(key string) error {
	_, err := s.db.Exec(`DELETE FROM meta WHERE key = ?`, key)
	return err
}

// GetSyncState membaca status sync untuk user tertentu. Baris kosong berarti belum terhubung.
func (s *Store) GetSyncState(userID string) (SyncState, error) {
	var st SyncState
	var connected int
	err := s.db.QueryRow(`SELECT user_id, cursor, last_push_at, last_pull_at, last_error, connected, updated_at
		FROM sync_state WHERE user_id = ?`, userID).
		Scan(&st.UserID, &st.Cursor, &st.LastPushAt, &st.LastPullAt, &st.LastError, &connected, &st.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return SyncState{UserID: userID}, nil
	}
	if err != nil {
		return SyncState{}, err
	}
	st.Connected = connected == 1
	return st, nil
}

// SaveSyncState menyimpan status sync.
func (s *Store) SaveSyncState(st SyncState) error {
	_, err := s.db.Exec(`INSERT INTO sync_state
		(user_id, cursor, last_push_at, last_pull_at, last_error, connected, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(user_id) DO UPDATE SET cursor = excluded.cursor,
			last_push_at = excluded.last_push_at, last_pull_at = excluded.last_pull_at,
			last_error = excluded.last_error, connected = excluded.connected,
			updated_at = excluded.updated_at`,
		st.UserID, st.Cursor, st.LastPushAt, st.LastPullAt, st.LastError, Bool(st.Connected), Now())
	return err
}

// ConnectedUserID mengembalikan user id yang terhubung, atau kosong pada mode lokal.
func (s *Store) ConnectedUserID() (string, error) {
	var userID string
	err := s.db.QueryRow(`SELECT user_id FROM sync_state WHERE connected = 1 LIMIT 1`).Scan(&userID)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	return userID, err
}

// EnqueueOutbox menambahkan mutasi dan mengompres upsert beruntun pada entity yang sama.
func (s *Store) EnqueueOutbox(m OutboxMutation) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if m.ID == "" {
		m.ID = newUUID()
	}
	if m.ClientAt == "" {
		m.ClientAt = Now()
	}
	var existingID, existingOp string
	var existingBase int
	err = tx.QueryRow(`SELECT id, op, base_rev FROM sync_outbox
		WHERE entity = ? AND entity_id = ? ORDER BY rowid DESC LIMIT 1`, m.Entity, m.EntityID).
		Scan(&existingID, &existingOp, &existingBase)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	if err == nil {
		if m.Op == "upsert" && existingOp == "upsert" &&
			!(m.Entity == "settings" && m.BaseRev != existingBase) {
			if _, err := tx.Exec(`UPDATE sync_outbox SET op = ?, base_rev = ?, payload_json = ?,
				client_at = ?, attempts = 0, next_attempt_at = '' WHERE id = ?`,
				m.Op, m.BaseRev, m.PayloadJSON, m.ClientAt, existingID); err != nil {
				return err
			}
			return tx.Commit()
		}
		if m.Op == "delete" && existingOp == "upsert" && existingBase == 0 {
			if _, err := tx.Exec(`DELETE FROM sync_outbox WHERE id = ?`, existingID); err != nil {
				return err
			}
			return tx.Commit()
		}
		if m.Op == "delete" && existingOp == "upsert" && existingBase > 0 {
			if _, err := tx.Exec(`UPDATE sync_outbox SET op = 'delete', payload_json = ?,
				client_at = ?, attempts = 0, next_attempt_at = '' WHERE id = ?`,
				m.PayloadJSON, m.ClientAt, existingID); err != nil {
				return err
			}
			return tx.Commit()
		}
	}
	if _, err := tx.Exec(`INSERT INTO sync_outbox
		(id, entity, entity_id, op, base_rev, payload_json, client_at, attempts, next_attempt_at, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, 0, '', ?)`,
		m.ID, m.Entity, m.EntityID, m.Op, m.BaseRev, m.PayloadJSON, m.ClientAt, Now()); err != nil {
		return err
	}
	return tx.Commit()
}

// ListOutbox membaca mutasi yang siap dikirim sesuai urutan masuk.
func (s *Store) ListOutbox(limit int, now time.Time) ([]OutboxMutation, error) {
	if limit <= 0 {
		limit = 100
	}
	rows, err := s.db.Query(`SELECT id, entity, entity_id, op, base_rev, payload_json, client_at,
		attempts, next_attempt_at, created_at FROM sync_outbox
		WHERE next_attempt_at = '' OR next_attempt_at <= ?
		ORDER BY rowid ASC LIMIT ?`, now.UTC().Format(time.RFC3339Nano), limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []OutboxMutation
	for rows.Next() {
		var m OutboxMutation
		if err := rows.Scan(&m.ID, &m.Entity, &m.EntityID, &m.Op, &m.BaseRev, &m.PayloadJSON,
			&m.ClientAt, &m.Attempts, &m.NextAttemptAt, &m.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

// CountOutbox menghitung semua mutasi yang belum terkirim.
func (s *Store) CountOutbox() (int, error) {
	var n int
	err := s.db.QueryRow(`SELECT count(*) FROM sync_outbox`).Scan(&n)
	return n, err
}

// DeleteOutbox menghapus satu mutasi setelah diterapkan server.
func (s *Store) DeleteOutbox(id string) error {
	_, err := s.db.Exec(`DELETE FROM sync_outbox WHERE id = ?`, id)
	return err
}

// MarkOutboxAttempt menaikkan percobaan dan menjadwalkan pengiriman ulang.
func (s *Store) MarkOutboxAttempt(id string, attempts int, nextAttempt time.Time) error {
	next := ""
	if !nextAttempt.IsZero() {
		next = nextAttempt.UTC().Format(time.RFC3339Nano)
	}
	_, err := s.db.Exec(`UPDATE sync_outbox SET attempts = ?, next_attempt_at = ? WHERE id = ?`,
		attempts, next, id)
	return err
}

// AddConflict menyimpan konflik baru.
func (s *Store) AddConflict(c Conflict) error {
	if c.ID == "" {
		c.ID = newUUID()
	}
	if c.CreatedAt == "" {
		c.CreatedAt = Now()
	}
	_, err := s.db.Exec(`INSERT INTO sync_conflicts
		(id, mutation_id, entity, entity_id, server_row_json, message, created_at, resolved_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, '')`,
		c.ID, c.MutationID, c.Entity, c.EntityID, c.ServerRowJSON, c.Message, c.CreatedAt)
	return err
}

// ListConflicts membaca konflik yang belum ditutup, terbaru dahulu.
func (s *Store) ListConflicts() ([]Conflict, error) {
	rows, err := s.db.Query(`SELECT id, mutation_id, entity, entity_id, server_row_json, message,
		created_at, resolved_at FROM sync_conflicts WHERE resolved_at = ''
		ORDER BY created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Conflict
	for rows.Next() {
		var c Conflict
		if err := rows.Scan(&c.ID, &c.MutationID, &c.Entity, &c.EntityID, &c.ServerRowJSON,
			&c.Message, &c.CreatedAt, &c.ResolvedAt); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// ResolveConflict menutup satu konflik.
func (s *Store) ResolveConflict(id string) error {
	_, err := s.db.Exec(`UPDATE sync_conflicts SET resolved_at = ? WHERE id = ?`, Now(), id)
	return err
}

// PendingChangeFor menghitung mutasi outbox untuk entity tertentu.
func (s *Store) PendingChangeFor(entity, entityID string) (int, error) {
	var n int
	err := s.db.QueryRow(`SELECT count(*) FROM sync_outbox WHERE entity = ? AND entity_id = ?`,
		entity, entityID).Scan(&n)
	return n, err
}

// ListAllMedications membaca semua obat aktif dan arsip yang belum dihapus.
func (s *Store) ListAllMedications() ([]Medication, error) {
	rows, err := s.db.Query(`SELECT ` + medColumns + ` FROM medications WHERE deleted_at IS NULL
		ORDER BY patient_id, created_at`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Medication
	for rows.Next() {
		m, err := scanMedication(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

// ListAllLogs membaca semua log aktif.
func (s *Store) ListAllLogs() ([]Log, error) {
	rows, err := s.db.Query(`SELECT ` + logColumns + ` FROM medication_logs WHERE deleted_at IS NULL
		ORDER BY created_at`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Log
	for rows.Next() {
		l, err := scanLog(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, l)
	}
	return out, rows.Err()
}

// ListAllStockTransactions membaca semua transaksi stok.
func (s *Store) ListAllStockTransactions() ([]StockTransaction, error) {
	rows, err := s.db.Query(`SELECT ` + stockColumns + ` FROM stock_transactions ORDER BY created_at`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []StockTransaction
	for rows.Next() {
		t, err := scanStock(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

// ListAllNotes membaca semua catatan aktif.
func (s *Store) ListAllNotes() ([]Note, error) {
	rows, err := s.db.Query(`SELECT ` + noteColumns + ` FROM patient_notes WHERE deleted_at IS NULL
		ORDER BY created_at`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Note
	for rows.Next() {
		n, err := scanNote(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, n)
	}
	return out, rows.Err()
}

// HasLocalData menandakan ada data pengguna di luar profil diri default.
func (s *Store) HasLocalData() (bool, error) {
	var n int
	err := s.db.QueryRow(`SELECT
		(SELECT count(*) FROM medications WHERE deleted_at IS NULL) +
		(SELECT count(*) FROM medication_logs WHERE deleted_at IS NULL) +
		(SELECT count(*) FROM stock_transactions) +
		(SELECT count(*) FROM patient_notes WHERE deleted_at IS NULL) +
		(SELECT count(*) FROM patients WHERE is_self = 0 AND deleted_at IS NULL)`).Scan(&n)
	if err != nil {
		return false, err
	}
	return n > 0, nil
}

// ResetLocalAccount menghapus data akun dari perangkat setelah logout.
func (s *Store) ResetLocalAccount() error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, table := range []string{
		"stock_transactions", "medication_logs", "patient_notes", "medications", "patients",
		"settings", "sync_outbox", "sync_conflicts", "sync_state",
	} {
		if _, err := tx.Exec(`DELETE FROM ` + table); err != nil {
			return err
		}
	}
	if _, err := tx.Exec(`DELETE FROM meta WHERE key IN ('user_id', 'session_display_name', 'session_email')`); err != nil {
		return err
	}
	return tx.Commit()
}
