package app

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/friesipayung/medhabit/pkg/domain"
)

type careInviteCreatedDTO struct {
	ID          string    `json:"id"`
	PatientID   string    `json:"patient_id"`
	Code        string    `json:"code"`
	QRPayload   string    `json:"qr_payload"`
	Role        string    `json:"role"`
	Relation    string    `json:"relation"`
	InviteEmail *string   `json:"invite_email"`
	ExpiresAt   time.Time `json:"expires_at"`
}

type careInvitePreviewDTO struct {
	InviteID      string     `json:"invite_id"`
	PatientID     string     `json:"patient_id"`
	PatientName   string     `json:"patient_name"`
	OwnerName     string     `json:"owner_name"`
	OwnerRelation string     `json:"owner_relation"`
	Relation      string     `json:"relation"`
	Role          string     `json:"role"`
	ExpiresAt     *time.Time `json:"expires_at"`
}

type careLinkDTO struct {
	ID              string     `json:"id"`
	PatientID       string     `json:"patient_id"`
	PatientName     string     `json:"patient_name"`
	CaregiverName   string     `json:"caregiver_name"`
	CaregiverID     *string    `json:"caregiver_id"`
	InviteEmail     *string    `json:"invite_email"`
	Relation        string     `json:"relation"`
	Role            string     `json:"role"`
	Status          string     `json:"status"`
	InvitedBy       string     `json:"invited_by"`
	InviteExpiresAt *time.Time `json:"invite_expires_at"`
	DecidedAt       *time.Time `json:"decided_at"`
	CreatedAt       time.Time  `json:"created_at"`
	Direction       string     `json:"direction"`
}

type carePatientDTO struct {
	Patient struct {
		ID          string `json:"id"`
		DisplayName string `json:"display_name"`
		Relation    string `json:"relation"`
		Timezone    string `json:"timezone"`
	} `json:"patient"`
	Role         string `json:"role"`
	IsOwner      bool   `json:"is_owner"`
	Adherence7d  *int   `json:"adherence_7d"`
	Adherence30d *int   `json:"adherence_30d"`
}

type careSummaryDTO struct {
	AdherencePct *int `json:"adherence_pct"`
	Scheduled    int  `json:"scheduled"`
	TakenOnTime  int  `json:"taken_on_time"`
	TakenLate    int  `json:"taken_late"`
	Skipped      int  `json:"skipped"`
	Missed       int  `json:"missed"`
	PRNTaken     int  `json:"prn_taken"`
}

type careOverviewDTO struct {
	Patient struct {
		ID          string `json:"id"`
		DisplayName string `json:"display_name"`
	} `json:"patient"`
	Range   string         `json:"range"`
	Role    string         `json:"role"`
	IsOwner bool           `json:"is_owner"`
	Summary careSummaryDTO `json:"summary"`
}

type careReportDTO struct {
	Summary careSummaryDTO `json:"summary"`
	Stock   []struct {
		MedicationID string `json:"medication_id"`
		Name         string `json:"name"`
		CurrentQty   string `json:"current_qty"`
		Unit         string `json:"unit"`
		ThresholdQty string `json:"threshold_qty"`
		RefillNeeded bool   `json:"refill_needed"`
	} `json:"stock"`
	Notes []struct {
		ID         string `json:"id"`
		Date       string `json:"date"`
		Kind       string `json:"kind"`
		Text       string `json:"text"`
		Author     string `json:"author"`
		AuthorKind string `json:"author_kind"`
	} `json:"notes"`
}

type careMedicationDTO struct {
	ID                 string          `json:"id"`
	Name               string          `json:"name"`
	DoseValue          any             `json:"dose_value"`
	DoseUnit           string          `json:"dose_unit"`
	StrengthNote       string          `json:"strength_note"`
	Route              string          `json:"route"`
	DosageForm         string          `json:"dosage_form"`
	MealRelation       string          `json:"meal_relation"`
	AsNeeded           bool            `json:"as_needed"`
	MustFinish         bool            `json:"must_finish"`
	IsActive           bool            `json:"is_active"`
	StartDate          string          `json:"start_date"`
	StartTime          string          `json:"start_time"`
	EndDate            *string         `json:"end_date"`
	ColorTag           string          `json:"color_tag"`
	QtyPerDose         any             `json:"qty_per_dose"`
	RefillThresholdQty any             `json:"refill_threshold_qty"`
	RefillReminder     bool            `json:"refill_reminder"`
	Rev                int             `json:"rev"`
	Schedule           json.RawMessage `json:"schedule"`
}

