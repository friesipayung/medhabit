package sync

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
)

func decodeRow(raw json.RawMessage) (map[string]any, error) {
	if len(bytes.TrimSpace(raw)) == 0 || string(bytes.TrimSpace(raw)) == "null" {
		return nil, nil
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	var m map[string]any
	if err := dec.Decode(&m); err != nil {
		return nil, err
	}
	return m, nil
}

func strVal(m map[string]any, key string) string {
	v, ok := m[key]
	if !ok || v == nil {
		return ""
	}
	switch t := v.(type) {
	case string:
		return t
	case json.Number:
		return t.String()
	case bool:
		if t {
			return "true"
		}
		return "false"
	default:
		return fmt.Sprint(t)
	}
}

func nullableVal(m map[string]any, key string) any {
	v, ok := m[key]
	if !ok || v == nil {
		return nil
	}
	return strVal(m, key)
}

func intVal(m map[string]any, key string) int {
	v, ok := m[key]
	if !ok || v == nil {
		return 0
	}
	switch t := v.(type) {
	case json.Number:
		n, _ := t.Int64()
		return int(n)
	case float64:
		return int(t)
	case int:
		return t
	}
	return 0
}

func boolVal(m map[string]any, key string) bool {
	v, ok := m[key]
	if !ok || v == nil {
		return false
	}
	switch t := v.(type) {
	case bool:
		return t
	case string:
		return t == "true" || t == "1" || t == "t"
	case json.Number:
		n, _ := t.Int64()
		return n != 0
	case float64:
		return t != 0
	}
	return false
}

func clockVal(v string) string {
	if len(v) >= 5 {
		return v[:5]
	}
	return v
}

func applyRowTx(tx *sql.Tx, entity, entityID string, raw json.RawMessage) error {
	m, err := decodeRow(raw)
	if err != nil {
		return err
	}
	if m == nil {
		return nil
	}
	id := strVal(m, "id")
	if id == "" {
		id = entityID
	}
	switch entity {
	case "patient":
		return applyPatientRow(tx, id, m)
	case "medication":
		return applyMedicationRow(tx, id, m)
	case "patient_note":
		return applyNoteRow(tx, id, m)
	case "medication_log":
		return applyLogRow(tx, id, m)
	case "stock_tx":
		return applyStockRow(tx, id, m)
	case "settings":
		return applySettingsRow(tx, id, m)
	default:
		// catalog_item, dose_event, care_link, care_alert belum punya tabel lokal.
		return nil
	}
}

func applyPatientRow(tx *sql.Tx, id string, m map[string]any) error {
	relation := strVal(m, "relation")
	if relation == "" && boolVal(m, "is_self") {
		relation = "self"
	}
	if relation == "" {
		relation = "other"
	}
	_, err := tx.Exec(`INSERT INTO patients
		(id, display_name, birth_date, sex, relation, is_self, timezone, rev, created_at, updated_at, deleted_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET display_name = excluded.display_name,
			birth_date = excluded.birth_date, sex = excluded.sex, relation = excluded.relation,
			is_self = excluded.is_self, timezone = excluded.timezone, rev = excluded.rev,
			created_at = excluded.created_at, updated_at = excluded.updated_at,
			deleted_at = excluded.deleted_at`,
		id, strVal(m, "display_name"), strVal(m, "birth_date"), strVal(m, "sex"), relation,
		boolInt(boolVal(m, "is_self")), strVal(m, "timezone"), intVal(m, "rev"),
		strVal(m, "created_at"), strVal(m, "updated_at"), nullableVal(m, "deleted_at"))
	return err
}

func applyMedicationRow(tx *sql.Tx, id string, m map[string]any) error {
	schedule := "{}"
	if s, ok := m["schedule"]; ok && s != nil {
		if b, err := json.Marshal(s); err == nil {
			schedule = string(b)
		}
	}
	_, err := tx.Exec(`INSERT INTO medications
		(id, patient_id, name, dose_value, dose_unit, strength_note, route, dosage_form, meal_relation,
		 as_needed, must_finish, start_date, start_time, end_date, notes, notes_reminder, color_tag,
		 qty_per_dose, refill_threshold_qty, refill_reminder, is_active, schedule_json, rev,
		 created_at, updated_at, deleted_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET patient_id = excluded.patient_id, name = excluded.name,
			dose_value = excluded.dose_value, dose_unit = excluded.dose_unit,
			strength_note = excluded.strength_note, route = excluded.route,
			dosage_form = excluded.dosage_form, meal_relation = excluded.meal_relation,
			as_needed = excluded.as_needed, must_finish = excluded.must_finish,
			start_date = excluded.start_date, start_time = excluded.start_time,
			end_date = excluded.end_date, notes = excluded.notes,
			notes_reminder = excluded.notes_reminder, color_tag = excluded.color_tag,
			qty_per_dose = excluded.qty_per_dose, refill_threshold_qty = excluded.refill_threshold_qty,
			refill_reminder = excluded.refill_reminder, is_active = excluded.is_active,
			schedule_json = excluded.schedule_json, rev = excluded.rev,
			created_at = excluded.created_at, updated_at = excluded.updated_at,
			deleted_at = excluded.deleted_at`,
		id, strVal(m, "patient_id"), strVal(m, "name"), strVal(m, "dose_value"),
		strVal(m, "dose_unit"), strVal(m, "strength_note"), strVal(m, "route"),
		strVal(m, "dosage_form"), strVal(m, "meal_relation"), boolInt(boolVal(m, "as_needed")),
		boolInt(boolVal(m, "must_finish")), strVal(m, "start_date"), strVal(m, "start_time"),
		strVal(m, "end_date"), strVal(m, "notes"), strVal(m, "notes_reminder"),
		strVal(m, "color_tag"), strVal(m, "qty_per_dose"), strVal(m, "refill_threshold_qty"),
		boolInt(boolVal(m, "refill_reminder")), boolInt(boolVal(m, "is_active")), schedule,
		intVal(m, "rev"), strVal(m, "created_at"), strVal(m, "updated_at"), nullableVal(m, "deleted_at"))
	return err
}

func applyNoteRow(tx *sql.Tx, id string, m map[string]any) error {
	_, err := tx.Exec(`INSERT INTO patient_notes
		(id, patient_id, note_date, kind, text, source, recorded_by, rev, created_at, updated_at, deleted_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET patient_id = excluded.patient_id,
			note_date = excluded.note_date, kind = excluded.kind, text = excluded.text,
			source = excluded.source, recorded_by = excluded.recorded_by, rev = excluded.rev,
			created_at = excluded.created_at, updated_at = excluded.updated_at,
			deleted_at = excluded.deleted_at`,
		id, strVal(m, "patient_id"), strVal(m, "note_date"), strVal(m, "kind"), strVal(m, "text"),
		strVal(m, "source"), strVal(m, "recorded_by"), intVal(m, "rev"),
		strVal(m, "created_at"), strVal(m, "updated_at"), nullableVal(m, "deleted_at"))
	return err
}

func applyLogRow(tx *sql.Tx, id string, m map[string]any) error {
	var scheduleTimeID any
	if v := strVal(m, "schedule_time_id"); v != "" {
		scheduleTimeID = v
	}
	var supersedesID any
	if v := strVal(m, "supersedes_id"); v != "" {
		supersedesID = v
	}
	_, err := tx.Exec(`INSERT OR REPLACE INTO medication_logs
		(id, patient_id, medication_id, schedule_time_id, slot_date, scheduled_hour, scheduled_minute,
		 scheduled_tz, scheduled_at, status, taken_at, skipped_reason, note, source, recorded_by,
		 supersedes_id, created_at, updated_at, deleted_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		id, strVal(m, "patient_id"), strVal(m, "medication_id"), scheduleTimeID,
		strVal(m, "slot_date"), intVal(m, "scheduled_hour"), intVal(m, "scheduled_minute"),
		strVal(m, "scheduled_tz"), strVal(m, "scheduled_at"), strVal(m, "status"),
		nullableVal(m, "taken_at"), strVal(m, "skipped_reason"), strVal(m, "note"),
		defaultStr(strVal(m, "source"), "self"), strVal(m, "recorded_by"), supersedesID,
		strVal(m, "created_at"), strVal(m, "updated_at"), nullableVal(m, "deleted_at"))
	return err
}

func applyStockRow(tx *sql.Tx, id string, m map[string]any) error {
	_, err := tx.Exec(`INSERT OR REPLACE INTO stock_transactions
		(id, patient_id, medication_id, kind, delta, reason, occurred_at, source, recorded_by, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		id, strVal(m, "patient_id"), strVal(m, "medication_id"), strVal(m, "kind"),
		strVal(m, "delta"), strVal(m, "reason"), strVal(m, "occurred_at"),
		defaultStr(strVal(m, "source"), "self"), strVal(m, "recorded_by"), strVal(m, "created_at"))
	return err
}

func applySettingsRow(tx *sql.Tx, id string, m map[string]any) error {
	snooze := "[5,10,30]"
	if s, ok := m["snooze_minutes"]; ok && s != nil {
		if b, err := json.Marshal(s); err == nil {
			snooze = string(b)
		}
	}
	var existing int
	if err := tx.QueryRow(`SELECT count(*) FROM settings`).Scan(&existing); err != nil {
		return err
	}
	if existing == 0 {
		_, err := tx.Exec(`INSERT INTO settings
			(id, timezone, quiet_start, quiet_end, advance_minutes, snooze_minutes, refill_reminder, rev, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			id, defaultStr(strVal(m, "timezone"), "Asia/Jakarta"), clockVal(strVal(m, "quiet_start")),
			clockVal(strVal(m, "quiet_end")), intVal(m, "advance_minutes"), snooze,
			boolInt(boolVal(m, "refill_reminder")), intVal(m, "rev"), strVal(m, "updated_at"))
		return err
	}
	_, err := tx.Exec(`UPDATE settings SET timezone = ?, quiet_start = ?, quiet_end = ?,
		advance_minutes = ?, snooze_minutes = ?, refill_reminder = ?, rev = ?, updated_at = ?
		WHERE id = (SELECT id FROM settings LIMIT 1)`,
		defaultStr(strVal(m, "timezone"), "Asia/Jakarta"), clockVal(strVal(m, "quiet_start")),
		clockVal(strVal(m, "quiet_end")), intVal(m, "advance_minutes"), snooze,
		boolInt(boolVal(m, "refill_reminder")), intVal(m, "rev"), strVal(m, "updated_at"))
	return err
}

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

func defaultStr(v, fallback string) string {
	if strings.TrimSpace(v) == "" {
		return fallback
	}
	return v
}
