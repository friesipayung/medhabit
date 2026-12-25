package domain

import (
	"fmt"
	"sort"
	"strings"
	"time"
)

// Slot is one generated dose occurrence. Its occurrence key is stable across
// clients and servers:
//
//	medication_id|schedule_time_id|slot_date|hh|mm
type Slot struct {
	MedicationID   string
	ScheduleTimeID string
	SlotDate       string
	Hour           int
	Minute         int
	ScheduledAt    time.Time
	Label          TimeLabel
	SortOrder      int
}

// OccurrenceKey builds the five-part stable key for a slot.
func OccurrenceKey(s Slot) string {
	return fmt.Sprintf("%s|%s|%s|%02d|%02d",
		s.MedicationID, s.ScheduleTimeID, s.SlotDate, s.Hour, s.Minute)
}

// ParseOccurrenceKey parses a five-part occurrence key. It is the inverse of
// OccurrenceKey and rejects malformed keys instead of guessing.
func ParseOccurrenceKey(key string) (Slot, error) {
	parts := strings.Split(key, "|")
	if len(parts) != 5 {
		return Slot{}, fmt.Errorf("%w: occurrence key butuh 5 bagian", ErrValidation)
	}
	var hour, minute int
	if _, err := fmt.Sscanf(parts[3], "%d", &hour); err != nil {
		return Slot{}, fmt.Errorf("%w: jam occurrence key tidak valid", ErrValidation)
	}
	if _, err := fmt.Sscanf(parts[4], "%d", &minute); err != nil {
		return Slot{}, fmt.Errorf("%w: menit occurrence key tidak valid", ErrValidation)
	}
	if hour < 0 || hour > 23 || minute < 0 || minute > 59 {
		return Slot{}, fmt.Errorf("%w: jam occurrence key di luar rentang", ErrValidation)
	}
	if parts[0] == "" || parts[1] == "" || parts[2] == "" {
		return Slot{}, fmt.Errorf("%w: bagian occurrence key kosong", ErrValidation)
	}
	return Slot{
		MedicationID:   parts[0],
		ScheduleTimeID: parts[1],
		SlotDate:       parts[2],
		Hour:           hour,
		Minute:         minute,
	}, nil
}

// Occurrences generates every scheduled dose in [from, to], inclusive by local
// calendar date, bounded by the medication start/end dates. end may be nil
// (therapy still open). PRN schedules have no occurrences by design.
//
// sched.MedicationID must be set by the caller; Schedule embeds it outside the
// JSON contract so every slot carries the id used by OccurrenceKey.
func Occurrences(sched Schedule, medStart time.Time, medEnd *time.Time, from, to time.Time, loc *time.Location) []Slot {
	if loc == nil {
		var err error
		loc, err = time.LoadLocation(sched.ScheduleTimezone)
		if err != nil {
			return nil
		}
	}
	if to.Before(from) || sched.Pattern == PatternPRN {
		return nil
	}
	if sched.Pattern == PatternInterval {
		return intervalOccurrences(sched, medStart, medEnd, from, to, loc)
	}

	// Medication start/end are calendar dates: keep the date as written in
	// the value's own location instead of shifting it through the schedule
	// location (a DATE scanned as UTC midnight must not become yesterday).
	startDate := dateValue(medStart)
	hasStart := !medStart.IsZero()
	var endDate time.Time
	hasEnd := medEnd != nil
	if hasEnd {
		endDate = dateValue(*medEnd)
	}
	fromDay := localDate(from, loc)
	toDay := localDate(to, loc)

	var slots []Slot
	for day := fromDay; !day.After(toDay); day = day.AddDate(0, 0, 1) {
		if hasStart && day.Before(startDate) {
			continue
		}
		if hasEnd && day.After(endDate) {
			break
		}
		if !patternAllowsDay(sched, startDate, day) {
			continue
		}
		wbit := bitForWeekday(time.Weekday(day.Weekday()))
		// day was built in UTC from local Y/M/D, so Weekday is the local weekday.
		for _, ts := range sched.Times {
			if ts.Weekdays != 0 && ts.Weekdays&wbit == 0 {
				continue
			}
			at := time.Date(day.Year(), day.Month(), day.Day(), ts.Hour, ts.Minute, 0, 0, loc)
			slots = append(slots, Slot{
				MedicationID:   sched.MedicationID,
				ScheduleTimeID: ts.ID,
				SlotDate:       day.Format(DateLayout),
				Hour:           ts.Hour,
				Minute:         ts.Minute,
				ScheduledAt:    at,
				Label:          ts.Label,
				SortOrder:      ts.SortOrder,
			})
		}
	}
	sortSlots(slots)
	return slots
}

// DateLayout is the local calendar date format used by slot_date.
const DateLayout = "2006-01-02"

func localDate(t time.Time, loc *time.Location) time.Time {
	t = t.In(loc)
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}

// dateValue treats t as a calendar date already (DATE columns have no
// timezone), preserving its Y/M/D in the value's own location.
func dateValue(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}