type careLogDTO struct {
	ID              string  `json:"id"`
	MedicationID    string  `json:"medication_id"`
	ScheduleTimeID  string  `json:"schedule_time_id"`
	SlotDate        string  `json:"slot_date"`
	ScheduledHour   int     `json:"scheduled_hour"`
	ScheduledMinute int     `json:"scheduled_minute"`
	Status          string  `json:"status"`
	TakenAt         *string `json:"taken_at"`
}

func careBody(code, token string) map[string]string {
	body := map[string]string{}
	if strings.TrimSpace(code) != "" {
		body["code"] = strings.TrimSpace(code)
	}
	if strings.TrimSpace(token) != "" {
		body["token"] = strings.TrimSpace(token)
	}
	return body
}

// CareInviteCreate membuat undangan akun untuk pasien milik pengguna.
func (a *App) CareInviteCreate(patientID, role, relation, email string) (CareInviteCreated, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	var out careInviteCreatedDTO
	err := a.sess.Do(ctx, "POST", "/api/v1/care/invites", map[string]string{
		"patient_id": patientID,
		"role":       role,
		"relation":   relation,
		"email":      email,
	}, &out)
	if err != nil {
		return CareInviteCreated{}, err
	}
	emailOut := ""
	if out.InviteEmail != nil {
		emailOut = *out.InviteEmail
	}
	return CareInviteCreated{
		ID: out.ID, PatientID: out.PatientID, Code: out.Code, QRPayload: out.QRPayload,
		Role: out.Role, Relation: out.Relation, InviteEmail: emailOut,
		ExpiresAt: out.ExpiresAt.Format(time.RFC3339),
	}, nil
}

// CareInviteResolve membaca undangan tanpa menerimanya.
func (a *App) CareInviteResolve(code, token string) (CareInvitePreview, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	var out careInvitePreviewDTO
	if err := a.sess.Do(ctx, "POST", "/api/v1/care/invites/resolve", careBody(code, token), &out); err != nil {
		return CareInvitePreview{}, err
	}
	expires := ""
	if out.ExpiresAt != nil {
		expires = out.ExpiresAt.Format(time.RFC3339)
	}
	return CareInvitePreview{
		InviteID: out.InviteID, PatientID: out.PatientID, PatientName: out.PatientName,
		OwnerName: out.OwnerName, OwnerRelation: out.OwnerRelation,
		Relation: out.Relation, Role: out.Role, ExpiresAt: expires,
	}, nil
}

// CareInviteAccept menerima undangan.
func (a *App) CareInviteAccept(code, token string) (CareLinkView, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	var out careLinkDTO
	if err := a.sess.Do(ctx, "POST", "/api/v1/care/invites/accept", careBody(code, token), &out); err != nil {
		return CareLinkView{}, err
	}
	return careLinkView(out), nil
}

// CareInviteReject menolak undangan.
func (a *App) CareInviteReject(code, token string) (CareLinkView, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	var out careLinkDTO
	if err := a.sess.Do(ctx, "POST", "/api/v1/care/invites/reject", careBody(code, token), &out); err != nil {
		return CareLinkView{}, err
	}
	return careLinkView(out), nil
}

// CareLinks mengembalikan tautan dan undangan yang terkait akun.
func (a *App) CareLinks() ([]CareLinkView, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	var rows []careLinkDTO
	if err := a.sess.Do(ctx, "GET", "/api/v1/care/links", nil, &rows); err != nil {
		return nil, err
	}
	out := make([]CareLinkView, 0, len(rows))
	for _, row := range rows {
		out = append(out, careLinkView(row))
	}
	return out, nil
}

