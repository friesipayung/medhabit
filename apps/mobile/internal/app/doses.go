package app

import (
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/shopspring/decimal"

	"github.com/friesipayung/medhabit/apps/mobile/internal/store"
	"github.com/friesipayung/medhabit/apps/mobile/internal/sync"
	"github.com/friesipayung/medhabit/pkg/domain"
)

func toDomainLog(l store.Log) domain.Log {
	return domain.Log{
		ID: l.ID, MedicationID: l.MedicationID, ScheduleTimeID: l.ScheduleTimeID,
		SlotDate: l.SlotDate, ScheduledHour: l.ScheduledHour, ScheduledMinute: l.ScheduledMinute,
		ScheduledAt: store.NullTime(l.ScheduledAt), Status: domain.LogStatus(l.Status),
		TakenAt: store.NullTime(l.TakenAt), SkippedReason: l.SkippedReason,
		Source: domain.Source(l.Source), SupersedesID: l.SupersedesID,
		CreatedAt: store.ParseTime(l.CreatedAt), DeletedAt: store.NullTime(l.DeletedAt),
	}
}

func doseLabel(l domain.TimeLabel) string {
	switch l {
	case domain.LabelMorning:
		return "Pagi"
	case domain.LabelAfternoon:
		return "Siang"
	case domain.LabelEvening:
		return "Sore"
	case domain.LabelDawn:
		return "Subuh"
	default:
		return "Malam"
	}
}

func doseText(value, unit string) string {
	v := strings.TrimSpace(value)
	if d, err := decimal.NewFromString(strings.ReplaceAll(v, ",", ".")); err == nil {
		v = d.String()
	}
	u := strings.TrimSpace(unit)
	if v == "" {
		return u
	}
	if u == "" {
		return v
	}
	return v + " " + u
}

func formatDateID(t time.Time) string {
	hari := [...]string{"Minggu", "Senin", "Selasa", "Rabu", "Kamis", "Jumat", "Sabtu"}
	bulan := [...]string{"", "Januari", "Februari", "Maret", "April", "Mei", "Juni", "Juli",
		"Agustus", "September", "Oktober", "November", "Desember"}
	return fmt.Sprintf("%s, %d %s %d", hari[t.Weekday()], t.Day(), bulan[int(t.Month())], t.Year())
}

func weekdayID(t time.Time) string {
	return [...]string{"Minggu", "Senin", "Selasa", "Rabu", "Kamis", "Jumat", "Sabtu"}[t.Weekday()]
}

func roundPercent(ratio *float64) int {
	if ratio == nil {
		return 0
	}
	v := int(*ratio*100 + 0.5)
	if v < 0 {
		return 0
	}
	if v > 100 {
		return 100
	}
	return v
}

func adherenceView(s domain.AdherenceSummary) AdherenceView {
	return AdherenceView{
		Scheduled: s.ScheduledDoses, Taken: s.TakenDoses, Late: s.LateDoses,
		Skipped: s.SkippedDoses, Missed: s.MissedDoses, Pending: s.PendingDoses,
		Percent: roundPercent(s.Ratio),
	}
}

