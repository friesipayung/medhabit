package domain

import (
	"reflect"
	"testing"
	"time"
)

func TestOccurrencesDailyAndWeekdayOverride(t *testing.T) {
	sched := validDaily()
	sched.MedicationID = "med-1"
	sched.TimesPerDay = 2
	sched.Times = []TimeSpec{
		{ID: "weekday-morning", Hour: 7, Label: LabelMorning, Weekdays: 31, SortOrder: 1},
		{ID: "every-evening", Hour: 20, Label: LabelEvening, SortOrder: 2},
	}
	// Mon 2026-12-21 through Sun 2026-12-27.
	from := mustDate(t, "2026-12-21")
	to := mustDate(t, "2026-12-27")
	start := mustDate(t, "2026-12-21")

	slots := Occurrences(sched, start, nil, from, to, testLoc)
	if len(slots) != 5+7 {
		t.Fatalf("want 12 slots, got %d", len(slots))
	}
	if slots[0].SlotDate != "2026-12-21" || slots[0].Hour != 7 || slots[0].Minute != 0 {
		t.Fatalf("first slot unexpected: %+v", slots[0])
	}
	if slots[0].MedicationID != "med-1" || slots[0].ScheduleTimeID != "weekday-morning" {
		t.Fatalf("slot identity unexpected: %+v", slots[0])
	}
	if slots[0].ScheduledAt.Location() != testLoc {
		t.Fatalf("slot timezone should be Jakarta, got %v", slots[0].ScheduledAt.Location())
	}
	if got := OccurrenceKey(slots[0]); got != "med-1|weekday-morning|2026-12-21|07|00" {
		t.Fatalf("occurrence key: %s", got)
	}
	// Saturday only has the evening time.
	for _, s := range slots {
		if s.SlotDate == "2026-12-26" && s.ScheduleTimeID != "every-evening" {
			t.Fatalf("weekday override leaked into Saturday: %+v", s)
		}
	}
}

func TestOccurrencesWeekly(t *testing.T) {
	sched := validDaily()
	sched.Pattern = PatternWeekly
	sched.DaysOfWeek = 1 | 4 | 16 // Mon, Wed, Fri
	slots := Occurrences(sched, mustDate(t, "2026-12-21"), nil, mustDate(t, "2026-12-21"), mustDate(t, "2026-12-27"), testLoc)
	got := slotDates(slots)
	want := []string{"2026-12-21", "2026-12-23", "2026-12-25"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("weekly dates: got %v want %v", got, want)
	}

	// Per-time weekday mask can only further restrict a weekly schedule.
	sched.Times[0].Weekdays = 1
	slots = Occurrences(sched, mustDate(t, "2026-12-21"), nil, mustDate(t, "2026-12-21"), mustDate(t, "2026-12-27"), testLoc)
	if len(slots) != 1 || slots[0].SlotDate != "2026-12-21" {
		t.Fatalf("weekly + time mask: %+v", slots)
	}
	sched.Times[0].Weekdays = 0
	slots = Occurrences(sched, mustDate(t, "2026-12-21"), nil, mustDate(t, "2026-12-21"), mustDate(t, "2026-12-27"), testLoc)
	if len(slots) != 3 {
		t.Fatalf("zero mask means every day: %d", len(slots))
	}
}

func TestOccurrencesInterval(t *testing.T) {
	sched := validDaily()
	sched.Pattern = PatternInterval
	sched.IntervalHours = 8
	sched.IntervalMinHours = 4
	sched.StartTime = "06:00"
	sched.Times = []TimeSpec{{ID: "anchor", Hour: 6, Label: LabelMorning}}

	start := mustDate(t, "2026-12-21")
	slots := Occurrences(sched, start, nil, start, mustDate(t, "2026-12-23"), testLoc)
	if len(slots) != 9 { // 06 14 22 each of 3 days
		t.Fatalf("want 9 interval slots, got %d", len(slots))
	}
	wantTimes := []string{
		"2026-12-21 06:00", "2026-12-21 14:00", "2026-12-21 22:00",
		"2026-12-22 06:00", "2026-12-22 14:00", "2026-12-22 22:00",
		"2026-12-23 06:00", "2026-12-23 14:00", "2026-12-23 22:00",
	}
	for i, want := range wantTimes {
		if got := slots[i].ScheduledAt.Format("2006-01-02 15:04"); got != want {
			t.Fatalf("slot %d: got %s want %s", i, got, want)
		}
	}

	// Range starting mid-cycle must begin at the first arithmetic multiple,
	// not at an anchor of its own.
	mid := Occurrences(sched, start, nil, mustDate(t, "2026-12-22 10:00"), mustDate(t, "2026-12-22 23:59"), testLoc)
	if len(mid) != 3 || mid[0].ScheduledAt.Format("15:04") != "06:00" || mid[1].ScheduledAt.Format("15:04") != "14:00" || mid[2].ScheduledAt.Format("15:04") != "22:00" {
		t.Fatalf("mid-range interval: %+v", mid)
	}

	// End date is inclusive.
	short := Occurrences(sched, start, newDate("2026-12-22"), start, mustDate(t, "2026-12-27"), testLoc)
	if len(short) != 6 {
		t.Fatalf("end-date bound: want 6, got %d", len(short))
	}

	// Time weekday mask guards individual occurrences but not cadence.
	sched.Times[0].Weekdays = 1 // Monday
	mon := Occurrences(sched, start, nil, start, mustDate(t, "2026-12-23"), testLoc)
	if len(mon) != 3 {
		t.Fatalf("Monday-only interval over 3 days should keep Dec 21's 3 slots, got %d", len(mon))
	}
	for _, s := range mon {
		if s.SlotDate != "2026-12-21" {
			t.Fatalf("unexpected weekday slot: %+v", s)
		}
	}
	sched.Times[0].Weekdays = 0

	// Without a start date the anchor falls back to the from date.
	noStart := Occurrences(sched, time.Time{}, nil, mustDate(t, "2026-12-22"), mustDate(t, "2026-12-22"), testLoc)
	if len(noStart) != 3 || noStart[0].SlotDate != "2026-12-22" {
		t.Fatalf("zero start fallback: %+v", noStart)
	}

	// A range wholly before the anchor yields nothing.
	before := Occurrences(sched, mustDate(t, "2026-12-25"), nil, wouldDate(t, "2026-12-21"), mustDate(t, "2026-12-22"), testLoc)
	if len(before) != 0 {
		t.Fatalf("before anchor should be empty: %+v", before)
	}
}

