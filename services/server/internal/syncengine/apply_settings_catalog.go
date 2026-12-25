package syncengine

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/shopspring/decimal"
)

type catalogPayload struct {
	Name            string           `json:"name"`
	GenericName     string           `json:"generic_name"`
	DoseValue       decimal.Decimal  `json:"dose_value"`
	DoseUnit        string           `json:"dose_unit"`
	Route           string           `json:"route"`
	DosageForm      string           `json:"dosage_form"`
	StrengthNote    string           `json:"strength_note"`
	DefaultSchedule *json.RawMessage `json:"default_schedule"`
}

func (s *Service) applyCatalogItem(ctx context.Context, tx pgx.Tx, userID string, m Mutation) Result {
	if m.Op == "delete" {
		return s.deleteCatalogSync(ctx, tx, userID, m)
	}
	var p catalogPayload
	if err := decodePayload(m.Payload, &p); err != nil {
		return errorResult(m.ID, "VALIDATION", "payload catalog_item tidak valid")
	}
	baseRev, ok := baseRevValue(m)
	if !ok {
		return errorResult(m.ID, "VALIDATION", "base_rev wajib diisi")
	}
	name := strings.TrimSpace(p.Name)
	if name == "" {
		return errorResult(m.ID, "VALIDATION", "name wajib diisi")
	}
	if !p.DoseValue.GreaterThan(decimal.Zero) {
		return errorResult(m.ID, "VALIDATION", "dose_value harus lebih dari 0")
	}
	doseUnit := strings.TrimSpace(p.DoseUnit)
	if doseUnit == "" {
		return errorResult(m.ID, "VALIDATION", "dose_unit wajib diisi")
	}
	var defaultSchedule *string
	if p.DefaultSchedule != nil && len(strings.TrimSpace(string(*p.DefaultSchedule))) > 0 {
		v := strings.TrimSpace(string(*p.DefaultSchedule))
		if v != "null" {
			var tmp map[string]any
			if err := json.Unmarshal([]byte(v), &tmp); err != nil {
				return errorResult(m.ID, "VALIDATION", "default_schedule harus objek JSON")
			}
			defaultSchedule = &v
		}
	}

	var ownerID string
	var rev int
	var deletedAt *time.Time
	err := tx.QueryRow(ctx, `SELECT owner_id::text, rev, deleted_at FROM catalog_items WHERE id = $1`, m.EntityID).
		Scan(&ownerID, &rev, &deletedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		if baseRev != 0 {
			return s.conflictResult(ctx, tx, m.ID, "catalog_item", m.EntityID)
		}
		var dupID string
		dupErr := tx.QueryRow(ctx, `SELECT id::text FROM catalog_items
			WHERE owner_id = $1 AND lower(name) = lower($2) AND deleted_at IS NULL LIMIT 1`, userID, name).Scan(&dupID)
		if dupErr == nil {
			return s.duplicateResult(ctx, tx, m.ID, "catalog_item", dupID)
		}
		if !errors.Is(dupErr, pgx.ErrNoRows) {
			return errorResult(m.ID, "SYNC_RETRYABLE", "gagal membaca katalog")
		}
		if _, err := tx.Exec(ctx, `INSERT INTO catalog_items
			(id, owner_id, name, generic_name, dose_value, dose_unit, route, dosage_form, strength_note, default_schedule, rev)
			VALUES ($1, $2, $3, $4, $5::numeric, $6, $7, $8, $9, $10::jsonb, 1)`,
			m.EntityID, userID, name, p.GenericName, p.DoseValue.String(), doseUnit, p.Route,
			p.DosageForm, p.StrengthNote, defaultSchedule); err != nil {
			return appErrResult(m.ID, err)
		}
		row, err := s.fetchRow(ctx, tx, "catalog_item", m.EntityID)
		if err != nil || row == nil {
			return errorResult(m.ID, "SYNC_RETRYABLE", "gagal membaca katalog")
		}
		newRev := 1
		seq, err := addChange(ctx, tx, userID, "catalog_item", m.EntityID, "upsert", &newRev, row)
		if err != nil {
			return errorResult(m.ID, "SYNC_RETRYABLE", "gagal mencatat perubahan")
		}
		return dataResult(m.ID, m.EntityID, seq, row)
	}
	if err != nil {
		return errorResult(m.ID, "SYNC_RETRYABLE", "gagal membaca katalog")
	}
	if ownerID != userID {
		return errorResult(m.ID, "FORBIDDEN", "katalog bukan milik akun")
	}
	if deletedAt != nil || baseRev != rev {
		return s.conflictResult(ctx, tx, m.ID, "catalog_item", m.EntityID)
	}
	var dupID string
	dupErr := tx.QueryRow(ctx, `SELECT id::text FROM catalog_items
		WHERE owner_id = $1 AND lower(name) = lower($2) AND deleted_at IS NULL AND id <> $3 LIMIT 1`,
		userID, name, m.EntityID).Scan(&dupID)
	if dupErr == nil {
		return s.duplicateResult(ctx, tx, m.ID, "catalog_item", dupID)
	}
	if !errors.Is(dupErr, pgx.ErrNoRows) {
		return errorResult(m.ID, "SYNC_RETRYABLE", "gagal membaca katalog")
	}
	if _, err := tx.Exec(ctx, `UPDATE catalog_items SET
			name = $3, generic_name = $4, dose_value = $5::numeric, dose_unit = $6, route = $7,
			dosage_form = $8, strength_note = $9, default_schedule = $10::jsonb,
			rev = rev + 1, updated_at = now()
		WHERE id = $1 AND owner_id = $2`,
		m.EntityID, userID, name, p.GenericName, p.DoseValue.String(), doseUnit, p.Route,
		p.DosageForm, p.StrengthNote, defaultSchedule); err != nil {
		return appErrResult(m.ID, err)
	}
	row, err := s.fetchRow(ctx, tx, "catalog_item", m.EntityID)
	if err != nil || row == nil {
		return errorResult(m.ID, "SYNC_RETRYABLE", "gagal membaca katalog")
	}
	newRev := rev + 1
	seq, err := addChange(ctx, tx, userID, "catalog_item", m.EntityID, "upsert", &newRev, row)
	if err != nil {
		return errorResult(m.ID, "SYNC_RETRYABLE", "gagal mencatat perubahan")
	}
	return dataResult(m.ID, m.EntityID, seq, row)
}

