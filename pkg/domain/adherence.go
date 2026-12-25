package domain

import (
	"sort"
	"time"
)

// AdherenceSummary is the denominator-from-rules summary for one range.
// ScheduledDoses always comes from the schedule, never from logs: a patient
// who never opens the app must not look 100% adherent.
type AdherenceSummary struct {
	From           time.Time `json:"from"`
	To             time.Time `json:"to"`
	ScheduledDoses int       `json:"scheduled_doses"`
	TakenDoses     int       `json:"taken_doses"`
	LateDoses      int       `json:"late_doses"`
	SkippedDoses   int       `json:"skipped_doses"`
	MissedDoses    int       `json:"missed_doses"`
	PendingDoses   int       `json:"pending_doses"`
	Ratio          *float64  `json:"ratio"`
}

// MedicationAdherence is the same summary broken down per medication.
type MedicationAdherence struct {
	MedicationID   string   `json:"medication_id"`
	MedicationName string   `json:"medication_name,omitempty"`
	ScheduledDoses int      `json:"scheduled_doses"`
	TakenDoses     int      `json:"taken_doses"`
	LateDoses      int      `json:"late_doses"`
	SkippedDoses   int      `json:"skipped_doses"`
	MissedDoses    int      `json:"missed_doses"`
	PendingDoses   int      `json:"pending_doses"`
	Ratio          *float64 `json:"ratio"`
}

// Adherence computes a summary for slots in [from, to]. logs are append-only;
// soft-deleted rows are ignored and for duplicate keys the newest CreatedAt
// wins (so a correction supersedes the row it replaced even if a sync cursor
// delivered both).
func Adherence(slots []Slot, logs []Log, from, to, now time.Time, loc *time.Location) AdherenceSummary {
	if loc == nil {
		loc = time.UTC
	}
	summary := AdherenceSummary{From: from, To: to}
	byKey := activeLogMap(logs)
	fromDay := localDate(from, loc)
	toDay := localDate(to, loc)
	for _, slot := range slots {
		d, ok := slotDay(slot, loc)
		if ok && (d.Before(fromDay) || d.After(toDay)) {
			continue
		}
		summary.ScheduledDoses++
		var l *Log
		if v, ok := byKey[OccurrenceKey(slot)]; ok {
			l = &v
		}
		switch classifySlot(slot, l, now) {
		case StateTaken:
			summary.TakenDoses++
		case StateLate:
			summary.TakenDoses++
			summary.LateDoses++
		case StateSkipped:
			summary.SkippedDoses++
		case StateMissed:
			summary.MissedDoses++
		case StatePending:
			summary.PendingDoses++
		}
	}
	summary.Ratio = ComputeRatio(summary.TakenDoses, summary.ScheduledDoses, summary.PendingDoses)
	return summary
}

// ComputeRatio is taken/(scheduled-pending), nil when nothing is decided yet.
func ComputeRatio(taken, scheduled, pending int) *float64 {
	denominator := scheduled - pending
	if denominator <= 0 {
		return nil
	}
	r := float64(taken) / float64(denominator)
	if r < 0 {
		r = 0
	}
	if r > 1 {
		r = 1
	}
	return &r
}

// ClassifySlot returns the persisted-or-derived state of a slot given its
// active log (nil when none). A missing log after the scheduled time is
// missed; future scheduled times are pending and excluded from the ratio.
func ClassifySlot(slot Slot, log *Log, toleranceMinutes int, now time.Time) SlotState {
	return classifySlot(slot, log, now)
}

func classifySlot(slot Slot, log *Log, now time.Time) SlotState {
	if log != nil {
		switch log.Status {
		case StatusTaken:
			return StateTaken
		case StatusLate:
			return StateLate
		case StatusSkipped:
			return StateSkipped
		}
	}
	if now.After(slot.ScheduledAt) {
		return StateMissed
	}
	return StatePending
}

// SlotStateAt uses the schedule tolerance explicitly. It is the write-path
// helper: callers can defer "missed" until the tolerance has elapsed even
// though adherence uses the same tolerance-free classification for records
// whose status was already persisted.
func SlotStateAt(slot Slot, log *Log, toleranceMinutes int, now time.Time) SlotState {
	if log != nil {
		return classifySlot(slot, log, now)
	}
	if now.After(MissedDeadline(slot, toleranceMinutes)) {
		return StateMissed
	}
	return StatePending
}

// AdherenceByMedication groups slots by MedicationID and returns rows ordered
// by id so reports are deterministic.
func AdherenceByMedication(slots []Slot, logs []Log, names map[string]string, from, to, now time.Time, loc *time.Location) []MedicationAdherence {
	groups := make(map[string][]Slot)
	for _, s := range slots {
		groups[s.MedicationID] = append(groups[s.MedicationID], s)
	}
	ids := make([]string, 0, len(groups))
	for id := range groups {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	out := make([]MedicationAdherence, 0, len(ids))
	for _, id := range ids {
		sum := Adherence(groups[id], logs, from, to, now, loc)
		out = append(out, MedicationAdherence{
			MedicationID:   id,
			MedicationName: names[id],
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

func activeLogMap(logs []Log) map[string]Log {
	byKey := make(map[string]Log, len(logs))
	for _, l := range logs {
		if l.DeletedAt != nil || l.ScheduleTimeID == "" || l.SlotDate == "" {
			continue
		}
		key := OccurrenceKey(Slot{
			MedicationID:   l.MedicationID,
			ScheduleTimeID: l.ScheduleTimeID,
			SlotDate:       l.SlotDate,
			Hour:           l.ScheduledHour,
			Minute:         l.ScheduledMinute,
		})
		prev, ok := byKey[key]
		if !ok || newerLog(l, prev) {
			byKey[key] = l
		}
	}
	return byKey
}

func newerLog(a, b Log) bool {
	if !a.CreatedAt.Equal(b.CreatedAt) {
		return a.CreatedAt.After(b.CreatedAt)
	}
	return a.ID > b.ID
}

func slotDay(slot Slot, loc *time.Location) (time.Time, bool) {
	if slot.SlotDate == "" {
		if slot.ScheduledAt.IsZero() {
			return time.Time{}, false
		}
		return localDate(slot.ScheduledAt, loc), true
	}
	t, err := time.Parse(DateLayout, slot.SlotDate)
	if err != nil {
		return time.Time{}, false
	}
	return dateValue(t), true
}