// CareRevokeLink mencabut tautan atau membatalkan undangan pending.
func (a *App) CareRevokeLink(linkID string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	return a.sess.Do(ctx, "DELETE", "/api/v1/care/links/"+url.PathEscape(linkID), nil, nil)
}

// CareUpdateLinkRole mengubah izin tautan.
func (a *App) CareUpdateLinkRole(linkID, role string) (CareLinkView, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	var out careLinkDTO
	if err := a.sess.Do(ctx, "PATCH", "/api/v1/care/links/"+url.PathEscape(linkID),
		map[string]string{"role": role}, &out); err != nil {
		return CareLinkView{}, err
	}
	return careLinkView(out), nil
}

// CarePatients mengembalikan pasien milik akun dan pasien yang didampingi.
func (a *App) CarePatients() ([]CarePatientView, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	var rows []carePatientDTO
	if err := a.sess.Do(ctx, "GET", "/api/v1/care/patients", nil, &rows); err != nil {
		return nil, err
	}
	out := make([]CarePatientView, 0, len(rows))
	for _, row := range rows {
		out = append(out, CarePatientView{
			ID: row.Patient.ID, DisplayName: row.Patient.DisplayName,
			Relation: row.Patient.Relation, Role: row.Role, Timezone: row.Patient.Timezone,
			IsOwner: row.IsOwner, Adherence7d: row.Adherence7d, Adherence30d: row.Adherence30d,
		})
	}
	return out, nil
}

func (a *App) careOverview(patientID, rangeStr string) (CareOverviewView, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	var out careOverviewDTO
	path := "/api/v1/care/patients/" + url.PathEscape(patientID) + "/overview?range=" + url.QueryEscape(rangeStr)
	if err := a.sess.Do(ctx, "GET", path, nil, &out); err != nil {
		return CareOverviewView{}, err
	}
	return CareOverviewView{
		PatientID: out.Patient.ID, DisplayName: out.Patient.DisplayName,
		Range: out.Range, Role: out.Role, IsOwner: out.IsOwner,
		AdherencePct: out.Summary.AdherencePct, Scheduled: out.Summary.Scheduled,
		TakenOnTime: out.Summary.TakenOnTime, TakenLate: out.Summary.TakenLate,
		Skipped: out.Summary.Skipped, Missed: out.Summary.Missed, PRNTaken: out.Summary.PRNTaken,
	}, nil
}

// CareOverview mengembalikan ringkasan kepatuhan pasien.
func (a *App) CareOverview(patientID, rangeStr string) (CareOverviewView, error) {
	return a.careOverview(patientID, rangeStr)
}

func (a *App) careMedications(patientID string) ([]careMedicationDTO, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	var rows []careMedicationDTO
	path := "/api/v1/care/patients/" + url.PathEscape(patientID) + "/medications"
	if err := a.sess.Do(ctx, "GET", path, nil, &rows); err != nil {
		return nil, err
	}
	return rows, nil
}

func (a *App) careLogs(patientID, from, to string) ([]careLogDTO, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	q := url.Values{}
	if from != "" {
		q.Set("from", from)
	}
	if to != "" {
		q.Set("to", to)
	}
	path := "/api/v1/care/patients/" + url.PathEscape(patientID) + "/logs"
	if encoded := q.Encode(); encoded != "" {
		path += "?" + encoded
	}
	var rows []careLogDTO
	if err := a.sess.Do(ctx, "GET", path, nil, &rows); err != nil {
		return nil, err
	}
	return rows, nil
}

func (a *App) careReport(patientID, from, to string) (careReportDTO, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	q := url.Values{}
	q.Set("include_notes", "true")
	if from != "" {
		q.Set("from", from)
	}
	if to != "" {
		q.Set("to", to)
	}
	path := "/api/v1/care/patients/" + url.PathEscape(patientID) + "/report-data?" + q.Encode()
	var out careReportDTO
	if err := a.sess.Do(ctx, "GET", path, nil, &out); err != nil {
		return careReportDTO{}, err
	}
	return out, nil
}

