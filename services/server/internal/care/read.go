package care

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/shopspring/decimal"

	"github.com/friesipayung/medhabit/pkg/domain"
	"github.com/friesipayung/medhabit/pkg/domain/report"
	"github.com/friesipayung/medhabit/services/server/internal/apperr"
	"github.com/friesipayung/medhabit/services/server/internal/patients"
)

// PatientSummary adalah ringkasan pasien untuk daftar caregiver.
type PatientSummary struct {
	Patient      patients.Patient `json:"patient"`
	Role         string           `json:"role"`
	IsOwner      bool             `json:"is_owner"`
	Adherence7d  *int             `json:"adherence_7d"`
	Adherence30d *int             `json:"adherence_30d"`
}

// Overview adalah ringkasan 7/30 hari untuk satu pasien.
type Overview struct {
	Patient patients.Patient   `json:"patient"`
	Range   string             `json:"range"`
	Role    string             `json:"role"`
	IsOwner bool               `json:"is_owner"`
	Period  report.PeriodView  `json:"period"`
	Summary report.SummaryView `json:"summary"`
}

type reportData struct {
	meds  []report.Medication
	logs  []domain.Log
	notes []report.Note
	stock []domain.StockTransaction
}

func (s *Service) loadReportData(ctx context.Context, patientID string, from, to time.Time, withNotes bool) (reportData, error) {
	out := reportData{}
	rows, err := s.pool.Query(ctx, `SELECT id, name, dose_value::text, dose_unit,
		strength_note, coalesce(route, ''), coalesce(dosage_form, ''),
		coalesce(meal_relation::text, ''), as_needed, must_finish, start_date, end_date,
		deleted_at, is_active, notes, notes_reminder, schedule,
		coalesce(refill_threshold_qty, 0)::text
		FROM medications WHERE patient_id = $1 ORDER BY created_at, id`, patientID)
	if err != nil {
		return out, apperr.Internal("gagal membaca obat")
	}
	for rows.Next() {
		var m report.Medication
		var schedRaw []byte
		var endDate, archivedAt *time.Time
		var deleted *time.Time
		var asNeeded, mustFinish, isActive bool
		var privateNote, privateReminder, threshold string
		var startDate time.Time
		if err := rows.Scan(&m.ID, &m.Name, &m.DoseValue, &m.DoseUnit, &m.StrengthNote,
			&m.Route, &m.DosageForm, &m.MealRelation, &asNeeded, &mustFinish,
			&startDate, &endDate, &deleted, &isActive, &privateNote, &privateReminder,
			&schedRaw, &threshold); err != nil {
			rows.Close()
			return out, apperr.Internal("gagal membaca obat")
		}
		if err := json.Unmarshal(schedRaw, &m.Schedule); err != nil {
			rows.Close()
			return out, apperr.Internal("data jadwal obat tidak valid")
		}
		m.StartDate = startDate
		m.EndDate = endDate
		m.ArchivedAt = deleted
		_ = archivedAt
		if deleted != nil {
			m.Status = "archived"
		} else if !isActive {
			m.Status = "stopped"
		} else {
			m.Status = "active"
		}
		m.MustFinish = mustFinish
		m.IsPRN = asNeeded
		m.PrivateNote = strings.TrimSpace(strings.TrimSpace(privateNote) + " " + strings.TrimSpace(privateReminder))
		th, err := decimal.NewFromString(threshold)
		if err != nil {
			rows.Close()
			return out, apperr.Internal("data stok obat tidak valid")
		}
		m.RefillThresholdQty = th
		m.StockUnit = m.DoseUnit
		out.meds = append(out.meds, m)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return out, apperr.Internal("gagal membaca obat")
	}

	rows, err = s.pool.Query(ctx, `SELECT id, medication_id, coalesce(schedule_time_id::text, ''),
		coalesce(to_char(slot_date, 'YYYY-MM-DD'), ''), coalesce(scheduled_hour, 0),
		coalesce(scheduled_minute, 0), scheduled_at, status::text, taken_at,
		coalesce(skipped_reason, ''), coalesce(source::text, 'self'),
		coalesce(supersedes_id::text, ''), created_at, deleted_at
		FROM medication_logs WHERE patient_id = $1 ORDER BY created_at, id`, patientID)
	if err != nil {
		return out, apperr.Internal("gagal membaca log obat")
	}
	for rows.Next() {
		var l domain.Log
		var status, source string
		if err := rows.Scan(&l.ID, &l.MedicationID, &l.ScheduleTimeID, &l.SlotDate,
			&l.ScheduledHour, &l.ScheduledMinute, &l.ScheduledAt, &status, &l.TakenAt,
			&l.SkippedReason, &source, &l.SupersedesID, &l.CreatedAt, &l.DeletedAt); err != nil {
			rows.Close()
			return out, apperr.Internal("gagal membaca log obat")
		}
		l.Status = domain.LogStatus(status)
		l.Source = domain.Source(source)
		out.logs = append(out.logs, l)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return out, apperr.Internal("gagal membaca log obat")
	}

	rows, err = s.pool.Query(ctx, `SELECT id, medication_id, kind::text, delta::text,
		occurred_at, coalesce(source::text, 'self'), coalesce(recorded_by::text, '')
		FROM stock_transactions WHERE patient_id = $1 ORDER BY occurred_at, id`, patientID)
	if err != nil {
		return out, apperr.Internal("gagal membaca stok")
	}
	for rows.Next() {
		var tx domain.StockTransaction
		var kind, source, delta string
		if err := rows.Scan(&tx.ID, &tx.MedicationID, &kind, &delta, &tx.OccurredAt, &source, &tx.RecordedBy); err != nil {
			rows.Close()
			return out, apperr.Internal("gagal membaca stok")
		}
		d, err := decimal.NewFromString(delta)
		if err != nil {
			rows.Close()
			return out, apperr.Internal("data stok tidak valid")
		}
		tx.Kind = domain.StockKind(kind)
		tx.Delta = d
		tx.Source = domain.Source(source)
		out.stock = append(out.stock, tx)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return out, apperr.Internal("gagal membaca stok")
	}

	if !withNotes {
		return out, nil
	}
	rows, err = s.pool.Query(ctx, `SELECT n.id, n.note_date, n.kind::text, n.text,
		coalesce(u.display_name, ''), coalesce(n.source::text, 'self')
		FROM patient_notes n LEFT JOIN users u ON u.id = n.recorded_by
		WHERE n.patient_id = $1 AND n.deleted_at IS NULL
		  AND n.note_date >= $2::date AND n.note_date <= $3::date
		ORDER BY n.note_date, n.id`, patientID, from.Format(domain.DateLayout), to.Format(domain.DateLayout))
	if err != nil {
		return out, apperr.Internal("gagal membaca catatan")
	}
	for rows.Next() {
		var n report.Note
		var kind, source string
		if err := rows.Scan(&n.ID, &n.Date, &kind, &n.Text, &n.Author, &source); err != nil {
			rows.Close()
			return out, apperr.Internal("gagal membaca catatan")
		}
		n.Kind = kind
		n.AuthorKind = source
		out.notes = append(out.notes, n)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return out, apperr.Internal("gagal membaca catatan")
	}
	return out, nil
}

