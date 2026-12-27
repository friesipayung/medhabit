package care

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
	"github.com/friesipayung/medhabit/services/server/internal/apperr"
	"github.com/friesipayung/medhabit/services/server/internal/syncengine"
)

// LogInput adalah data log obat yang diisi caregiver.
type LogInput struct {
	MedicationID    string     `json:"medication_id"`
	ScheduleTimeID  *string    `json:"schedule_time_id"`
	SlotDate        string     `json:"slot_date"`
	Hour            *int       `json:"hour"`
	ScheduledHour   *int       `json:"scheduled_hour"`
	Minute          *int       `json:"minute"`
	ScheduledMinute *int       `json:"scheduled_minute"`
	Status          string     `json:"status"`
	TakenAt         *time.Time `json:"taken_at"`
	SkippedReason   *string    `json:"skipped_reason"`
	Note            *string    `json:"note"`
	SupersedesID    *string    `json:"supersedes_id"`
}

func intValue(a, b *int) int {
	if a != nil {
		return *a
	}
	if b != nil {
		return *b
	}
	return 0
}

func cleanPtr(v *string) *string {
	if v == nil {
		return nil
	}
	clean := strings.TrimSpace(*v)
	if clean == "" {
		return nil
	}
	return &clean
}

func (s *Service) ensureMedication(ctx context.Context, a Access, patientID, medicationID string) error {
	if _, err := uuid.Parse(medicationID); err != nil {
		return apperr.Validation("medication_id harus UUID")
	}
	var medPatient, ownerID string
	err := s.pool.QueryRow(ctx, `SELECT patient_id::text, owner_id::text FROM medications
		WHERE id = $1 AND deleted_at IS NULL`, medicationID).Scan(&medPatient, &ownerID)
	if errors.Is(err, pgx.ErrNoRows) {
		return apperr.NotFound("obat tidak ditemukan")
	}
	if err != nil {
		return apperr.Internal("gagal membaca obat")
	}
	if medPatient != patientID || ownerID != a.OwnerID {
		return apperr.NotFound("obat tidak ditemukan")
	}
	return nil
}

