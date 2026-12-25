package report

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/shopspring/decimal"

	"github.com/friesipayung/medhabit/pkg/domain"
)

var loc = mustLoc("Asia/Jakarta")

func mustLoc(name string) *time.Location {
	l, err := time.LoadLocation(name)
	if err != nil {
		panic(err)
	}
	return l
}

func day(s string) time.Time {
	t, err := time.ParseInLocation("2006-01-02 15:04", s, loc)
	if err == nil {
		return t
	}
	t, err = time.ParseInLocation(domain.DateLayout, s, loc)
	if err != nil {
		panic(err)
	}
	return t
}

func dayPtr(s string) *time.Time { t := day(s); return &t }

func schedDaily(hour int, id string) domain.Schedule {
	return domain.Schedule{
		Pattern:          domain.PatternDaily,
		ScheduleTimezone: "Asia/Jakarta",
		ToleranceMinutes: 30,
		StartTime:        domain.FormatClock(hour, 0),
		TimesPerDay:      1,
		Times: []domain.TimeSpec{{
			ID: id, Hour: hour, Minute: 0, Label: domain.LabelMorning,
		}},
	}
}

func med(id, name string, hour int, unit string, threshold int) Medication {
	return Medication{
		ID:                 id,
		Name:               name,
		DoseValue:          "1",
		DoseUnit:           "tablet",
		Schedule:           schedDaily(hour, "t-"+id),
		StartDate:          day("2026-12-01"),
		StockUnit:          unit,
		RefillThresholdQty: decimal.NewFromInt(int64(threshold)),
	}
}

func logFor(medID string, hour, minute int, slotDate string, status domain.LogStatus, created, taken string) domain.Log {
	l := domain.Log{
		ID:              "l-" + medID + "-" + slotDate + "-" + string(status),
		MedicationID:    medID,
		ScheduleTimeID:  "t-" + medID,
		SlotDate:        slotDate,
		ScheduledHour:   hour,
		ScheduledMinute: minute,
		Status:          status,
		CreatedAt:       day(created),
	}
	if taken != "" {
		t := day(taken)
		l.TakenAt = &t
	}
	return l
}

