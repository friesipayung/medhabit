package app

import (
	"testing"
	"time"

	"github.com/friesipayung/medhabit/apps/mobile/internal/store"
	"github.com/friesipayung/medhabit/pkg/domain"
)

func TestHistoryTimelineItems(t *testing.T) {
	loc := time.FixedZone("WIB", 7*3600)
	now := time.Date(2026, 12, 27, 12, 0, 0, 0, loc)

	slot := func(medID, timeID, date string, hour, minute int) domain.Slot {
		return domain.Slot{
			MedicationID:   medID,
			ScheduleTimeID: timeID,
			SlotDate:       date,
			Hour:           hour,
			Minute:         minute,
			ScheduledAt:    time.Date(2026, 12, 26, hour, minute, 0, 0, loc),
		}
	}
	slots := []domain.Slot{
		slot("med-a", "t-a", "2026-12-26", 8, 0),
		slot("med-b", "t-b", "2026-12-26", 12, 0),
		slot("med-c", "t-c", "2026-12-26", 17, 0),
		slot("med-d", "t-d", "2026-12-26", 20, 0),
		slot("med-e", "t-e", "2026-12-27", 18, 0),
	}
	slots[4].ScheduledAt = time.Date(2026, 12, 27, 18, 0, 0, 0, loc)

	logs := []store.Log{
		{
			MedicationID: "med-a", ScheduleTimeID: "t-a", SlotDate: "2026-12-26",
			ScheduledHour: 8, ScheduledMinute: 0, Status: "taken", Source: "self",
			TakenAt: "2026-12-26T08:05:00+07:00", Note: "Sesudah makan",
			CreatedAt: "2026-12-26T08:05:00+07:00",
		},
		{
			MedicationID: "med-b", ScheduleTimeID: "t-b", SlotDate: "2026-12-26",
			ScheduledHour: 12, ScheduledMinute: 0, Status: "late", Source: "caregiver",
			TakenAt:   "2026-12-26T13:30:00+07:00",
			CreatedAt: "2026-12-26T13:30:00+07:00",
		},
		{
			MedicationID: "med-a", SlotDate: "2026-12-26",
			ScheduledHour: 21, ScheduledMinute: 15, Status: "taken",
			TakenAt: "2026-12-26T21:15:00+07:00", Note: "Nyeri kepala",
			CreatedAt: "2026-12-26T21:15:00+07:00",
		},
	}
	names := map[string]string{
		"med-a": "Amoxicillin",
		"med-b": "Paracetamol",
		"med-c": "Vitamin D",
		"med-d": "Zinc",
		"med-e": "Antasida",
	}
	doseTexts := map[string]string{
		"med-a": "1 kapsul",
		"med-b": "1 tablet",
		"med-c": "1 kapsul",
		"med-d": "1 tablet",
		"med-e": "1 tablet",
	}

	items := historyTimelineItems(slots, logs, names, doseTexts, loc, now)
	day := items["2026-12-26"]
	if len(day) != 5 {
		t.Fatalf("item 2026-12-26 = %d, mau 5: %+v", len(day), day)
	}
	if day[0].Name != "Amoxicillin" || day[0].Status != "taken" || day[0].TakenTime != "08:05" || day[0].Note != "Sesudah makan" || day[0].RecordedBy != "self" {
		t.Fatalf("item taken salah: %+v", day[0])
	}
	if day[1].Name != "Paracetamol" || day[1].Status != "late" || day[1].TakenTime != "13:30" || day[1].RecordedBy != "caregiver" {
		t.Fatalf("item late salah: %+v", day[1])
	}
	if day[2].Name != "Vitamin D" || day[2].Status != "missed" || day[2].TakenTime != "" {
		t.Fatalf("item missed salah: %+v", day[2])
	}
	if day[4].Name != "Amoxicillin" || !day[4].PRN || day[4].Time != "21:15" || day[4].Note != "Nyeri kepala" {
		t.Fatalf("item PRN salah: %+v", day[4])
	}
	today := items["2026-12-27"]
	if len(today) != 1 || today[0].Status != "pending" {
		t.Fatalf("item pending salah: %+v", today)
	}
}