// CreateLog mencatat log obat dengan sumber caregiver. Bila supersedes_id
// diisi, baris lama di-soft-delete dan baris baru ditambahkan.
func (s *Service) CreateLog(ctx context.Context, userID, patientID string, in LogInput) (json.RawMessage, error) {
	a, err := s.resolveAccess(ctx, userID, patientID)
	if err != nil {
		return nil, err
	}
	if err := requireWrite(a, "helper", "manager"); err != nil {
		return nil, err
	}
	medID := strings.TrimSpace(in.MedicationID)
	if err := s.ensureMedication(ctx, a, patientID, medID); err != nil {
		return nil, err
	}
	status := strings.ToLower(strings.TrimSpace(in.Status))
	if status != "taken" && status != "late" && status != "skipped" {
		return nil, apperr.Validation("status harus taken, late, atau skipped")
	}
	loc, err := time.LoadLocation(a.Timezone)
	if err != nil || loc == nil {
		loc = time.FixedZone("WIB", 7*3600)
	}
	slotDate, err := time.ParseInLocation(domain.DateLayout, strings.TrimSpace(in.SlotDate), loc)
	if err != nil {
		return nil, apperr.Validation("slot_date harus berformat YYYY-MM-DD")
	}
	hour := intValue(in.Hour, in.ScheduledHour)
	minute := intValue(in.Minute, in.ScheduledMinute)
	if hour < 0 || hour > 23 || minute < 0 || minute > 59 {
		return nil, apperr.Validation("hour/minute tidak valid")
	}
	var scheduleTimeID *string
	if in.ScheduleTimeID != nil && strings.TrimSpace(*in.ScheduleTimeID) != "" {
		v := strings.TrimSpace(*in.ScheduleTimeID)
		if _, err := uuid.Parse(v); err != nil {
			return nil, apperr.Validation("schedule_time_id harus UUID")
		}
		scheduleTimeID = &v
	}
	scheduledAt := time.Date(slotDate.Year(), slotDate.Month(), slotDate.Day(), hour, minute, 0, 0, loc)
	skipped := cleanPtr(in.SkippedReason)
	note := cleanPtr(in.Note)

	var supersedesID *string
	if in.SupersedesID != nil && strings.TrimSpace(*in.SupersedesID) != "" {
		v := strings.TrimSpace(*in.SupersedesID)
		if _, err := uuid.Parse(v); err != nil {
			return nil, apperr.Validation("supersedes_id harus UUID")
		}
		supersedesID = &v
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, apperr.Internal("gagal memulai transaksi")
	}
	defer tx.Rollback(ctx)
	if supersedesID != nil {
		var oldOwner, oldPatient, oldMed string
		var deletedAt *time.Time
		err := tx.QueryRow(ctx, `SELECT owner_id::text, patient_id::text, medication_id::text, deleted_at
			FROM medication_logs WHERE id = $1 FOR UPDATE`, *supersedesID).
			Scan(&oldOwner, &oldPatient, &oldMed, &deletedAt)
		if errors.Is(err, pgx.ErrNoRows) || (err == nil && (oldOwner != a.OwnerID || oldPatient != patientID)) {
			return nil, apperr.NotFound("log yang digantikan tidak ditemukan")
		}
		if err != nil {
			return nil, apperr.Internal("gagal membaca log yang digantikan")
		}
		if oldMed != medID {
			return nil, apperr.Validation("supersedes_id bukan log obat yang sama")
		}
		if deletedAt != nil {
			return nil, apperr.Conflict("log sudah digantikan")
		}
		if _, err := tx.Exec(ctx, `UPDATE medication_logs SET deleted_at = now(), updated_at = now()
			WHERE id = $1`, *supersedesID); err != nil {
			return nil, apperr.Internal("gagal menggantikan log")
		}
		oldRow, err := s.sync.SnapshotRow(ctx, tx, "medication_log", *supersedesID)
		if err != nil || oldRow == nil {
			return nil, apperr.Internal("gagal membaca log lama")
		}
		if err := ensureSyncState(ctx, tx, a.OwnerID); err != nil {
			return nil, apperr.Internal("gagal menyiapkan sinkronisasi")
		}
		if _, err := syncengine.RecordChange(ctx, tx, a.OwnerID, "medication_log", *supersedesID, "delete", nil, oldRow); err != nil {
			return nil, apperr.Internal("gagal mencatat perubahan log")
		}
	}
	id := domain.NewID()
	var schID any
	if scheduleTimeID != nil {
		schID = *scheduleTimeID
	}
	_, err = tx.Exec(ctx, `INSERT INTO medication_logs
		(id, owner_id, patient_id, medication_id, schedule_time_id, slot_date,
		 scheduled_hour, scheduled_minute, scheduled_tz, scheduled_at, status, taken_at,
		 skipped_reason, note, source, recorded_by, supersedes_id)
		VALUES ($1, $2, $3, $4, $5, $6::date, $7, $8, $9, $10, $11::log_status, $12,
		 $13, $14, 'caregiver', $15, $16)`,
		id, a.OwnerID, patientID, medID, schID, slotDate.Format(domain.DateLayout),
		hour, minute, a.Timezone, scheduledAt, status, in.TakenAt, skipped, note, userID, supersedesID)
	if err != nil {
		if isUniqueViolation(err) {
			return nil, apperr.Conflict("log untuk jadwal ini sudah ada")
		}
		return nil, apperr.Internal("gagal menyimpan log")
	}
	row, err := s.sync.SnapshotRow(ctx, tx, "medication_log", id)
	if err != nil || row == nil {
		return nil, apperr.Internal("gagal membaca log")
	}
	if err := ensureSyncState(ctx, tx, a.OwnerID); err != nil {
		return nil, apperr.Internal("gagal menyiapkan sinkronisasi")
	}
	if _, err := syncengine.RecordChange(ctx, tx, a.OwnerID, "medication_log", id, "append", nil, row); err != nil {
		return nil, apperr.Internal("gagal mencatat perubahan log")
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, apperr.Internal("gagal menyimpan log")
	}
	return row, nil
}