func careMedicationView(m careMedicationDTO) CareMedicationView {
	return CareMedicationView{
		ID: m.ID, Name: m.Name, DoseText: careDoseText(m.DoseValue, m.DoseUnit),
		DoseValue: careNumberText(m.DoseValue), DoseUnit: m.DoseUnit,
		StrengthNote: m.StrengthNote, MealRelation: m.MealRelation,
		AsNeeded: m.AsNeeded, Active: m.IsActive, Times: careScheduleTimes(m.Schedule),
	}
}

func careNumberText(value any) string {
	if f, ok := value.(float64); ok {
		return strings.TrimRight(strings.TrimRight(fmt.Sprintf("%.3f", f), "0"), ".")
	}
	v := strings.TrimSpace(fmt.Sprint(value))
	if v == "<nil>" {
		return ""
	}
	return v
}

func careScheduleTimes(raw json.RawMessage) []string {
	if len(raw) == 0 {
		return []string{}
	}
	var sched domain.Schedule
	if err := json.Unmarshal(raw, &sched); err != nil {
		return []string{}
	}
	out := make([]string, 0, len(sched.Times))
	for _, t := range sched.Times {
		out = append(out, fmt.Sprintf("%02d:%02d", t.Hour, t.Minute))
	}
	return out
}

func careDoseText(value any, unit string) string {
	v := strings.TrimSpace(fmt.Sprint(value))
	if f, ok := value.(float64); ok {
		v = strings.TrimRight(strings.TrimRight(fmt.Sprintf("%.2f", f), "0"), ".")
	}
	v = strings.TrimSpace(v)
	u := strings.TrimSpace(unit)
	if v == "" || v == "<nil>" {
		return u
	}
	if u == "" {
		return v
	}
	return v + " " + u
}

func parseCareDate(value string) (time.Time, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return time.Time{}, fmt.Errorf("tanggal kosong")
	}
	if t, err := time.Parse(time.RFC3339, value); err == nil {
		return t, nil
	}
	return time.ParseInLocation(domain.DateLayout, value, time.UTC)
}

func (a *App) careToday(patientID string) (CareTodayView, error) {
	patients, err := a.CarePatients()
	if err != nil {
		return CareTodayView{}, err
	}
	loc := loadLoc("Asia/Jakarta")
	for _, p := range patients {
		if p.ID == patientID {
			loc = loadLoc(p.Timezone)
			break
		}
	}
	now := time.Now().In(loc)
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc)
	dateStr := today.Format(domain.DateLayout)
	logs, err := a.careLogs(patientID, dateStr, dateStr)
	if err != nil {
		return CareTodayView{}, err
	}
	byKey := map[string]careLogDTO{}
	for _, l := range logs {
		if l.ScheduleTimeID == "" {
			continue
		}
		key := fmt.Sprintf("%s|%s|%s|%02d|%02d", l.MedicationID, l.ScheduleTimeID,
			l.SlotDate, l.ScheduledHour, l.ScheduledMinute)
		byKey[key] = l
	}
	meds, err := a.careMedications(patientID)
	if err != nil {
		return CareTodayView{}, err
	}
	out := CareTodayView{PatientID: patientID, Date: dateStr, Items: []CareDoseSlotView{}}
	for _, m := range meds {
		if !m.IsActive || m.AsNeeded || len(m.Schedule) == 0 {
			continue
		}
		var sched domain.Schedule
		if err := json.Unmarshal(m.Schedule, &sched); err != nil {
			continue
		}
		if sched.Pattern == domain.PatternPRN {
			continue
		}
		sched.MedicationID = m.ID
		start, err := parseCareDate(m.StartDate)
		if err != nil {
			continue
		}
		var end *time.Time
		if m.EndDate != nil {
			if t, err := parseCareDate(*m.EndDate); err == nil {
				end = &t
			}
		}
		slots := domain.Occurrences(sched, start, end, today, today, loc)
		for _, slot := range slots {
			key := domain.OccurrenceKey(slot)
			status := "due"
			if now.Before(slot.ScheduledAt) {
				status = "later"
			}
			if l, ok := byKey[key]; ok {
				status = l.Status
			}
			if status == "taken" || status == "late" {
				out.Taken++
			}
			out.Items = append(out.Items, CareDoseSlotView{
				Key: key, MedicationID: m.ID, MedicationName: m.Name,
				DoseText: careDoseText(m.DoseValue, m.DoseUnit),
				TimeID:   slot.ScheduleTimeID,
				Time:     fmt.Sprintf("%02d:%02d", slot.Hour, slot.Minute),
				Label:    string(slot.Label), Hour: slot.Hour, Minute: slot.Minute, Status: status,
			})
		}
	}
	out.Total = len(out.Items)
	return out, nil
}