func intervalOccurrences(sched Schedule, medStart time.Time, medEnd *time.Time, from, to time.Time, loc *time.Location) []Slot {
	if len(sched.Times) == 0 || sched.IntervalHours < 1 {
		return nil
	}
	h, m, err := ParseClock(sched.StartTime)
	if err != nil {
		return nil
	}
	baseDate := dateValue(medStart)
	if medStart.IsZero() {
		baseDate = localDate(from, loc)
	}
	anchor := time.Date(baseDate.Year(), baseDate.Month(), baseDate.Day(), h, m, 0, 0, loc)

	interval := time.Duration(sched.IntervalHours) * time.Hour
	if interval <= 0 {
		return nil
	}
	fromStart := time.Date(localDate(from, loc).Year(), localDate(from, loc).Month(), localDate(from, loc).Day(), 0, 0, 0, 0, loc)
	toLocal := to.In(loc)
	limit := time.Date(toLocal.Year(), toLocal.Month(), toLocal.Day()+1, 0, 0, 0, 0, loc)
	if medEnd != nil {
		me := dateValue(*medEnd)
		endLimit := time.Date(me.Year(), me.Month(), me.Day()+1, 0, 0, 0, 0, loc)
		if endLimit.Before(limit) {
			limit = endLimit
		}
	}
	if !limit.After(fromStart) {
		return nil
	}

	// Start at the first arithmetic multiple that can land in range instead of
	// walking from day zero (relevant when a schedule is years old).
	n := int64(0)
	if anchor.Before(fromStart) {
		n = int64(fromStart.Sub(anchor) / interval)
		if n > 0 {
			n--
		}
	}
	ts := sched.Times[0]
	var slots []Slot
	// A weekly-style weekday override on the anchor only filters slots; it
	// never shifts the arithmetic cadence.
	for i := 0; i < 100000; i++ {
		at := anchor.Add(time.Duration(n) * interval)
		if !at.Before(limit) {
			break
		}
		if at.Before(fromStart) {
			n++
			continue
		}
		local := at.In(loc)
		day := localDate(local, loc)
		wbit := bitForWeekday(local.Weekday())
		if ts.Weekdays == 0 || ts.Weekdays&wbit != 0 {
			slots = append(slots, Slot{
				MedicationID:   sched.MedicationID,
				ScheduleTimeID: ts.ID,
				SlotDate:       day.Format(DateLayout),
				Hour:           local.Hour(),
				Minute:         local.Minute(),
				ScheduledAt:    local,
				Label:          ts.Label,
				SortOrder:      ts.SortOrder,
			})
		}
		n++
	}
	sortSlots(slots)
	return slots
}

func patternAllowsDay(sched Schedule, startDate, day time.Time) bool {
	bit := bitForWeekday(time.Weekday(day.Weekday()))
	switch sched.Pattern {
	case PatternDaily:
		return true
	case PatternWeekly:
		return sched.DaysOfWeek&bit != 0
	case PatternMonthlyCycle:
		return cycleAllowsDay(sched, startDate, day)
	}
	return false
}

func cycleAllowsDay(sched Schedule, startDate, day time.Time) bool {
	if sched.CyclePauseDays == 0 {
		return true
	}
	cycleLen := sched.CycleIntakeDays + sched.CyclePauseDays
	if cycleLen <= 0 {
		return false
	}
	var anchor time.Time
	switch sched.CycleAnchor {
	case AnchorFromStart:
		anchor = startDate
		if anchor.IsZero() {
			anchor = day
		}
	case AnchorDOM, AnchorEndOfMonth:
		anchor = monthlyAnchor(sched, day.Year(), time.Month(day.Month()))
		if anchor.After(day) {
			prev := time.Date(day.Year(), day.Month(), 1, 0, 0, 0, 0, time.UTC).AddDate(0, -1, 0)
			anchor = monthlyAnchor(sched, prev.Year(), prev.Month())
		}
	default:
		anchor = startDate
		if anchor.IsZero() {
			anchor = day
		}
	}
	pos := daysBetween(anchor, day) % cycleLen
	if pos < 0 {
		pos += cycleLen
	}
	return pos < sched.CycleIntakeDays
}

func monthlyAnchor(sched Schedule, year int, month time.Month) time.Time {
	dim := daysInMonth(year, month)
	dom := dim
	switch sched.CycleAnchor {
	case AnchorDOM:
		if sched.CycleAnchorDOM > 0 && sched.CycleAnchorDOM < dim {
			dom = sched.CycleAnchorDOM
		}
	case AnchorEndOfMonth:
		dom = dim
	}
	return time.Date(year, month, dom, 0, 0, 0, 0, time.UTC)
}

func sortSlots(slots []Slot) {
	sort.SliceStable(slots, func(i, j int) bool {
		if !slots[i].ScheduledAt.Equal(slots[j].ScheduledAt) {
			return slots[i].ScheduledAt.Before(slots[j].ScheduledAt)
		}
		if slots[i].SortOrder != slots[j].SortOrder {
			return slots[i].SortOrder < slots[j].SortOrder
		}
		return slots[i].ScheduleTimeID < slots[j].ScheduleTimeID
	})
}

// MissedDeadline is the instant after which an unlogged occurrence is missed.
func MissedDeadline(slot Slot, toleranceMinutes int) time.Time {
	return slot.ScheduledAt.Add(time.Duration(toleranceMinutes) * time.Minute)
}