// Today mengembalikan ringkasan dosis pada tanggal lokal tertentu (kosong = hari ini).
// date wajib berformat YYYY-MM-DD.
func (a *App) Today(patientID, date string) (TodayView, error) {
	patient, err := a.st.GetPatient(patientID)
	if err != nil {
		return TodayView{}, err
	}
	loc := loadLoc(patient.Timezone)
	now := time.Now()
	day := now.In(loc)
	if strings.TrimSpace(date) != "" {
		parsed, err := time.ParseInLocation(domain.DateLayout, date, loc)
		if err != nil {
			return TodayView{}, errors.New("tanggal harus berformat YYYY-MM-DD")
		}
		day = parsed
	}
	dateStr := day.Format(domain.DateLayout)
	dayStart := time.Date(day.Year(), day.Month(), day.Day(), 0, 0, 0, 0, loc)
	logs, err := a.st.ListLogs(patient.ID, dateStr, dateStr)
	if err != nil {
		return TodayView{}, err
	}
	logByKey := make(map[string]store.Log)
	prnLogs := make(map[string]int)
	for _, l := range logs {
		if l.ScheduleTimeID == "" {
			prnLogs[l.MedicationID]++
			continue
		}
		slot := domain.Slot{MedicationID: l.MedicationID, ScheduleTimeID: l.ScheduleTimeID,
			SlotDate: l.SlotDate, Hour: l.ScheduledHour, Minute: l.ScheduledMinute}
		logByKey[domain.OccurrenceKey(slot)] = l
	}

	meds, err := a.st.ListMedications(patient.ID, false)
	if err != nil {
		return TodayView{}, err
	}
	view := TodayView{
		Patient: patientView(patient), Date: dateStr, DateLabel: formatDateID(day),
		Now: now.In(loc).Format(time.RFC3339),
	}
	for _, m := range meds {
		dm, err := a.medicationDomain(m)
		if err != nil {
			return TodayView{}, err
		}
		mv, err := a.medicationView(m)
		if err != nil {
			return TodayView{}, err
		}
		if mv.StockLow {
			view.LowStock = append(view.LowStock, mv)
		}
		if dm.Schedule.Pattern == domain.PatternPRN {
			used := prnLogs[m.ID]
			max := dm.Schedule.PRNMaxPerDay
			view.PRN = append(view.PRN, PRNView{
				MedicationID: m.ID, Name: m.Name, StrengthNote: m.StrengthNote,
				DoseText: doseText(m.DoseValue, m.DoseUnit), UsedToday: used, MaxPerDay: max,
				CanRecord: max == 0 || used < max, Stock: mv.Stock, StockLow: mv.StockLow,
			})
			continue
		}
		slots := domain.Occurrences(dm.Schedule, dm.StartDate, dm.EndDate, dayStart, dayStart, loc)
		for _, slot := range slots {
			key := domain.OccurrenceKey(slot)
			var logPtr *domain.Log
			note := ""
			status := "later"
			if st, ok := logByKey[key]; ok {
				dl := toDomainLog(st)
				logPtr = &dl
				status = st.Status
				note = st.Note
			} else if now.Before(slot.ScheduledAt) {
				status = "later"
			} else if now.Before(domain.MissedDeadline(slot, dm.Schedule.ToleranceMinutes)) ||
				now.Equal(domain.MissedDeadline(slot, dm.Schedule.ToleranceMinutes)) {
				status = "due"
			} else {
				status = "missed"
			}
			dv := DoseView{
				Key: key, MedicationID: m.ID, Name: m.Name, StrengthNote: m.StrengthNote,
				DoseText: doseText(m.DoseValue, m.DoseUnit), TimeID: slot.ScheduleTimeID,
				Time: fmt.Sprintf("%02d:%02d", slot.Hour, slot.Minute), Label: doseLabel(slot.Label),
				Status: status, ScheduledAt: slot.ScheduledAt.Format(time.RFC3339),
				ToleranceMinutes: dm.Schedule.ToleranceMinutes,
			}
			if logPtr != nil {
				if logPtr.TakenAt != nil {
					dv.TakenAt = logPtr.TakenAt.In(loc).Format(time.RFC3339)
				}
				dv.RecordedBy = string(logPtr.Source)
				dv.Reason = logPtr.SkippedReason
				dv.Note = note
			}
			view.Items = append(view.Items, dv)
		}
	}
	sort.SliceStable(view.Items, func(i, j int) bool {
		if view.Items[i].ScheduledAt != view.Items[j].ScheduledAt {
			return view.Items[i].ScheduledAt < view.Items[j].ScheduledAt
		}
		return view.Items[i].Name < view.Items[j].Name
	})
	for i := range view.Items {
		it := &view.Items[i]
		switch it.Status {
		case "taken", "late":
			view.Taken++
		case "skipped":
			view.Skipped++
		case "missed":
			view.Missed++
		case "due":
			view.Due++
		case "later":
			view.Later++
		}
		if it.Status != "later" {
			view.TotalDue++
		}
	}
	if view.Taken > 0 && view.TotalDue > 0 {
		view.Percent = int(float64(view.Taken)/float64(view.TotalDue)*100 + 0.5)
	}
	for i := range view.Items {
		if view.Items[i].Status == "due" {
			next := view.Items[i]
			view.Next = &next
			break
		}
	}
	if view.Next == nil {
		for i := range view.Items {
			if view.Items[i].Status == "later" {
				next := view.Items[i]
				view.Next = &next
				break
			}
		}
	}
	return view, nil
}

