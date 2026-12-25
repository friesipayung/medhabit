package syncengine

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/shopspring/decimal"

	"github.com/friesipayung/medhabit/pkg/domain"
)

type medicationPayload struct {
	PatientID          string           `json:"patient_id"`
	Name               string           `json:"name"`
	DoseValue          decimal.Decimal  `json:"dose_value"`
	DoseUnit           string           `json:"dose_unit"`
	StrengthNote       string           `json:"strength_note"`
	Route              string           `json:"route"`
	DosageForm         string           `json:"dosage_form"`
	MealRelation       *string          `json:"meal_relation"`
	AsNeeded           bool             `json:"as_needed"`
	MustFinish         bool             `json:"must_finish"`
	StartDate          string           `json:"start_date"`
	StartTime          string           `json:"start_time"`
	EndDate            *string          `json:"end_date"`
	Notes              string           `json:"notes"`
	NotesReminder      string           `json:"notes_reminder"`
	ColorTag           string           `json:"color_tag"`
	QtyPerDose         *decimal.Decimal `json:"qty_per_dose"`
	RefillThresholdQty *decimal.Decimal `json:"refill_threshold_qty"`
	RefillReminder     *bool            `json:"refill_reminder"`
	IsActive           *bool            `json:"is_active"`
	Schedule           *domain.Schedule `json:"schedule"`
}

func decPtrString(d *decimal.Decimal) *string {
	if d == nil {
		return nil
	}
	s := d.String()
	return &s
}

func (s *Service) applyMedication(ctx context.Context, tx pgx.Tx, userID string, m Mutation) Result {
	return s.ApplyMedicationAs(ctx, tx, userID, userID, m)
}

