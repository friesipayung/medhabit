package sync

import (
	"encoding/json"
	"strings"

	"github.com/friesipayung/medhabit/apps/mobile/internal/store"
)

func nullable(v string) any {
	if strings.TrimSpace(v) == "" {
		return nil
	}
	return v
}

// PatientPayload menyusun payload patient untuk sync.
func PatientPayload(p store.Patient) map[string]any {
	relation := p.Relation
	if p.IsSelf {
		relation = "self"
	}
	return map[string]any{
		"display_name": p.DisplayName,
		"birth_date":   nullable(p.BirthDate),
		"sex":          nullable(p.Sex),
		"relation":     relation,
		"timezone":     p.Timezone,
		"is_self":      p.IsSelf,
	}
}

// MedicationPayload menyusun payload medication untuk sync.
func MedicationPayload(m store.Medication) map[string]any {
	var schedule any = map[string]any{}
	if strings.TrimSpace(m.ScheduleJSON) != "" {
		var parsed any
		if err := json.Unmarshal([]byte(m.ScheduleJSON), &parsed); err == nil {
			schedule = parsed
		}
	}
	return map[string]any{
		"patient_id":           m.PatientID,
		"name":                 m.Name,
		"dose_value":           m.DoseValue,
		"dose_unit":            m.DoseUnit,
		"strength_note":        m.StrengthNote,
		"route":                m.Route,
		"dosage_form":          m.DosageForm,
		"meal_relation":        nullable(m.MealRelation),
		"as_needed":            m.AsNeeded,
		"must_finish":          m.MustFinish,
		"start_date":           m.StartDate,
		"start_time":           m.StartTime,
		"end_date":             nullable(m.EndDate),
		"notes":                m.Notes,
		"notes_reminder":       m.NotesReminder,
		"color_tag":            m.ColorTag,
		"qty_per_dose":         m.QtyPerDose,
		"refill_threshold_qty": nullable(m.RefillThresholdQty),
		"refill_reminder":      m.RefillReminder,
		"is_active":            m.Active,
		"schedule":             schedule,
	}
}

// LogPayload menyusun payload medication_log untuk sync.
func LogPayload(l store.Log) map[string]any {
	var scheduleTimeID any
	if l.ScheduleTimeID != "" {
		scheduleTimeID = l.ScheduleTimeID
	}
	var supersedesID any
	if l.SupersedesID != "" {
		supersedesID = l.SupersedesID
	}
	return map[string]any{
		"patient_id":       l.PatientID,
		"medication_id":    l.MedicationID,
		"schedule_time_id": scheduleTimeID,
		"slot_date":        l.SlotDate,
		"scheduled_hour":   l.ScheduledHour,
		"scheduled_minute": l.ScheduledMinute,
		"scheduled_tz":     nullable(l.ScheduledTZ),
		"scheduled_at":     nullable(l.ScheduledAt),
		"status":           l.Status,
		"taken_at":         nullable(l.TakenAt),
		"skipped_reason":   nullable(l.SkippedReason),
		"note":             nullable(l.Note),
		"source":           l.Source,
		"created_at":       nullable(l.CreatedAt),
		"supersedes_id":    supersedesID,
	}
}

// StockPayload menyusun payload stock_tx untuk sync.
func StockPayload(t store.StockTransaction) map[string]any {
	return map[string]any{
		"patient_id":    t.PatientID,
		"medication_id": t.MedicationID,
		"kind":          t.Kind,
		"delta":         t.Delta,
		"reason":        nullable(t.Reason),
		"occurred_at":   nullable(t.OccurredAt),
	}
}

// NotePayload menyusun payload patient_note untuk sync.
func NotePayload(n store.Note) map[string]any {
	return map[string]any{
		"patient_id": n.PatientID,
		"note_date":  n.NoteDate,
		"kind":       n.Kind,
		"text":       n.Text,
		"created_at": nullable(n.CreatedAt),
	}
}

// SettingsPayload menyusun payload settings untuk sync.
func SettingsPayload(s store.Settings) map[string]any {
	var snooze any = []int{5, 10, 30}
	if strings.TrimSpace(s.SnoozeMinutes) != "" {
		var parsed any
		if err := json.Unmarshal([]byte(s.SnoozeMinutes), &parsed); err == nil {
			snooze = parsed
		}
	}
	return map[string]any{
		"timezone":        s.Timezone,
		"quiet_start":     s.QuietStart,
		"quiet_end":       s.QuietEnd,
		"advance_minutes": s.AdvanceMinutes,
		"snooze_minutes":  snooze,
		"refill_reminder": s.RefillReminder,
	}
}
