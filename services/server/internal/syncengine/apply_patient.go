package syncengine

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
)

type patientPayload struct {
	DisplayName *string `json:"display_name"`
	BirthDate   *string `json:"birth_date"`
	Sex         *string `json:"sex"`
	Relation    *string `json:"relation"`
	Timezone    *string `json:"timezone"`
	IsSelf      *bool   `json:"is_self"`
}

var patientRelations = map[string]bool{
	"self": true, "child": true, "parent": true, "spouse": true, "sibling": true,
	"friend": true, "cadre": true, "other": true,
}

func (s *Service) applyPatient(ctx context.Context, tx pgx.Tx, userID string, m Mutation) Result {
	if m.Op == "delete" {
		return s.deletePatientSync(ctx, tx, userID, m)
	}
	var p patientPayload
	if err := decodePayload(m.Payload, &p); err != nil {
		return errorResult(m.ID, "VALIDATION", "payload patient tidak valid")
	}
	baseRev, ok := baseRevValue(m)
	if !ok {
		return errorResult(m.ID, "VALIDATION", "base_rev wajib diisi")
	}
	var displayName string
	if p.DisplayName != nil {
		displayName = strings.TrimSpace(*p.DisplayName)
		if displayName == "" || utf8.RuneCountInString(displayName) > 100 {
			return errorResult(m.ID, "VALIDATION", "display_name wajib 1..100 karakter")
		}
	}
	var birthDate *string
	if p.BirthDate != nil && strings.TrimSpace(*p.BirthDate) != "" {
		v, ok := validateDate(*p.BirthDate)
		if !ok {
			return errorResult(m.ID, "VALIDATION", "birth_date harus YYYY-MM-DD")
		}
		if t, _ := time.Parse("2006-01-02", v); t.After(time.Now()) {
			return errorResult(m.ID, "VALIDATION", "birth_date tidak boleh di masa depan")
		}
		birthDate = &v
	}
	var sex *string
	if p.Sex != nil && strings.TrimSpace(*p.Sex) != "" {
		v := strings.TrimSpace(*p.Sex)
		if v != "male" && v != "female" && v != "unknown" {
			return errorResult(m.ID, "VALIDATION", "sex tidak valid")
		}
		sex = &v
	}
	var relation string
	if p.Relation != nil {
		relation = strings.TrimSpace(*p.Relation)
		if !patientRelations[relation] {
			return errorResult(m.ID, "VALIDATION", "relation tidak valid")
		}
	}
	timezone := ""
	if p.Timezone != nil {
		timezone = strings.TrimSpace(*p.Timezone)
		if _, err := time.LoadLocation(timezone); err != nil {
			return errorResult(m.ID, "VALIDATION", "timezone tidak valid")
		}
	}

	var accountID string
	var isSelf bool
	var rev int
	var deletedAt *time.Time
	err := tx.QueryRow(ctx, `SELECT account_id::text, is_self, rev, deleted_at
		FROM patients WHERE id = $1`, m.EntityID).Scan(&accountID, &isSelf, &rev, &deletedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		if baseRev != 0 {
			return s.conflictResult(ctx, tx, m.ID, "patient", m.EntityID)
		}
		if p.IsSelf != nil && *p.IsSelf {
			if m.EntityID != userID {
				return errorResult(m.ID, "VALIDATION", "profil diri harus memakai user id")
			}
			isSelf = true
			if relation == "" {
				relation = "self"
			}
			if relation != "self" {
				return errorResult(m.ID, "VALIDATION", "relasi profil diri harus self")
			}
		} else {
			if m.EntityID == userID {
				// id user id selalu profil diri
				isSelf = true
				if relation == "" {
					relation = "self"
				}
			} else if relation == "" || relation == "self" {
				return errorResult(m.ID, "VALIDATION", "profil terkelola butuh relation selain self")
			}
		}
		if displayName == "" {
			return errorResult(m.ID, "VALIDATION", "display_name wajib diisi")
		}
		if timezone == "" {
			timezone = "Asia/Jakarta"
		}
		if _, err := tx.Exec(ctx, `INSERT INTO patients
			(id, account_id, display_name, birth_date, sex, relation, is_self, timezone, rev)
			VALUES ($1, $2, $3, $4::date, $5::sex, $6, $7, $8, 1)`,
			m.EntityID, userID, displayName, birthDate, sex, relation, isSelf, timezone); err != nil {
			return appErrResult(m.ID, err)
		}
		row, err := s.fetchRow(ctx, tx, "patient", m.EntityID)
		if err != nil || row == nil {
			return errorResult(m.ID, "SYNC_RETRYABLE", "gagal membaca pasien")
		}
		newRev := 1
		seq, err := addChange(ctx, tx, userID, "patient", m.EntityID, "upsert", &newRev, row)
		if err != nil {
			return errorResult(m.ID, "SYNC_RETRYABLE", "gagal mencatat perubahan")
		}
		return dataResult(m.ID, m.EntityID, seq, row)
	}
	if err != nil {
		return errorResult(m.ID, "SYNC_RETRYABLE", "gagal membaca pasien")
	}
	if accountID != userID {
		return errorResult(m.ID, "FORBIDDEN", "pasien bukan milik akun")
	}
	if deletedAt != nil || baseRev != rev {
		return s.conflictResult(ctx, tx, m.ID, "patient", m.EntityID)
	}
	if p.IsSelf != nil && *p.IsSelf != isSelf {
		return errorResult(m.ID, "VALIDATION", "is_self tidak dapat diubah")
	}
	if isSelf {
		if relation != "" && relation != "self" {
			return errorResult(m.ID, "VALIDATION", "relasi profil diri harus self")
		}
	} else if relation == "self" {
		return errorResult(m.ID, "VALIDATION", "relasi profil terkelola tidak boleh self")
	}
	if displayName == "" {
		displayName = ""
	}
	if p.DisplayName == nil {
		// tetap pakai nilai lama; query update memakai COALESCE
	}
	if timezone == "" && p.Timezone != nil {
		return errorResult(m.ID, "VALIDATION", "timezone wajib diisi")
	}
	_, err = tx.Exec(ctx, `UPDATE patients SET
			display_name = COALESCE($3, display_name),
			birth_date = COALESCE($4::date, birth_date),
			sex = COALESCE($5::sex, sex),
			relation = COALESCE($6, relation),
			timezone = COALESCE($7, timezone),
			rev = rev + 1, updated_at = now()
		WHERE id = $1 AND account_id = $2`,
		m.EntityID, userID, nullableString(p.DisplayName), birthDate, sex,
		nullableString(p.Relation), nullableString(p.Timezone))
	if err != nil {
		return appErrResult(m.ID, err)
	}
	row, err := s.fetchRow(ctx, tx, "patient", m.EntityID)
	if err != nil || row == nil {
		return errorResult(m.ID, "SYNC_RETRYABLE", "gagal membaca pasien")
	}
	newRev := rev + 1
	seq, err := addChange(ctx, tx, userID, "patient", m.EntityID, "upsert", &newRev, row)
	if err != nil {
		return errorResult(m.ID, "SYNC_RETRYABLE", "gagal mencatat perubahan")
	}
	return dataResult(m.ID, m.EntityID, seq, row)
}