func userDisplayName(ctx context.Context, q interface {
	QueryRow(context.Context, string, ...any) pgx.Row
}, userID string) string {
	var name string
	_ = q.QueryRow(ctx, `SELECT display_name FROM users WHERE id = $1`, userID).Scan(&name)
	return name
}

func (s *Service) buildReport(ctx context.Context, userID string, p patients.Patient, data reportData,
	from, to time.Time, includeNotes bool, actorKind string, now time.Time) (report.Report, error) {
	loc, err := time.LoadLocation(p.Timezone)
	if err != nil || loc == nil {
		loc = time.FixedZone("WIB", 7*3600)
	}
	var birth *time.Time
	if p.BirthDate != nil && strings.TrimSpace(*p.BirthDate) != "" {
		if t, err := time.ParseInLocation(domain.DateLayout, *p.BirthDate, loc); err == nil {
			birth = &t
		}
	}
	sex := ""
	if p.Sex != nil {
		sex = *p.Sex
	}
	rep := report.BuildReport(report.BuildInput{
		Patient: report.Patient{ID: p.ID, DisplayName: p.DisplayName, BirthDate: birth, Sex: sex},
		Meds:    data.meds, Logs: data.logs, Notes: data.notes, Stock: data.stock,
		From: from, To: to, Loc: loc, Now: now,
		IncludePatientNotes: includeNotes, IncludePrivateMedNotes: false,
		GeneratedBy: userDisplayName(ctx, s.pool, userID), ActorID: userID, ActorKind: actorKind,
		GeneratedLocally: false,
	})
	return rep, nil
}