func wouldDate(t *testing.T, s string) time.Time { return mustDate(t, s) }

func TestOccurrencesIntervalInvalid(t *testing.T) {
	sched := validDaily()
	sched.Pattern = PatternInterval
	sched.IntervalHours = 8
	sched.Times = nil
	if got := Occurrences(sched, mustDate(t, "2026-12-21"), nil, mustDate(t, "2026-12-21"), mustDate(t, "2026-12-22"), testLoc); len(got) != 0 {
		t.Fatalf("no anchor time should return nil: %+v", got)
	}
	sched.Times = []TimeSpec{{ID: "a", Hour: 6, Label: LabelMorning}}
	sched.StartTime = "bad"
	if got := Occurrences(sched, mustDate(t, "2026-12-21"), nil, mustDate(t, "2026-12-21"), mustDate(t, "2026-12-22"), testLoc); len(got) != 0 {
		t.Fatalf("bad clock should return nil: %+v", got)
	}
	// The loop guard is generous, but a range ending before the start is a
	// clean empty result.
	sched.StartTime = "06:00"
	if got := Occurrences(sched, mustDate(t, "2026-12-21"), nil, mustDate(t, "2026-12-22"), mustDate(t, "2026-12-21"), testLoc); len(got) != 0 {
		t.Fatalf("from after to should be nil: %+v", got)
	}
}

func TestOccurrencesMonthlyFromStart(t *testing.T) {
	sched := validDaily()
	sched.Pattern = PatternMonthlyCycle
	sched.CycleAnchor = AnchorFromStart
	sched.CycleIntakeDays = 21
	sched.CyclePauseDays = 7
	start := mustDate(t, "2026-12-01")

	oneCycle := Occurrences(sched, start, nil, start, mustDate(t, "2026-12-28"), testLoc)
	if len(oneCycle) != 21 {
		t.Fatalf("21 intake days: got %d", len(oneCycle))
	}
	if oneCycle[20].SlotDate != "2026-12-21" {
		t.Fatalf("last intake day: %+v", oneCycle[20])
	}

	// Pause days produce nothing, then the cycle restarts after 28 days.
	extended := Occurrences(sched, start, nil, mustDate(t, "2026-12-29"), mustDate(t, "2027-01-10"), testLoc)
	if len(extended) != 13 {
		t.Fatalf("second cycle Dec29..Jan10: got %d", len(extended))
	}
	if extended[0].SlotDate != "2026-12-29" {
		t.Fatalf("second cycle should start after pause: %+v", extended[0])
	}

	// pause=0 makes every day active.
	sched.CyclePauseDays = 0
	all := Occurrences(sched, start, nil, start, mustDate(t, "2026-12-10"), testLoc)
	if len(all) != 10 {
		t.Fatalf("no pause: got %d", len(all))
	}
}