func (s *Service) deleteCatalogSync(ctx context.Context, tx pgx.Tx, userID string, m Mutation) Result {
	baseRev, ok := baseRevValue(m)
	if !ok {
		return errorResult(m.ID, "VALIDATION", "base_rev wajib diisi")
	}
	var ownerID string
	var rev int
	var deletedAt *time.Time
	err := tx.QueryRow(ctx, `SELECT owner_id::text, rev, deleted_at FROM catalog_items WHERE id = $1`, m.EntityID).
		Scan(&ownerID, &rev, &deletedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return errorResult(m.ID, "SYNC_RETRYABLE", "katalog belum ada")
	}
	if err != nil {
		return errorResult(m.ID, "SYNC_RETRYABLE", "gagal membaca katalog")
	}
	if ownerID != userID {
		return errorResult(m.ID, "FORBIDDEN", "katalog bukan milik akun")
	}
	if deletedAt != nil || baseRev != rev {
		return s.conflictResult(ctx, tx, m.ID, "catalog_item", m.EntityID)
	}
	if _, err := tx.Exec(ctx, `UPDATE catalog_items SET deleted_at = now(), rev = rev + 1, updated_at = now()
		WHERE id = $1 AND owner_id = $2`, m.EntityID, userID); err != nil {
		return appErrResult(m.ID, err)
	}
	row, err := s.fetchRow(ctx, tx, "catalog_item", m.EntityID)
	if err != nil || row == nil {
		return errorResult(m.ID, "SYNC_RETRYABLE", "gagal membaca katalog")
	}
	newRev := rev + 1
	seq, err := addChange(ctx, tx, userID, "catalog_item", m.EntityID, "delete", &newRev, row)
	if err != nil {
		return errorResult(m.ID, "SYNC_RETRYABLE", "gagal mencatat perubahan")
	}
	return dataResult(m.ID, m.EntityID, seq, row)
}

type settingsPayload struct {
	Timezone       *string          `json:"timezone"`
	QuietStart     *string          `json:"quiet_start"`
	QuietEnd       *string          `json:"quiet_end"`
	AdvanceMinutes *int             `json:"advance_minutes"`
	SnoozeMinutes  *json.RawMessage `json:"snooze_minutes"`
	RefillReminder *bool            `json:"refill_reminder"`
	Payload        *json.RawMessage `json:"payload"`
}

