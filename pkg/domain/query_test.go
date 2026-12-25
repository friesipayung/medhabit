package domain

import (
	"testing"
	"time"
)

func TestMissedSlots(t *testing.T) {
	med := Medication{
		ID:        "med-1",
		StartDate: mustDate(t, "2026-12-01"),
		Schedule:  validDaily(),
	}
	med.Schedule.ToleranceMinutes = 30
	from := mustDate(t, "2026-12-01")
	to := mustDate(t, "2026-12-03")
	logs := []Log{{
		ID: "l1", MedicationID: "med-1", ScheduleTimeID: "t1", SlotDate: "2026-12-01",
		ScheduledHour: 8, ScheduledMinute: 0, Status: StatusTaken,
		TakenAt: newDate("2026-12-01 08:05"), CreatedAt: mustDate(t, "2026-12-01 08:05"),
	}}
	// At exact deadline now.After is false: not missed yet.
	got := MissedSlots(med, logs, from, to, mustDate(t, "2026-12-02 08:30"), testLoc)
	if len(got) != 0 {
		t.Fatalf("exact deadline should not be missed yet: %+v", got)
	}
	got = MissedSlots(med, logs, from, to, mustDate(t, "2026-12-02 08:31"), testLoc)
	if len(got) != 1 || got[0].SlotDate != "2026-12-02" {
		t.Fatalf("after deadline: %+v", got)
	}
	// Dec 1 has a log, so it never appears even though its deadline passed.
	// Dec 3 is still in the future at now=Dec2 08:31 and is skipped.
	// A soft-deleted log must not suppress a missed dose.
	logs[0].DeletedAt = newDate("2026-12-01 09:00")
	got = MissedSlots(med, logs, from, to, mustDate(t, "2026-12-01 08:31"), testLoc)
	if len(got) != 1 || got[0].SlotDate != "2026-12-01" {
		t.Fatalf("deleted log should expose missed: %+v", got)
	}
	// Nil loc falls back to schedule timezone; bad tz falls back to UTC.
	noLoc := med
	noLoc.Schedule.ScheduleTimezone = "Nowhere/Nope"
	if got := MissedSlots(noLoc, nil, mustDate(t, "2026-12-01 12:00"), mustDate(t, "2026-12-01 12:00"), mustDate(t, "2026-12-02"), nil); len(got) != 1 {
		t.Fatalf("bad tz fallback: %+v", got)
	}
}

func TestAdherenceByDay(t *testing.T) {
	sched := validDaily()
	sched.MedicationID = "m"
	start := mustDate(t, "2026-12-01")
	slots := Occurrences(sched, start, nil, start, mustDate(t, "2026-12-03"), testLoc)
	logs := []Log{{
		ID: "l1", MedicationID: "m", ScheduleTimeID: "t1", SlotDate: "2026-12-01",
		ScheduledHour: 8, Status: StatusTaken, CreatedAt: mustDate(t, "2026-12-01 08:01"),
	}}
	now := mustDate(t, "2026-12-03 12:00")
	days := AdherenceByDay(slots, logs, start, mustDate(t, "2026-12-03"), now, testLoc)
	if len(days) != 3 {
		t.Fatalf("want 3 days, got %d", len(days))
	}
	if days[0].Date != "2026-12-01" || days[0].TakenDoses != 1 || days[0].Ratio == nil || *days[0].Ratio != 1 {
		t.Fatalf("day 1: %+v", days[0])
	}
	if days[1].Date != "2026-12-02" || days[1].MissedDoses != 1 || days[1].Ratio == nil || *days[1].Ratio != 0 {
		t.Fatalf("day 2: %+v", days[1])
	}
	if days[2].Date != "2026-12-03" || days[2].MissedDoses != 1 {
		t.Fatalf("day 3: %+v", days[2])
	}
	if AdherenceByDay(slots, logs, mustDate(t, "2026-12-03"), start, now, testLoc) != nil {
		t.Fatal("reverse range should be nil")
	}
	// nil loc fallback
	if got := AdherenceByDay(slots, nil, start, start, now, nil); len(got) != 1 {
		t.Fatalf("nil loc: %+v", got)
	}
}

func TestDSTDailyAndInterval(t *testing.T) {
	ny, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Fatal(err)
	}
	nyDate := func(y int, m time.Month, d int) time.Time {
		return time.Date(y, m, d, 12, 0, 0, 0, ny)
	}
	// Spring forward: 2027-03-14 in New York. A daily 07:00 dose stays 07:00
	// local, not shifted by the 23-hour day.
	sched := validDaily()
	sched.ScheduleTimezone = "America/New_York"
	sched.MedicationID = "dst"
	slots := Occurrences(sched, nyDate(2027, 3, 13), nil, nyDate(2027, 3, 13), nyDate(2027, 3, 15), ny)
	if len(slots) != 3 {
		t.Fatalf("daily across DST: %d", len(slots))
	}
	if got := slots[1].ScheduledAt.Format("2006-01-02 15:04 -0700"); got != "2027-03-14 08:00 -0400" {
		t.Fatalf("daily DST time: %s", got)
	}
	// Interval uses elapsed time; an 8-hour cadence crossing spring-forward
	// advances wall clock by 7 hours and still yields exactly 3/day.
	isched := validDaily()
	isched.Pattern = PatternInterval
	isched.IntervalHours = 8
	isched.StartTime = "06:00"
	isched.Times = []TimeSpec{{ID: "a", Hour: 6, Label: LabelMorning}}
	islots := Occurrences(isched, nyDate(2027, 3, 13), nil, nyDate(2027, 3, 13), nyDate(2027, 3, 14), ny)
	if len(islots) != 6 {
		t.Fatalf("interval across DST: want 6 slots, got %d (%v)", len(islots), slotTimes(islots))
	}
	// Last pre-DST slot is Mar 14 22:00 EST; adding 8 elapsed hours crosses
	// the skipped 02:00 hour, so the next wall clock is 07:00 EDT. Local clock
	// labels after the jump are shifted by the DST offset, never duplicated.
	if islots[3].SlotDate != "2027-03-14" || islots[3].Hour != 7 {
		t.Fatalf("DST interval sequence: %v", slotTimes(islots))
	}
}

func slotTimes(slots []Slot) []string {
	out := make([]string, len(slots))
	for i, s := range slots {
		out[i] = s.ScheduledAt.Format("2006-01-02 15:04")
	}
	return out
}
