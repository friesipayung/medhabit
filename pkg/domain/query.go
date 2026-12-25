package domain

import "time"

// Event is a dose lifecycle event recorded by clients for the timeline. It is
// not used to compute adherence; logs are the source of truth for outcomes.
type Event struct {
	ID           string    `json:"id"`
	MedicationID string    `json:"medication_id"`
	OccurrenceID string    `json:"occurrence_id,omitempty"`
	Kind         string    `json:"kind"`
	OccurredAt   time.Time `json:"occurred_at"`
	CreatedAt    time.Time `json:"created_at"`
}

// IsDue reports whether the occurrence's scheduled time has arrived.
func IsDue(slot Slot, now time.Time) bool {
	return !now.Before(slot.ScheduledAt)
}

// TakenStatus derives the persisted log status from the moment the dose was
// actually taken compared with scheduled_at + tolerance. A dose taken exactly
// at the deadline is still on time; one minute after is late.
func TakenStatus(slot Slot, takenAt time.Time, toleranceMinutes int) LogStatus {
	if takenAt.After(MissedDeadline(slot, toleranceMinutes)) {
		return StatusLate
	}
	return StatusTaken
}

// MissedSlots returns occurrences in [from, to] whose scheduled+tolerance
// deadline has passed with no active log. The caller supplies the medication
// (start/end bounds and schedule) so the result uses the same occurrences as
// the UI and report.
func MissedSlots(med Medication, logs []Log, from, to, now time.Time, loc *time.Location) []Slot {
	sched := med.Schedule
	if sched.MedicationID == "" {
		sched.MedicationID = med.ID
	}
	if loc == nil {
		var err error
		loc, err = time.LoadLocation(sched.ScheduleTimezone)
		if err != nil {
			loc = time.UTC
		}
	}
	slots := Occurrences(sched, med.StartDate, med.EndDate, from, to, loc)
	byKey := activeLogMap(logs)
	var missing []Slot
	for _, slot := range slots {
		if _, ok := byKey[OccurrenceKey(slot)]; ok {
			continue
		}
		if now.After(MissedDeadline(slot, sched.ToleranceMinutes)) {
			missing = append(missing, slot)
		}
	}
	return missing
}

// LatestLogs exposes the active-log index used by adherence. Consumers that
// need to derive per-slot states (reports, exports) must resolve superseded
// rows the same way instead of independently picking the last row they saw.
func LatestLogs(logs []Log) map[string]Log {
	return activeLogMap(logs)
}

// DailyAdherence is one calendar day's derived summary. Every day in the range
// is present so a trend chart does not silently close gaps.
type DailyAdherence struct {
	Date           string   `json:"date"`
	ScheduledDoses int      `json:"scheduled_doses"`
	TakenDoses     int      `json:"taken_doses"`
	LateDoses      int      `json:"late_doses"`
	SkippedDoses   int      `json:"skipped_doses"`
	MissedDoses    int      `json:"missed_doses"`
	PendingDoses   int      `json:"pending_doses"`
	Ratio          *float64 `json:"ratio"`
}

// AdherenceByDay returns one row per local calendar day from..to inclusive.
func AdherenceByDay(slots []Slot, logs []Log, from, to, now time.Time, loc *time.Location) []DailyAdherence {
	if loc == nil {
		loc = time.UTC
	}
	fromDay := localDate(from, loc)
	toDay := localDate(to, loc)
	if toDay.Before(fromDay) {
		return nil
	}
	var out []DailyAdherence
	for day := fromDay; !day.After(toDay); day = day.AddDate(0, 0, 1) {
		dayStart := time.Date(day.Year(), day.Month(), day.Day(), 0, 0, 0, 0, loc)
		sum := Adherence(slots, logs, dayStart, dayStart, now, loc)
		out = append(out, DailyAdherence{
			Date:           day.Format(DateLayout),
			ScheduledDoses: sum.ScheduledDoses,
			TakenDoses:     sum.TakenDoses,
			LateDoses:      sum.LateDoses,
			SkippedDoses:   sum.SkippedDoses,
			MissedDoses:    sum.MissedDoses,
			PendingDoses:   sum.PendingDoses,
			Ratio:          sum.Ratio,
		})
	}
	return out
}