func TestBuildReportFull(t *testing.T) {
	patient := Patient{
		ID: "pat-1", DisplayName: "Surya", BirthDate: dayPtr("1960-05-01"), Sex: "male",
	}
	A := med("A", "Amlodipine", 8, "tablet", 5)
	A.PrivateNote = "rahasia"
	B := med("B", "Captopril", 20, "tablet", 10)
	C := Medication{
		ID: "C", Name: "Paracetamol", IsPRN: true, StartDate: day("2026-12-01"),
		Schedule: domain.Schedule{
			Pattern: domain.PatternPRN, ScheduleTimezone: "Asia/Jakarta",
			PRNMaxPerDay: 3, StartTime: "00:00",
		},
	}
	D := med("D", "Furosemide", 7, "tablet", 5)
	D.EndDate = dayPtr("2026-12-20")
	E := med("E", "Old", 7, "tablet", 5)
	E.EndDate = dayPtr("2026-11-30")
	F := med("F", "Future", 7, "tablet", 5)
	F.StartDate = day("2026-12-30")
	G := med("G", "ArchivedEarly", 7, "tablet", 5)
	G.Status = "archived"
	G.ArchivedAt = dayPtr("2026-11-01")

	logs := []domain.Log{
		func() domain.Log {
			l := logFor("A", 8, 0, "2026-12-17", domain.StatusSkipped, "2026-12-17 08:02", "")
			l.ID = "a-old"
			return l
		}(),
		func() domain.Log {
			l := logFor("A", 8, 0, "2026-12-17", domain.StatusTaken, "2026-12-17 08:05", "2026-12-17 08:05")
			l.ID = "a-new"
			return l
		}(),
		logFor("A", 8, 0, "2026-12-18", domain.StatusLate, "2026-12-18 10:00", "2026-12-18 10:00"),
		logFor("A", 8, 0, "2026-12-19", domain.StatusSkipped, "2026-12-19 08:01", ""),
		logFor("B", 20, 0, "2026-12-17", domain.StatusTaken, "2026-12-17 20:00", "2026-12-17 20:00"),
		logFor("D", 7, 0, "2026-12-20", domain.StatusTaken, "2026-12-20 07:01", "2026-12-20 07:01"),
		{ID: "prn1", MedicationID: "C", SlotDate: "2026-12-17", Status: domain.StatusTaken, CreatedAt: day("2026-12-17 10:00")},
		{ID: "prn2", MedicationID: "C", SlotDate: "2026-12-17", Status: domain.StatusTaken, CreatedAt: day("2026-12-17 15:00")},
		{ID: "prn3", MedicationID: "C", SlotDate: "2026-12-18", Status: domain.StatusSkipped, CreatedAt: day("2026-12-18 10:00")},
		{ID: "prn4", MedicationID: "C", SlotDate: "2026-12-19", Status: domain.StatusLate, CreatedAt: day("2026-12-19 10:00"), TakenAt: dayPtr("2026-12-19 10:00")},
		func() domain.Log {
			l := domain.Log{ID: "prn-del", MedicationID: "C", SlotDate: "2026-12-20", Status: domain.StatusTaken}
			d := day("2026-12-20 01:00")
			l.DeletedAt = &d
			return l
		}(),
		{ID: "prn-out", MedicationID: "C", SlotDate: "2026-12-24", Status: domain.StatusTaken, CreatedAt: day("2026-12-24 10:00")},
	}
	notes := []Note{
		{ID: "n2", Date: day("2026-12-20 09:00"), Kind: "side_effect", Text: "pusing", Author: "Pasien", AuthorKind: "self"},
		{ID: "n1", Date: day("2026-12-18 09:00"), Kind: "question", Text: "boleh diminum malam?", Author: "Ibu Sari", AuthorKind: "caregiver"},
		{ID: "n3", Date: day("2026-12-24 09:00"), Kind: "other", Text: "di luar periode", Author: "Pasien", AuthorKind: "self"},
	}
	stock := []domain.StockTransaction{
		{ID: "s1", MedicationID: "A", Kind: domain.StockRestock, Delta: decimal.NewFromInt(10)},
		{ID: "s2", MedicationID: "A", Kind: domain.StockDose, Delta: decimal.NewFromInt(-2)},
		{ID: "s3", MedicationID: "B", Kind: domain.StockRestock, Delta: decimal.NewFromInt(3)},
		{ID: "s4", MedicationID: "D", Kind: domain.StockRestock, Delta: decimal.NewFromInt(100)},
	}

	in := BuildInput{
		Patient: patient, Meds: []Medication{A, B, C, D, E, F, G},
		Logs: logs, Notes: notes, Stock: stock,
		From: day("2026-12-17"), To: day("2026-12-23"),
		Loc: loc, Now: day("2026-12-23 10:00"),
		IncludePatientNotes: true, GeneratedBy: "Pasien", ActorID: "actor-1",
		GeneratedLocally: true,
	}
	r := BuildReport(in)

	if r.Patient.DisplayName != "Surya" || r.Patient.AgeYears != 66 || r.Patient.BirthDate != "1960-05-01" {
		t.Fatalf("patient: %+v", r.Patient)
	}
	if r.Period.From != "2026-12-17" || r.Period.To != "2026-12-23" || r.Period.Days != 7 || r.Period.Timezone != "Asia/Jakarta" {
		t.Fatalf("period: %+v", r.Period)
	}
	if r.Generated.By != "Pasien" || r.Generated.ActorID != "actor-1" || r.Generated.At == "" {
		t.Fatalf("generated: %+v", r.Generated)
	}

	// Active first (A, B, C), stopped (D); E/F/G excluded.
	if len(r.Medications) != 4 {
		t.Fatalf("medications: %+v", r.Medications)
	}
	gotIDs := []string{r.Medications[0].ID, r.Medications[1].ID, r.Medications[2].ID, r.Medications[3].ID}
	wantIDs := []string{"A", "B", "C", "D"}
	for i := range wantIDs {
		if gotIDs[i] != wantIDs[i] {
			t.Fatalf("med order: got %v want %v", gotIDs, wantIDs)
		}
	}
	if r.Medications[3].Status != "stopped" || r.Medications[3].EndDate == nil || *r.Medications[3].EndDate != "2026-12-20" {
		t.Fatalf("stopped med view: %+v", r.Medications[3])
	}
	if r.Medications[0].PrivateNote != "" || r.Medications[0].PrivateNoteIncluded {
		t.Fatalf("private note leaked when unchecked: %+v", r.Medications[0])
	}
	if r.Medications[2].FrequencyText != "Sesuai kebutuhan (maks 3 kali sehari)" || !r.Medications[2].IsPRN {
		t.Fatalf("prn view: %+v", r.Medications[2])
	}

	// Summary: scheduled due excludes pending; total due 17, taken 4, late 1,
	// skipped 1, missed 12, ratio 4/17 -> 24%.
	if r.Summary.AdherencePct == nil || *r.Summary.AdherencePct != 24 {
		t.Fatalf("adherence pct: %v", r.Summary.AdherencePct)
	}
	if r.Summary.Scheduled != 17 || r.Summary.TakenOnTime != 3 || r.Summary.TakenLate != 1 ||
		r.Summary.Skipped != 1 || r.Summary.Missed != 12 || r.Summary.PRNTaken != 3 {
		t.Fatalf("summary: %+v", r.Summary)
	}
	if len(r.Summary.WeeklyAdherence) != 1 || r.Summary.WeeklyAdherence[0].Pct == nil || *r.Summary.WeeklyAdherence[0].Pct != 24 {
		t.Fatalf("weekly: %+v", r.Summary.WeeklyAdherence)
	}
	wantHours := []HourCount{{Hour: 20, Count: 5}, {Hour: 8, Count: 4}, {Hour: 7, Count: 3}}
	if len(r.Summary.MostMissedHours) != 3 {
		t.Fatalf("most missed hours: %+v", r.Summary.MostMissedHours)
	}
	for i, w := range wantHours {
		if r.Summary.MostMissedHours[i] != w {
			t.Fatalf("most missed hours[%d]: %+v want %+v", i, r.Summary.MostMissedHours[i], w)
		}
	}

	// Per medication.
	if len(r.AdherenceByMedication) != 4 {
		t.Fatalf("adherence rows: %+v", r.AdherenceByMedication)
	}
	a := r.AdherenceByMedication[0]
	if a.MedicationID != "A" || a.Pct == nil || *a.Pct != 29 || a.Scheduled != 7 ||
		a.TakenOnTime != 1 || a.TakenLate != 1 || a.Skipped != 1 || a.Missed != 4 {
		t.Fatalf("A row: %+v", a)
	}
	if len(a.WorstHours) != 1 || a.WorstHours[0] != (HourCount{Hour: 8, Count: 4}) {
		t.Fatalf("A worst hours: %+v", a.WorstHours)
	}
	b := r.AdherenceByMedication[1]
	if b.MedicationID != "B" || b.Pct == nil || *b.Pct != 17 || b.Scheduled != 6 ||
		b.TakenOnTime != 1 || b.Missed != 5 {
		t.Fatalf("B row: %+v", b)
	}
	c := r.AdherenceByMedication[2]
	if !c.IsPRN || c.PRNTaken != 3 || c.Pct != nil || c.Scheduled != 0 {
		t.Fatalf("C row: %+v", c)
	}
	d := r.AdherenceByMedication[3]
	if d.MedicationID != "D" || d.Pct == nil || *d.Pct != 25 || d.Scheduled != 4 || d.Missed != 3 {
		t.Fatalf("D row: %+v", d)
	}

	// Stopped list only D.
	if len(r.StoppedMedications) != 1 || r.StoppedMedications[0].ID != "D" ||
		r.StoppedMedications[0].EndDate == nil || *r.StoppedMedications[0].EndDate != "2026-12-20" ||
		r.StoppedMedications[0].Reason != "dihentikan" {
		t.Fatalf("stopped: %+v", r.StoppedMedications)
	}

	// Notes filtered to period and sorted.
	if len(r.Notes) != 2 || r.Notes[0].ID != "n1" || r.Notes[1].ID != "n2" {
		t.Fatalf("notes: %+v", r.Notes)
	}
	if r.Notes[1].Text != "pusing" || r.Notes[1].Kind != "side_effect" || r.Notes[0].AuthorKind != "caregiver" {
		t.Fatalf("note content: %+v", r.Notes)
	}

	// Stock active only; A balance 8 threshold 5 no refill; B 3 <= 10 refill.
	if len(r.Stock) != 2 {
		t.Fatalf("stock: %+v", r.Stock)
	}
	if r.Stock[0].MedicationID != "A" || r.Stock[0].CurrentQty != "8" || r.Stock[0].ThresholdQty != "5" || r.Stock[0].RefillNeeded {
		t.Fatalf("A stock: %+v", r.Stock[0])
	}
	if r.Stock[1].MedicationID != "B" || r.Stock[1].CurrentQty != "3" || !r.Stock[1].RefillNeeded || r.Stock[1].Unit != "tablet" {
		t.Fatalf("B stock: %+v", r.Stock[1])
	}
	if r.Privacy.IncludesPatientNotes != true || r.Privacy.IncludesPrivateMedNotes != false || r.Privacy.GeneratedLocally != true {
		t.Fatalf("privacy: %+v", r.Privacy)
	}

	// Private note option must be explicit.
	r2 := BuildReport(withPrivate(in))
	foundPrivate := false
	for _, m := range r2.Medications {
		if m.ID == "A" {
			foundPrivate = m.PrivateNoteIncluded && m.PrivateNote == "rahasia"
		}
	}
	if !foundPrivate || !r2.Privacy.IncludesPrivateMedNotes {
		t.Fatalf("private note with flag: %+v", r2.Medications)
	}
	raw, _ := json.Marshal(r)
	if strings.Contains(string(raw), `"private_note":`) {
		t.Fatalf("private_note key leaked in JSON: %s", raw)
	}
	raw2, _ := json.Marshal(r2)
	if !strings.Contains(string(raw2), `"private_note":"rahasia"`) {
		t.Fatalf("private note missing from JSON: %s", raw2)
	}

	// Unchecked patient notes are omitted.
	r3 := BuildReport(withNotesOff(in))
	if len(r3.Notes) != 0 || r3.Privacy.IncludesPatientNotes {
		t.Fatalf("notes off: %+v %+v", r3.Notes, r3.Privacy)
	}
}