func (s *Service) deletePatientSync(ctx context.Context, tx pgx.Tx, userID string, m Mutation) Result {
	baseRev, ok := baseRevValue(m)
	if !ok {
		return errorResult(m.ID, "VALIDATION", "base_rev wajib diisi")
	}
	var accountID string
	var isSelf bool
	var rev int
	var deletedAt *time.Time
	err := tx.QueryRow(ctx, `SELECT account_id::text, is_self, rev, deleted_at
		FROM patients WHERE id = $1`, m.EntityID).Scan(&accountID, &isSelf, &rev, &deletedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return errorResult(m.ID, "SYNC_RETRYABLE", "pasien belum ada")
	}
	if err != nil {
		return errorResult(m.ID, "SYNC_RETRYABLE", "gagal membaca pasien")
	}
	if accountID != userID {
		return errorResult(m.ID, "FORBIDDEN", "pasien bukan milik akun")
	}
	if isSelf {
		return errorResult(m.ID, "VALIDATION", "profil diri tidak dapat dihapus")
	}
	if deletedAt != nil || baseRev != rev {
		return s.conflictResult(ctx, tx, m.ID, "patient", m.EntityID)
	}
	if _, err := tx.Exec(ctx, `UPDATE patients SET deleted_at = now(), rev = rev + 1, updated_at = now()
		WHERE id = $1 AND account_id = $2`, m.EntityID, userID); err != nil {
		return appErrResult(m.ID, err)
	}
	row, err := s.fetchRow(ctx, tx, "patient", m.EntityID)
	if err != nil || row == nil {
		return errorResult(m.ID, "SYNC_RETRYABLE", "gagal membaca pasien")
	}
	newRev := rev + 1
	seq, err := addChange(ctx, tx, userID, "patient", m.EntityID, "delete", &newRev, row)
	if err != nil {
		return errorResult(m.ID, "SYNC_RETRYABLE", "gagal mencatat perubahan")
	}
	return dataResult(m.ID, m.EntityID, seq, row)
}

func decodePayload(raw json.RawMessage, dst any) error {
	if len(strings.TrimSpace(string(raw))) == 0 {
		return errors.New("payload kosong")
	}
	return json.Unmarshal(raw, dst)
}

func baseRevValue(m Mutation) (int, bool) {
	if m.BaseRev == nil {
		return 0, false
	}
	return *m.BaseRev, true
}

func nullableString(v *string) *string {
	if v == nil {
		return nil
	}
	clean := strings.TrimSpace(*v)
	if clean == "" {
		return nil
	}
	return &clean
}
