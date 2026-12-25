package syncengine

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type logPayload struct {
	PatientID       string  `json:"patient_id"`
	MedicationID    string  `json:"medication_id"`
	ScheduleTimeID  *string `json:"schedule_time_id"`
	SlotDate        string  `json:"slot_date"`
	ScheduledHour   *int    `json:"scheduled_hour"`
	ScheduledMinute *int    `json:"scheduled_minute"`
	ScheduledTZ     *string `json:"scheduled_tz"`
	ScheduledAt     *string `json:"scheduled_at"`
	Status          string  `json:"status"`
	TakenAt         *string `json:"taken_at"`
	SkippedReason   *string `json:"skipped_reason"`
	Note            *string `json:"note"`
	Source          *string `json:"source"`
	CreatedAt       *string `json:"created_at"`
	SupersedesID    *string `json:"supersedes_id"`
}

func validateLogPayload(m Mutation, p logPayload) (slotDate string, status string, schedTimeID *string,
	schedTZ *string, schedAt, takenAt, createdAt *time.Time, res Result) {
	if _, err := uuid.Parse(strings.TrimSpace(p.PatientID)); err != nil {
		return "", "", nil, nil, nil, nil, nil, errorResult(m.ID, "VALIDATION", "patient_id wajib UUID")
	}
	if _, err := uuid.Parse(strings.TrimSpace(p.MedicationID)); err != nil {
		return "", "", nil, nil, nil, nil, nil, errorResult(m.ID, "VALIDATION", "medication_id wajib UUID")
	}
	slotDate, ok := validateDate(p.SlotDate)
	if !ok {
		return "", "", nil, nil, nil, nil, nil, errorResult(m.ID, "VALIDATION", "slot_date wajib YYYY-MM-DD")
	}
	status = strings.TrimSpace(p.Status)
	if status != "taken" && status != "late" && status != "skipped" {
		return "", "", nil, nil, nil, nil, nil, errorResult(m.ID, "VALIDATION", "status log tidak valid")
	}
	if p.ScheduledHour != nil && (*p.ScheduledHour < 0 || *p.ScheduledHour > 23) {
		return "", "", nil, nil, nil, nil, nil, errorResult(m.ID, "VALIDATION", "scheduled_hour di luar 0..23")
	}
	if p.ScheduledMinute != nil && (*p.ScheduledMinute < 0 || *p.ScheduledMinute > 59) {
		return "", "", nil, nil, nil, nil, nil, errorResult(m.ID, "VALIDATION", "scheduled_minute di luar 0..59")
	}
	if p.ScheduleTimeID != nil && strings.TrimSpace(*p.ScheduleTimeID) != "" {
		v := strings.TrimSpace(*p.ScheduleTimeID)
		if _, err := uuid.Parse(v); err != nil {
			return "", "", nil, nil, nil, nil, nil, errorResult(m.ID, "VALIDATION", "schedule_time_id harus UUID")
		}
		schedTimeID = &v
	}
	if p.ScheduledTZ != nil && strings.TrimSpace(*p.ScheduledTZ) != "" {
		v := strings.TrimSpace(*p.ScheduledTZ)
		if _, err := time.LoadLocation(v); err != nil {
			return "", "", nil, nil, nil, nil, nil, errorResult(m.ID, "VALIDATION", "scheduled_tz tidak valid")
		}
		schedTZ = &v
	}
	var err error
	if schedAt, err = parseTimePtr(p.ScheduledAt); err != nil {
		return "", "", nil, nil, nil, nil, nil, errorResult(m.ID, "VALIDATION", "scheduled_at harus RFC3339")
	}
	if takenAt, err = parseTimePtr(p.TakenAt); err != nil {
		return "", "", nil, nil, nil, nil, nil, errorResult(m.ID, "VALIDATION", "taken_at harus RFC3339")
	}
	if createdAt, err = parseTimePtr(p.CreatedAt); err != nil {
		return "", "", nil, nil, nil, nil, nil, errorResult(m.ID, "VALIDATION", "created_at harus RFC3339")
	}
	return slotDate, status, schedTimeID, schedTZ, schedAt, takenAt, createdAt, Result{}
}