func withPrivate(in BuildInput) BuildInput {
	in.IncludePrivateMedNotes = true
	return in
}

func withNotesOff(in BuildInput) BuildInput {
	in.IncludePatientNotes = false
	return in
}

func TestBuildReportPendingOnlyAndInvalidRange(t *testing.T) {
	medA := med("A", "Amlodipine", 8, "tablet", 5)
	medA.StartDate = day("2026-12-01")
	in := BuildInput{
		Patient: Patient{ID: "p", DisplayName: "P"},
		Meds:    []Medication{medA}, From: day("2026-12-24"), To: day("2026-12-30"),
		Loc: loc, Now: day("2026-12-23 12:00"),
	}
	r := BuildReport(in)
	if r.Summary.Scheduled != 0 || r.Summary.AdherencePct != nil || r.Summary.Missed != 0 {
		t.Fatalf("future summary: %+v", r.Summary)
	}
	if len(r.Summary.WeeklyAdherence) != 1 || r.Summary.WeeklyAdherence[0].Pct != nil {
		t.Fatalf("future weekly: %+v", r.Summary.WeeklyAdherence)
	}
	if len(r.AdherenceByMedication) != 1 || r.AdherenceByMedication[0].Scheduled != 0 || r.AdherenceByMedication[0].Pct != nil {
		t.Fatalf("future per med: %+v", r.AdherenceByMedication)
	}

	// Two weeks of missed doses: 0% not nil, two weekly rows.
	in2 := in
	in2.From = day("2026-12-10")
	in2.To = day("2026-12-23")
	in2.Now = day("2026-12-24")
	r2 := BuildReport(in2)
	if r2.Summary.AdherencePct == nil || *r2.Summary.AdherencePct != 0 || r2.Summary.Missed != 14 {
		t.Fatalf("all missed summary: %+v", r2.Summary)
	}
	if len(r2.Summary.WeeklyAdherence) != 2 {
		t.Fatalf("two weeks: %+v", r2.Summary.WeeklyAdherence)
	}
	for _, w := range r2.Summary.WeeklyAdherence {
		if w.Pct == nil || *w.Pct != 0 {
			t.Fatalf("weekly pct: %+v", w)
		}
	}
	if len(r2.Summary.MostMissedHours) != 1 || r2.Summary.MostMissedHours[0].Hour != 8 || r2.Summary.MostMissedHours[0].Count != 14 {
		t.Fatalf("missed hours: %+v", r2.Summary.MostMissedHours)
	}

	// No logs and no slots at all.
	r3 := BuildReport(BuildInput{
		Patient: Patient{ID: "p", DisplayName: "P"},
		From:    day("2026-12-24"), To: day("2026-12-23"), Loc: loc, Now: day("2026-12-24"),
	})
	if r3.Period.Days != 0 || r3.Summary.AdherencePct != nil {
		t.Fatalf("invalid range: %+v %+v", r3.Period, r3.Summary)
	}
	raw, _ := json.Marshal(r3)
	for _, want := range []string{`"medications":[]`, `"notes":[]`, `"stock":[]`, `"adherence_by_medication":[]`, `"weekly_adherence":[]`, `"most_missed_hours":[]`} {
		if !strings.Contains(string(raw), want) {
			t.Fatalf("missing empty array %s in %s", want, raw)
		}
	}
}

