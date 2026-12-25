package report

import (
	"fmt"
	"math"
	"sort"
	"strings"
	"time"

	"github.com/shopspring/decimal"

	"github.com/friesipayung/medhabit/pkg/domain"
)

// BuildReport assembles the patient-doctor report from raw domain data. It is
// pure: callers pass time, location, and visibility choices explicitly. The
// private medication note is copied only when IncludePrivateMedNotes is true;
// callers serving a remote caregiver must always pass false.
func BuildReport(in BuildInput) Report {
	loc := in.Loc
	if loc == nil {
		loc = time.UTC
	}
	fromDay := localDay(in.From, loc)
	toDay := localDay(in.To, loc)
	validRange := !toDay.Before(fromDay)
	days := 0
	if validRange {
		days = int(toDay.Sub(fromDay).Hours()/24) + 1
	}
	rangeFrom := time.Date(fromDay.Year(), fromDay.Month(), fromDay.Day(), 0, 0, 0, 0, loc)
	rangeTo := time.Date(toDay.Year(), toDay.Month(), toDay.Day(), 23, 59, 59, 0, loc)

	rep := Report{
		Patient: PatientView{
			ID:          in.Patient.ID,
			DisplayName: in.Patient.DisplayName,
			Sex:         in.Patient.Sex,
		},
		Period: PeriodView{
			From:     fromDay.Format(domain.DateLayout),
			To:       toDay.Format(domain.DateLayout),
			Days:     days,
			Timezone: loc.String(),
		},
		Generated: GeneratedView{
			At:      in.Now.In(loc).Format(time.RFC3339),
			By:      in.GeneratedBy,
			ActorID: in.ActorID,
		},
		Summary: SummaryView{
			WeeklyAdherence: []WeeklyAdherence{},
			MostMissedHours: []HourCount{},
		},
		Medications:           []MedicationView{},
		AdherenceByMedication: []MedAdherence{},
		Notes:                 []NoteView{},
		Stock:                 []StockView{},
		StoppedMedications:    []StoppedMedication{},
		Privacy: PrivacyView{
			IncludesPrivateMedNotes: in.IncludePrivateMedNotes,
			IncludesPatientNotes:    in.IncludePatientNotes,
			GeneratedLocally:        in.GeneratedLocally,
		},
	}
	if in.Patient.BirthDate != nil && !in.Patient.BirthDate.IsZero() {
		rep.Patient.BirthDate = in.Patient.BirthDate.Format(domain.DateLayout)
		if !in.Now.IsZero() {
			rep.Patient.AgeYears = ageYears(*in.Patient.BirthDate, in.Now, loc)
		}
	}
	if !validRange {
		return rep
	}

	type entry struct {
		med      Medication
		state    medicationState
		view     MedicationView
		slots    []domain.Slot
		isPRN    bool
		prnTaken int
	}
	var entries []entry
	for _, med := range in.Meds {
		state := classifyMedication(med, fromDay, toDay, loc)
		if !state.include {
			continue
		}
		sched := med.Schedule
		sched.MedicationID = med.ID
		isPRN := med.IsPRN || sched.Pattern == domain.PatternPRN
		view := buildMedicationView(med, sched, state, isPRN, in.IncludePrivateMedNotes)
		slots := domain.Occurrences(sched, med.StartDate, med.EndDate, rangeFrom, rangeTo, loc)
		entries = append(entries, entry{med: med, state: state, view: view, slots: slots, isPRN: isPRN})
	}
	sort.SliceStable(entries, func(i, j int) bool {
		return !entries[i].state.stoppedNow && entries[j].state.stoppedNow
	})

	var allSlots []domain.Slot
	for i := range entries {
		allSlots = append(allSlots, entries[i].slots...)
	}
	latest := domain.LatestLogs(in.Logs)
	prnIDs := make(map[string]bool)
	for _, e := range entries {
		if e.isPRN {
			prnIDs[e.med.ID] = true
		}
	}

	totalPRN := 0
	for i := range entries {
		e := &entries[i]
		rep.Medications = append(rep.Medications, e.view)
		sum := domain.Adherence(e.slots, in.Logs, rangeFrom, rangeTo, in.Now, loc)
		row := MedAdherence{
			MedicationID: e.med.ID,
			Name:         e.med.Name,
			Pct:          pct(sum.Ratio),
			Scheduled:    dueDoses(sum),
			TakenOnTime:  onTimeDoses(sum),
			TakenLate:    sum.LateDoses,
			Skipped:      sum.SkippedDoses,
			Missed:       sum.MissedDoses,
			WorstHours:   topHours(missedHourCounts(e.slots, latest, in.Now), 3),
			IsPRN:        e.isPRN,
		}
		if e.isPRN {
			e.prnTaken = countPRNTaken(e.med.ID, in.Logs, fromDay, toDay, loc)
			row.PRNTaken = e.prnTaken
			totalPRN += e.prnTaken
			row.Pct = nil
			row.Scheduled = 0
			row.TakenOnTime = 0
			row.TakenLate = 0
			row.Skipped = 0
			row.Missed = 0
			row.WorstHours = []HourCount{}
		}
		rep.AdherenceByMedication = append(rep.AdherenceByMedication, row)

		if e.state.stoppedNow {
			rep.StoppedMedications = append(rep.StoppedMedications, StoppedMedication{
				ID:      e.med.ID,
				Name:    e.med.Name,
				EndDate: formatDatePtr(e.state.stopDate),
				Reason:  e.state.reason,
			})
			continue
		}
		txs := stockFor(e.med.ID, in.Stock)
		threshold := e.med.RefillThresholdQty
		if len(txs) == 0 && threshold.LessThanOrEqual(decimal.Zero) {
			continue
		}
		balance := domain.StockBalance(txs)
		refill := threshold.GreaterThan(decimal.Zero) && balance.LessThanOrEqual(threshold)
		rep.Stock = append(rep.Stock, StockView{
			MedicationID: e.med.ID,
			Name:         e.med.Name,
			CurrentQty:   balance.String(),
			Unit:         e.med.StockUnit,
			ThresholdQty: threshold.String(),
			RefillNeeded: refill,
		})
	}

	if in.IncludePatientNotes {
		for _, n := range in.Notes {
			if n.Date.IsZero() || inRange(localDay(n.Date, loc), fromDay, toDay) {
				rep.Notes = append(rep.Notes, NoteView{
					ID:         n.ID,
					Date:       formatNoteDate(n.Date, loc),
					Kind:       n.Kind,
					Text:       n.Text,
					Author:     n.Author,
					AuthorKind: n.AuthorKind,
				})
			}
		}
		sort.SliceStable(rep.Notes, func(i, j int) bool {
			if rep.Notes[i].Date != rep.Notes[j].Date {
				return rep.Notes[i].Date < rep.Notes[j].Date
			}
			return rep.Notes[i].ID < rep.Notes[j].ID
		})
	}

	total := domain.Adherence(allSlots, in.Logs, rangeFrom, rangeTo, in.Now, loc)
	rep.Summary = SummaryView{
		AdherencePct:    pct(total.Ratio),
		Scheduled:       dueDoses(total),
		TakenOnTime:     onTimeDoses(total),
		TakenLate:       total.LateDoses,
		Skipped:         total.SkippedDoses,
		Missed:          total.MissedDoses,
		PRNTaken:        totalPRN,
		WeeklyAdherence: weeklyAdherence(allSlots, in.Logs, fromDay, toDay, in.Now, loc),
		MostMissedHours: topHours(missedHourCounts(allSlots, latest, in.Now), 3),
	}
	return rep
}