// CarePatientDetail mengumpulkan ringkasan, dosis hari ini, obat, stok, dan catatan.
func (a *App) CarePatientDetail(patientID string) (CarePatientDetail, error) {
	overview, err := a.careOverview(patientID, "7d")
	if err != nil {
		return CarePatientDetail{}, err
	}
	today, err := a.careToday(patientID)
	if err != nil {
		return CarePatientDetail{}, err
	}
	meds, err := a.careMedications(patientID)
	if err != nil {
		return CarePatientDetail{}, err
	}
	now := time.Now()
	from := now.AddDate(0, 0, -6).Format(domain.DateLayout)
	to := now.Format(domain.DateLayout)
	report, err := a.careReport(patientID, from, to)
	if err != nil {
		return CarePatientDetail{}, err
	}
	detail := CarePatientDetail{
		Overview: overview, Today: today,
		Medications: make([]CareMedicationView, 0, len(meds)),
		Stock:       make([]CareStockView, 0, len(report.Stock)),
		Notes:       make([]CareNoteView, 0, len(report.Notes)),
	}
	for _, m := range meds {
		detail.Medications = append(detail.Medications, careMedicationView(m))
	}
	for _, s := range report.Stock {
		detail.Stock = append(detail.Stock, CareStockView{
			MedicationID: s.MedicationID, Name: s.Name, CurrentQty: s.CurrentQty,
			Unit: s.Unit, ThresholdQty: s.ThresholdQty, RefillNeeded: s.RefillNeeded,
		})
	}
	for _, n := range report.Notes {
		detail.Notes = append(detail.Notes, CareNoteView{
			ID: n.ID, Date: n.Date, Kind: n.Kind, Text: n.Text,
			Author: n.Author, AuthorKind: n.AuthorKind,
		})
	}
	return detail, nil
}

// CareRecordDose mencatat satu dosis terjadwal sebagai diminum.
func (a *App) CareRecordDose(patientID, medicationID, timeID, slotDate string, hour, minute int) (CareTodayView, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	body := map[string]any{
		"medication_id": medicationID, "slot_date": slotDate,
		"hour": hour, "minute": minute, "status": "taken",
	}
	if strings.TrimSpace(timeID) != "" {
		body["schedule_time_id"] = timeID
	}
	path := "/api/v1/care/patients/" + url.PathEscape(patientID) + "/logs"
	if err := a.sess.Do(ctx, "POST", path, body, nil); err != nil {
		return CareTodayView{}, err
	}
	return a.careToday(patientID)
}

