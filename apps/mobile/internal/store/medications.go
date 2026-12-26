package store

import (
	"database/sql"
	"errors"
)

// Medication adalah baris tabel medications.
type Medication struct {
	ID                 string
	PatientID          string
	Name               string
	DoseValue          string
	DoseUnit           string
	StrengthNote       string
	Route              string
	DosageForm         string
	MealRelation       string
	AsNeeded           bool
	MustFinish         bool
	StartDate          string
	StartTime          string
	EndDate            string
	Notes              string
	NotesReminder      string
	ColorTag           string
	QtyPerDose         string
	RefillThresholdQty string
	RefillReminder     bool
	Active             bool
	ScheduleJSON       string
	Rev                int
	CreatedAt          string
	UpdatedAt          string
	DeletedAt          string
}

// Log adalah baris tabel medication_logs.
type Log struct {
	ID              string
	PatientID       string
	MedicationID    string
	ScheduleTimeID  string
	SlotDate        string
	ScheduledHour   int
	ScheduledMinute int
	ScheduledTZ     string
	ScheduledAt     string
	Status          string
	TakenAt         string
	SkippedReason   string
	Note            string
	Source          string
	RecordedBy      string
	SupersedesID    string
	CreatedAt       string
	UpdatedAt       string
	DeletedAt       string
}

// StockTransaction adalah baris tabel stock_transactions.
type StockTransaction struct {
	ID           string
	PatientID    string
	MedicationID string
	Kind         string
	Delta        string
	Reason       string
	OccurredAt   string
	Source       string
	RecordedBy   string
	CreatedAt    string
}

// Note adalah baris tabel patient_notes.
type Note struct {
	ID         string
	PatientID  string
	NoteDate   string
	Kind       string
	Text       string
	CreatedAt  string
	UpdatedAt  string
	DeletedAt  string
	Rev        int
	Source     string
	RecordedBy string
}

const medColumns = `id, patient_id, name, dose_value, dose_unit, strength_note, route, dosage_form,
	meal_relation, as_needed, must_finish, start_date, start_time, end_date, notes, notes_reminder,
	color_tag, qty_per_dose, refill_threshold_qty, refill_reminder, is_active, schedule_json, rev,
	created_at, updated_at, deleted_at`

func scanMedication(sc interface{ Scan(...any) error }) (Medication, error) {
	var m Medication
	var asNeeded, mustFinish, refill, active int
	var deleted sql.NullString
	err := sc.Scan(&m.ID, &m.PatientID, &m.Name, &m.DoseValue, &m.DoseUnit, &m.StrengthNote,
		&m.Route, &m.DosageForm, &m.MealRelation, &asNeeded, &mustFinish, &m.StartDate, &m.StartTime,
		&m.EndDate, &m.Notes, &m.NotesReminder, &m.ColorTag, &m.QtyPerDose, &m.RefillThresholdQty,
		&refill, &active, &m.ScheduleJSON, &m.Rev, &m.CreatedAt, &m.UpdatedAt, &deleted)
	if err != nil {
		return Medication{}, err
	}
	m.DeletedAt = deleted.String
	m.AsNeeded = asNeeded == 1
	m.MustFinish = mustFinish == 1
	m.RefillReminder = refill == 1
	m.Active = active == 1
	return m, nil
}