func (s *Service) applySettings(ctx context.Context, tx pgx.Tx, userID string, m Mutation) Result {
	if m.EntityID != userID {
		return errorResult(m.ID, "FORBIDDEN", "settings hanya boleh milik akun sendiri")
	}
	var p settingsPayload
	if err := decodePayload(m.Payload, &p); err != nil {
		return errorResult(m.ID, "VALIDATION", "payload settings tidak valid")
	}
	baseRev, ok := baseRevValue(m)
	if !ok {
		return errorResult(m.ID, "VALIDATION", "base_rev wajib diisi")
	}
	timezone := "Asia/Jakarta"
	if p.Timezone != nil {
		timezone = strings.TrimSpace(*p.Timezone)
		if _, err := time.LoadLocation(timezone); err != nil {
			return errorResult(m.ID, "VALIDATION", "timezone tidak valid")
		}
	}
	var quietStart, quietEnd *string
	if p.QuietStart != nil && strings.TrimSpace(*p.QuietStart) != "" {
		v := strings.TrimSpace(*p.QuietStart)
		if _, err := time.Parse("15:04", v); err != nil {
			return errorResult(m.ID, "VALIDATION", "quiet_start harus HH:MM")
		}
		quietStart = &v
	}
	if p.QuietEnd != nil && strings.TrimSpace(*p.QuietEnd) != "" {
		v := strings.TrimSpace(*p.QuietEnd)
		if _, err := time.Parse("15:04", v); err != nil {
			return errorResult(m.ID, "VALIDATION", "quiet_end harus HH:MM")
		}
		quietEnd = &v
	}
	advance := 0
	if p.AdvanceMinutes != nil {
		advance = *p.AdvanceMinutes
		if advance < 0 || advance > 1440 {
			return errorResult(m.ID, "VALIDATION", "advance_minutes harus 0..1440")
		}
	}
	snooze := "[5,10,30]"
	if p.SnoozeMinutes != nil && len(strings.TrimSpace(string(*p.SnoozeMinutes))) > 0 {
		v := strings.TrimSpace(string(*p.SnoozeMinutes))
		var arr []int
		if err := json.Unmarshal([]byte(v), &arr); err != nil {
			return errorResult(m.ID, "VALIDATION", "snooze_minutes harus array angka")
		}
		snooze = v
	}
	refill := true
	if p.RefillReminder != nil {
		refill = *p.RefillReminder
	}
	extra := "{}"
	if p.Payload != nil && len(strings.TrimSpace(string(*p.Payload))) > 0 {
		v := strings.TrimSpace(string(*p.Payload))
		var tmp map[string]any
		if err := json.Unmarshal([]byte(v), &tmp); err != nil {
			return errorResult(m.ID, "VALIDATION", "payload settings harus objek JSON")
		}
		extra = v
	}
	var rev int
	err := tx.QueryRow(ctx, `SELECT rev FROM settings WHERE id = $1`, userID).Scan(&rev)
	if errors.Is(err, pgx.ErrNoRows) {
		if baseRev != 0 {
			return s.conflictResult(ctx, tx, m.ID, "settings", userID)
		}
		if _, err := tx.Exec(ctx, `INSERT INTO settings
			(id, timezone, quiet_start, quiet_end, advance_minutes, snooze_minutes, refill_reminder, payload, rev)
			VALUES ($1, $2, $3::time, $4::time, $5, $6::jsonb, $7, $8::jsonb, 1)`,
			userID, timezone, quietStart, quietEnd, advance, snooze, refill, extra); err != nil {
			return appErrResult(m.ID, err)
		}
		row, err := s.fetchRow(ctx, tx, "settings", userID)
		if err != nil || row == nil {
			return errorResult(m.ID, "SYNC_RETRYABLE", "gagal membaca settings")
		}
		newRev := 1
		seq, err := addChange(ctx, tx, userID, "settings", userID, "upsert", &newRev, row)
		if err != nil {
			return errorResult(m.ID, "SYNC_RETRYABLE", "gagal mencatat perubahan")
		}
		return dataResult(m.ID, userID, seq, row)
	}
	if err != nil {
		return errorResult(m.ID, "SYNC_RETRYABLE", "gagal membaca settings")
	}
	if baseRev != rev {
		return s.conflictResult(ctx, tx, m.ID, "settings", userID)
	}
	if _, err := tx.Exec(ctx, `UPDATE settings SET
			timezone = $2, quiet_start = $3::time, quiet_end = $4::time,
			advance_minutes = $5, snooze_minutes = $6::jsonb, refill_reminder = $7,
			payload = $8::jsonb, rev = rev + 1, updated_at = now()
		WHERE id = $1`,
		userID, timezone, quietStart, quietEnd, advance, snooze, refill, extra); err != nil {
		return appErrResult(m.ID, err)
	}
	row, err := s.fetchRow(ctx, tx, "settings", userID)
	if err != nil || row == nil {
		return errorResult(m.ID, "SYNC_RETRYABLE", "gagal membaca settings")
	}
	newRev := rev + 1
	seq, err := addChange(ctx, tx, userID, "settings", userID, "upsert", &newRev, row)
	if err != nil {
		return errorResult(m.ID, "SYNC_RETRYABLE", "gagal mencatat perubahan")
	}
	return dataResult(m.ID, userID, seq, row)
}