func TestBuildReportMedicationStatesAndFrequency(t *testing.T) {
	periodFrom, periodTo := day("2026-12-17"), day("2026-12-23")
	mk := func(id string, mod func(*Medication)) Medication {
		m := med(id, id, 8, "tablet", 5)
		mod(&m)
		return m
	}
	meds := []Medication{
		mk("ended_before", func(m *Medication) { m.EndDate = dayPtr("2026-12-16") }),
		mk("ends_after", func(m *Medication) { m.EndDate = dayPtr("2026-12-25") }),
		mk("starts_after", func(m *Medication) { m.StartDate = day("2026-12-24") }),
		mk("archived_in", func(m *Medication) { m.Status = "archived"; m.ArchivedAt = dayPtr("2026-12-20 10:00") }),
		mk("archived_nodate", func(m *Medication) { m.Status = "archived" }),
		mk("stopped_nodate", func(m *Medication) { m.Status = "stopped" }),
		mk("archived_before", func(m *Medication) { m.Status = "archived"; m.ArchivedAt = dayPtr("2026-12-01") }),
		mk("ends_on_from", func(m *Medication) { m.EndDate = dayPtr("2026-12-17") }),
	}
	r := BuildReport(BuildInput{Patient: Patient{ID: "p"}, Meds: meds, From: periodFrom, To: periodTo, Loc: loc, Now: day("2026-12-23 12:00")})
	present := map[string]MedicationView{}
	for _, v := range r.Medications {
		present[v.ID] = v
	}
	for _, excluded := range []string{"ended_before", "starts_after", "archived_before"} {
		if _, ok := present[excluded]; ok {
			t.Fatalf("%s should be excluded: %+v", excluded, present)
		}
	}
	if present["ends_after"].Status != "active" || present["ends_after"].EndDate == nil || *present["ends_after"].EndDate != "2026-12-25" {
		t.Fatalf("ends_after: %+v", present["ends_after"])
	}
	if present["archived_in"].Status != "stopped" {
		t.Fatalf("archived_in: %+v", present["archived_in"])
	}
	if present["archived_nodate"].Status != "stopped" || present["stopped_nodate"].Status != "stopped" || present["ends_on_from"].Status != "stopped" {
		t.Fatalf("stopped views: %+v", present)
	}
	stopped := map[string]StoppedMedication{}
	for _, s := range r.StoppedMedications {
		stopped[s.ID] = s
	}
	if stopped["archived_in"].EndDate == nil || *stopped["archived_in"].EndDate != "2026-12-20" || stopped["archived_in"].Reason != "diarsipkan" {
		t.Fatalf("archived_in stopped: %+v", stopped["archived_in"])
	}
	if stopped["archived_nodate"].EndDate != nil || stopped["archived_nodate"].Reason != "diarsipkan" {
		t.Fatalf("archived_nodate stopped: %+v", stopped["archived_nodate"])
	}
	if stopped["stopped_nodate"].EndDate != nil || stopped["stopped_nodate"].Reason != "dihentikan" {
		t.Fatalf("stopped_nodate stopped: %+v", stopped["stopped_nodate"])
	}
	if stopped["ends_on_from"].Reason != "dihentikan" {
		t.Fatalf("ends_on_from stopped: %+v", stopped["ends_on_from"])
	}
	if _, ok := stopped["ends_after"]; ok {
		t.Fatalf("ends_after must not be in stopped list")
	}

	// Frequency and times formatting across patterns.
	base := med("x", "X", 0, "tablet", 0)
	w := base
	w.Schedule = schedDaily(0, "w")
	w.Schedule.Pattern = domain.PatternDaily
	w.Schedule.TimesPerDay = 2
	w.Schedule.Times = []domain.TimeSpec{{ID: "a", Hour: 8, Label: domain.LabelMorning}, {ID: "b", Hour: 20, Label: domain.LabelEvening}}
	v := buildMedicationView(w, w.Schedule, medicationState{include: true}, false, false)
	if v.FrequencyText != "2× sehari" || len(v.TimesText) != 2 || v.TimesText[0] != "08:00" || v.TimesText[1] != "20:00" {
		t.Fatalf("daily view: %+v", v)
	}
	weekly := base
	weekly.Schedule.Pattern = domain.PatternWeekly
	weekly.Schedule.DaysOfWeek = 1 | 4 | 16
	weekly.Schedule.Times = []domain.TimeSpec{{ID: "a", Hour: 9, Label: domain.LabelMorning}}
	if got := frequencyText(weekly.Schedule, false); got != "mingguan (Sen, Rab, Jum)" {
		t.Fatalf("weekly freq: %s", got)
	}
	weekly.Schedule.DaysOfWeek = 127
	if got := frequencyText(weekly.Schedule, false); got != "mingguan (setiap hari)" {
		t.Fatalf("weekly all freq: %s", got)
	}
	weekly.Schedule.DaysOfWeek = 0
	if got := frequencyText(weekly.Schedule, false); got != "mingguan ()" {
		t.Fatalf("weekly empty freq: %s", got)
	}
	interval := base
	interval.Schedule.Pattern = domain.PatternInterval
	interval.Schedule.IntervalHours = 8
	interval.Schedule.StartTime = "06:00"
	interval.Schedule.Times = nil
	if got := frequencyText(interval.Schedule, false); got != "tiap 8 jam" {
		t.Fatalf("interval freq: %s", got)
	}
	if times := timesText(interval.Schedule); len(times) != 1 || times[0] != "06:00" {
		t.Fatalf("interval times fallback: %v", times)
	}
	interval.Schedule.StartTime = "not-a-time"
	if times := timesText(interval.Schedule); len(times) != 0 {
		t.Fatalf("invalid interval anchor times: %v", times)
	}
	monthly := base
	monthly.Schedule.Pattern = domain.PatternMonthlyCycle
	monthly.Schedule.CycleIntakeDays = 10
	monthly.Schedule.CyclePauseDays = 5
	monthly.Schedule.Times = []domain.TimeSpec{{Hour: 7, Label: domain.LabelMorning}}
	if got := frequencyText(monthly.Schedule, false); got != "10 hari minum, 5 hari jeda" {
		t.Fatalf("monthly freq: %s", got)
	}
	monthly.Schedule.CyclePauseDays = 0
	if got := frequencyText(monthly.Schedule, false); got != "10 hari minum" {
		t.Fatalf("monthly no-pause freq: %s", got)
	}
	prn := base
	prn.Schedule.Pattern = domain.PatternPRN
	prn.Schedule.PRNMaxPerDay = 0
	if got := frequencyText(prn.Schedule, true); got != "Sesuai kebutuhan" {
		t.Fatalf("prn unlimited freq: %s", got)
	}
	if got := frequencyText(base.Schedule, false); got != "1× sehari" {
		t.Fatalf("daily one freq: %s", got)
	}
	unknown := base
	unknown.Schedule.Pattern = ""
	if got := frequencyText(unknown.Schedule, false); got != "" {
		t.Fatalf("unknown freq: %s", got)
	}
}