// ListPatients mengembalikan pasien yang dapat diakses user beserta ringkasan.
func (s *Service) ListPatients(ctx context.Context, userID string) ([]PatientSummary, error) {
	rows, err := s.pool.Query(ctx, `SELECT p.id, p.display_name, to_char(p.birth_date, 'YYYY-MM-DD'),
		p.sex::text, p.relation, p.is_self, p.timezone, p.rev, p.created_at, p.updated_at,
		'manager' AS role, true AS is_owner
		FROM patients p WHERE p.account_id = $1 AND p.deleted_at IS NULL
		UNION ALL
		SELECT p.id, p.display_name, to_char(p.birth_date, 'YYYY-MM-DD'),
		p.sex::text, p.relation, p.is_self, p.timezone, p.rev, p.created_at, p.updated_at,
		cl.role::text AS role, false AS is_owner
		FROM care_links cl JOIN patients p ON p.id = cl.patient_id
		WHERE cl.caregiver_id = $1 AND cl.status = 'accepted' AND cl.deleted_at IS NULL
		  AND p.deleted_at IS NULL
		ORDER BY is_self DESC, display_name`, userID)
	if err != nil {
		return nil, apperr.Internal("gagal membaca pasien caregiver")
	}
	var base []PatientSummary
	for rows.Next() {
		var ps PatientSummary
		if err := rows.Scan(&ps.Patient.ID, &ps.Patient.DisplayName, &ps.Patient.BirthDate,
			&ps.Patient.Sex, &ps.Patient.Relation, &ps.Patient.IsSelf, &ps.Patient.Timezone,
			&ps.Patient.Rev, &ps.Patient.CreatedAt, &ps.Patient.UpdatedAt, &ps.Role, &ps.IsOwner); err != nil {
			rows.Close()
			return nil, apperr.Internal("gagal membaca pasien caregiver")
		}
		base = append(base, ps)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, apperr.Internal("gagal membaca pasien caregiver")
	}
	now := time.Now()
	for i := range base {
		p := base[i].Patient
		loc, err := time.LoadLocation(p.Timezone)
		if err != nil || loc == nil {
			loc = time.FixedZone("WIB", 7*3600)
		}
		today := now.In(loc)
		from30 := today.AddDate(0, 0, -29)
		data, err := s.loadReportData(ctx, p.ID, from30, today, false)
		if err != nil {
			return nil, err
		}
		kind := "caregiver"
		if base[i].IsOwner {
			kind = "owner"
		}
		rep, err := s.buildReport(ctx, userID, p, data, from30, today, false, kind, now)
		if err != nil {
			return nil, err
		}
		base[i].Adherence30d = rep.Summary.AdherencePct
		rep7, err := s.buildReport(ctx, userID, p, data, today.AddDate(0, 0, -6), today, false, kind, now)
		if err != nil {
			return nil, err
		}
		base[i].Adherence7d = rep7.Summary.AdherencePct
	}
	return base, nil
}

