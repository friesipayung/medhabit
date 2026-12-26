// Package patients mengurus profil pasien milik akun.
package patients

import (
	"context"
	"errors"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/friesipayung/medhabit/pkg/domain"
	"github.com/friesipayung/medhabit/services/server/internal/apperr"
	"github.com/friesipayung/medhabit/services/server/internal/syncengine"
)

// Patient adalah profil pasien yang dikelola sebuah akun.
type Patient struct {
	ID          string    `json:"id"`
	DisplayName string    `json:"display_name"`
	BirthDate   *string   `json:"birth_date"`
	Sex         *string   `json:"sex"`
	Relation    string    `json:"relation"`
	IsSelf      bool      `json:"is_self"`
	Timezone    string    `json:"timezone"`
	Rev         int       `json:"rev"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// CreateInput adalah data profil terkelola baru.
type CreateInput struct {
	DisplayName string
	BirthDate   *string
	Sex         *string
	Relation    string
	Timezone    *string
}

// UpdateInput adalah field yang boleh diubah.
type UpdateInput struct {
	DisplayName *string
	BirthDate   *string
	Sex         *string
	Timezone    *string
}

// Service mengakses tabel patients.
type Service struct {
	pool *pgxpool.Pool
}

func NewService(pool *pgxpool.Pool) *Service { return &Service{pool: pool} }

var allowedRelations = map[string]bool{
	"child": true, "parent": true, "spouse": true, "sibling": true,
	"friend": true, "cadre": true, "other": true,
}

// List mengembalikan semua profil milik akun (diri + terkelola).
func (s *Service) List(ctx context.Context, accountID string) ([]Patient, error) {
	rows, err := s.pool.Query(ctx, `SELECT id, display_name, to_char(birth_date, 'YYYY-MM-DD'),
			sex::text, relation, is_self, timezone, rev, created_at, updated_at
		FROM patients WHERE account_id = $1 AND deleted_at IS NULL
		ORDER BY is_self DESC, created_at, id`, accountID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := make([]Patient, 0)
	for rows.Next() {
		var p Patient
		if err := rows.Scan(&p.ID, &p.DisplayName, &p.BirthDate, &p.Sex, &p.Relation,
			&p.IsSelf, &p.Timezone, &p.Rev, &p.CreatedAt, &p.UpdatedAt); err != nil {
			return nil, err
		}
		list = append(list, p)
	}
	return list, rows.Err()
}

// GET mengambil satu profil milik akun.
func (s *Service) Get(ctx context.Context, accountID, patientID string) (Patient, error) {
	var p Patient
	err := s.pool.QueryRow(ctx, `SELECT id, display_name, to_char(birth_date, 'YYYY-MM-DD'),
			sex::text, relation, is_self, timezone, rev, created_at, updated_at
		FROM patients WHERE id = $1 AND account_id = $2 AND deleted_at IS NULL`, patientID, accountID).
		Scan(&p.ID, &p.DisplayName, &p.BirthDate, &p.Sex, &p.Relation, &p.IsSelf,
			&p.Timezone, &p.Rev, &p.CreatedAt, &p.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Patient{}, apperr.NotFound("profil pasien tidak ditemukan")
		}
		return Patient{}, err
	}
	return p, nil
}

// Create membuat profil terkelola baru.
func (s *Service) Create(ctx context.Context, accountID string, in CreateInput) (Patient, error) {
	displayName, err := validateDisplayName(in.DisplayName)
	if err != nil {
		return Patient{}, err
	}
	relation := strings.TrimSpace(in.Relation)
	if !allowedRelations[relation] {
		return Patient{}, apperr.Validation("relasi profil tidak valid")
	}
	birthDate, err := normalizeBirthDate(in.BirthDate)
	if err != nil {
		return Patient{}, err
	}
	sex, err := normalizeSex(in.Sex)
	if err != nil {
		return Patient{}, err
	}
	var timezone string
	if in.Timezone != nil {
		timezone = strings.TrimSpace(*in.Timezone)
		if _, err := time.LoadLocation(timezone); err != nil {
			return Patient{}, apperr.Validation("zona waktu tidak valid")
		}
	} else {
		timezone = "Asia/Jakarta"
	}
	id := domain.NewID()
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return Patient{}, err
	}
	defer tx.Rollback(ctx)
	_, err = tx.Exec(ctx, `INSERT INTO patients
		(id, account_id, display_name, birth_date, sex, relation, is_self, timezone)
		VALUES ($1, $2, $3, $4::date, $5::sex, $6, false, $7)`,
		id, accountID, displayName, birthDate, sex, relation, timezone)
	if err != nil {
		return Patient{}, err
	}
	if err := s.recordPatientChange(ctx, tx, accountID, id, "upsert"); err != nil {
		return Patient{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return Patient{}, err
	}
	return s.Get(ctx, accountID, id)
}

// Update mengubah field profil milik akun.
func (s *Service) Update(ctx context.Context, accountID, patientID string, in UpdateInput) (Patient, error) {
	var displayName *string
	if in.DisplayName != nil {
		v, err := validateDisplayName(*in.DisplayName)
		if err != nil {
			return Patient{}, err
		}
		displayName = &v
	}
	birthDate, err := normalizeBirthDate(in.BirthDate)
	if err != nil {
		return Patient{}, err
	}
	sex, err := normalizeSex(in.Sex)
	if err != nil {
		return Patient{}, err
	}
	var timezone *string
	if in.Timezone != nil {
		v := strings.TrimSpace(*in.Timezone)
		if _, err := time.LoadLocation(v); err != nil {
			return Patient{}, apperr.Validation("zona waktu tidak valid")
		}
		timezone = &v
	}
	if displayName == nil && birthDate == nil && sex == nil && timezone == nil {
		return Patient{}, apperr.Validation("tidak ada perubahan")
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return Patient{}, err
	}
	defer tx.Rollback(ctx)
	tag, err := tx.Exec(ctx, `UPDATE patients SET
			display_name = COALESCE($3, display_name),
			birth_date = COALESCE($4::date, birth_date),
			sex = COALESCE($5::sex, sex),
			timezone = COALESCE($6, timezone),
			rev = rev + 1,
			updated_at = now()
		WHERE id = $1 AND account_id = $2 AND deleted_at IS NULL`,
		patientID, accountID, displayName, birthDate, sex, timezone)
	if err != nil {
		return Patient{}, err
	}
	if tag.RowsAffected() == 0 {
		return Patient{}, apperr.NotFound("profil pasien tidak ditemukan")
	}
	if err := s.recordPatientChange(ctx, tx, accountID, patientID, "upsert"); err != nil {
		return Patient{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return Patient{}, err
	}
	return s.Get(ctx, accountID, patientID)
}

// Archive mengarsipkan profil terkelola; profil diri ditolak.
func (s *Service) Archive(ctx context.Context, accountID, patientID string) error {
	var isSelf bool
	err := s.pool.QueryRow(ctx, `SELECT is_self FROM patients
		WHERE id = $1 AND account_id = $2 AND deleted_at IS NULL`, patientID, accountID).Scan(&isSelf)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return apperr.NotFound("profil pasien tidak ditemukan")
		}
		return err
	}
	if isSelf {
		return apperr.Validation("profil diri tidak dapat diarsipkan")
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	_, err = tx.Exec(ctx, `UPDATE patients SET deleted_at = now(), rev = rev + 1, updated_at = now()
		WHERE id = $1 AND account_id = $2 AND deleted_at IS NULL`, patientID, accountID)
	if err != nil {
		return err
	}
	if err := s.recordPatientChange(ctx, tx, accountID, patientID, "delete"); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// recordPatientChange mencatat perubahan profil ke feed sync milik akun.
func (s *Service) recordPatientChange(ctx context.Context, tx pgx.Tx, accountID, patientID, op string) error {
	var rev int
	if err := tx.QueryRow(ctx, `SELECT rev FROM patients WHERE id = $1`, patientID).Scan(&rev); err != nil {
		return err
	}
	row, err := syncengine.NewService(s.pool).SnapshotRow(ctx, tx, "patient", patientID)
	if err != nil {
		return err
	}
	if row == nil {
		return apperr.NotFound("profil pasien tidak ditemukan")
	}
	_, err = syncengine.RecordChange(ctx, tx, accountID, "patient", patientID, op, &rev, row)
	return err
}

func validateDisplayName(v string) (string, error) {
	v = strings.TrimSpace(v)
	if v == "" || utf8.RuneCountInString(v) > 100 {
		return "", apperr.Validation("nama profil wajib diisi (maksimal 100 karakter)")
	}
	return v, nil
}

func normalizeBirthDate(v *string) (*string, error) {
	if v == nil || strings.TrimSpace(*v) == "" {
		return nil, nil
	}
	t, err := time.Parse("2006-01-02", strings.TrimSpace(*v))
	if err != nil {
		return nil, apperr.Validation("tanggal lahir harus berformat YYYY-MM-DD")
	}
	if t.After(time.Now()) {
		return nil, apperr.Validation("tanggal lahir tidak boleh di masa depan")
	}
	out := t.Format("2006-01-02")
	return &out, nil
}

func normalizeSex(v *string) (*string, error) {
	if v == nil || strings.TrimSpace(*v) == "" {
		return nil, nil
	}
	s := strings.TrimSpace(*v)
	if s != "male" && s != "female" && s != "unknown" {
		return nil, apperr.Validation("jenis kelamin tidak valid")
	}
	return &s, nil
}