// NoteInput adalah data catatan caregiver.
type NoteInput struct {
	NoteDate string `json:"note_date"`
	Kind     string `json:"kind"`
	Text     string `json:"text"`
}

func validNoteKind(kind string) bool {
	return kind == "symptom" || kind == "side_effect" || kind == "question" || kind == "other"
}

// CreateNote membuat catatan dengan sumber caregiver.
func (s *Service) CreateNote(ctx context.Context, userID, patientID string, in NoteInput) (json.RawMessage, error) {
	a, err := s.resolveAccess(ctx, userID, patientID)
	if err != nil {
		return nil, err
	}
	if err := requireWrite(a, "helper", "manager"); err != nil {
		return nil, err
	}
	kind := strings.ToLower(strings.TrimSpace(in.Kind))
	if !validNoteKind(kind) {
		return nil, apperr.Validation("kind catatan tidak valid")
	}
	text := strings.TrimSpace(in.Text)
	if text == "" {
		return nil, apperr.Validation("text wajib diisi")
	}
	if len([]rune(text)) > 4000 {
		return nil, apperr.Validation("text terlalu panjang")
	}
	loc, err := time.LoadLocation(a.Timezone)
	if err != nil || loc == nil {
		loc = time.FixedZone("WIB", 7*3600)
	}
	dateStr := strings.TrimSpace(in.NoteDate)
	if dateStr == "" {
		dateStr = time.Now().In(loc).Format(domain.DateLayout)
	}
	if _, err := time.ParseInLocation(domain.DateLayout, dateStr, loc); err != nil {
		return nil, apperr.Validation("note_date harus berformat YYYY-MM-DD")
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, apperr.Internal("gagal memulai transaksi")
	}
	defer tx.Rollback(ctx)
	id := domain.NewID()
	_, err = tx.Exec(ctx, `INSERT INTO patient_notes
		(id, owner_id, patient_id, note_date, kind, text, source, recorded_by, rev)
		VALUES ($1, $2, $3, $4::date, $5::note_kind, $6, 'caregiver', $7, 1)`,
		id, a.OwnerID, patientID, dateStr, kind, text, userID)
	if err != nil {
		return nil, apperr.Internal("gagal menyimpan catatan")
	}
	row, err := s.sync.SnapshotRow(ctx, tx, "patient_note", id)
	if err != nil || row == nil {
		return nil, apperr.Internal("gagal membaca catatan")
	}
	if err := ensureSyncState(ctx, tx, a.OwnerID); err != nil {
		return nil, apperr.Internal("gagal menyiapkan sinkronisasi")
	}
	rev := 1
	if _, err := syncengine.RecordChange(ctx, tx, a.OwnerID, "patient_note", id, "upsert", &rev, row); err != nil {
		return nil, apperr.Internal("gagal mencatat perubahan catatan")
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, apperr.Internal("gagal menyimpan catatan")
	}
	return row, nil
}

// NotePatch adalah field catatan yang boleh diubah caregiver.
type NotePatch struct {
	NoteDate *string `json:"note_date"`
	Kind     *string `json:"kind"`
	Text     *string `json:"text"`
	BaseRev  *int    `json:"base_rev"`
}

