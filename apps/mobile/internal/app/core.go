package app

import (
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
	stdsync "sync"
	"time"

	"github.com/shopspring/decimal"

	"github.com/friesipayung/medhabit/apps/mobile/internal/session"
	"github.com/friesipayung/medhabit/apps/mobile/internal/store"
	syncengine "github.com/friesipayung/medhabit/apps/mobile/internal/sync"
	"github.com/friesipayung/medhabit/pkg/domain"
)

// Version mengikuti versionName rilis terakhir (lihat docs/handover/mobile-release.md).
const Version = "1.0.14"

// App adalah lapisan layanan yang dipanggil frontend lewat binding Wails.
type App struct {
	st     *store.Store
	sess   *session.Client
	syncer *syncengine.Engine

	autoMu     stdsync.Mutex
	autoSync   bool
	autoTimer  *time.Timer
	tickerOnce stdsync.Once
}

// New membuat App dengan basis data yang sudah dibuka.
func New(st *store.Store) *App {
	sess := session.New(st)
	syncer := syncengine.New(st, sess)
	return &App{st: st, sess: sess, syncer: syncer, autoSync: true}
}

// SetAutoSync dipakai test untuk mematikan sinkronisasi latar.
func (a *App) SetAutoSync(enabled bool) {
	a.autoMu.Lock()
	defer a.autoMu.Unlock()
	a.autoSync = enabled
}

// Store mengembalikan store untuk kebutuhan internal/test.
func (a *App) Store() *store.Store { return a.st }

func (a *App) settingsView() (SettingsView, store.Settings, error) {
	st, err := a.st.GetSettings()
	if err != nil {
		return SettingsView{}, st, err
	}
	return SettingsView{
		Timezone:        st.Timezone,
		QuietStart:      st.QuietStart,
		QuietEnd:        st.QuietEnd,
		AdvanceMinutes:  st.AdvanceMinutes,
		RefillReminder:  st.RefillReminder,
		Onboarded:       st.Onboarded,
		ActivePatientID: st.ActivePatientID,
	}, st, nil
}

func patientView(p store.Patient) PatientView {
	return PatientView{
		ID: p.ID, DisplayName: p.DisplayName, BirthDate: p.BirthDate, Sex: p.Sex,
		Relation: p.Relation, IsSelf: p.IsSelf, Timezone: p.Timezone,
	}
}

// loadLoc memuat zona waktu pasien dan fallback ke Asia/Jakarta.
func loadLoc(tz string) *time.Location {
	if tz != "" {
		if loc, err := time.LoadLocation(tz); err == nil {
			return loc
		}
	}
	loc, err := time.LoadLocation("Asia/Jakarta")
	if err != nil {
		return time.FixedZone("WIB", 7*3600)
	}
	return loc
}

func parseDate(s string) (time.Time, error) {
	if s == "" {
		return time.Time{}, errors.New("tanggal wajib diisi")
	}
	return time.ParseInLocation(domain.DateLayout, s, time.UTC)
}

func parseClock(s string) (int, int, error) { return domain.ParseClock(s) }

func labelForHour(hour int) domain.TimeLabel {
	switch {
	case hour >= 4 && hour < 11:
		return domain.LabelMorning
	case hour >= 11 && hour < 15:
		return domain.LabelAfternoon
	case hour >= 15 && hour < 19:
		return domain.LabelEvening
	default:
		return domain.LabelOther
	}
}

func validLabel(s string) bool { return domain.TimeLabel(s).Valid() }

func scheduleViewFromDomain(s domain.Schedule) ScheduleView {
	times := make([]TimeView, 0, len(s.Times))
	for _, t := range s.Times {
		times = append(times, TimeView{
			ID: t.ID, Hour: t.Hour, Minute: t.Minute, Label: string(t.Label),
			Weekdays: t.Weekdays, DoseOverride: t.DoseOverride, SortOrder: t.SortOrder,
		})
	}
	return ScheduleView{
		Pattern: string(s.Pattern), ScheduleTimezone: s.ScheduleTimezone,
		ToleranceMinutes: s.ToleranceMinutes, StartTime: s.StartTime, TimesPerDay: s.TimesPerDay,
		IntervalHours: s.IntervalHours, IntervalMinHours: s.IntervalMinHours,
		DaysOfWeek: s.DaysOfWeek, CycleIntakeDays: s.CycleIntakeDays,
		CyclePauseDays: s.CyclePauseDays, CycleAnchor: string(s.CycleAnchor),
		CycleAnchorDOM: s.CycleAnchorDOM, PRNMaxPerDay: s.PRNMaxPerDay, Times: times,
	}
}