func (s *Service) applyMedicationLog(ctx context.Context, tx pgx.Tx, userID string, m Mutation) Result {
	var p logPayload
	if err := decodePayload(m.Payload, &p); err != nil {
		return errorResult(m.ID, "VALIDATION", "payload medication_log tidak valid")
	}
	slotDate, status, schedTimeID, schedTZ, schedAt, takenAt, createdAt, res := validateLogPayload(m, p)
	if res.Status == "error" {
		return res
	}
	_, pres := ownedPatientTx(ctx, tx, userID, strings.TrimSpace(p.PatientID))
	if pres.Status == "error" {
		pres.ID = m.ID
		return pres
	}
	var medPatient string
	err := tx.QueryRow(ctx, `SELECT patient_id::text FROM medications WHERE id = $1 AND owner_id = $2`,
		strings.TrimSpace(p.MedicationID), userID).Scan(&medPatient)
	if errors.Is(err, pgx.ErrNoRows) {
		return parentMissing(m.ID)
	}
	if err != nil {
		return errorResult(m.ID, "SYNC_RETRYABLE", "gagal membaca obat")
	}
	if medPatient != strings.TrimSpace(p.PatientID) {
		return errorResult(m.ID, "VALIDATION", "medication_id bukan milik patient_id")
	}

	isSupersede := m.Op == "supersede"
	var supersedesID *string
	if isSupersede {
		if p.SupersedesID == nil || strings.TrimSpace(*p.SupersedesID) == "" {
			return errorResult(m.ID, "VALIDATION", "supersedes_id wajib untuk supersede")
		}
		v := strings.TrimSpace(*p.SupersedesID)
		if _, err := uuid.Parse(v); err != nil {
			return errorResult(m.ID, "VALIDATION", "supersedes_id harus UUID")
		}
		supersedesID = &v
	}
	// ID yang sudah ada selalu duplicate, termasuk replay entitas berbeda mutasi.
	var existingID string
	err = tx.QueryRow(ctx, `SELECT id::text FROM medication_logs WHERE id = $1`, m.EntityID).Scan(&existingID)
	if err == nil {
		return s.duplicateResult(ctx, tx, m.ID, "medication_log", existingID)
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return errorResult(m.ID, "SYNC_RETRYABLE", "gagal membaca log")
	}
	if schedTimeID != nil && p.ScheduledHour != nil && p.ScheduledMinute != nil {
		var dupID string
		dupErr := tx.QueryRow(ctx, `SELECT id::text FROM medication_logs
			WHERE medication_id = $1 AND schedule_time_id = $2 AND slot_date = $3::date
			  AND scheduled_hour = $4 AND scheduled_minute = $5 AND deleted_at IS NULL
			LIMIT 1`, strings.TrimSpace(p.MedicationID), *schedTimeID, slotDate,
			*p.ScheduledHour, *p.ScheduledMinute).Scan(&dupID)
		if dupErr == nil {
			if supersedesID == nil || dupID != *supersedesID {
				return s.duplicateResult(ctx, tx, m.ID, "medication_log", dupID)
			}
		} else if !errors.Is(dupErr, pgx.ErrNoRows) {
			return errorResult(m.ID, "SYNC_RETRYABLE", "gagal memeriksa duplikat log")
		}
	}

	if supersedesID != nil {
		var ownerID, patientID string
		var deletedAt *time.Time
		err := tx.QueryRow(ctx, `SELECT owner_id::text, patient_id::text, deleted_at
			FROM medication_logs WHERE id = $1`, *supersedesID).Scan(&ownerID, &patientID, &deletedAt)
		if errors.Is(err, pgx.ErrNoRows) {
			return errorResult(m.ID, "SYNC_RETRYABLE", "log target supersede belum ada")
		}
		if err != nil {
			return errorResult(m.ID, "SYNC_RETRYABLE", "gagal membaca log target")
		}
		if ownerID != userID {
			return errorResult(m.ID, "FORBIDDEN", "log target bukan milik akun")
		}
		if patientID != strings.TrimSpace(p.PatientID) {
			return errorResult(m.ID, "VALIDATION", "log target beda patient")
		}
		if deletedAt != nil {
			return errorResult(m.ID, "VALIDATION", "log target sudah dihapus")
		}
		if _, err := tx.Exec(ctx, `UPDATE medication_logs SET deleted_at = now(), updated_at = now()
			WHERE id = $1`, *supersedesID); err != nil {
			return errorResult(m.ID, "SYNC_RETRYABLE", "gagal menghapus log target")
		}
		row, err := s.fetchRow(ctx, tx, "medication_log", *supersedesID)
		if err != nil || row == nil {
			return errorResult(m.ID, "SYNC_RETRYABLE", "gagal membaca log target")
		}
		if _, err := addChange(ctx, tx, userID, "medication_log", *supersedesID, "delete", nil, row); err != nil {
			return errorResult(m.ID, "SYNC_RETRYABLE", "gagal mencatat perubahan")
		}
	}

	source := "self"
	if p.Source != nil && strings.TrimSpace(*p.Source) == "caregiver" {
		source = "caregiver"
	}
	if _, err := tx.Exec(ctx, `INSERT INTO medication_logs
		(id, owner_id, patient_id, medication_id, schedule_time_id, slot_date, scheduled_hour,
		 scheduled_minute, scheduled_tz, scheduled_at, status, taken_at, skipped_reason, note,
		 source, recorded_by, supersedes_id, created_at)
		VALUES ($1, $2, $3, $4, $5::uuid, $6::date, $7::smallint, $8::smallint, $9, $10,
		 $11::log_status, $12, $13, $14, $15::log_source, $2, $16::uuid, COALESCE($17, now()))`,
		m.EntityID, userID, strings.TrimSpace(p.PatientID), strings.TrimSpace(p.MedicationID),
		schedTimeID, slotDate, p.ScheduledHour, p.ScheduledMinute, schedTZ, schedAt, status,
		takenAt, p.SkippedReason, p.Note, source, supersedesID, createdAt); err != nil {
		return appErrResult(m.ID, err)
	}
	row, err := s.fetchRow(ctx, tx, "medication_log", m.EntityID)
	if err != nil || row == nil {
		return errorResult(m.ID, "SYNC_RETRYABLE", "gagal membaca log")
	}
	seq, err := addChange(ctx, tx, userID, "medication_log", m.EntityID, "append", nil, row)
	if err != nil {
		return errorResult(m.ID, "SYNC_RETRYABLE", "gagal mencatat perubahan")
	}
	return dataResult(m.ID, m.EntityID, seq, row)
}