// --- medication state and views -------------------------------------------

type medicationState struct {
	include    bool
	stoppedNow bool
	stopDate   *time.Time
	reason     string
}

func classifyMedication(m Medication, fromDay, toDay time.Time, loc *time.Location) medicationState {
	if !m.StartDate.IsZero() && dateValue(m.StartDate).After(toDay) {
		return medicationState{}
	}
	st := medicationState{include: true}
	if m.EndDate != nil {
		d := dateValue(*m.EndDate)
		st.stopDate = &d
		st.reason = "dihentikan"
	}
	if m.Status == "archived" {
		if m.ArchivedAt != nil {
			d := localDay(*m.ArchivedAt, loc)
			if st.stopDate == nil || d.After(*st.stopDate) {
				st.stopDate = &d
			}
		}
		if st.reason == "" {
			st.reason = "diarsipkan"
		}
	}
	if m.Status == "stopped" && st.stopDate == nil && st.reason == "" {
		st.reason = "dihentikan"
	}
	if st.stopDate != nil {
		sd := *st.stopDate
		if sd.Before(fromDay) {
			return medicationState{}
		}
		st.stoppedNow = !sd.After(toDay)
	} else if st.reason != "" {
		// Archived/stopped without a timestamp: still a stopped medication,
		// but do not invent a date.
		st.stoppedNow = true
	}
	return st
}