// RecordDose mencatat dosis terjadwal atau PRN.
func (a *App) RecordDose(in DoseActionInput) (TodayView, error) {
	patient, err := a.st.GetPatient(in.PatientID)
	if err != nil {
		return TodayView{}, err
	}
	med, err := a.st.GetMedication(in.MedicationID)
	if err != nil {
		return TodayView{}, errors.New("obat tidak ditemukan")
	}
	if med.PatientID != patient.ID {
		return TodayView{}, errors.New("obat bukan milik pasien ini")
	}
	dm, err := a.medicationDomain(med)
	if err != nil {
		return TodayView{}, err
	}
	loc := loadLoc(patient.Timezone)
	now := time.Now()
	if in.Action != "taken" && in.Action != "skipped" {
		return TodayView{}, errors.New("aksi dosis tidak dikenal")
	}
	// PRN: tanpa occurrence terjadwal, maksimal per hari.
	if in.PRN || dm.Schedule.Pattern == domain.PatternPRN {
		if in.Action != "taken" {
			return TodayView{}, errors.New("dosis PRN hanya dapat dicatat sebagai diminum")
		}
		dateStr := in.SlotDate
		if dateStr == "" {
			dateStr = now.In(loc).Format(domain.DateLayout)
		}
		if _, err := time.ParseInLocation(domain.DateLayout, dateStr, loc); err != nil {
			return TodayView{}, errors.New("tanggal tidak valid")
		}
		logs, err := a.st.ListLogs(patient.ID, dateStr, dateStr)
		if err != nil {
			return TodayView{}, err
		}
		used := 0
		for _, l := range logs {
			if l.MedicationID == med.ID && l.ScheduleTimeID == "" {
				used++
			}
		}
		if dm.Schedule.PRNMaxPerDay > 0 && used >= dm.Schedule.PRNMaxPerDay {
			return TodayView{}, fmt.Errorf("batas pemakaian PRN hari ini (%d×) sudah tercapai", dm.Schedule.PRNMaxPerDay)
		}
		localNow := now.In(loc)
		saved, err := a.st.InsertPRNLog(store.Log{
			ID: domain.NewID(), PatientID: patient.ID, MedicationID: med.ID, SlotDate: dateStr,
			ScheduledHour: localNow.Hour(), ScheduledMinute: localNow.Minute(), ScheduledTZ: patient.Timezone,
			Status: string(domain.StatusTaken), TakenAt: now.Format(time.RFC3339Nano), Note: strings.TrimSpace(in.Note),
			Source: string(domain.SourceSelf), CreatedAt: now.Format(time.RFC3339Nano),
		})
		if err != nil {
			return TodayView{}, err
		}
		a.track("medication_log", saved.ID, "append", 0, sync.LogPayload(saved))
		_ = a.consumeStock(patient.ID, med)
		return a.Today(patient.ID, dateStr)
	}

	if in.SlotDate == "" || in.TimeID == "" {
		return TodayView{}, errors.New("slot dosis tidak lengkap")
	}
	slotDay, err := time.ParseInLocation(domain.DateLayout, in.SlotDate, loc)
	if err != nil {
		return TodayView{}, errors.New("tanggal dosis tidak valid")
	}
	if in.Hour < 0 || in.Hour > 23 || in.Minute < 0 || in.Minute > 59 {
		return TodayView{}, errors.New("jam dosis tidak valid")
	}
	slot := domain.Slot{
		MedicationID: med.ID, ScheduleTimeID: in.TimeID, SlotDate: in.SlotDate,
		Hour: in.Hour, Minute: in.Minute,
		ScheduledAt: time.Date(slotDay.Year(), slotDay.Month(), slotDay.Day(), in.Hour, in.Minute, 0, 0, loc),
	}
	key := domain.OccurrenceKey(slot)
	existing, err := a.st.FindLog(med.ID, in.TimeID, in.SlotDate, in.Hour, in.Minute)
	hasExisting := err == nil
	if err != nil && !errors.Is(err, store.ErrNotFound) {
		return TodayView{}, err
	}
	l := store.Log{
		ID: domain.OccurrenceUUID(key), PatientID: patient.ID, MedicationID: med.ID,
		ScheduleTimeID: in.TimeID, SlotDate: in.SlotDate, ScheduledHour: in.Hour,
		ScheduledMinute: in.Minute, ScheduledTZ: patient.Timezone,
		ScheduledAt: slot.ScheduledAt.Format(time.RFC3339Nano),
		Source:      string(domain.SourceSelf), Note: strings.TrimSpace(in.Note),
	}
	if in.Action == "taken" {
		takenAt := now
		if tt := strings.TrimSpace(in.TakenTime); tt != "" {
			clock, parseErr := time.Parse("15:04", tt)
			if parseErr != nil {
				return TodayView{}, errors.New("waktu diminum harus HH:MM")
			}
			takenAt = time.Date(slotDay.Year(), slotDay.Month(), slotDay.Day(), clock.Hour(), clock.Minute(), 0, 0, loc)
			if takenAt.After(now.In(loc).Add(time.Minute)) {
				return TodayView{}, errors.New("waktu diminum tidak boleh di masa depan")
			}
		}
		l.Status = string(domain.TakenStatus(slot, takenAt, dm.Schedule.ToleranceMinutes))
		l.TakenAt = takenAt.Format(time.RFC3339Nano)
	} else {
		l.Status = string(domain.StatusSkipped)
		l.SkippedReason = strings.TrimSpace(in.Reason)
		if l.SkippedReason == "" {
			l.SkippedReason = "Tidak disebutkan"
		}
	}
	if hasExisting {
		same := false
		if in.Action == "taken" && (existing.Status == string(domain.StatusTaken) || existing.Status == string(domain.StatusLate)) {
			same = existing.Note == l.Note
			if same && strings.TrimSpace(in.TakenTime) != "" {
				same = sameTakenMinute(existing.TakenAt, l.TakenAt, loc) && existing.Status == l.Status
			}
		}
		if in.Action == "skipped" && existing.Status == string(domain.StatusSkipped) && existing.SkippedReason == l.SkippedReason && existing.Note == l.Note {
			same = true
		}
		if same {
			return a.Today(patient.ID, in.SlotDate)
		}
	}
	op := "append"
	if hasExisting {
		if err := a.st.DeleteLog(existing.ID); err != nil {
			return TodayView{}, err
		}
		l.ID = domain.NewID()
		l.SupersedesID = existing.ID
		op = "supersede"
	}
	saved, err := a.st.UpsertLog(l)
	if err != nil {
		return TodayView{}, err
	}
	a.track("medication_log", saved.ID, op, 0, sync.LogPayload(saved))
	// Kurangi stok hanya saat berubah menjadi diminum, bukan saat mengubah catatan.
	if in.Action == "taken" && !(hasExisting && (existing.Status == string(domain.StatusTaken) || existing.Status == string(domain.StatusLate))) {
		_ = a.consumeStock(patient.ID, med)
	}
	return a.Today(patient.ID, in.SlotDate)
}