// ListMedications mengembalikan obat milik seorang pasien.
func (s *Store) ListMedications(patientID string, includeInactive bool) ([]Medication, error) {
	q := `SELECT ` + medColumns + ` FROM medications WHERE patient_id = ? AND deleted_at IS NULL`
	if !includeInactive {
		q += ` AND is_active = 1`
	}
	q += ` ORDER BY is_active DESC, name COLLATE NOCASE`
	rows, err := s.db.Query(q, patientID)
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

// GetMedication membaca satu obat.
func (s *Store) GetMedication(id string) (Medication, error) {
	m, err := scanMedication(s.db.QueryRow(`SELECT `+medColumns+` FROM medications WHERE id = ? AND deleted_at IS NULL`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return Medication{}, ErrNotFound
	}
	return m, err
}

// InsertMedication menyimpan obat baru.
func (s *Store) InsertMedication(m Medication) (Medication, error) {
	now := Now()
	_, err := s.db.Exec(`INSERT INTO medications
		(id, patient_id, name, dose_value, dose_unit, strength_note, route, dosage_form, meal_relation,
		 as_needed, must_finish, start_date, start_time, end_date, notes, notes_reminder, color_tag,
		 qty_per_dose, refill_threshold_qty, refill_reminder, is_active, schedule_json, rev, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 1, ?, ?)`,
		m.ID, m.PatientID, m.Name, m.DoseValue, m.DoseUnit, m.StrengthNote, m.Route, m.DosageForm,
		m.MealRelation, Bool(m.AsNeeded), Bool(m.MustFinish), m.StartDate, m.StartTime, m.EndDate,
		m.Notes, m.NotesReminder, m.ColorTag, m.QtyPerDose, m.RefillThresholdQty, Bool(m.RefillReminder),
		Bool(m.Active), m.ScheduleJSON, now, now)
	if err != nil {
		return Medication{}, err
	}
	return s.GetMedication(m.ID)
}

// UpdateMedication mengganti isi obat yang sudah ada.
func (s *Store) UpdateMedication(m Medication) (Medication, error) {
	res, err := s.db.Exec(`UPDATE medications SET name = ?, dose_value = ?, dose_unit = ?, strength_note = ?,
		route = ?, dosage_form = ?, meal_relation = ?, as_needed = ?, must_finish = ?, start_date = ?,
		start_time = ?, end_date = ?, notes = ?, notes_reminder = ?, color_tag = ?, qty_per_dose = ?,
		refill_threshold_qty = ?, refill_reminder = ?, is_active = ?, schedule_json = ?,
		updated_at = ?, rev = rev + 1 WHERE id = ? AND deleted_at IS NULL`,
		m.Name, m.DoseValue, m.DoseUnit, m.StrengthNote, m.Route, m.DosageForm, m.MealRelation,
		Bool(m.AsNeeded), Bool(m.MustFinish), m.StartDate, m.StartTime, m.EndDate, m.Notes,
		m.NotesReminder, m.ColorTag, m.QtyPerDose, m.RefillThresholdQty, Bool(m.RefillReminder),
		Bool(m.Active), m.ScheduleJSON, Now(), m.ID)
	if err != nil {
		return Medication{}, err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return Medication{}, ErrNotFound
	}
	return s.GetMedication(m.ID)
}

// SetMedicationActive mengaktifkan atau mengarsipkan obat.
func (s *Store) SetMedicationActive(id string, active bool) error {
	res, err := s.db.Exec(`UPDATE medications SET is_active = ?, updated_at = ?, rev = rev + 1
		WHERE id = ? AND deleted_at IS NULL`, Bool(active), Now(), id)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

// DeleteMedication menghapus lunak obat.
func (s *Store) DeleteMedication(id string) error {
	res, err := s.db.Exec(`UPDATE medications SET deleted_at = ?, updated_at = ? WHERE id = ? AND deleted_at IS NULL`,
		Now(), Now(), id)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

const logColumns = `id, patient_id, medication_id, schedule_time_id, slot_date, scheduled_hour,
	scheduled_minute, scheduled_tz, scheduled_at, status, taken_at, skipped_reason, note, source,
	recorded_by, supersedes_id, created_at, updated_at, deleted_at`

func scanLog(sc interface{ Scan(...any) error }) (Log, error) {
	var l Log
	var deleted sql.NullString
	err := sc.Scan(&l.ID, &l.PatientID, &l.MedicationID, &l.ScheduleTimeID, &l.SlotDate,
		&l.ScheduledHour, &l.ScheduledMinute, &l.ScheduledTZ, &l.ScheduledAt, &l.Status, &l.TakenAt,
		&l.SkippedReason, &l.Note, &l.Source, &l.RecordedBy, &l.SupersedesID, &l.CreatedAt,
		&l.UpdatedAt, &deleted)
	l.DeletedAt = deleted.String
	return l, err
}

// ListLogs membaca catatan obat pada rentang tanggal slot [from, to] (YYYY-MM-DD).
func (s *Store) ListLogs(patientID, from, to string) ([]Log, error) {
	rows, err := s.db.Query(`SELECT `+logColumns+` FROM medication_logs
		WHERE patient_id = ? AND slot_date >= ? AND slot_date <= ? AND deleted_at IS NULL
		ORDER BY slot_date DESC, scheduled_hour DESC, scheduled_minute DESC, created_at DESC`,
		patientID, from, to)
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

// FindLog mencari catatan aktif untuk satu occurrence.
func (s *Store) FindLog(medID, timeID, slotDate string, hour, minute int) (Log, error) {
	l, err := scanLog(s.db.QueryRow(`SELECT `+logColumns+` FROM medication_logs
		WHERE medication_id = ? AND schedule_time_id = ? AND slot_date = ? AND scheduled_hour = ?
		AND scheduled_minute = ? AND deleted_at IS NULL`, medID, timeID, slotDate, hour, minute))
	if errors.Is(err, sql.ErrNoRows) {
		return Log{}, ErrNotFound
	}
	return l, err
}

// UpsertLog menulis catatan occurrence terjadwal; bila sudah ada, baris yang sama diperbarui.
func (s *Store) UpsertLog(l Log) (Log, error) {
	now := Now()
	if l.ID == "" {
		l.ID = newUUID()
	}
	if l.Source == "" {
		l.Source = "self"
	}
	if l.ScheduleTimeID != "" {
		res, err := s.db.Exec(`UPDATE medication_logs SET scheduled_tz = ?, scheduled_at = ?, status = ?, taken_at = ?,
			skipped_reason = ?, note = ?, source = ?, updated_at = ? WHERE medication_id = ? AND
			schedule_time_id = ? AND slot_date = ? AND scheduled_hour = ? AND scheduled_minute = ?
			AND deleted_at IS NULL`,
			l.ScheduledTZ, l.ScheduledAt, l.Status, l.TakenAt, l.SkippedReason, l.Note, l.Source, now,
			l.MedicationID, l.ScheduleTimeID, l.SlotDate, l.ScheduledHour, l.ScheduledMinute)
		if err != nil {
			return Log{}, err
		}
		n, _ := res.RowsAffected()
		if n > 0 {
			return s.FindLog(l.MedicationID, l.ScheduleTimeID, l.SlotDate, l.ScheduledHour, l.ScheduledMinute)
		}
	}
	_, err := s.db.Exec(`INSERT INTO medication_logs (id, patient_id, medication_id, schedule_time_id,
		slot_date, scheduled_hour, scheduled_minute, scheduled_tz, scheduled_at, status, taken_at,
		skipped_reason, note, source, recorded_by, supersedes_id, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		l.ID, l.PatientID, l.MedicationID, l.ScheduleTimeID, l.SlotDate, l.ScheduledHour,
		l.ScheduledMinute, l.ScheduledTZ, l.ScheduledAt, l.Status, l.TakenAt, l.SkippedReason, l.Note, l.Source,
		l.RecordedBy, l.SupersedesID, now, now)
	if err != nil {
		return Log{}, err
	}
	return scanLog(s.db.QueryRow(`SELECT `+logColumns+` FROM medication_logs WHERE id = ?`, l.ID))
}

// InsertPRNLog menambah catatan pemakaian sesuai kebutuhan (tanpa occurrence terjadwal).
func (s *Store) InsertPRNLog(l Log) (Log, error) {
	if l.ScheduleTimeID != "" {
		return Log{}, errors.New("log PRN tidak boleh punya schedule_time_id")
	}
	return s.UpsertLog(l)
}

// DeleteLog menghapus lunak satu catatan.
func (s *Store) DeleteLog(id string) error {
	_, err := s.db.Exec(`UPDATE medication_logs SET deleted_at = ?, updated_at = ? WHERE id = ?`, Now(), Now(), id)
	return err
}

const stockColumns = `id, patient_id, medication_id, kind, delta, reason, occurred_at, source, recorded_by, created_at`

func scanStock(sc interface{ Scan(...any) error }) (StockTransaction, error) {
	var t StockTransaction
	err := sc.Scan(&t.ID, &t.PatientID, &t.MedicationID, &t.Kind, &t.Delta, &t.Reason, &t.OccurredAt,
		&t.Source, &t.RecordedBy, &t.CreatedAt)
	return t, err
}

// ListStockTransactions membaca semua transaksi stok satu obat.
func (s *Store) ListStockTransactions(medID string) ([]StockTransaction, error) {
	rows, err := s.db.Query(`SELECT `+stockColumns+` FROM stock_transactions WHERE medication_id = ?
		ORDER BY occurred_at, created_at`, medID)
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

// InsertStockTransaction menambah transaksi stok.
func (s *Store) InsertStockTransaction(t StockTransaction) (StockTransaction, error) {
	if t.ID == "" {
		t.ID = newUUID()
	}
	if t.Source == "" {
		t.Source = "self"
	}
	now := Now()
	_, err := s.db.Exec(`INSERT INTO stock_transactions (id, patient_id, medication_id, kind, delta,
		reason, occurred_at, source, recorded_by, created_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		t.ID, t.PatientID, t.MedicationID, t.Kind, t.Delta, t.Reason, t.OccurredAt, t.Source,
		t.RecordedBy, now)
	if err != nil {
		return StockTransaction{}, err
	}
	t.CreatedAt = now
	return t, nil
}

const noteColumns = `id, patient_id, note_date, kind, text, created_at, updated_at, deleted_at,
	rev, source, recorded_by`

func scanNote(sc interface{ Scan(...any) error }) (Note, error) {
	var n Note
	var deleted sql.NullString
	err := sc.Scan(&n.ID, &n.PatientID, &n.NoteDate, &n.Kind, &n.Text, &n.CreatedAt, &n.UpdatedAt,
		&deleted, &n.Rev, &n.Source, &n.RecordedBy)
	n.DeletedAt = deleted.String
	return n, err
}

// ListNotes membaca catatan aktif seorang pasien, terbaru dahulu.
func (s *Store) ListNotes(patientID string) ([]Note, error) {
	rows, err := s.db.Query(`SELECT `+noteColumns+` FROM patient_notes
		WHERE patient_id = ? AND deleted_at IS NULL ORDER BY note_date DESC, created_at DESC`, patientID)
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

// GetNote membaca satu catatan aktif.
func (s *Store) GetNote(id string) (Note, error) {
	n, err := scanNote(s.db.QueryRow(`SELECT `+noteColumns+` FROM patient_notes WHERE id = ? AND deleted_at IS NULL`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return Note{}, ErrNotFound
	}
	return n, err
}

// InsertNote menyimpan catatan baru.
func (s *Store) InsertNote(n Note) (Note, error) {
	if n.ID == "" {
		n.ID = newUUID()
	}
	if n.Kind == "" {
		n.Kind = "other"
	}
	now := Now()
	_, err := s.db.Exec(`INSERT INTO patient_notes (id, patient_id, note_date, kind, text, source, recorded_by, rev, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, 'self', '', 1, ?, ?)`, n.ID, n.PatientID, n.NoteDate, n.Kind, n.Text, now, now)
	if err != nil {
		return Note{}, err
	}
	n.CreatedAt, n.UpdatedAt = now, now
	return n, nil
}

// UpdateNote mengubah catatan.
func (s *Store) UpdateNote(n Note) (Note, error) {
	res, err := s.db.Exec(`UPDATE patient_notes SET note_date = ?, kind = ?, text = ?, updated_at = ?, rev = rev + 1
		WHERE id = ? AND deleted_at IS NULL`, n.NoteDate, n.Kind, n.Text, Now(), n.ID)
	if err != nil {
		return Note{}, err
	}
	rows, _ := res.RowsAffected()
	if rows == 0 {
		return Note{}, ErrNotFound
	}
	return scanNote(s.db.QueryRow(`SELECT `+noteColumns+` FROM patient_notes WHERE id = ?`, n.ID))
}

// DeleteNote menghapus lunak catatan.
func (s *Store) DeleteNote(id string) error {
	res, err := s.db.Exec(`UPDATE patient_notes SET deleted_at = ?, updated_at = ? WHERE id = ? AND deleted_at IS NULL`,
		Now(), Now(), id)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return nil
}