// buildSchedule mengubah ScheduleView dari UI menjadi Schedule tervalidasi.
func buildSchedule(in ScheduleView, tz string) (domain.Schedule, error) {
	if tz == "" {
		tz = "Asia/Jakarta"
	}
	s := domain.Schedule{
		Pattern:          domain.Pattern(in.Pattern),
		ScheduleTimezone: in.ScheduleTimezone,
		ToleranceMinutes: in.ToleranceMinutes,
		StartTime:        in.StartTime,
		TimesPerDay:      in.TimesPerDay,
		IntervalHours:    in.IntervalHours,
		IntervalMinHours: in.IntervalMinHours,
		DaysOfWeek:       in.DaysOfWeek,
		CycleIntakeDays:  in.CycleIntakeDays,
		CyclePauseDays:   in.CyclePauseDays,
		CycleAnchor:      domain.CycleAnchor(in.CycleAnchor),
		CycleAnchorDOM:   in.CycleAnchorDOM,
		PRNMaxPerDay:     in.PRNMaxPerDay,
	}
	if s.ScheduleTimezone == "" {
		s.ScheduleTimezone = tz
	}
	if s.ToleranceMinutes == 0 {
		s.ToleranceMinutes = 30
	}
	if s.StartTime == "" {
		s.StartTime = "08:00"
	}
	if s.CycleAnchor == "" {
		s.CycleAnchor = domain.AnchorFromStart
	}
	for i, t := range in.Times {
		id := strings.TrimSpace(t.ID)
		if id == "" {
			id = domain.NewID()
		}
		label := domain.TimeLabel(t.Label)
		if !label.Valid() {
			label = labelForHour(t.Hour)
		}
		sortOrder := t.SortOrder
		if sortOrder == 0 {
			sortOrder = i + 1
		}
		weekdays := t.Weekdays
		s.Times = append(s.Times, domain.TimeSpec{
			ID: id, Hour: t.Hour, Minute: t.Minute, Label: label,
			Weekdays: weekdays, DoseOverride: t.DoseOverride, SortOrder: sortOrder,
		})
	}
	sort.SliceStable(s.Times, func(i, j int) bool {
		if s.Times[i].Hour != s.Times[j].Hour {
			return s.Times[i].Hour < s.Times[j].Hour
		}
		return s.Times[i].Minute < s.Times[j].Minute
	})
	switch s.Pattern {
	case domain.PatternDaily:
		s.TimesPerDay = len(s.Times)
	case domain.PatternPRN:
		s.PRNMaxPerDay = maxInt(0, s.PRNMaxPerDay)
	case domain.PatternInterval:
		if len(s.Times) == 0 {
			return domain.Schedule{}, errors.New("obat interval butuh satu jam jangkar")
		}
		// Interval memakai jam jangkar pertama dan StartTime sebagai dasar hitung.
		anchor := s.Times[0]
		s.StartTime = fmt.Sprintf("%02d:%02d", anchor.Hour, anchor.Minute)
		s.Times = []domain.TimeSpec{anchor}
	case domain.PatternWeekly:
		// Weekday mask berada di jadwal; ui dapat mengirim Times kosong -> pakai StartTime.
		if len(s.Times) == 0 {
			h, m, err := parseClock(s.StartTime)
			if err != nil {
				return domain.Schedule{}, err
			}
			s.Times = []domain.TimeSpec{{ID: domain.NewID(), Hour: h, Minute: m,
				Label: labelForHour(h), SortOrder: 1}}
		}
	case domain.PatternMonthlyCycle:
		if len(s.Times) == 0 {
			h, m, err := parseClock(s.StartTime)
			if err != nil {
				return domain.Schedule{}, err
			}
			s.Times = []domain.TimeSpec{{ID: domain.NewID(), Hour: h, Minute: m,
				Label: labelForHour(h), SortOrder: 1}}
		}
	}
	if err := domain.ValidateSchedule(s); err != nil {
		return domain.Schedule{}, err
	}
	return s, nil
}

func scheduleFromStore(m store.Medication) (domain.Schedule, error) {
	var s domain.Schedule
	if err := json.Unmarshal([]byte(m.ScheduleJSON), &s); err != nil {
		return domain.Schedule{}, fmt.Errorf("jadwal obat rusak: %w", err)
	}
	s.MedicationID = m.ID
	return s, nil
}

func (a *App) medicationDomain(m store.Medication) (domain.Medication, error) {
	sched, err := scheduleFromStore(m)
	if err != nil {
		return domain.Medication{}, err
	}
	start, err := parseDate(m.StartDate)
	if err != nil {
		return domain.Medication{}, err
	}
	var end *time.Time
	if m.EndDate != "" {
		e, err := parseDate(m.EndDate)
		if err != nil {
			return domain.Medication{}, err
		}
		end = &e
	}
	return domain.Medication{
		ID: m.ID, Name: m.Name, StartDate: start, EndDate: end,
		Schedule: sched, Active: m.Active, PrivateNote: m.Notes,
	}, nil
}

func (a *App) stockBalance(medID string) (decimal.Decimal, []store.StockTransaction, error) {
	txs, err := a.st.ListStockTransactions(medID)
	if err != nil {
		return decimal.Zero, nil, err
	}
	balance := decimal.Zero
	for _, tx := range txs {
		d, err := decimal.NewFromString(tx.Delta)
		if err != nil {
			continue
		}
		balance = balance.Add(d)
	}
	return balance, txs, nil
}

func (a *App) medicationView(m store.Medication) (MedicationView, error) {
	sched, err := scheduleFromStore(m)
	if err != nil {
		return MedicationView{}, err
	}
	balance, _, err := a.stockBalance(m.ID)
	if err != nil {
		return MedicationView{}, err
	}
	threshold := strings.TrimSpace(m.RefillThresholdQty)
	low := false
	if threshold != "" {
		th, err := decimal.NewFromString(threshold)
		if err == nil && threshold != "" && balance.LessThanOrEqual(th) {
			low = true
		}
	}
	return MedicationView{
		ID: m.ID, PatientID: m.PatientID, Name: m.Name, DoseValue: m.DoseValue, DoseUnit: m.DoseUnit,
		StrengthNote: m.StrengthNote, Route: m.Route, DosageForm: m.DosageForm,
		MealRelation: m.MealRelation, AsNeeded: m.AsNeeded, MustFinish: m.MustFinish,
		StartDate: m.StartDate, StartTime: m.StartTime, EndDate: m.EndDate, Notes: m.Notes,
		NotesReminder: m.NotesReminder, ColorTag: m.ColorTag, QtyPerDose: m.QtyPerDose,
		RefillThresholdQty: m.RefillThresholdQty, RefillReminder: m.RefillReminder,
		Active: m.Active, Schedule: scheduleViewFromDomain(sched), Stock: balance.String(),
		StockLow: low, Rev: m.Rev,
	}, nil
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