func TestAgeAndTimezoneBoundaries(t *testing.T) {
	birth := day("1960-12-31")
	// Before the birthday in 2026: still 65.
	r := BuildReport(BuildInput{
		Patient: Patient{ID: "p", BirthDate: &birth},
		From:    day("2026-12-23"), To: day("2026-12-23"), Loc: loc, Now: day("2026-12-23 10:00"),
	})
	if r.Patient.AgeYears != 65 || r.Patient.BirthDate != "1960-12-31" {
		t.Fatalf("age before birthday: %+v", r.Patient)
	}
	// After the birthday: 66.
	r = BuildReport(BuildInput{
		Patient: Patient{ID: "p", BirthDate: &birth},
		From:    day("2026-12-31"), To: day("2026-12-31"), Loc: loc, Now: day("2026-12-31 00:01"),
	})
	if r.Patient.AgeYears != 66 {
		t.Fatalf("age on birthday: %+v", r.Patient)
	}
	if ageYears(birth, day("1959-12-31"), loc) != 0 {
		t.Fatal("negative age should clamp to zero")
	}

	// A dose exactly at scheduled time is pending (not missed) and excluded
	// from due denominator; one minute later it is due+missed.
	midnight := med("M", "Malam", 0, "tablet", 0)
	in := BuildInput{
		Patient: Patient{ID: "p"}, Meds: []Medication{midnight},
		From: day("2026-12-23"), To: day("2026-12-23"), Loc: loc, Now: day("2026-12-23 00:00"),
	}
	r = BuildReport(in)
	if r.Summary.Scheduled != 0 || r.Summary.AdherencePct != nil {
		t.Fatalf("exact scheduled time should be pending: %+v", r.Summary)
	}
	in.Now = day("2026-12-23 00:01")
	r = BuildReport(in)
	if r.Summary.Scheduled != 1 || r.Summary.Missed != 1 || r.Summary.AdherencePct == nil || *r.Summary.AdherencePct != 0 {
		t.Fatalf("after midnight: %+v", r.Summary)
	}
}

