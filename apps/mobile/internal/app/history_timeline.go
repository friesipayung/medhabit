package app

import (
	"fmt"
	"sort"
	"time"

	"github.com/friesipayung/medhabit/apps/mobile/internal/store"
	"github.com/friesipayung/medhabit/pkg/domain"
)

// historyTimelineItems menyusun dosis terjadwal dan pemakaian PRN per hari.
// Status dosis terjadwal mengikuti aturan domain yang sama dengan kepatuhan.
func historyTimelineItems(slots []domain.Slot, logs []store.Log, names, doseTexts map[string]string, loc *time.Location, now time.Time) map[string][]HistoryDoseView {
	items := make(map[string][]HistoryDoseView)
	active := make(map[string]store.Log, len(logs))
	for _, l := range logs {
		if l.ScheduleTimeID == "" {
			continue
		}
		key := domain.OccurrenceKey(domain.Slot{
			MedicationID:   l.MedicationID,
			ScheduleTimeID: l.ScheduleTimeID,
			SlotDate:       l.SlotDate,
			Hour:           l.ScheduledHour,
			Minute:         l.ScheduledMinute,
		})
		prev, ok := active[key]
		if !ok || newerHistoryLog(l, prev) {
			active[key] = l
		}
	}

	for _, slot := range slots {
		day := slot.ScheduledAt.In(loc).Format(domain.DateLayout)
		item := HistoryDoseView{
			MedicationID: slot.MedicationID,
			Name:         names[slot.MedicationID],
			DoseText:     doseTexts[slot.MedicationID],
			Time:         fmt.Sprintf("%02d:%02d", slot.Hour, slot.Minute),
		}
		var domainLog *domain.Log
		if l, ok := active[domain.OccurrenceKey(slot)]; ok {
			converted := toDomainLog(l)
			domainLog = &converted
			item.Reason = l.SkippedReason
			item.Note = l.Note
			item.RecordedBy = l.Source
			if l.TakenAt != "" {
				if taken := store.ParseTime(l.TakenAt); !taken.IsZero() {
					item.TakenTime = taken.In(loc).Format("15:04")
				}
			}
		}
		item.Status = string(domain.ClassifySlot(slot, domainLog, 0, now))
		if item.Status != string(domain.StateTaken) && item.Status != string(domain.StateLate) {
			item.TakenTime = ""
		}
		items[day] = append(items[day], item)
	}

	for _, l := range logs {
		if l.ScheduleTimeID != "" {
			continue
		}
		item := HistoryDoseView{
			MedicationID: l.MedicationID,
			Name:         names[l.MedicationID],
			DoseText:     doseTexts[l.MedicationID],
			Time:         fmt.Sprintf("%02d:%02d", l.ScheduledHour, l.ScheduledMinute),
			Status:       l.Status,
			Reason:       l.SkippedReason,
			Note:         l.Note,
			RecordedBy:   l.Source,
			PRN:          true,
		}
		if item.Status == "" {
			item.Status = string(domain.StatusTaken)
		}
		if l.TakenAt != "" {
			if taken := store.ParseTime(l.TakenAt); !taken.IsZero() {
				item.TakenTime = taken.In(loc).Format("15:04")
				item.Time = item.TakenTime
			}
		}
		items[l.SlotDate] = append(items[l.SlotDate], item)
	}

	for day := range items {
		sort.SliceStable(items[day], func(i, j int) bool {
			if items[day][i].Time != items[day][j].Time {
				return items[day][i].Time < items[day][j].Time
			}
			if items[day][i].Name != items[day][j].Name {
				return items[day][i].Name < items[day][j].Name
			}
			return items[day][i].MedicationID < items[day][j].MedicationID
		})
	}
	return items
}

func newerHistoryLog(candidate, current store.Log) bool {
	candidateTime := store.ParseTime(candidate.CreatedAt)
	currentTime := store.ParseTime(current.CreatedAt)
	if candidateTime.IsZero() || currentTime.IsZero() {
		return candidate.CreatedAt > current.CreatedAt
	}
	return candidateTime.After(currentTime)
}