func buildMedicationView(m Medication, sched domain.Schedule, st medicationState, isPRN, includePrivate bool) MedicationView {
	status := "active"
	if st.stoppedNow {
		status = "stopped"
	}
	v := MedicationView{
		ID:                  m.ID,
		Name:                m.Name,
		DoseValue:           m.DoseValue,
		DoseUnit:            m.DoseUnit,
		StrengthNote:        m.StrengthNote,
		Route:               m.Route,
		DosageForm:          m.DosageForm,
		MealRelation:        m.MealRelation,
		FrequencyText:       frequencyText(sched, isPRN),
		TimesText:           timesText(sched),
		Status:              status,
		MustFinish:          m.MustFinish,
		IsPRN:               isPRN,
		PrivateNoteIncluded: includePrivate,
	}
	if !m.StartDate.IsZero() {
		v.StartDate = m.StartDate.Format(domain.DateLayout)
	}
	if m.EndDate != nil {
		v.EndDate = formatDatePtr(m.EndDate)
	}
	if includePrivate {
		v.PrivateNote = m.PrivateNote
	}
	return v
}

func frequencyText(s domain.Schedule, isPRN bool) string {
	if isPRN {
		if s.PRNMaxPerDay > 0 {
			return fmt.Sprintf("Sesuai kebutuhan (maks %d kali sehari)", s.PRNMaxPerDay)
		}
		return "Sesuai kebutuhan"
	}
	switch s.Pattern {
	case domain.PatternDaily:
		return fmt.Sprintf("%d× sehari", s.TimesPerDay)
	case domain.PatternInterval:
		return fmt.Sprintf("tiap %d jam", s.IntervalHours)
	case domain.PatternWeekly:
		return "mingguan (" + weekdayList(s.DaysOfWeek) + ")"
	case domain.PatternMonthlyCycle:
		if s.CyclePauseDays == 0 {
			return fmt.Sprintf("%d hari minum", s.CycleIntakeDays)
		}
		return fmt.Sprintf("%d hari minum, %d hari jeda", s.CycleIntakeDays, s.CyclePauseDays)
	}
	return ""
}

var weekdayShort = []struct {
	bit  int
	name string
}{
	{1, "Sen"}, {2, "Sel"}, {4, "Rab"}, {8, "Kam"}, {16, "Jum"}, {32, "Sab"}, {64, "Min"},
}

func weekdayList(mask int) string {
	if mask == 127 {
		return "setiap hari"
	}
	var names []string
	for _, d := range weekdayShort {
		if mask&d.bit != 0 {
			names = append(names, d.name)
		}
	}
	return strings.Join(names, ", ")
}

func timesText(s domain.Schedule) []string {
	out := []string{}
	for _, t := range s.Times {
		out = append(out, domain.FormatClock(t.Hour, t.Minute))
	}
	if s.Pattern == domain.PatternInterval && len(out) == 0 {
		if h, m, err := domain.ParseClock(s.StartTime); err == nil {
			out = append(out, domain.FormatClock(h, m))
		}
	}
	return out
}

// --- derived counts --------------------------------------------------------

func pct(r *float64) *int {
	if r == nil {
		return nil
	}
	n := int(math.Round(*r * 100))
	return &n
}

func dueDoses(s domain.AdherenceSummary) int {
	n := s.ScheduledDoses - s.PendingDoses
	if n < 0 {
		return 0
	}
	return n
}

func onTimeDoses(s domain.AdherenceSummary) int {
	n := s.TakenDoses - s.LateDoses
	if n < 0 {
		return 0
	}
	return n
}

func weeklyAdherence(slots []domain.Slot, logs []domain.Log, fromDay, toDay, now time.Time, loc *time.Location) []WeeklyAdherence {
	out := []WeeklyAdherence{}
	for start := fromDay; !start.After(toDay); start = start.AddDate(0, 0, 7) {
		end := start.AddDate(0, 0, 6)
		if end.After(toDay) {
			end = toDay
		}
		ws := time.Date(start.Year(), start.Month(), start.Day(), 0, 0, 0, 0, loc)
		we := time.Date(end.Year(), end.Month(), end.Day(), 23, 59, 59, 0, loc)
		sum := domain.Adherence(slots, logs, ws, we, now, loc)
		out = append(out, WeeklyAdherence{
			From: start.Format(domain.DateLayout),
			To:   end.Format(domain.DateLayout),
			Pct:  pct(sum.Ratio),
		})
	}
	return out
}