func TestReportNoteAndLogDateFallbacks(t *testing.T) {
	// Notes with zero dates are included and sorted before dated notes.
	notes := []Note{
		{ID: "z", Date: time.Time{}, Kind: "other", Text: "tanpa tanggal"},
		{ID: "a", Date: day("2026-12-18"), Kind: "question", Text: "q"},
	}
	r := BuildReport(BuildInput{
		Patient: Patient{ID: "p"}, From: day("2026-12-17"), To: day("2026-12-23"),
		Loc: loc, Now: day("2026-12-23"), Notes: notes, IncludePatientNotes: true,
	})
	if len(r.Notes) != 2 || r.Notes[0].ID != "z" || r.Notes[0].Date != "" || r.Notes[1].ID != "a" {
		t.Fatalf("zero-date note sorting: %+v", r.Notes)
	}

	// PRN count falls back to TakenAt then CreatedAt; logs without any date
	// are ignored.
	prn := Medication{
		ID: "P", Name: "PRN", StartDate: day("2026-12-01"),
		Schedule: domain.Schedule{Pattern: domain.PatternPRN, ScheduleTimezone: "Asia/Jakarta"},
	}
	logs := []domain.Log{
		{ID: "takenat", MedicationID: "P", Status: domain.StatusTaken, TakenAt: dayPtr("2026-12-18 10:00")},
		{ID: "createdat", MedicationID: "P", Status: domain.StatusLate, CreatedAt: day("2026-12-19 10:00")},
		{ID: "nodate", MedicationID: "P", Status: domain.StatusTaken},
		{ID: "out", MedicationID: "P", Status: domain.StatusTaken, SlotDate: "2026-12-24"},
		{ID: "delete", MedicationID: "P", Status: domain.StatusTaken, SlotDate: "2026-12-18", DeletedAt: dayPtr("2026-12-18 11:00")},
	}
	r = BuildReport(BuildInput{
		Patient: Patient{ID: "p"}, Meds: []Medication{prn}, Logs: logs,
		From: day("2026-12-17"), To: day("2026-12-23"), Loc: loc, Now: day("2026-12-23 12:00"),
	})
	if r.Summary.PRNTaken != 2 || len(r.AdherenceByMedication) != 1 || r.AdherenceByMedication[0].PRNTaken != 2 {
		t.Fatalf("prn fallback counts: %+v %+v", r.Summary, r.AdherenceByMedication)
	}
	// logDate edge cases
	if _, ok := logDate(domain.Log{ID: "none"}, loc); ok {
		t.Fatal("log without any date should not resolve")
	}
	if d, ok := logDate(domain.Log{SlotDate: "bad-date", TakenAt: dayPtr("2026-12-18 10:00")}, loc); !ok || d.Format(domain.DateLayout) != "2026-12-18" {
		t.Fatalf("bad SlotDate fallback: %v %v", d, ok)
	}
}