// PatientOverview mengembalikan ringkasan 7/30 hari untuk pasien.
func (s *Service) PatientOverview(ctx context.Context, userID, patientID, rangeStr string) (Overview, error) {
	a, err := s.resolveAccess(ctx, userID, patientID)
	if err != nil {
		return Overview{}, err
	}
	rangeStr = strings.ToLower(strings.TrimSpace(rangeStr))
	if rangeStr == "" {
		rangeStr = "7d"
	}
	days := 7
	if rangeStr == "30d" {
		days = 30
	} else if rangeStr != "7d" {
		return Overview{}, apperr.Validation("range harus 7d atau 30d")
	}
	loc, err := time.LoadLocation(a.Timezone)
	if err != nil || loc == nil {
		loc = time.FixedZone("WIB", 7*3600)
	}
	now := time.Now()
	today := now.In(loc)
	from := today.AddDate(0, 0, -(days - 1))
	data, err := s.loadReportData(ctx, patientID, from, today, false)
	if err != nil {
		return Overview{}, err
	}
	kind := "caregiver"
	if a.IsOwner {
		kind = "owner"
	}
	rep, err := s.buildReport(ctx, userID, a.Patient, data, from, today, false, kind, now)
	if err != nil {
		return Overview{}, err
	}
	return Overview{Patient: a.Patient, Range: rangeStr, Role: a.Role, IsOwner: a.IsOwner,
		Period: rep.Period, Summary: rep.Summary}, nil
}

func parseDateRange(fromStr, toStr string, loc *time.Location, defDays int) (time.Time, time.Time, error) {
	now := time.Now().In(loc)
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc)
	to := today
	if strings.TrimSpace(toStr) != "" {
		t, err := time.ParseInLocation(domain.DateLayout, strings.TrimSpace(toStr), loc)
		if err != nil {
			return time.Time{}, time.Time{}, apperr.Validation("to harus berformat YYYY-MM-DD")
		}
		to = t
	}
	from := to.AddDate(0, 0, -(defDays - 1))
	if strings.TrimSpace(fromStr) != "" {
		t, err := time.ParseInLocation(domain.DateLayout, strings.TrimSpace(fromStr), loc)
		if err != nil {
			return time.Time{}, time.Time{}, apperr.Validation("from harus berformat YYYY-MM-DD")
		}
		from = t
	}
	if from.After(to) {
		return time.Time{}, time.Time{}, apperr.Validation("from harus sebelum atau sama dengan to")
	}
	return from, to, nil
}

// ReportData membangun laporan dokter untuk pasien; catatan pribadi obat
// tidak pernah disertakan pada endpoint caregiver.
func (s *Service) ReportData(ctx context.Context, userID, patientID, fromStr, toStr string, includeNotes bool) (report.Report, error) {
	a, err := s.resolveAccess(ctx, userID, patientID)
	if err != nil {
		return report.Report{}, err
	}
	loc, err := time.LoadLocation(a.Timezone)
	if err != nil || loc == nil {
		loc = time.FixedZone("WIB", 7*3600)
	}
	from, to, err := parseDateRange(fromStr, toStr, loc, 30)
	if err != nil {
		return report.Report{}, err
	}
	data, err := s.loadReportData(ctx, patientID, from, to, includeNotes)
	if err != nil {
		return report.Report{}, err
	}
	kind := "caregiver"
	if a.IsOwner {
		kind = "owner"
	}
	return s.buildReport(ctx, userID, a.Patient, data, from, to, includeNotes, kind, time.Now())
}