// consumeStock mencatat pemakaian stok bila saldo mencukupi; kegagalan stok tidak membatalkan log dosis.
func (a *App) consumeStock(patientID string, med store.Medication) error {
	qty, err := decimal.NewFromString(med.QtyPerDose)
	if err != nil || !qty.IsPositive() {
		return nil
	}
	balance, _, err := a.stockBalance(med.ID)
	if err != nil {
		return err
	}
	if balance.LessThan(qty) {
		return nil
	}
	tx, err := a.st.InsertStockTransaction(store.StockTransaction{
		PatientID: patientID, MedicationID: med.ID, Kind: string(domain.StockDose),
		Delta: qty.Neg().String(), Reason: "Dosis diminum", OccurredAt: store.Now(),
	})
	if err != nil {
		return err
	}
	a.track("stock_tx", tx.ID, "append", 0, sync.StockPayload(tx))
	return nil
}

// History mengembalikan ringkasan kepatuhan dan riwayat dosis beberapa hari terakhir.
func (a *App) History(patientID string, days int) (HistoryView, error) {
	patient, err := a.st.GetPatient(patientID)
	if err != nil {
		return HistoryView{}, err
	}
	if days <= 0 {
		days = 14
	}
	if days > 90 {
		days = 90
	}
	loc := loadLoc(patient.Timezone)
	now := time.Now()
	today := now.In(loc)
	to := time.Date(today.Year(), today.Month(), today.Day(), 0, 0, 0, 0, loc)
	from := to.AddDate(0, 0, -(days - 1))
	fromStr, toStr := from.Format(domain.DateLayout), to.Format(domain.DateLayout)
	meds, err := a.st.ListMedications(patient.ID, true)
	if err != nil {
		return HistoryView{}, err
	}
	names := make(map[string]string, len(meds))
	doseTexts := make(map[string]string, len(meds))
	var allSlots []domain.Slot
	for _, m := range meds {
		names[m.ID] = m.Name
		doseTexts[m.ID] = doseText(m.DoseValue, m.DoseUnit)
		dm, err := a.medicationDomain(m)
		if err != nil {
			return HistoryView{}, err
		}
		if dm.Schedule.Pattern == domain.PatternPRN {
			continue
		}
		allSlots = append(allSlots, domain.Occurrences(dm.Schedule, dm.StartDate, dm.EndDate, from, to, loc)...)
	}
	logRows, err := a.st.ListLogs(patient.ID, fromStr, toStr)
	if err != nil {
		return HistoryView{}, err
	}
	var logs []domain.Log
	for _, l := range logRows {
		logs = append(logs, toDomainLog(l))
	}
	sum := domain.Adherence(allSlots, logs, from, to, now, loc)
	daily := domain.AdherenceByDay(allSlots, logs, from, to, now, loc)
	byMed := domain.AdherenceByMedication(allSlots, logs, names, from, to, now, loc)
	view := HistoryView{
		Patient: patientView(patient), From: fromStr, To: toStr, Days: days,
		Summary: adherenceView(sum),
	}
	itemsByDay := historyTimelineItems(allSlots, logRows, names, doseTexts, loc, now)
	for _, d := range daily {
		parsed, _ := time.Parse(domain.DateLayout, d.Date)
		items := itemsByDay[d.Date]
		if items == nil {
			items = []HistoryDoseView{}
		}
		view.Daily = append(view.Daily, DayAdherenceView{
			Date: d.Date, Weekday: weekdayID(parsed), Scheduled: d.ScheduledDoses,
			Taken: d.TakenDoses, Late: d.LateDoses, Skipped: d.SkippedDoses,
			Missed: d.MissedDoses, Pending: d.PendingDoses, Percent: roundPercent(d.Ratio),
			Items: items,
		})
	}
	for _, m := range byMed {
		dm := MedicationView{}
		for _, mv := range meds {
			if mv.ID == m.MedicationID {
				dm = mustMedicationView(a, mv)
				break
			}
		}
		view.Medications = append(view.Medications, MedAdherenceView{
			MedicationID: m.MedicationID, Name: names[m.MedicationID],
			DoseText: doseText(dm.DoseValue, dm.DoseUnit), Scheduled: m.ScheduledDoses,
			Taken: m.TakenDoses, Late: m.LateDoses, Skipped: m.SkippedDoses,
			Missed: m.MissedDoses, Pending: m.PendingDoses, Percent: roundPercent(m.Ratio),
		})
	}
	logRowsSorted := append([]store.Log(nil), logRows...)
	sort.SliceStable(logRowsSorted, func(i, j int) bool {
		if logRowsSorted[i].SlotDate != logRowsSorted[j].SlotDate {
			return logRowsSorted[i].SlotDate > logRowsSorted[j].SlotDate
		}
		if logRowsSorted[i].ScheduledHour != logRowsSorted[j].ScheduledHour {
			return logRowsSorted[i].ScheduledHour > logRowsSorted[j].ScheduledHour
		}
		return logRowsSorted[i].ScheduledMinute > logRowsSorted[j].ScheduledMinute
	})
	for _, l := range logRowsSorted {
		mv := MedicationView{}
		for _, m := range meds {
			if m.ID == l.MedicationID {
				mv = mustMedicationView(a, m)
				break
			}
		}
		hv := HistoryLogView{
			ID: l.ID, MedicationID: l.MedicationID, Name: names[l.MedicationID],
			DoseText: doseText(mv.DoseValue, mv.DoseUnit), Date: l.SlotDate,
			Time:   fmt.Sprintf("%02d:%02d", l.ScheduledHour, l.ScheduledMinute),
			Status: l.Status, Reason: l.SkippedReason, Note: l.Note, TakenAt: l.TakenAt,
			RecordedBy: l.Source,
			PRN:        l.ScheduleTimeID == "",
		}
		if l.TakenAt != "" {
			if t := store.ParseTime(l.TakenAt); !t.IsZero() {
				hv.Time = t.In(loc).Format("15:04")
			}
		}
		view.Logs = append(view.Logs, hv)
	}
	if len(view.Logs) > 100 {
		view.Logs = view.Logs[:100]
	}
	return view, nil
}

func mustMedicationView(a *App, m store.Medication) MedicationView {
	v, err := a.medicationView(m)
	if err != nil {
		return MedicationView{ID: m.ID, Name: m.Name, DoseValue: m.DoseValue, DoseUnit: m.DoseUnit}
	}
	return v
}