func TestOccurrencesMonthlyDOMAndEndOfMonth(t *testing.T) {
	sched := validDaily()
	sched.Pattern = PatternMonthlyCycle
	sched.CycleAnchor = AnchorDOM
	sched.CycleAnchorDOM = 1
	sched.CycleIntakeDays = 10
	sched.CyclePauseDays = 5
	slots := Occurrences(sched, mustDate(t, "2027-01-01"), nil, mustDate(t, "2027-01-01"), mustDate(t, "2027-01-31"), testLoc)
	// 10 active, 5 pause repeating in a 15-day cycle over a 31-day month:
	// Jan 1-10, Jan 16-25, Jan 31.
	if len(slots) != 21 {
		t.Fatalf("dom cycle count: want 21, got %d", len(slots))
	}
	got := map[string]bool{}
	for _, s := range slots {
		got[s.SlotDate] = true
	}
	if !got["2027-01-01"] || !got["2027-01-10"] || got["2027-01-11"] || got["2027-01-15"] || !got["2027-01-16"] || !got["2027-01-31"] {
		t.Fatalf("dom active days wrong: %v", got)
	}

	// Anchor DOM 31 clamps to the last day of short months.
	sched.CycleAnchorDOM = 31
	sched.CycleIntakeDays = 1
	sched.CyclePauseDays = 1
	feb := Occurrences(sched, mustDate(t, "2027-02-01"), nil, mustDate(t, "2027-02-01"), mustDate(t, "2027-03-02"), testLoc)
	if len(feb) == 0 {
		t.Fatalf("expected slots across clamped anchor")
	}

	// end_of_month anchor restarts the cycle on the final day of each month.
	sched.CycleAnchor = AnchorEndOfMonth
	sched.CycleAnchorDOM = 0
	sched.CycleIntakeDays = 5
	sched.CyclePauseDays = 5
	eom := Occurrences(sched, mustDate(t, "2026-12-01"), nil, mustDate(t, "2026-12-01"), mustDate(t, "2027-01-04"), testLoc)
	set := map[string]bool{}
	for _, s := range eom {
		set[s.SlotDate] = true
	}
	// Previous anchor is Nov 30: Dec 1-4 active, Dec 5-9 pause, Dec 10-14
	// active, Dec 15-19 pause, Dec 20-24 active, Dec 25-29 pause, Dec 30-31
	// new cycle (anchor Dec 31 starts Dec 31; Dec 30 is pos 0 modulo cycle),
	// Jan 1-4 active.
	if !set["2026-12-01"] || !set["2026-12-04"] || set["2026-12-05"] || !set["2026-12-10"] || !set["2026-12-30"] || !set["2026-12-31"] || !set["2027-01-04"] {
		t.Fatalf("end_of_month active days wrong: %v", set)
	}
}

func TestOccurrencesBoundsAndGuards(t *testing.T) {
	sched := validDaily()
	start := mustDate(t, "2026-12-22")
	// Before start and after end are excluded.
	slots := Occurrences(sched, start, newDate("2026-12-23"), mustDate(t, "2026-12-21"), mustDate(t, "2026-12-25"), testLoc)
	if dates := slotDates(slots); !reflect.DeepEqual(dates, []string{"2026-12-22", "2026-12-23"}) {
		t.Fatalf("medication bounds: %v", dates)
	}
	// PRN never generates scheduled occurrences.
	prn := validDaily()
	prn.Pattern = PatternPRN
	if got := Occurrences(prn, start, nil, start, start, testLoc); len(got) != 0 {
		t.Fatalf("prn: %+v", got)
	}
	// Reverse range.
	if got := Occurrences(sched, start, nil, mustDate(t, "2026-12-23"), mustDate(t, "2026-12-22"), testLoc); len(got) != 0 {
		t.Fatalf("reverse range: %+v", got)
	}
	// Unknown timezone fallback.
	bad := validDaily()
	bad.ScheduleTimezone = "Nowhere/Nope"
	if got := Occurrences(bad, start, nil, start, start, nil); len(got) != 0 {
		t.Fatalf("bad timezone: %+v", got)
	}
	// Nil location resolves from the schedule timezone.
	if got := Occurrences(sched, start, nil, start, start, nil); len(got) != 1 || got[0].ScheduledAt.Location().String() != "Asia/Jakarta" {
		t.Fatalf("nil location: %+v", got)
	}
}

func TestOccurrenceKeyRoundTripAndParseErrors(t *testing.T) {
	slot := Slot{
		MedicationID:   "019a0d4a-0000-7000-8000-000000000001",
		ScheduleTimeID: "t-1",
		SlotDate:       "2026-12-25",
		Hour:           7,
		Minute:         5,
	}
	key := OccurrenceKey(slot)
	got, err := ParseOccurrenceKey(key)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if got.MedicationID != slot.MedicationID || got.ScheduleTimeID != slot.ScheduleTimeID || got.SlotDate != slot.SlotDate || got.Hour != 7 || got.Minute != 5 {
		t.Fatalf("roundtrip mismatch: %+v", got)
	}
	for _, bad := range []string{"", "a|b", "a|b|c|d", "a|b|c|x|00", "a|b|c|07|x", "a|b|c|24|00", "a|b|c|07|60", "|b|c|07|00", "a||c|07|00", "a|b||07|00"} {
		if _, err := ParseOccurrenceKey(bad); err == nil {
			t.Fatalf("expected parse error for %q", bad)
		}
	}
}

func TestMissedDeadline(t *testing.T) {
	slot := Slot{ScheduledAt: mustDate(t, "2026-12-23 07:00")}
	got := MissedDeadline(slot, 45)
	want := mustDate(t, "2026-12-23 07:45")
	if !got.Equal(want) {
		t.Fatalf("deadline: got %v want %v", got, want)
	}
}