// Medications mengembalikan daftar obat tanpa catatan pribadi.
func (s *Service) Medications(ctx context.Context, userID, patientID string) ([]json.RawMessage, error) {
	if _, err := s.resolveAccess(ctx, userID, patientID); err != nil {
		return nil, err
	}
	rows, err := s.pool.Query(ctx, `SELECT to_jsonb(m) - 'owner_id' - 'created_by' - 'updated_by'
		- 'notes' - 'notes_reminder'
		FROM medications m WHERE m.patient_id = $1 AND m.deleted_at IS NULL
		ORDER BY m.created_at, m.id`, patientID)
	if err != nil {
		return nil, apperr.Internal("gagal membaca obat")
	}
	defer rows.Close()
	list := make([]json.RawMessage, 0)
	for rows.Next() {
		var raw []byte
		if err := rows.Scan(&raw); err != nil {
			return nil, apperr.Internal("gagal membaca obat")
		}
		list = append(list, append(json.RawMessage(nil), raw...))
	}
	if err := rows.Err(); err != nil {
		return nil, apperr.Internal("gagal membaca obat")
	}
	return list, nil
}

// Logs mengembalikan log obat pasien dalam rentang tanggal.
func (s *Service) Logs(ctx context.Context, userID, patientID, fromStr, toStr string) ([]json.RawMessage, error) {
	a, err := s.resolveAccess(ctx, userID, patientID)
	if err != nil {
		return nil, err
	}
	loc, err := time.LoadLocation(a.Timezone)
	if err != nil || loc == nil {
		loc = time.FixedZone("WIB", 7*3600)
	}
	from, to, err := parseDateRange(fromStr, toStr, loc, 30)
	if err != nil {
		return nil, err
	}
	rows, err := s.pool.Query(ctx, `SELECT to_jsonb(l) - 'owner_id' - 'recorded_by' - 'received_at'
		FROM medication_logs l WHERE l.patient_id = $1 AND l.deleted_at IS NULL
		  AND l.slot_date >= $2::date AND l.slot_date <= $3::date
		ORDER BY l.slot_date DESC, l.scheduled_hour DESC NULLS LAST, l.scheduled_minute DESC NULLS LAST,
		  l.created_at DESC LIMIT 1000`, patientID, from.Format(domain.DateLayout), to.Format(domain.DateLayout))
	if err != nil {
		return nil, apperr.Internal("gagal membaca log obat")
	}
	defer rows.Close()
	list := make([]json.RawMessage, 0)
	for rows.Next() {
		var raw []byte
		if err := rows.Scan(&raw); err != nil {
			return nil, apperr.Internal("gagal membaca log obat")
		}
		list = append(list, append(json.RawMessage(nil), raw...))
	}
	if err := rows.Err(); err != nil {
		return nil, apperr.Internal("gagal membaca log obat")
	}
	return list, nil
}

// Notes mengembalikan patient_notes pasien dalam rentang tanggal.
func (s *Service) Notes(ctx context.Context, userID, patientID, fromStr, toStr string) ([]json.RawMessage, error) {
	a, err := s.resolveAccess(ctx, userID, patientID)
	if err != nil {
		return nil, err
	}
	loc, err := time.LoadLocation(a.Timezone)
	if err != nil || loc == nil {
		loc = time.FixedZone("WIB", 7*3600)
	}
	from, to, err := parseDateRange(fromStr, toStr, loc, 30)
	if err != nil {
		return nil, err
	}
	rows, err := s.pool.Query(ctx, `SELECT to_jsonb(n) - 'owner_id' - 'recorded_by'
		FROM patient_notes n WHERE n.patient_id = $1 AND n.deleted_at IS NULL
		  AND n.note_date >= $2::date AND n.note_date <= $3::date
		ORDER BY n.note_date DESC, n.created_at DESC`, patientID,
		from.Format(domain.DateLayout), to.Format(domain.DateLayout))
	if err != nil {
		return nil, apperr.Internal("gagal membaca catatan")
	}
	defer rows.Close()
	list := make([]json.RawMessage, 0)
	for rows.Next() {
		var raw []byte
		if err := rows.Scan(&raw); err != nil {
			return nil, apperr.Internal("gagal membaca catatan")
		}
		list = append(list, append(json.RawMessage(nil), raw...))
	}
	if err := rows.Err(); err != nil {
		return nil, apperr.Internal("gagal membaca catatan")
	}
	return list, nil
}

var _ = errors.Is
