package syncengine

import (
	"context"
	"errors"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type notePayload struct {
	PatientID string  `json:"patient_id"`
	NoteDate  string  `json:"note_date"`
	Kind      string  `json:"kind"`
	Text      string  `json:"text"`
	CreatedAt *string `json:"created_at"`
}

var noteKinds = map[string]bool{"symptom": true, "side_effect": true, "question": true, "other": true}

// ownedPatientTx memastikan patient_id milik akun dan belum diarsipkan.
func ownedPatientTx(ctx context.Context, tx pgx.Tx, userID, patientID string) (string, Result) {
	var accountID string
	var deletedAt *time.Time
	err := tx.QueryRow(ctx, `SELECT account_id::text, deleted_at FROM patients WHERE id = $1`, patientID).
		Scan(&accountID, &deletedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", Result{Status: "error", Error: &SyncError{Code: "SYNC_RETRYABLE", Message: "patient belum ada"}}
	}
	if err != nil {
		return "", Result{Status: "error", Error: &SyncError{Code: "SYNC_RETRYABLE", Message: "gagal membaca patient"}}
	}
	if accountID != userID {
		return "", Result{Status: "error", Error: &SyncError{Code: "FORBIDDEN", Message: "patient_id bukan milik akun"}}
	}
	if deletedAt != nil {
		return "", Result{Status: "error", Error: &SyncError{Code: "VALIDATION", Message: "patient sudah diarsipkan"}}
	}
	return accountID, Result{}
}

func noteValidation(m Mutation, patientID, noteDateRaw, kindRaw, textRaw string) (date, kind, text string, res Result) {
	if _, err := uuid.Parse(strings.TrimSpace(patientID)); err != nil {
		return "", "", "", errorResult(m.ID, "VALIDATION", "patient_id wajib UUID")
	}
	date, ok := validateDate(noteDateRaw)
	if !ok {
		return "", "", "", errorResult(m.ID, "VALIDATION", "note_date harus YYYY-MM-DD")
	}
	kind = strings.TrimSpace(kindRaw)
	if !noteKinds[kind] {
		return "", "", "", errorResult(m.ID, "VALIDATION", "kind catatan tidak valid")
	}
	text = strings.TrimSpace(textRaw)
	if text == "" || utf8.RuneCountInString(text) > 4000 {
		return "", "", "", errorResult(m.ID, "VALIDATION", "text catatan wajib 1..4000 karakter")
	}
	return date, kind, text, Result{}
}

func (s *Service) applyPatientNote(ctx context.Context, tx pgx.Tx, userID string, m Mutation) Result {
	if m.Op == "delete" {
		return s.deleteNoteSync(ctx, tx, userID, m)
	}
	var p notePayload
	if err := decodePayload(m.Payload, &p); err != nil {
		return errorResult(m.ID, "VALIDATION", "payload patient_note tidak valid")
	}
	baseRev, ok := baseRevValue(m)
	if !ok {
		return errorResult(m.ID, "VALIDATION", "base_rev wajib diisi")
	}
	date, kind, text, res := noteValidation(m, p.PatientID, p.NoteDate, p.Kind, p.Text)
	if res.Status == "error" {
		return res
	}
	_, pres := ownedPatientTx(ctx, tx, userID, p.PatientID)
	if pres.Status == "error" {
		pres.ID = m.ID
		return pres
	}
	createdAt, err := parseTimePtr(p.CreatedAt)
	if err != nil {
		return errorResult(m.ID, "VALIDATION", "created_at harus RFC3339")
	}

	var ownerID, patientID string
	var rev int
	var deletedAt *time.Time
	err = tx.QueryRow(ctx, `SELECT owner_id::text, patient_id::text, rev, deleted_at
		FROM patient_notes WHERE id = $1`, m.EntityID).Scan(&ownerID, &patientID, &rev, &deletedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		if baseRev != 0 {
			return s.conflictResult(ctx, tx, m.ID, "patient_note", m.EntityID)
		}
		if _, err := tx.Exec(ctx, `INSERT INTO patient_notes
			(id, owner_id, patient_id, note_date, kind, text, source, recorded_by, rev, created_at)
			VALUES ($1, $2, $3, $4::date, $5::note_kind, $6, 'self', $2, 1, COALESCE($7, now()))`,
			m.EntityID, userID, p.PatientID, date, kind, text, createdAt); err != nil {
			return appErrResult(m.ID, err)
		}
		row, err := s.fetchRow(ctx, tx, "patient_note", m.EntityID)
		if err != nil || row == nil {
			return errorResult(m.ID, "SYNC_RETRYABLE", "gagal membaca catatan")
		}
		newRev := 1
		seq, err := addChange(ctx, tx, userID, "patient_note", m.EntityID, "upsert", &newRev, row)
		if err != nil {
			return errorResult(m.ID, "SYNC_RETRYABLE", "gagal mencatat perubahan")
		}
		return dataResult(m.ID, m.EntityID, seq, row)
	}
	if err != nil {
		return errorResult(m.ID, "SYNC_RETRYABLE", "gagal membaca catatan")
	}
	if ownerID != userID {
		return errorResult(m.ID, "FORBIDDEN", "catatan bukan milik akun")
	}
	if deletedAt != nil || baseRev != rev {
		return s.conflictResult(ctx, tx, m.ID, "patient_note", m.EntityID)
	}
	if patientID != p.PatientID {
		return errorResult(m.ID, "VALIDATION", "patient_id catatan tidak dapat dipindah")
	}
	if _, err := tx.Exec(ctx, `UPDATE patient_notes SET
			note_date = $3::date, kind = $4::note_kind, text = $5,
			rev = rev + 1, updated_at = now()
		WHERE id = $1 AND owner_id = $2`,
		m.EntityID, userID, date, kind, text); err != nil {
		return appErrResult(m.ID, err)
	}
	row, err := s.fetchRow(ctx, tx, "patient_note", m.EntityID)
	if err != nil || row == nil {
		return errorResult(m.ID, "SYNC_RETRYABLE", "gagal membaca catatan")
	}
	newRev := rev + 1
	seq, err := addChange(ctx, tx, userID, "patient_note", m.EntityID, "upsert", &newRev, row)
	if err != nil {
		return errorResult(m.ID, "SYNC_RETRYABLE", "gagal mencatat perubahan")
	}
	return dataResult(m.ID, m.EntityID, seq, row)
}

func (s *Service) deleteNoteSync(ctx context.Context, tx pgx.Tx, userID string, m Mutation) Result {
	baseRev, ok := baseRevValue(m)
	if !ok {
		return errorResult(m.ID, "VALIDATION", "base_rev wajib diisi")
	}
	var ownerID string
	var patientID string
	var rev int
	var deletedAt *time.Time
	err := tx.QueryRow(ctx, `SELECT owner_id::text, patient_id::text, rev, deleted_at
		FROM patient_notes WHERE id = $1`, m.EntityID).Scan(&ownerID, &patientID, &rev, &deletedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return errorResult(m.ID, "SYNC_RETRYABLE", "catatan belum ada")
	}
	if err != nil {
		return errorResult(m.ID, "SYNC_RETRYABLE", "gagal membaca catatan")
	}
	if ownerID != userID {
		return errorResult(m.ID, "FORBIDDEN", "catatan bukan milik akun")
	}
	if deletedAt != nil || baseRev != rev {
		return s.conflictResult(ctx, tx, m.ID, "patient_note", m.EntityID)
	}
	if _, err := tx.Exec(ctx, `UPDATE patient_notes SET deleted_at = now(), rev = rev + 1, updated_at = now()
		WHERE id = $1 AND owner_id = $2`, m.EntityID, userID); err != nil {
		return appErrResult(m.ID, err)
	}
	row, err := s.fetchRow(ctx, tx, "patient_note", m.EntityID)
	if err != nil || row == nil {
		return errorResult(m.ID, "SYNC_RETRYABLE", "gagal membaca catatan")
	}
	newRev := rev + 1
	seq, err := addChange(ctx, tx, userID, "patient_note", m.EntityID, "delete", &newRev, row)
	if err != nil {
		return errorResult(m.ID, "SYNC_RETRYABLE", "gagal mencatat perubahan")
	}
	return dataResult(m.ID, m.EntityID, seq, row)
}
