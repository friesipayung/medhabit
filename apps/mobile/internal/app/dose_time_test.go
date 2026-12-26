package app

import (
	"testing"
	"time"

	"github.com/friesipayung/medhabit/pkg/domain"
)

func doseStatusForMedication(view TodayView, medicationID string) string {
	for _, item := range view.Items {
		if item.MedicationID == medicationID {
			return item.Status
		}
	}
	return ""
}

func TestRecordDoseMengubahWaktuDiminum(t *testing.T) {
	a := New(openTestStore(t, "dose-time"))
	a.SetAutoSync(false)
	if _, err := a.Bootstrap(); err != nil {
		t.Fatalf("bootstrap: %v", err)
	}
	if _, err := a.Onboard("Uji", "Asia/Jakarta"); err != nil {
		t.Fatalf("onboard: %v", err)
	}
	patients, err := a.ListPatients()
	if err != nil {
		t.Fatalf("list patients: %v", err)
	}
	patientID := ""
	for _, patient := range patients {
		if patient.IsSelf {
			patientID = patient.ID
			break
		}
	}
	if patientID == "" {
		t.Fatal("patient diri tidak ditemukan")
	}
	med, err := a.SaveMedication(MedicationInput{
		PatientID: patientID, Name: "Amoxicillin", DoseValue: "1", DoseUnit: "tablet",
		QtyPerDose: "1", StartDate: "2026-01-01", StartTime: "08:00",
		Schedule: ScheduleView{
			Pattern: "daily", ScheduleTimezone: "Asia/Jakarta", ToleranceMinutes: 60,
			StartTime: "08:00",
			Times:     []TimeView{{ID: domain.NewID(), Hour: 8, Minute: 0, Weekdays: 127}},
		},
	})
	if err != nil {
		t.Fatalf("save medication: %v", err)
	}
	if _, err := a.AddStock(StockInput{PatientID: patientID, MedicationID: med.ID, Kind: "restock", Amount: "10", Reason: "Awal"}); err != nil {
		t.Fatalf("add stock: %v", err)
	}
	slotDate := "2026-01-02"
	input := DoseActionInput{
		PatientID: patientID, MedicationID: med.ID, TimeID: med.Schedule.Times[0].ID,
		SlotDate: slotDate, Hour: 8, Minute: 0, Action: "taken", Note: "Sesudah makan",
		TakenTime: "10:00",
	}
	view, err := a.RecordDose(input)
	if err != nil {
		t.Fatalf("record dose late: %v", err)
	}
	if got := doseStatusForMedication(view, med.ID); got != string(domain.StatusLate) {
		t.Fatalf("status awal %q, mau late", got)
	}
	logs, err := a.st.ListLogs(patientID, slotDate, slotDate)
	if err != nil || len(logs) != 1 {
		t.Fatalf("log awal: len=%d err=%v", len(logs), err)
	}
	firstID := logs[0].ID
	if logs[0].Note != "Sesudah makan" {
		t.Fatalf("catatan hilang: %q", logs[0].Note)
	}

	input.TakenTime = "08:30"
	view, err = a.RecordDose(input)
	if err != nil {
		t.Fatalf("ubah waktu diminum: %v", err)
	}
	if got := doseStatusForMedication(view, med.ID); got != string(domain.StatusTaken) {
		t.Fatalf("status setelah ubah %q, mau taken", got)
	}
	logs, err = a.st.ListLogs(patientID, slotDate, slotDate)
	if err != nil || len(logs) != 1 {
		t.Fatalf("log setelah ubah: len=%d err=%v", len(logs), err)
	}
	if logs[0].ID == firstID {
		t.Fatal("ubah waktu harus membuat log koreksi baru")
	}
	if logs[0].Status != string(domain.StatusTaken) || logs[0].Note != "Sesudah makan" {
		t.Fatalf("log koreksi tidak membawa status atau catatan: %+v", logs[0])
	}
	takenAt, err := time.Parse(time.RFC3339Nano, logs[0].TakenAt)
	if err != nil {
		t.Fatalf("taken_at tidak valid: %v", err)
	}
	loc, _ := time.LoadLocation("Asia/Jakarta")
	if got := takenAt.In(loc).Format("15:04"); got != "08:30" {
		t.Fatalf("taken_at %q, mau 08:30", got)
	}
	stock, err := a.Stock(med.ID)
	if err != nil {
		t.Fatalf("stock: %v", err)
	}
	if stock.Balance != "9" {
		t.Fatalf("stok %q, mau 9 (tidak dikurangi dua kali)", stock.Balance)
	}

	// Menyimpan ulang menit yang sama tidak boleh membuat koreksi baru.
	revisionID := logs[0].ID
	if _, err := a.RecordDose(input); err != nil {
		t.Fatalf("simpan ulang waktu sama: %v", err)
	}
	logs, err = a.st.ListLogs(patientID, slotDate, slotDate)
	if err != nil || len(logs) != 1 || logs[0].ID != revisionID {
		t.Fatalf("simpan ulang membuat log baru: len=%d err=%v", len(logs), err)
	}

	input.TakenTime = "25:00"
	if _, err := a.RecordDose(input); err == nil {
		t.Fatal("waktu di luar 24 jam harus ditolak")
	}
}