func TestReportWorstHoursTopAndPRNScheduled(t *testing.T) {
	// topHours handles n<=0/empty; more than 3 hour groups truncates.
	if got := topHours(nil, 3); len(got) != 0 {
		t.Fatalf("nil topHours: %v", got)
	}
	if got := topHours([]HourCount{{Hour: 1, Count: 2}}, 0); len(got) != 0 {
		t.Fatalf("zero n: %v", got)
	}
	four := []HourCount{{Hour: 4, Count: 4}, {Hour: 2, Count: 3}, {Hour: 3, Count: 2}, {Hour: 1, Count: 1}, {Hour: 1, Count: 1}}
	got := topHours(four, 3)
	if len(got) != 3 || got[0].Hour != 4 || got[1].Hour != 2 || got[2].Hour != 3 {
		t.Fatalf("topHours: %v", got)
	}
	// A schedule whose pattern is PRN but IsPRN flag is false still behaves
	// as PRN (no scheduled occurrences, counted from logs).
	m := Medication{
		ID: "schedprn", Name: "SchedPRN", StartDate: day("2026-12-01"), IsPRN: false,
		Schedule: domain.Schedule{
			Pattern: domain.PatternPRN, ScheduleTimezone: "Asia/Jakarta", PRNMaxPerDay: 2,
		},
	}
	r := BuildReport(BuildInput{
		Patient: Patient{ID: "p"}, Meds: []Medication{m},
		Logs: []domain.Log{{ID: "one", MedicationID: "schedprn", Status: domain.StatusTaken, SlotDate: "2026-12-18"}},
		From: day("2026-12-17"), To: day("2026-12-23"), Loc: loc, Now: day("2026-12-23 12:00"),
	})
	if len(r.Medications) != 1 || !r.Medications[0].IsPRN || r.Summary.PRNTaken != 1 {
		t.Fatalf("schedule pattern PRN: %+v %+v", r.Medications, r.Summary)
	}
	if r.Summary.AdherencePct != nil {
		t.Fatalf("PRN alone has no adherence pct: %v", r.Summary.AdherencePct)
	}
}
