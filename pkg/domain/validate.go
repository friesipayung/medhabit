package domain

import (
	"fmt"
	"time"
)

// ValidateSchedule enforces ADR-005 / 03-data-model: timezone IANA, tolerance
// 0..120, pattern-specific counts, per-time ranges, and unique time_local per
// (hour, minute, weekdays) for every non-PRN pattern.
func ValidateSchedule(s Schedule) error {
	if !s.Pattern.Valid() {
		return fmt.Errorf("%w: pattern %q tidak dikenal", ErrValidation, s.Pattern)
	}
	if s.ScheduleTimezone == "" {
		return fmt.Errorf("%w: schedule_timezone wajib diisi", ErrValidation)
	}
	if _, err := time.LoadLocation(s.ScheduleTimezone); err != nil {
		return fmt.Errorf("%w: schedule_timezone %q tidak dikenal", ErrValidation, s.ScheduleTimezone)
	}
	if s.ToleranceMinutes < 0 || s.ToleranceMinutes > 120 {
		return fmt.Errorf("%w: tolerance_minutes harus 0..120", ErrValidation)
	}
	if s.StartTime == "" {
		return fmt.Errorf("%w: start_time wajib diisi", ErrValidation)
	}
	if _, _, err := ParseClock(s.StartTime); err != nil {
		return err
	}
	if len(s.Times) > 24 {
		return fmt.Errorf("%w: maksimal 24 jam per jadwal", ErrValidation)
	}
	for i, t := range s.Times {
		if err := validateTimeSpec(t); err != nil {
			return fmt.Errorf("times[%d]: %w", i, err)
		}
	}
	switch s.Pattern {
	case PatternDaily:
		if s.TimesPerDay < 1 || s.TimesPerDay > 24 {
			return fmt.Errorf("%w: times_per_day harus 1..24", ErrValidation)
		}
		if len(s.Times) != s.TimesPerDay {
			return fmt.Errorf("%w: daily butuh %d jam, ada %d", ErrValidation, s.TimesPerDay, len(s.Times))
		}
	case PatternInterval:
		if s.IntervalHours < 1 || s.IntervalHours > 168 {
			return fmt.Errorf("%w: interval_hours harus 1..168", ErrValidation)
		}
		if s.IntervalMinHours != 0 && (s.IntervalMinHours < 1 || s.IntervalMinHours > 168) {
			return fmt.Errorf("%w: interval_min_hours harus 0 atau 1..168", ErrValidation)
		}
		if len(s.Times) < 1 {
			return fmt.Errorf("%w: interval butuh minimal satu jam anchor", ErrValidation)
		}
	case PatternWeekly:
		if s.DaysOfWeek < 1 || s.DaysOfWeek > 127 {
			return fmt.Errorf("%w: days_of_week harus 1..127", ErrValidation)
		}
		if len(s.Times) < 1 {
			return fmt.Errorf("%w: weekly butuh minimal satu jam", ErrValidation)
		}
	case PatternMonthlyCycle:
		if s.CycleIntakeDays < 1 || s.CycleIntakeDays > 365 {
			return fmt.Errorf("%w: cycle_intake_days harus 1..365", ErrValidation)
		}
		if s.CyclePauseDays < 0 || s.CyclePauseDays > 365 {
			return fmt.Errorf("%w: cycle_pause_days harus 0..365", ErrValidation)
		}
		switch s.CycleAnchor {
		case AnchorFromStart:
			// no extra fields
		case AnchorDOM:
			if s.CycleAnchorDOM < 1 || s.CycleAnchorDOM > 31 {
				return fmt.Errorf("%w: cycle_anchor_dom harus 1..31", ErrValidation)
			}
		case AnchorEndOfMonth:
			// no extra fields
		default:
			return fmt.Errorf("%w: cycle_anchor %q tidak dikenal", ErrValidation, s.CycleAnchor)
		}
		if len(s.Times) < 1 {
			return fmt.Errorf("%w: monthly_cycle butuh minimal satu jam", ErrValidation)
		}
	case PatternPRN:
		if s.PRNMaxPerDay < 0 || s.PRNMaxPerDay > 24 {
			return fmt.Errorf("%w: prn_max_per_day harus 0..24", ErrValidation)
		}
	}

	// PRN has no scheduled occurrences, so duplicates in its on-demand list
	// would be harmless; every other pattern must map 1:1 to time_local.
	if s.Pattern != PatternPRN {
		seen := make(map[string]struct{}, len(s.Times))
		for i, t := range s.Times {
			mask := t.Weekdays
			if mask == 0 {
				mask = 127
			}
			key := fmt.Sprintf("%02d:%02d:%d", t.Hour, t.Minute, mask)
			if _, dup := seen[key]; dup {
				return fmt.Errorf("%w: times[%d] menduplikasi jam %02d:%02d", ErrValidation, i, t.Hour, t.Minute)
			}
			seen[key] = struct{}{}
		}
	}
	return nil
}

func validateTimeSpec(t TimeSpec) error {
	if t.Hour < 0 || t.Hour > 23 {
		return fmt.Errorf("%w: hour harus 0..23", ErrValidation)
	}
	if t.Minute < 0 || t.Minute > 59 {
		return fmt.Errorf("%w: minute harus 0..59", ErrValidation)
	}
	if !t.Label.Valid() {
		return fmt.Errorf("%w: label %q tidak dikenal", ErrValidation, t.Label)
	}
	if t.Weekdays < 0 || t.Weekdays > 127 {
		return fmt.Errorf("%w: weekdays harus 0..127", ErrValidation)
	}
	return nil
}

// ValidateMedicationDates ensures a start date exists and the end date, when
// present, is not before the start date.
func ValidateMedicationDates(start time.Time, end *time.Time) error {
	if start.IsZero() {
		return fmt.Errorf("%w: start_date wajib diisi", ErrValidation)
	}
	if end != nil && dateOnly(*end).Before(dateOnly(start)) {
		return fmt.Errorf("%w: end_date tidak boleh sebelum start_date", ErrValidation)
	}
	return nil
}

// ValidateLogStatus rejects unknown persisted statuses.
func ValidateLogStatus(s LogStatus) error {
	switch s {
	case StatusTaken, StatusLate, StatusSkipped:
		return nil
	}
	return fmt.Errorf("%w: status log %q tidak dikenal", ErrValidation, s)
}