func missedHourCounts(slots []domain.Slot, latest map[string]domain.Log, now time.Time) []HourCount {
	counts := map[int]int{}
	for _, slot := range slots {
		key := domain.OccurrenceKey(slot)
		var l *domain.Log
		if v, ok := latest[key]; ok {
			l = &v
		}
		if domain.ClassifySlot(slot, l, 0, now) == domain.StateMissed {
			counts[slot.Hour]++
		}
	}
	out := make([]HourCount, 0, len(counts))
	for h, c := range counts {
		if c > 0 {
			out = append(out, HourCount{Hour: h, Count: c})
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Count != out[j].Count {
			return out[i].Count > out[j].Count
		}
		return out[i].Hour < out[j].Hour
	})
	return out
}

func topHours(counts []HourCount, n int) []HourCount {
	if n <= 0 || len(counts) == 0 {
		return []HourCount{}
	}
	if len(counts) > n {
		counts = counts[:n]
	}
	out := make([]HourCount, len(counts))
	copy(out, counts)
	return out
}

func countPRNTaken(medID string, logs []domain.Log, fromDay, toDay time.Time, loc *time.Location) int {
	seen := map[string]bool{}
	n := 0
	for _, l := range logs {
		if l.MedicationID != medID || l.DeletedAt != nil {
			continue
		}
		if l.Status != domain.StatusTaken && l.Status != domain.StatusLate {
			continue
		}
		// A non-PRN log has a schedule_time_id and can be keyed by occurrence
		// so a superseding row is not counted twice. PRN doses are unscheduled
		// and several may share a day, so each active row counts by id.
		id := l.ID
		if l.SlotDate != "" && l.ScheduleTimeID != "" {
			id = domain.OccurrenceKey(domain.Slot{
				MedicationID:   l.MedicationID,
				ScheduleTimeID: l.ScheduleTimeID,
				SlotDate:       l.SlotDate,
				Hour:           l.ScheduledHour,
				Minute:         l.ScheduledMinute,
			})
		}
		if seen[id] {
			continue
		}
		seen[id] = true
		d, ok := logDate(l, loc)
		if !ok || !inRange(d, fromDay, toDay) {
			continue
		}
		n++
	}
	return n
}

func logDate(l domain.Log, loc *time.Location) (time.Time, bool) {
	if l.SlotDate != "" {
		if t, err := time.Parse(domain.DateLayout, l.SlotDate); err == nil {
			return dateValue(t), true
		}
	}
	if l.TakenAt != nil {
		return localDay(*l.TakenAt, loc), true
	}
	if !l.CreatedAt.IsZero() {
		return localDay(l.CreatedAt, loc), true
	}
	return time.Time{}, false
}

func stockFor(medID string, txs []domain.StockTransaction) []domain.StockTransaction {
	var out []domain.StockTransaction
	for _, tx := range txs {
		if tx.MedicationID == medID {
			out = append(out, tx)
		}
	}
	return out
}

// --- date helpers ----------------------------------------------------------

func localDay(t time.Time, loc *time.Location) time.Time {
	t = t.In(loc)
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}

// dateValue treats t as a DATE (Y/M/D in its own location) without applying a
// timezone conversion that could change the calendar day.
func dateValue(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}

func inRange(day, fromDay, toDay time.Time) bool {
	return !day.Before(fromDay) && !day.After(toDay)
}

func formatDatePtr(t *time.Time) *string {
	if t == nil {
		return nil
	}
	s := t.Format(domain.DateLayout)
	return &s
}

func formatNoteDate(t time.Time, loc *time.Location) string {
	if t.IsZero() {
		return ""
	}
	return t.In(loc).Format(domain.DateLayout)
}

func ageYears(birth, now time.Time, loc *time.Location) int {
	// birth is a DATE: its Y/M/D is authoritative in its own location.
	n := now.In(loc)
	age := n.Year() - birth.Year()
	if n.Month() < birth.Month() || (n.Month() == birth.Month() && n.Day() < birth.Day()) {
		age--
	}
	if age < 0 {
		return 0
	}
	return age
}
