package domain

import (
	"errors"
	"testing"
)

func validDaily() Schedule {
	return Schedule{
		MedicationID:     "med-1",
		Pattern:          PatternDaily,
		ScheduleTimezone: "Asia/Jakarta",
		ToleranceMinutes: 30,
		StartTime:        "08:00",
		TimesPerDay:      1,
		Times: []TimeSpec{{
			ID: "t1", Hour: 8, Minute: 0, Label: LabelMorning,
		}},
	}
}

func TestValidateSchedulePatterns(t *testing.T) {
	daily := validDaily()
	interval := validDaily()
	interval.Pattern = PatternInterval
	interval.IntervalHours = 8
	interval.IntervalMinHours = 4

	weekly := validDaily()
	weekly.Pattern = PatternWeekly
	weekly.DaysOfWeek = 1 | 4 | 16

	monthlyStart := validDaily()
	monthlyStart.Pattern = PatternMonthlyCycle
	monthlyStart.CycleIntakeDays = 21
	monthlyStart.CyclePauseDays = 7
	monthlyStart.CycleAnchor = AnchorFromStart

	monthlyDOM := monthlyStart
	monthlyDOM.CycleAnchor = AnchorDOM
	monthlyDOM.CycleAnchorDOM = 1

	monthlyEnd := monthlyStart
	monthlyEnd.CycleAnchor = AnchorEndOfMonth

	prn := validDaily()
	prn.Pattern = PatternPRN
	prn.PRNMaxPerDay = 3
	prn.Times = nil

	cases := []struct {
		name string
		s    Schedule
		ok   bool
	}{
		{"daily", daily, true},
		{"interval", interval, true},
		{"weekly", weekly, true},
		{"monthly from_start", monthlyStart, true},
		{"monthly dom", monthlyDOM, true},
		{"monthly end_of_month", monthlyEnd, true},
		{"prn", prn, true},
		{"prn with times", prn, true},
		{"unknown pattern", func() Schedule { s := validDaily(); s.Pattern = "hourly"; return s }(), false},
		{"empty timezone", func() Schedule { s := validDaily(); s.ScheduleTimezone = ""; return s }(), false},
		{"unknown timezone", func() Schedule { s := validDaily(); s.ScheduleTimezone = "Mars/Olympus"; return s }(), false},
		{"tolerance low", func() Schedule { s := validDaily(); s.ToleranceMinutes = -1; return s }(), false},
		{"tolerance high", func() Schedule { s := validDaily(); s.ToleranceMinutes = 121; return s }(), false},
		{"tolerance bounds", func() Schedule { s := validDaily(); s.ToleranceMinutes = 120; return s }(), true},
		{"start time empty", func() Schedule { s := validDaily(); s.StartTime = ""; return s }(), false},
		{"start time bad", func() Schedule { s := validDaily(); s.StartTime = "8"; return s }(), false},
		{"too many times", func() Schedule {
			s := validDaily()
			s.Times = make([]TimeSpec, 25)
			return s
		}(), false},
		{"bad hour", func() Schedule { s := validDaily(); s.Times[0].Hour = 24; return s }(), false},
		{"bad minute", func() Schedule { s := validDaily(); s.Times[0].Minute = 60; return s }(), false},
		{"bad label", func() Schedule { s := validDaily(); s.Times[0].Label = "night"; return s }(), false},
		{"bad weekdays", func() Schedule { s := validDaily(); s.Times[0].Weekdays = 128; return s }(), false},
		{"daily times_per_day zero", func() Schedule { s := validDaily(); s.TimesPerDay = 0; return s }(), false},
		{"daily times_per_day high", func() Schedule { s := validDaily(); s.TimesPerDay = 25; return s }(), false},
		{"daily count mismatch", func() Schedule { s := validDaily(); s.TimesPerDay = 2; return s }(), false},
		{"daily extra times", func() Schedule {
			s := validDaily()
			s.TimesPerDay = 1
			s.Times = append(s.Times, TimeSpec{ID: "t2", Hour: 9, Label: LabelAfternoon})
			return s
		}(), false},
		{"interval hours zero", func() Schedule { s := interval; s.IntervalHours = 0; return s }(), false},
		{"interval hours high", func() Schedule { s := interval; s.IntervalHours = 169; return s }(), false},
		{"interval min hours negative", func() Schedule { s := interval; s.IntervalMinHours = -1; return s }(), false},
		{"interval min hours high", func() Schedule { s := interval; s.IntervalMinHours = 169; return s }(), false},
		{"interval no times", func() Schedule { s := interval; s.Times = nil; return s }(), false},
		{"weekly days zero", func() Schedule { s := weekly; s.DaysOfWeek = 0; return s }(), false},
		{"weekly days high", func() Schedule { s := weekly; s.DaysOfWeek = 128; return s }(), false},
		{"weekly no times", func() Schedule { s := weekly; s.Times = nil; return s }(), false},
		{"monthly intake zero", func() Schedule { s := monthlyStart; s.CycleIntakeDays = 0; return s }(), false},
		{"monthly intake high", func() Schedule { s := monthlyStart; s.CycleIntakeDays = 366; return s }(), false},
		{"monthly pause negative", func() Schedule { s := monthlyStart; s.CyclePauseDays = -1; return s }(), false},
		{"monthly pause high", func() Schedule { s := monthlyStart; s.CyclePauseDays = 366; return s }(), false},
		{"monthly bad anchor", func() Schedule { s := monthlyStart; s.CycleAnchor = "waxing"; return s }(), false},
		{"monthly dom zero", func() Schedule { s := monthlyDOM; s.CycleAnchorDOM = 0; return s }(), false},
		{"monthly dom high", func() Schedule { s := monthlyDOM; s.CycleAnchorDOM = 32; return s }(), false},
		{"monthly no times", func() Schedule { s := monthlyStart; s.Times = nil; return s }(), false},
		{"prn max negative", func() Schedule { s := prn; s.PRNMaxPerDay = -1; return s }(), false},
		{"prn max high", func() Schedule { s := prn; s.PRNMaxPerDay = 25; return s }(), false},
		{"prn invalid time still validated", func() Schedule {
			s := prn
			s.Times = []TimeSpec{{Hour: 25, Label: LabelOther}}
			return s
		}(), false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := ValidateSchedule(tc.s)
			if tc.ok && err != nil {
				t.Fatalf("expected ok, got %v", err)
			}
			if !tc.ok {
				if err == nil {
					t.Fatalf("expected validation error")
				}
				if !errors.Is(err, ErrValidation) {
					t.Fatalf("expected ErrValidation, got %v", err)
				}
			}
		})
	}
}

