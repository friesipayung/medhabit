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
)

type doseEventPayload struct {
	PatientID      string          `json:"patient_id"`
	MedicationID   string          `json:"medication_id"`
	ScheduleTimeID *string         `json:"schedule_time_id"`
	SlotDate       string          `json:"slot_date"`
	Kind           string          `json:"kind"`
	EventKey       string          `json:"event_key"`
	Payload        json.RawMessage `json:"payload"`
}

func (s *Service) applyDoseEvent(ctx context.Context, tx pgx.Tx, userID string, m Mutation) Result {
	var p doseEventPayload
	if err := decodePayload(m.Payload, &p); err != nil {
		return errorResult(m.ID, "VALIDATION", "payload dose_event tidak valid")
	}
	if _, err := uuid.Parse(strings.TrimSpace(p.PatientID)); err != nil {
		return errorResult(m.ID, "VALIDATION", "patient_id wajib UUID")
	}
	if _, err := uuid.Parse(strings.TrimSpace(p.MedicationID)); err != nil {
		return errorResult(m.ID, "VALIDATION", "medication_id wajib UUID")
	}
	slotDate, ok := validateDate(p.SlotDate)
	if !ok {
		return errorResult(m.ID, "VALIDATION", "slot_date wajib YYYY-MM-DD")
	}
	kind := strings.TrimSpace(p.Kind)
	if kind != "missed" && kind != "dose_shift" {
		return errorResult(m.ID, "VALIDATION", "kind dose_event tidak valid")
	}
	eventKey := strings.TrimSpace(p.EventKey)
	if eventKey == "" {
		return errorResult(m.ID, "VALIDATION", "event_key wajib diisi")
	}
	var schedTimeID *string
	if p.ScheduleTimeID != nil && strings.TrimSpace(*p.ScheduleTimeID) != "" {
		v := strings.TrimSpace(*p.ScheduleTimeID)
		if _, err := uuid.Parse(v); err != nil {
			return errorResult(m.ID, "VALIDATION", "schedule_time_id harus UUID")
		}
		schedTimeID = &v
	}
	payload := "{}"
	if len(strings.TrimSpace(string(p.Payload))) > 0 {
		payload = string(p.Payload)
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
	var existingID string
	err = tx.QueryRow(ctx, `SELECT id::text FROM dose_events WHERE id = $1`, m.EntityID).Scan(&existingID)
	if err == nil {
		return s.duplicateResult(ctx, tx, m.ID, "dose_event", existingID)
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return errorResult(m.ID, "SYNC_RETRYABLE", "gagal membaca dose_event")
	}
	err = tx.QueryRow(ctx, `SELECT id::text FROM dose_events WHERE event_key = $1`, eventKey).Scan(&existingID)
	if err == nil {
		return s.duplicateResult(ctx, tx, m.ID, "dose_event", existingID)
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return errorResult(m.ID, "SYNC_RETRYABLE", "gagal membaca dose_event")
	}
	if _, err := tx.Exec(ctx, `INSERT INTO dose_events
		(id, owner_id, patient_id, medication_id, schedule_time_id, slot_date, kind, event_key, payload)
		VALUES ($1, $2, $3, $4, $5::uuid, $6::date, $7::dose_event_kind, $8, $9::jsonb)`,
		m.EntityID, userID, strings.TrimSpace(p.PatientID), strings.TrimSpace(p.MedicationID),
		schedTimeID, slotDate, kind, eventKey, payload); err != nil {
		return appErrResult(m.ID, err)
	}
	row, err := s.fetchRow(ctx, tx, "dose_event", m.EntityID)
	if err != nil || row == nil {
		return errorResult(m.ID, "SYNC_RETRYABLE", "gagal membaca dose_event")
	}
	seq, err := addChange(ctx, tx, userID, "dose_event", m.EntityID, "append", nil, row)
	if err != nil {
		return errorResult(m.ID, "SYNC_RETRYABLE", "gagal mencatat perubahan")
	}
	return dataResult(m.ID, m.EntityID, seq, row)
}

type stockPayload struct {
	PatientID    string          `json:"patient_id"`
	MedicationID string          `json:"medication_id"`
	Kind         string          `json:"kind"`
	Delta        decimal.Decimal `json:"delta"`
	Reason       *string         `json:"reason"`
	OccurredAt   *string         `json:"occurred_at"`
}

func (s *Service) applyStockTx(ctx context.Context, tx pgx.Tx, userID string, m Mutation) Result {
	var p stockPayload
	if err := decodePayload(m.Payload, &p); err != nil {
		return errorResult(m.ID, "VALIDATION", "payload stock_tx tidak valid")
	}
	if _, err := uuid.Parse(strings.TrimSpace(p.PatientID)); err != nil {
		return errorResult(m.ID, "VALIDATION", "patient_id wajib UUID")
	}
	if _, err := uuid.Parse(strings.TrimSpace(p.MedicationID)); err != nil {
		return errorResult(m.ID, "VALIDATION", "medication_id wajib UUID")
	}
	kind := strings.TrimSpace(p.Kind)
	if kind != "dose" && kind != "restock" && kind != "adjust" && kind != "expire" {
		return errorResult(m.ID, "VALIDATION", "kind stock_tx tidak valid")
	}
	occurredAt, err := parseTimePtr(p.OccurredAt)
	if err != nil {
		return errorResult(m.ID, "VALIDATION", "occurred_at harus RFC3339")
	}
	if occurredAt == nil {
		now := time.Now()
		occurredAt = &now
	}
	_, pres := ownedPatientTx(ctx, tx, userID, strings.TrimSpace(p.PatientID))
	if pres.Status == "error" {
		pres.ID = m.ID
		return pres
	}
	var medPatient string
	err = tx.QueryRow(ctx, `SELECT patient_id::text FROM medications WHERE id = $1 AND owner_id = $2`,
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
	var existingID string
	err = tx.QueryRow(ctx, `SELECT id::text FROM stock_transactions WHERE id = $1`, m.EntityID).Scan(&existingID)
	if err == nil {
		return s.duplicateResult(ctx, tx, m.ID, "stock_tx", existingID)
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return errorResult(m.ID, "SYNC_RETRYABLE", "gagal membaca stok")
	}
	var balanceText string
	if err := tx.QueryRow(ctx, `SELECT COALESCE(SUM(delta), 0)::text FROM stock_transactions
		WHERE medication_id = $1`, strings.TrimSpace(p.MedicationID)).Scan(&balanceText); err != nil {
		return errorResult(m.ID, "SYNC_RETRYABLE", "gagal membaca saldo stok")
	}
	balance, err := decimal.NewFromString(balanceText)
	if err != nil {
		return errorResult(m.ID, "SYNC_RETRYABLE", "saldo stok tidak terbaca")
	}
	if balance.Add(p.Delta).IsNegative() {
		return errorResult(m.ID, "VALIDATION", "stok tidak boleh negatif")
	}
	if _, err := tx.Exec(ctx, `INSERT INTO stock_transactions
		(id, owner_id, patient_id, medication_id, kind, delta, reason, occurred_at, source, recorded_by)
		VALUES ($1, $2, $3, $4, $5::stock_kind, $6::numeric, $7, $8, 'self', $2)`,
		m.EntityID, userID, strings.TrimSpace(p.PatientID), strings.TrimSpace(p.MedicationID),
		kind, p.Delta.String(), p.Reason, occurredAt); err != nil {
		return appErrResult(m.ID, err)
	}
	row, err := s.fetchRow(ctx, tx, "stock_tx", m.EntityID)
	if err != nil || row == nil {
		return errorResult(m.ID, "SYNC_RETRYABLE", "gagal membaca stok")
	}
	seq, err := addChange(ctx, tx, userID, "stock_tx", m.EntityID, "append", nil, row)
	if err != nil {
		return errorResult(m.ID, "SYNC_RETRYABLE", "gagal mencatat perubahan")
	}
	return dataResult(m.ID, m.EntityID, seq, row)
}