// UpdateNote mengubah catatan dengan optimistik rev.
func (s *Service) UpdateNote(ctx context.Context, userID, patientID, noteID string, in NotePatch) (json.RawMessage, error) {
	a, err := s.resolveAccess(ctx, userID, patientID)
	if err != nil {
		return nil, err
	}
	if err := requireWrite(a, "helper", "manager"); err != nil {
		return nil, err
	}
	if in.BaseRev == nil || *in.BaseRev <= 0 {
		return nil, apperr.Validation("base_rev wajib diisi")
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, apperr.Internal("gagal memulai transaksi")
	}
	defer tx.Rollback(ctx)
	var ownerID, notePatient, kind, text, dateStr string
	var rev int
	var deletedAt *time.Time
	err = tx.QueryRow(ctx, `SELECT owner_id::text, patient_id::text, note_date::text,
		kind::text, text, rev, deleted_at FROM patient_notes WHERE id = $1 FOR UPDATE`, noteID).
		Scan(&ownerID, &notePatient, &dateStr, &kind, &text, &rev, &deletedAt)
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && (ownerID != a.OwnerID || notePatient != patientID)) {
		return nil, apperr.NotFound("catatan tidak ditemukan")
	}
	if err != nil {
		return nil, apperr.Internal("gagal membaca catatan")
	}
	if deletedAt != nil {
		return nil, apperr.NotFound("catatan tidak ditemukan")
	}
	if rev != *in.BaseRev {
		return nil, apperr.Conflict("rev catatan sudah berubah")
	}
	if in.NoteDate != nil && strings.TrimSpace(*in.NoteDate) != "" {
		loc, _ := time.LoadLocation(a.Timezone)
		if loc == nil {
			loc = time.FixedZone("WIB", 7*3600)
		}
		if _, err := time.ParseInLocation(domain.DateLayout, strings.TrimSpace(*in.NoteDate), loc); err != nil {
			return nil, apperr.Validation("note_date harus berformat YYYY-MM-DD")
		}
		dateStr = strings.TrimSpace(*in.NoteDate)
	}
	if in.Kind != nil {
		k := strings.ToLower(strings.TrimSpace(*in.Kind))
		if !validNoteKind(k) {
			return nil, apperr.Validation("kind catatan tidak valid")
		}
		kind = k
	}
	if in.Text != nil {
		t := strings.TrimSpace(*in.Text)
		if t == "" || len([]rune(t)) > 4000 {
			return nil, apperr.Validation("text tidak valid")
		}
		text = t
	}
	if _, err := tx.Exec(ctx, `UPDATE patient_notes SET note_date = $2::date, kind = $3::note_kind,
		text = $4, source = 'caregiver', recorded_by = $5, rev = rev + 1, updated_at = now()
		WHERE id = $1`, noteID, dateStr, kind, text, userID); err != nil {
		return nil, apperr.Internal("gagal memperbarui catatan")
	}
	row, err := s.sync.SnapshotRow(ctx, tx, "patient_note", noteID)
	if err != nil || row == nil {
		return nil, apperr.Internal("gagal membaca catatan")
	}
	if err := ensureSyncState(ctx, tx, a.OwnerID); err != nil {
		return nil, apperr.Internal("gagal menyiapkan sinkronisasi")
	}
	newRev := rev + 1
	if _, err := syncengine.RecordChange(ctx, tx, a.OwnerID, "patient_note", noteID, "upsert", &newRev, row); err != nil {
		return nil, apperr.Internal("gagal mencatat perubahan catatan")
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, apperr.Internal("gagal menyimpan catatan")
	}
	return row, nil
}