// CareUpdateMedication mengubah nama, dosis, jam, dan status aktif obat.
// Hanya manager yang diizinkan server. Catatan pribadi tetap dipertahankan server.
func (a *App) CareUpdateMedication(patientID, medicationID, name, doseValue, doseUnit, timesCSV string, active bool) error {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	meds, err := a.careMedications(patientID)
	if err != nil {
		return err
	}
	var target *careMedicationDTO
	for i := range meds {
		if meds[i].ID == medicationID {
			target = &meds[i]
			break
		}
	}
	if target == nil {
		return fmt.Errorf("obat tidak ditemukan")
	}
	name = strings.TrimSpace(name)
	if name == "" {
		return fmt.Errorf("nama obat wajib diisi")
	}
	doseValue = strings.TrimSpace(doseValue)
	dose, err := strconv.ParseFloat(doseValue, 64)
	if err != nil || dose <= 0 {
		return fmt.Errorf("dosis harus angka lebih dari 0")
	}
	doseUnit = strings.TrimSpace(doseUnit)
	if doseUnit == "" {
		return fmt.Errorf("satuan dosis wajib diisi")
	}
	var sched domain.Schedule
	if len(target.Schedule) > 0 {
		_ = json.Unmarshal(target.Schedule, &sched)
	}
	times, err := parseCareTimes(timesCSV)
	if err != nil {
		return err
	}
	if len(times) == 0 && !target.AsNeeded {
		return fmt.Errorf("isi minimal satu jam minum")
	}
	sched.Times = times
	if len(times) > 0 {
		sched.TimesPerDay = len(times)
		sched.StartTime = fmt.Sprintf("%02d:%02d", times[0].Hour, times[0].Minute)
	}
	if sched.ScheduleTimezone == "" {
		sched.ScheduleTimezone = "Asia/Jakarta"
	}
	if sched.ToleranceMinutes == 0 {
		sched.ToleranceMinutes = 30
	}
	var meal any
	if strings.TrimSpace(target.MealRelation) != "" {
		meal = target.MealRelation
	}
	var endDate any
	if target.EndDate != nil && strings.TrimSpace(*target.EndDate) != "" {
		endDate = *target.EndDate
	}
	payload := map[string]any{
		"patient_id": patientID, "name": name, "dose_value": dose, "dose_unit": doseUnit,
		"strength_note": target.StrengthNote, "route": target.Route, "dosage_form": target.DosageForm,
		"meal_relation": meal, "as_needed": target.AsNeeded, "must_finish": target.MustFinish,
		"start_date": target.StartDate, "start_time": target.StartTime, "end_date": endDate,
		"color_tag": target.ColorTag, "qty_per_dose": target.QtyPerDose,
		"refill_threshold_qty": target.RefillThresholdQty, "refill_reminder": target.RefillReminder,
		"is_active": active, "schedule": sched, "base_rev": target.Rev,
	}
	path := "/api/v1/care/patients/" + url.PathEscape(patientID) + "/medications/" + url.PathEscape(medicationID)
	return a.sess.Do(ctx, "PATCH", path, payload, nil)
}

func parseCareTimes(raw string) ([]domain.TimeSpec, error) {
	fields := strings.FieldsFunc(raw, func(r rune) bool {
		return r == ',' || r == ';' || r == '\n' || r == ' '
	})
	out := make([]domain.TimeSpec, 0, len(fields))
	for _, field := range fields {
		field = strings.TrimSpace(field)
		if field == "" {
			continue
		}
		t, err := time.Parse("15:04", field)
		if err != nil {
			return nil, fmt.Errorf("jam %q harus berformat HH:MM", field)
		}
		out = append(out, domain.TimeSpec{
			ID: domain.NewID(), Hour: t.Hour(), Minute: t.Minute(),
			Label: labelForHour(t.Hour()), SortOrder: len(out) + 1,
		})
	}
	return out, nil
}

// CareAddStock menambah stok obat untuk manager.
func (a *App) CareAddStock(patientID, medicationID, delta, reason string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	body := map[string]any{
		"medication_id": medicationID, "kind": "restock",
		"delta": strings.TrimSpace(delta), "reason": strings.TrimSpace(reason),
	}
	path := "/api/v1/care/patients/" + url.PathEscape(patientID) + "/stock"
	return a.sess.Do(ctx, "POST", path, body, nil)
}

func careLinkView(d careLinkDTO) CareLinkView {
	out := CareLinkView{
		ID: d.ID, PatientID: d.PatientID, PatientName: d.PatientName,
		CaregiverName: d.CaregiverName, Relation: d.Relation, Role: d.Role, Status: d.Status,
		InvitedBy: d.InvitedBy, Direction: d.Direction,
		CreatedAt: d.CreatedAt.Format(time.RFC3339),
	}
	if d.CaregiverID != nil {
		out.CaregiverID = *d.CaregiverID
	}
	if d.InviteEmail != nil {
		out.InviteEmail = *d.InviteEmail
	}
	if d.InviteExpiresAt != nil {
		out.ExpiresAt = d.InviteExpiresAt.Format(time.RFC3339)
	}
	if d.DecidedAt != nil {
		out.DecidedAt = d.DecidedAt.Format(time.RFC3339)
	}
	return out
}