func TestValidateScheduleDuplicateTimeLocal(t *testing.T) {
	s := validDaily()
	s.TimesPerDay = 2
	s.Times = []TimeSpec{
		{ID: "a", Hour: 8, Minute: 0, Label: LabelMorning, Weekdays: 0},
		{ID: "b", Hour: 8, Minute: 0, Label: LabelMorning, Weekdays: 127},
	}
	if err := ValidateSchedule(s); err == nil {
		t.Fatal("expected duplicate effective weekdays to fail")
	}

	// Same clock time on different weekday masks is a different time_local.
	s.Times[1].Weekdays = 1 | 2
	if err := ValidateSchedule(s); err != nil {
		t.Fatalf("same time, different weekdays should be allowed: %v", err)
	}
}

func TestValidateMedicationDatesAndLogStatus(t *testing.T) {
	start := mustDate(t, "2026-12-01")
	end := mustDate(t, "2026-12-10")
	if err := ValidateMedicationDates(start, &end); err != nil {
		t.Fatalf("valid dates: %v", err)
	}
	if err := ValidateMedicationDates(start, nil); err != nil {
		t.Fatalf("open-ended dates: %v", err)
	}
	if err := ValidateMedicationDates(start, &start); err != nil {
		t.Fatalf("same-day end should pass: %v", err)
	}
	if err := ValidateMedicationDates(start, newDate("2026-11-30")); !errors.Is(err, ErrValidation) {
		t.Fatalf("end before start: %v", err)
	}
	if err := ValidateMedicationDates(start, newDate("2026-11-30 23:00")); !errors.Is(err, ErrValidation) {
		t.Fatalf("end before start (time): %v", err)
	}
	if err := ValidateMedicationDates(timeZero(), nil); !errors.Is(err, ErrValidation) {
		t.Fatalf("zero start: %v", err)
	}
	for _, s := range []LogStatus{StatusTaken, StatusLate, StatusSkipped} {
		if err := ValidateLogStatus(s); err != nil {
			t.Fatalf("%s: %v", s, err)
		}
	}
	if err := ValidateLogStatus("missed"); !errors.Is(err, ErrValidation) {
		t.Fatalf("invalid status: %v", err)
	}
}