// ApplyMedication membuat atau mengubah obat dengan aktor caregiver manager.
func (s *Service) ApplyMedication(ctx context.Context, userID, patientID, medID, rawPayload string) (json.RawMessage, error) {
	a, err := s.resolveAccess(ctx, userID, patientID)
	if err != nil {
		return nil, err
	}
	if err := requireWrite(a, "manager"); err != nil {
		return nil, err
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal([]byte(rawPayload), &fields); err != nil {
		return nil, apperr.Validation("payload medication tidak valid")
	}
	baseRev := 0
	if raw, ok := fields["base_rev"]; ok {
		if err := json.Unmarshal(raw, &baseRev); err != nil {
			return nil, apperr.Validation("base_rev harus angka")
		}
	}
	if raw, ok := fields["patient_id"]; ok {
		var pid string
		if err := json.Unmarshal(raw, &pid); err == nil && strings.TrimSpace(pid) != "" && strings.TrimSpace(pid) != patientID {
			return nil, apperr.Validation("patient_id tidak cocok dengan path")
		}
	}
	fields["patient_id"] = json.RawMessage(`"` + patientID + `"`)
	delete(fields, "base_rev")
	if medID == "" {
		if baseRev != 0 {
			return nil, apperr.Validation("base_rev harus 0 untuk membuat obat")
		}
		medID = domain.NewID()
	} else if _, err := uuid.Parse(medID); err != nil {
		return nil, apperr.Validation("medication id harus UUID")
	}
	if medID != "" && baseRev > 0 {
		// Catatan pribadi obat tidak pernah dikirim ke caregiver. Pertahankan
		// nilai lama agar perubahan jadwal oleh manager tidak menghapusnya.
		var notes, notesReminder string
		err := s.pool.QueryRow(ctx, `SELECT notes, notes_reminder FROM medications
			WHERE id = $1 AND patient_id = $2 AND deleted_at IS NULL`, medID, patientID).
			Scan(&notes, &notesReminder)
		if err == nil {
			if raw, err := json.Marshal(notes); err == nil {
				fields["notes"] = raw
			}
			if raw, err := json.Marshal(notesReminder); err == nil {
				fields["notes_reminder"] = raw
			}
		}
	}
	payload, err := json.Marshal(fields)
	if err != nil {
		return nil, apperr.Validation("payload medication tidak valid")
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, apperr.Internal("gagal memulai transaksi")
	}
	defer tx.Rollback(ctx)
	if err := ensureSyncState(ctx, tx, a.OwnerID); err != nil {
		return nil, apperr.Internal("gagal menyiapkan sinkronisasi")
	}
	res := s.sync.ApplyMedicationAs(ctx, tx, a.OwnerID, userID, syncengine.Mutation{
		ID: domain.NewID(), Entity: "medication", Op: "upsert", EntityID: medID,
		BaseRev: &baseRev, Payload: payload,
	})
	if res.Status != "applied" {
		return nil, resultError(res)
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, apperr.Internal("gagal menyimpan obat")
	}
	return res.Row, nil
}

func resultError(res syncengine.Result) error {
	msg := "operasi gagal"
	code := ""
	if res.Error != nil {
		msg = res.Error.Message
		code = res.Error.Code
	}
	switch res.Status {
	case "conflict", "duplicate":
		return apperr.Conflict(msg)
	case "error":
		switch code {
		case "VALIDATION":
			return apperr.Validation(msg)
		case "FORBIDDEN":
			return apperr.NotFound("data tidak ditemukan")
		default:
			return apperr.Internal(msg)
		}
	}
	return apperr.Internal(msg)
}

// StockInput adalah data transaksi stok caregiver.
type StockInput struct {
	MedicationID string          `json:"medication_id"`
	Kind         string          `json:"kind"`
	Delta        decimal.Decimal `json:"delta"`
	Reason       string          `json:"reason"`
}

// AddStock menambah transaksi stok atas nama caregiver manager.
func (s *Service) AddStock(ctx context.Context, userID, patientID string, in StockInput) (json.RawMessage, error) {
	a, err := s.resolveAccess(ctx, userID, patientID)
	if err != nil {
		return nil, err
	}
	if err := requireWrite(a, "manager"); err != nil {
		return nil, err
	}
	medID := strings.TrimSpace(in.MedicationID)
	if err := s.ensureMedication(ctx, a, patientID, medID); err != nil {
		return nil, err
	}
	kind := strings.ToLower(strings.TrimSpace(in.Kind))
	if kind != "restock" && kind != "adjust" && kind != "expire" {
		return nil, apperr.Validation("kind harus restock, adjust, atau expire")
	}
	reason := strings.TrimSpace(in.Reason)
	if kind == "adjust" && reason == "" {
		return nil, apperr.Validation("reason wajib untuk adjust")
	}
	if in.Delta.IsZero() {
		return nil, apperr.Validation("delta tidak boleh 0")
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, apperr.Internal("gagal memulai transaksi")
	}
	defer tx.Rollback(ctx)
	var balanceText string
	if err := tx.QueryRow(ctx, `SELECT coalesce(sum(delta), 0)::text FROM stock_transactions
		WHERE medication_id = $1`, medID).Scan(&balanceText); err != nil {
		return nil, apperr.Internal("gagal membaca saldo stok")
	}
	balance, err := decimal.NewFromString(balanceText)
	if err != nil {
		return nil, apperr.Internal("saldo stok tidak terbaca")
	}
	if balance.Add(in.Delta).IsNegative() {
		return nil, apperr.Validation("stok tidak boleh negatif")
	}
	id := domain.NewID()
	var reasonPtr *string
	if reason != "" {
		reasonPtr = &reason
	}
	_, err = tx.Exec(ctx, `INSERT INTO stock_transactions
		(id, owner_id, patient_id, medication_id, kind, delta, reason, occurred_at, source, recorded_by)
		VALUES ($1, $2, $3, $4, $5::stock_kind, $6::numeric, $7, now(), 'caregiver', $8)`,
		id, a.OwnerID, patientID, medID, kind, in.Delta.String(), reasonPtr, userID)
	if err != nil {
		return nil, apperr.Internal("gagal menyimpan stok")
	}
	row, err := s.sync.SnapshotRow(ctx, tx, "stock_tx", id)
	if err != nil || row == nil {
		return nil, apperr.Internal("gagal membaca stok")
	}
	if err := ensureSyncState(ctx, tx, a.OwnerID); err != nil {
		return nil, apperr.Internal("gagal menyiapkan sinkronisasi")
	}
	if _, err := syncengine.RecordChange(ctx, tx, a.OwnerID, "stock_tx", id, "append", nil, row); err != nil {
		return nil, apperr.Internal("gagal mencatat perubahan stok")
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, apperr.Internal("gagal menyimpan stok")
	}
	return row, nil
}

// Alert adalah notifikasi untuk caregiver.
type Alert struct {
	ID          string          `json:"id"`
	PatientID   string          `json:"patient_id"`
	CareLinkID  string          `json:"care_link_id"`
	CaregiverID string          `json:"caregiver_id"`
	Kind        string          `json:"kind"`
	Payload     json.RawMessage `json:"payload"`
	CreatedAt   time.Time       `json:"created_at"`
	ReadAt      *time.Time      `json:"read_at"`
}

// ListAlerts mengembalikan alert caregiver; menghasilkan alert missed_streak
// bila perlu. unreadOnly menyaring alert yang belum dibaca.
func (s *Service) ListAlerts(ctx context.Context, userID string, unreadOnly bool) ([]Alert, error) {
	if err := s.generateMissedAlerts(ctx, userID); err != nil {
		return nil, err
	}
	query := `SELECT id::text, patient_id::text, care_link_id::text, caregiver_id::text,
		kind, payload, created_at, read_at FROM care_alerts WHERE caregiver_id = $1`
	if unreadOnly {
		query += ` AND read_at IS NULL`
	}
	query += ` ORDER BY created_at DESC LIMIT 200`
	rows, err := s.pool.Query(ctx, query, userID)
	if err != nil {
		return nil, apperr.Internal("gagal membaca alert")
	}
	defer rows.Close()
	list := make([]Alert, 0)
	for rows.Next() {
		var a Alert
		if err := rows.Scan(&a.ID, &a.PatientID, &a.CareLinkID, &a.CaregiverID,
			&a.Kind, &a.Payload, &a.CreatedAt, &a.ReadAt); err != nil {
			return nil, apperr.Internal("gagal membaca alert")
		}
		list = append(list, a)
	}
	if err := rows.Err(); err != nil {
		return nil, apperr.Internal("gagal membaca alert")
	}
	return list, nil
}

// MarkAlertRead menandai alert milik user sudah dibaca.
func (s *Service) MarkAlertRead(ctx context.Context, userID, alertID string) (Alert, error) {
	if _, err := uuid.Parse(alertID); err != nil {
		return Alert{}, apperr.Validation("alert id harus UUID")
	}
	var a Alert
	err := s.pool.QueryRow(ctx, `UPDATE care_alerts SET read_at = coalesce(read_at, now())
		WHERE id = $1 AND caregiver_id = $2
		RETURNING id::text, patient_id::text, care_link_id::text, caregiver_id::text,
		kind, payload, created_at, read_at`, alertID, userID).
		Scan(&a.ID, &a.PatientID, &a.CareLinkID, &a.CaregiverID, &a.Kind, &a.Payload, &a.CreatedAt, &a.ReadAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return Alert{}, apperr.NotFound("alert tidak ditemukan")
	}
	if err != nil {
		return Alert{}, apperr.Internal("gagal menandai alert")
	}
	return a, nil
}

func (s *Service) generateMissedAlerts(ctx context.Context, userID string) error {
	type linkRef struct {
		id, patientID, caregiverID string
	}
	rows, err := s.pool.Query(ctx, `SELECT id::text, patient_id::text, caregiver_id::text
		FROM care_links WHERE caregiver_id = $1 AND status = 'accepted' AND deleted_at IS NULL`, userID)
	if err != nil {
		return apperr.Internal("gagal membaca tautan caregiver")
	}
	var links []linkRef
	for rows.Next() {
		var l linkRef
		if err := rows.Scan(&l.id, &l.patientID, &l.caregiverID); err != nil {
			rows.Close()
			return apperr.Internal("gagal membaca tautan caregiver")
		}
		links = append(links, l)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return apperr.Internal("gagal membaca tautan caregiver")
	}
	now := time.Now()
	for _, l := range links {
		p, _, err := s.loadPatient(ctx, l.patientID)
		if err != nil {
			continue
		}
		loc, err := time.LoadLocation(p.Timezone)
		if err != nil || loc == nil {
			loc = time.FixedZone("WIB", 7*3600)
		}
		today := now.In(loc)
		from := today.AddDate(0, 0, -6)
		fromDay := time.Date(from.Year(), from.Month(), from.Day(), 0, 0, 0, 0, loc)
		toDay := time.Date(today.Year(), today.Month(), today.Day(), 23, 59, 59, 0, loc)
		data, err := s.loadReportData(ctx, l.patientID, fromDay, toDay, false)
		if err != nil {
			continue
		}
		latest := domain.LatestLogs(data.logs)
		for _, m := range data.meds {
			if m.Status != "active" || m.IsPRN || m.Schedule.Pattern == domain.PatternPRN {
				continue
			}
			sched := m.Schedule
			sched.MedicationID = m.ID
			slots := domain.Occurrences(sched, m.StartDate, m.EndDate, fromDay, toDay, loc)
			missed := 0
			for i := len(slots) - 1; i >= 0; i-- {
				slot := slots[i]
				key := domain.OccurrenceKey(slot)
				var logPtr *domain.Log
				if v, ok := latest[key]; ok {
					logPtr = &v
				}
				state := domain.SlotStateAt(slot, logPtr, sched.ToleranceMinutes, now)
				if state == domain.StatePending {
					continue
				}
				if state == domain.StateMissed {
					missed++
					continue
				}
				break
			}
			if missed < 3 {
				continue
			}
			var exists bool
			if err := s.pool.QueryRow(ctx, `SELECT exists(SELECT 1 FROM care_alerts
				WHERE care_link_id = $1 AND kind = 'missed_streak'
				  AND payload->>'medication_id' = $2
				  AND created_at > now() - interval '24 hours')`, l.id, m.ID).Scan(&exists); err != nil || exists {
				continue
			}
			payload, _ := json.Marshal(map[string]any{
				"medication_id": m.ID, "medication_name": m.Name,
				"missed_count": missed, "as_of": now.In(loc).Format(time.RFC3339),
			})
			if err := s.insertAlert(ctx, l.id, l.patientID, l.caregiverID, string(payload)); err != nil {
				continue
			}
		}
	}
	return nil
}

func (s *Service) insertAlert(ctx context.Context, linkID, patientID, caregiverID, payload string) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	id := domain.NewID()
	_, err = tx.Exec(ctx, `INSERT INTO care_alerts (id, patient_id, care_link_id, caregiver_id, kind, payload)
		VALUES ($1, $2, $3, $4, 'missed_streak', $5::jsonb)`,
		id, patientID, linkID, caregiverID, payload)
	if err != nil {
		return err
	}
	var row []byte
	if err := tx.QueryRow(ctx, `SELECT to_jsonb(a) - 'caregiver_id' FROM care_alerts a WHERE a.id = $1`, id).Scan(&row); err != nil {
		return err
	}
	if err := ensureSyncState(ctx, tx, caregiverID); err != nil {
		return err
	}
	if _, err := syncengine.RecordChange(ctx, tx, caregiverID, "care_alert", id, "append", nil, row); err != nil {
		return err
	}
	return tx.Commit(ctx)
}
