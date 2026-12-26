package patients

import (
	"context"
	"errors"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"

	"github.com/friesipayung/medhabit/pkg/domain"
	"github.com/friesipayung/medhabit/services/server/internal/apperr"
	"github.com/friesipayung/medhabit/services/server/internal/syncengine"
)

// Note adalah catatan pasien milik akun.
type Note struct {
	ID         string    `json:"id"`
	PatientID  string    `json:"patient_id"`
	NoteDate   string    `json:"note_date"`
	Kind       string    `json:"kind"`
	Text       string    `json:"text"`
	Source     string    `json:"source"`
	RecordedBy *string   `json:"recorded_by"`
	Rev        int       `json:"rev"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

// NoteInput adalah data catatan baru.
type NoteInput struct {
	NoteDate string
	Kind     string
	Text     string
}

// NoteUpdate adalah perubahan catatan.
type NoteUpdate struct {
	NoteDate *string
	Kind     *string
	Text     *string
	BaseRev  int
}

var allowedNoteKinds = map[string]bool{"symptom": true, "side_effect": true, "question": true, "other": true}

func (s *Service) requireOwnedPatient(ctx context.Context, accountID, patientID string) error {
	var one int
	err := s.pool.QueryRow(ctx, `SELECT 1 FROM patients
		WHERE id = $1 AND account_id = $2 AND deleted_at IS NULL`, patientID, accountID).Scan(&one)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return apperr.NotFound("profil pasien tidak ditemukan")
		}
		return err
	}
	return nil
}

// ListNotes mengembalikan catatan pasien milik akun.
func (s *Service) ListNotes(ctx context.Context, accountID, patientID, from, to string) ([]Note, error) {
	if err := s.requireOwnedPatient(ctx, accountID, patientID); err != nil {
		return nil, err
	}
	if from != "" {
		if _, err := time.Parse("2006-01-02", from); err != nil {
			return nil, apperr.Validation("parameter from harus YYYY-MM-DD")
		}
	}
	if to != "" {
		if _, err := time.Parse("2006-01-02", to); err != nil {
			return nil, apperr.Validation("parameter to harus YYYY-MM-DD")
		}
	}
	rows, err := s.pool.Query(ctx, `SELECT id, patient_id, to_char(note_date, 'YYYY-MM-DD'),
			kind::text, text, source::text, recorded_by::text, rev, created_at, updated_at
		FROM patient_notes
		WHERE owner_id = $1 AND patient_id = $2 AND deleted_at IS NULL
		  AND ($3 = '' OR note_date >= $3::date)
		  AND ($4 = '' OR note_date <= $4::date)
		ORDER BY note_date DESC, created_at DESC, id`, accountID, patientID, from, to)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := make([]Note, 0)
	for rows.Next() {
		var n Note
		if err := rows.Scan(&n.ID, &n.PatientID, &n.NoteDate, &n.Kind, &n.Text, &n.Source,
			&n.RecordedBy, &n.Rev, &n.CreatedAt, &n.UpdatedAt); err != nil {
			return nil, err
		}
		list = append(list, n)
	}
	return list, rows.Err()
}

// CreateNote menyimpan catatan pasien baru.
func (s *Service) CreateNote(ctx context.Context, accountID, patientID string, in NoteInput) (Note, error) {
	if err := s.requireOwnedPatient(ctx, accountID, patientID); err != nil {
		return Note{}, err
	}
	date, err := validateNoteDate(in.NoteDate)
	if err != nil {
		return Note{}, err
	}
	kind, err := validateNoteKind(in.Kind)
	if err != nil {
		return Note{}, err
	}
	text, err := validateNoteText(in.Text)
	if err != nil {
		return Note{}, err
	}
	id := domain.NewID()
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return Note{}, err
	}
	defer tx.Rollback(ctx)
	_, err = tx.Exec(ctx, `INSERT INTO patient_notes
		(id, owner_id, patient_id, note_date, kind, text, source, recorded_by)
		VALUES ($1, $2, $3, $4::date, $5::note_kind, $6, 'self', $2)`,
		id, accountID, patientID, date, kind, text)
	if err != nil {
		return Note{}, err
	}
	if err := s.recordNoteChange(ctx, tx, accountID, patientID, id, "upsert"); err != nil {
		return Note{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return Note{}, err
	}
	return s.getNote(ctx, accountID, patientID, id)
}

// UpdateNote mengubah catatan dengan cek base_rev.
func (s *Service) UpdateNote(ctx context.Context, accountID, patientID, noteID string, in NoteUpdate) (Note, error) {
	if err := s.requireOwnedPatient(ctx, accountID, patientID); err != nil {
		return Note{}, err
	}
	var noteDate *string
	if in.NoteDate != nil {
		v, err := validateNoteDate(*in.NoteDate)
		if err != nil {
			return Note{}, err
		}
		noteDate = &v
	}
	var kind *string
	if in.Kind != nil {
		v, err := validateNoteKind(*in.Kind)
		if err != nil {
			return Note{}, err
		}
		kind = &v
	}
	var text *string
	if in.Text != nil {
		v, err := validateNoteText(*in.Text)
		if err != nil {
			return Note{}, err
		}
		text = &v
	}
	if noteDate == nil && kind == nil && text == nil {
		return Note{}, apperr.Validation("tidak ada perubahan")
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return Note{}, err
	}
	defer tx.Rollback(ctx)
	tag, err := tx.Exec(ctx, `UPDATE patient_notes SET
			note_date = COALESCE($4::date, note_date),
			kind = COALESCE($5::note_kind, kind),
			text = COALESCE($6, text),
			rev = rev + 1,
			updated_at = now()
		WHERE id = $3 AND owner_id = $1 AND patient_id = $2 AND deleted_at IS NULL AND rev = $7`,
		accountID, patientID, noteID, noteDate, kind, text, in.BaseRev)
	if err != nil {
		return Note{}, err
	}
	if tag.RowsAffected() == 0 {
		return Note{}, s.noteMutationMiss(ctx, accountID, patientID, noteID, in.BaseRev)
	}
	if err := s.recordNoteChange(ctx, tx, accountID, patientID, noteID, "upsert"); err != nil {
		return Note{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return Note{}, err
	}
	return s.getNote(ctx, accountID, patientID, noteID)
}

// DeleteNote mengarsipkan catatan dengan cek base_rev.
func (s *Service) DeleteNote(ctx context.Context, accountID, patientID, noteID string, baseRev int) error {
	if err := s.requireOwnedPatient(ctx, accountID, patientID); err != nil {
		return err
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	tag, err := tx.Exec(ctx, `UPDATE patient_notes SET deleted_at = now(), rev = rev + 1, updated_at = now()
		WHERE id = $3 AND owner_id = $1 AND patient_id = $2 AND deleted_at IS NULL AND rev = $4`,
		accountID, patientID, noteID, baseRev)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return s.noteMutationMiss(ctx, accountID, patientID, noteID, baseRev)
	}
	if err := s.recordNoteChange(ctx, tx, accountID, patientID, noteID, "delete"); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// recordNoteChange mencatat perubahan catatan ke feed sync milik akun.
func (s *Service) recordNoteChange(ctx context.Context, tx pgx.Tx, accountID, patientID, noteID, op string) error {
	var rev int
	if err := tx.QueryRow(ctx, `SELECT rev FROM patient_notes WHERE id = $1`, noteID).Scan(&rev); err != nil {
		return err
	}
	row, err := syncengine.NewService(s.pool).SnapshotRow(ctx, tx, "patient_note", noteID)
	if err != nil {
		return err
	}
	if row == nil {
		return apperr.NotFound("catatan pasien tidak ditemukan")
	}
	_, err = syncengine.RecordChange(ctx, tx, accountID, "patient_note", noteID, op, &rev, row)
	return err
}

func (s *Service) getNote(ctx context.Context, accountID, patientID, noteID string) (Note, error) {
	var n Note
	err := s.pool.QueryRow(ctx, `SELECT id, patient_id, to_char(note_date, 'YYYY-MM-DD'),
			kind::text, text, source::text, recorded_by::text, rev, created_at, updated_at
		FROM patient_notes WHERE id = $3 AND owner_id = $1 AND patient_id = $2 AND deleted_at IS NULL`,
		accountID, patientID, noteID).
		Scan(&n.ID, &n.PatientID, &n.NoteDate, &n.Kind, &n.Text, &n.Source,
			&n.RecordedBy, &n.Rev, &n.CreatedAt, &n.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Note{}, apperr.NotFound("catatan pasien tidak ditemukan")
		}
		return Note{}, err
	}
	return n, nil
}

// noteMutationMiss membedakan catatan tidak ada (404) dan rev basi (409).
func (s *Service) noteMutationMiss(ctx context.Context, accountID, patientID, noteID string, baseRev int) error {
	var rev int
	err := s.pool.QueryRow(ctx, `SELECT rev FROM patient_notes
		WHERE id = $3 AND owner_id = $1 AND patient_id = $2 AND deleted_at IS NULL`,
		accountID, patientID, noteID).Scan(&rev)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return apperr.NotFound("catatan pasien tidak ditemukan")
		}
		return err
	}
	_ = baseRev
	return apperr.New(409, "CONFLICT", "rev catatan sudah berubah", map[string]any{"rev": rev})
}

func validateNoteDate(v string) (string, error) {
	t, err := time.Parse("2006-01-02", strings.TrimSpace(v))
	if err != nil {
		return "", apperr.Validation("tanggal catatan harus berformat YYYY-MM-DD")
	}
	return t.Format("2006-01-02"), nil
}

func validateNoteKind(v string) (string, error) {
	v = strings.TrimSpace(v)
	if !allowedNoteKinds[v] {
		return "", apperr.Validation("jenis catatan tidak valid")
	}
	return v, nil
}

func validateNoteText(v string) (string, error) {
	v = strings.TrimSpace(v)
	if v == "" || utf8.RuneCountInString(v) > 4000 {
		return "", apperr.Validation("teks catatan wajib diisi (maksimal 4000 karakter)")
	}
	return v, nil
}
