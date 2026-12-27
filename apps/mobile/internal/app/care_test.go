package app

import (
	"encoding/json"
	"testing"
)

func TestParseCareTimes(t *testing.T) {
	times, err := parseCareTimes("08:00, 20:30")
	if err != nil {
		t.Fatalf("parseCareTimes: %v", err)
	}
	if len(times) != 2 {
		t.Fatalf("jumlah jam = %d, ingin 2", len(times))
	}
	if times[0].Hour != 8 || times[0].Minute != 0 {
		t.Fatalf("jam pertama = %02d:%02d", times[0].Hour, times[0].Minute)
	}
	if times[1].Hour != 20 || times[1].Minute != 30 {
		t.Fatalf("jam kedua = %02d:%02d", times[1].Hour, times[1].Minute)
	}
	if times[1].SortOrder != 2 {
		t.Fatalf("sort order = %d, ingin 2", times[1].SortOrder)
	}
	if _, err := parseCareTimes("25:99"); err == nil {
		t.Fatal("jam tidak valid seharusnya ditolak")
	}
}

func TestCareMedicationViewMapping(t *testing.T) {
	raw := json.RawMessage(`{"pattern":"daily","schedule_timezone":"Asia/Jakarta","tolerance_minutes":30,"times_per_day":2,"times":[{"id":"a","hour":7,"minute":15,"label":"morning","sort_order":1},{"id":"b","hour":19,"minute":45,"label":"evening","sort_order":2}]}`)
	dto := careMedicationDTO{
		ID: "med-1", Name: "Obat", DoseValue: float64(0.5), DoseUnit: "tablet",
		StrengthNote: "500 mg", MealRelation: "after_meal", AsNeeded: false, IsActive: true,
		Schedule: raw,
	}
	view := careMedicationView(dto)
	if view.DoseText != "0.5 tablet" {
		t.Fatalf("dose text = %q", view.DoseText)
	}
	if view.DoseValue != "0.5" || view.DoseUnit != "tablet" {
		t.Fatalf("dose = %q %q", view.DoseValue, view.DoseUnit)
	}
	if len(view.Times) != 2 || view.Times[0] != "07:15" || view.Times[1] != "19:45" {
		t.Fatalf("times = %v", view.Times)
	}
}