// ApplyMedicationAs menerapkan upsert medication atas nama owner akun dengan
// aktor tertentu (dipakai endpoint caregiver manager).
func (s *Service) ApplyMedicationAs(ctx context.Context, tx pgx.Tx, ownerID, actorID string, m Mutation) Result {
	if m.Op == "delete" {
		return s.deleteMedicationSync(ctx, tx, ownerID, m)
	}
	var p medicationPayload
	if err := decodePayload(m.Payload, &p); err != nil {
		return errorResult(m.ID, "VALIDATION", "payload medication tidak valid")
	}
	baseRev, ok := baseRevValue(m)
	if !ok {
		return errorResult(m.ID, "VALIDATION", "base_rev wajib diisi")
	}
	if _, err := uuid.Parse(strings.TrimSpace(p.PatientID)); err != nil {
		return errorResult(m.ID, "VALIDATION", "patient_id wajib UUID")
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
	startDate, ok := validateDate(p.StartDate)
	if !ok {
		return errorResult(m.ID, "VALIDATION", "start_date harus YYYY-MM-DD")
	}
	if _, err := time.Parse("15:04", strings.TrimSpace(p.StartTime)); err != nil {
		return errorResult(m.ID, "VALIDATION", "start_time harus HH:MM")
	}
	startTime := strings.TrimSpace(p.StartTime)
	var endDate *string
	if p.EndDate != nil && strings.TrimSpace(*p.EndDate) != "" {
		v, ok := validateDate(*p.EndDate)
		if !ok {
			return errorResult(m.ID, "VALIDATION", "end_date harus YYYY-MM-DD")
		}
		if v < startDate {
			return errorResult(m.ID, "VALIDATION", "end_date tidak boleh sebelum start_date")
		}
		endDate = &v
	}
	var mealRelation *string
	if p.MealRelation != nil && strings.TrimSpace(*p.MealRelation) != "" {
		v := strings.TrimSpace(*p.MealRelation)
		if v != "before_meal" && v != "after_meal" && v != "with_meal" && v != "not_related" {
			return errorResult(m.ID, "VALIDATION", "meal_relation tidak valid")
		}
		mealRelation = &v
	}
	qty := decimal.NewFromInt(1)
	if p.QtyPerDose != nil {
		qty = *p.QtyPerDose
	}
	if !qty.GreaterThan(decimal.Zero) {
		return errorResult(m.ID, "VALIDATION", "qty_per_dose harus lebih dari 0")
	}
	if p.RefillThresholdQty != nil && p.RefillThresholdQty.IsNegative() {
		return errorResult(m.ID, "VALIDATION", "refill_threshold_qty tidak boleh negatif")
	}
	if p.Schedule == nil {
		return errorResult(m.ID, "VALIDATION", "schedule wajib diisi")
	}
	sched := *p.Schedule
	sched.MedicationID = m.EntityID
	if strings.TrimSpace(sched.StartTime) == "" {
		sched.StartTime = startTime
	}
	if err := domain.ValidateSchedule(sched); err != nil {
		return errorResult(m.ID, "VALIDATION", err.Error())
	}
	schedJSON, err := json.Marshal(sched)
	if err != nil {
		return errorResult(m.ID, "VALIDATION", "schedule tidak dapat disusun")
	}
	refillReminder := false
	if p.RefillReminder != nil {
		refillReminder = *p.RefillReminder
	}
	isActive := true
	if p.IsActive != nil {
		isActive = *p.IsActive
	}

	_, pres := ownedPatientTx(ctx, tx, ownerID, strings.TrimSpace(p.PatientID))
	if pres.Status == "error" {
		pres.ID = m.ID
		return pres
	}

	var medOwner, patientID string
	var rev int
	var deletedAt *time.Time
	err = tx.QueryRow(ctx, `SELECT owner_id::text, patient_id::text, rev, deleted_at
		FROM medications WHERE id = $1`, m.EntityID).Scan(&medOwner, &patientID, &rev, &deletedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		if baseRev != 0 {
			return s.conflictResult(ctx, tx, m.ID, "medication", m.EntityID)
		}
		var dupID string
		dupErr := tx.QueryRow(ctx, `SELECT id::text FROM medications
			WHERE patient_id = $1 AND lower(name) = lower($2) AND dose_value = $3::numeric
			  AND dose_unit = $4 AND deleted_at IS NULL
			LIMIT 1`, strings.TrimSpace(p.PatientID), name, p.DoseValue.String(), doseUnit).Scan(&dupID)
		if dupErr == nil {
			return s.duplicateResult(ctx, tx, m.ID, "medication", dupID)
		}
		if !errors.Is(dupErr, pgx.ErrNoRows) {
			return errorResult(m.ID, "SYNC_RETRYABLE", "gagal membaca obat")
		}
		if _, err := tx.Exec(ctx, `INSERT INTO medications
			(id, owner_id, patient_id, name, dose_value, dose_unit, strength_note, route, dosage_form,
			 meal_relation, as_needed, must_finish, start_date, start_time, end_date, notes, notes_reminder,
			 color_tag, qty_per_dose, refill_threshold_qty, refill_reminder, is_active, schedule, rev,
			 created_by, updated_by)
			VALUES ($1, $2, $3, $4, $5::numeric, $6, $7, $8, $9, $10::meal_relation, $11, $12,
			 $13::date, $14::time, $15::date, $16, $17, $18, $19::numeric, $20::numeric, $21, $22, $23::jsonb, 1, $24, $24)`,
			m.EntityID, ownerID, strings.TrimSpace(p.PatientID), name, p.DoseValue.String(), doseUnit,
			p.StrengthNote, p.Route, p.DosageForm, mealRelation, p.AsNeeded, p.MustFinish,
			startDate, startTime, endDate, p.Notes, p.NotesReminder, p.ColorTag,
			qty.String(), decPtrString(p.RefillThresholdQty), refillReminder, isActive,
			string(schedJSON), actorID); err != nil {
			return appErrResult(m.ID, err)
		}
		row, err := s.fetchRow(ctx, tx, "medication", m.EntityID)
		if err != nil || row == nil {
			return errorResult(m.ID, "SYNC_RETRYABLE", "gagal membaca obat")
		}
		newRev := 1
		seq, err := addChange(ctx, tx, ownerID, "medication", m.EntityID, "upsert", &newRev, row)
		if err != nil {
			return errorResult(m.ID, "SYNC_RETRYABLE", "gagal mencatat perubahan")
		}
		return dataResult(m.ID, m.EntityID, seq, row)
	}
	if err != nil {
		return errorResult(m.ID, "SYNC_RETRYABLE", "gagal membaca obat")
	}
	if medOwner != ownerID {
		return errorResult(m.ID, "FORBIDDEN", "obat bukan milik akun")
	}
	if deletedAt != nil || baseRev != rev {
		return s.conflictResult(ctx, tx, m.ID, "medication", m.EntityID)
	}
	if patientID != strings.TrimSpace(p.PatientID) {
		return errorResult(m.ID, "VALIDATION", "patient_id obat tidak dapat dipindah")
	}
	var dupID string
	dupErr := tx.QueryRow(ctx, `SELECT id::text FROM medications
		WHERE patient_id = $1 AND lower(name) = lower($2) AND dose_value = $3::numeric
		  AND dose_unit = $4 AND deleted_at IS NULL AND id <> $5
		LIMIT 1`, strings.TrimSpace(p.PatientID), name, p.DoseValue.String(), doseUnit, m.EntityID).Scan(&dupID)
	if dupErr == nil {
		return s.duplicateResult(ctx, tx, m.ID, "medication", dupID)
	}
	if !errors.Is(dupErr, pgx.ErrNoRows) {
		return errorResult(m.ID, "SYNC_RETRYABLE", "gagal membaca obat")
	}
	if _, err := tx.Exec(ctx, `UPDATE medications SET
			name = $3, dose_value = $4::numeric, dose_unit = $5, strength_note = $6, route = $7,
			dosage_form = $8, meal_relation = $9::meal_relation, as_needed = $10, must_finish = $11,
			start_date = $12::date, start_time = $13::time, end_date = $14::date, notes = $15,
			notes_reminder = $16, color_tag = $17, qty_per_dose = $18::numeric,
			refill_threshold_qty = $19::numeric, refill_reminder = $20, is_active = $21,
			schedule = $22::jsonb, rev = rev + 1, updated_by = $23, updated_at = now()
		WHERE id = $1 AND owner_id = $2`,
		m.EntityID, ownerID, name, p.DoseValue.String(), doseUnit, p.StrengthNote, p.Route,
		p.DosageForm, mealRelation, p.AsNeeded, p.MustFinish, startDate, startTime, endDate,
		p.Notes, p.NotesReminder, p.ColorTag, qty.String(), decPtrString(p.RefillThresholdQty),
		refillReminder, isActive, string(schedJSON), actorID); err != nil {
		return appErrResult(m.ID, err)
	}
	row, err := s.fetchRow(ctx, tx, "medication", m.EntityID)
	if err != nil || row == nil {
		return errorResult(m.ID, "SYNC_RETRYABLE", "gagal membaca obat")
	}
	newRev := rev + 1
	seq, err := addChange(ctx, tx, ownerID, "medication", m.EntityID, "upsert", &newRev, row)
	if err != nil {
		return errorResult(m.ID, "SYNC_RETRYABLE", "gagal mencatat perubahan")
	}
	return dataResult(m.ID, m.EntityID, seq, row)
}

func (s *Service) deleteMedicationSync(ctx context.Context, tx pgx.Tx, userID string, m Mutation) Result {
	baseRev, ok := baseRevValue(m)
	if !ok {
		return errorResult(m.ID, "VALIDATION", "base_rev wajib diisi")
	}
	var ownerID string
	var rev int
	var deletedAt *time.Time
	err := tx.QueryRow(ctx, `SELECT owner_id::text, rev, deleted_at FROM medications WHERE id = $1`, m.EntityID).
		Scan(&ownerID, &rev, &deletedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return errorResult(m.ID, "SYNC_RETRYABLE", "obat belum ada")
	}
	if err != nil {
		return errorResult(m.ID, "SYNC_RETRYABLE", "gagal membaca obat")
	}
	if ownerID != userID {
		return errorResult(m.ID, "FORBIDDEN", "obat bukan milik akun")
	}
	if deletedAt != nil || baseRev != rev {
		return s.conflictResult(ctx, tx, m.ID, "medication", m.EntityID)
	}
	if _, err := tx.Exec(ctx, `UPDATE medications SET deleted_at = now(), rev = rev + 1,
		updated_by = $2, updated_at = now() WHERE id = $1 AND owner_id = $2`, m.EntityID, userID); err != nil {
		return appErrResult(m.ID, err)
	}
	row, err := s.fetchRow(ctx, tx, "medication", m.EntityID)
	if err != nil || row == nil {
		return errorResult(m.ID, "SYNC_RETRYABLE", "gagal membaca obat")
	}
	newRev := rev + 1
	seq, err := addChange(ctx, tx, userID, "medication", m.EntityID, "delete", &newRev, row)
	if err != nil {
		return errorResult(m.ID, "SYNC_RETRYABLE", "gagal mencatat perubahan")
	}
	return dataResult(m.ID, m.EntityID, seq, row)
}
