package app

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/friesipayung/medhabit/apps/mobile/internal/store"
	"github.com/friesipayung/medhabit/pkg/domain"
)

func openTestStore(t *testing.T, name string) *store.Store {
	t.Helper()
	st, err := store.Open(filepath.Join(t.TempDir(), name+".db"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	t.Cleanup(func() { _ = st.Close() })
	return st
}

func medInput(v MedicationView) MedicationInput {
	return MedicationInput{
		ID: v.ID, PatientID: v.PatientID, Name: v.Name, DoseValue: v.DoseValue, DoseUnit: v.DoseUnit,
		StrengthNote: v.StrengthNote, Route: v.Route, DosageForm: v.DosageForm, MealRelation: v.MealRelation,
		AsNeeded: v.AsNeeded, MustFinish: v.MustFinish, StartDate: v.StartDate, StartTime: v.StartTime,
		EndDate: v.EndDate, Notes: v.Notes, NotesReminder: v.NotesReminder, ColorTag: v.ColorTag,
		QtyPerDose: v.QtyPerDose, RefillThresholdQty: v.RefillThresholdQty,
		RefillReminder: v.RefillReminder, Active: v.Active, Schedule: v.Schedule,
	}
}

func TestSyncClaimAndConflictLive(t *testing.T) {
	base := os.Getenv("MEDHABIT_INTEGRATION_URL")
	if base == "" {
		t.Skip("MEDHABIT_INTEGRATION_URL tidak diisi")
	}
	t.Setenv("MEDHABIT_SERVER_URL", base)
	suffix := time.Now().UnixNano()
	email := fmt.Sprintf("mobile-%d@example.com", suffix)
	password := "rahasia123"

	// Perangkat satu: data lokal dibuat sebelum akun dipasang.
	a1 := New(openTestStore(t, "device1"))
	a1.SetAutoSync(false)
	if _, err := a1.Bootstrap(); err != nil {
		t.Fatalf("bootstrap 1: %v", err)
	}
	if _, err := a1.Onboard("Ibu Sari", "Asia/Jakarta"); err != nil {
		t.Fatalf("onboard: %v", err)
	}
	child, err := a1.SavePatient(PatientInput{
		DisplayName: "Anak", BirthDate: "2015-05-17", Sex: "male", Relation: "child", Timezone: "Asia/Jakarta",
	})
	if err != nil {
		t.Fatalf("save child: %v", err)
	}
	med, err := a1.SaveMedication(MedicationInput{
		PatientID: child.ID, Name: "Amoxicillin", DoseValue: "1", DoseUnit: "kapsul",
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
	if _, err := a1.AddStock(StockInput{PatientID: child.ID, MedicationID: med.ID, Kind: "restock", Amount: "10", Reason: "Awal"}); err != nil {
		t.Fatalf("add stock: %v", err)
	}
	if _, err := a1.SaveNote(NoteInput{PatientID: child.ID, Date: "2026-12-26", Kind: "symptom", Text: "Batuk malam"}); err != nil {
		t.Fatalf("save note: %v", err)
	}
	jakarta := time.FixedZone("WIB", 7*3600)
	slotDate := time.Now().In(jakarta).Format("2006-01-02")
	if _, err := a1.RecordDose(DoseActionInput{
		PatientID: child.ID, MedicationID: med.ID, TimeID: med.Schedule.Times[0].ID,
		SlotDate: slotDate, Hour: 8, Minute: 0, Action: "taken", Note: "Sesudah makan",
	}); err != nil {
		t.Fatalf("record dose: %v", err)
	}

	state, err := a1.Register("Ibu Sari", email, password)
	if err != nil {
		t.Fatalf("register: %v", err)
	}
	if state.UserID == "" {
		t.Fatal("user id kosong setelah register")
	}
	selfList, err := a1.ListPatients()
	if err != nil {
		t.Fatalf("list patient 1: %v", err)
	}
	for _, p := range selfList {
		if p.IsSelf && p.ID != state.UserID {
			t.Fatalf("self id tidak di-remap: %s != %s", p.ID, state.UserID)
		}
	}
	status1, err := a1.SyncStatus()
	if err != nil {
		t.Fatalf("status 1: %v", err)
	}
	if status1.Pending != 0 || status1.Conflicts != 0 || status1.LastError != "" {
		t.Fatalf("sync awal tidak bersih: %+v", status1)
	}
	if boot1, err := a1.Bootstrap(); err != nil || !boot1.Onboarded {
		t.Fatalf("onboarded setelah klaim: %+v err=%v", boot1, err)
	}
	// Masuk ulang ke akun yang sama tidak boleh mengantre ulang data.
	if _, err := a1.Login(email, password); err != nil {
		t.Fatalf("login ulang perangkat satu: %v", err)
	}
	if statusAgain, err := a1.SyncStatus(); err != nil || statusAgain.Pending != 0 || statusAgain.Conflicts != 0 {
		t.Fatalf("login ulang mengantre data: %+v err=%v", statusAgain, err)
	}
	if _, err := a1.RecordDose(DoseActionInput{
		PatientID: child.ID, MedicationID: med.ID, TimeID: med.Schedule.Times[0].ID,
		SlotDate: slotDate, Hour: 8, Minute: 0, Action: "skipped", Reason: "Mual",
	}); err != nil {
		t.Fatalf("ubah dosis: %v", err)
	}
	if err := a1.Logout(); err == nil {
		t.Fatal("logout harus ditolak saat masih ada perubahan menunggu")
	}
	if _, err := a1.SyncNow(); err != nil {
		t.Fatalf("sync ubah dosis: %v", err)
	}

	// Perangkat dua: masuk ke akun yang sama dan tarik semua data.
	a2 := New(openTestStore(t, "device2"))
	a2.SetAutoSync(false)
	if _, err := a2.Bootstrap(); err != nil {
		t.Fatalf("bootstrap 2: %v", err)
	}
	if _, err := a2.Login(email, password); err != nil {
		t.Fatalf("login 2: %v", err)
	}
	if boot2, err := a2.Bootstrap(); err != nil || !boot2.Onboarded {
		t.Fatalf("onboarded perangkat dua: %+v err=%v", boot2, err)
	}
	patients, err := a2.ListPatients()
	if err != nil {
		t.Fatalf("list patient 2: %v", err)
	}
	if len(patients) != 2 {
		t.Fatalf("pasien perangkat dua = %d, mau 2", len(patients))
	}
	meds, err := a2.ListMedications(child.ID, false)
	if err != nil || len(meds) != 1 {
		t.Fatalf("obat perangkat dua = %d err=%v", len(meds), err)
	}
	if meds[0].Name != "Amoxicillin" || meds[0].Rev == 0 {
		t.Fatalf("obat tidak tersinkron: %+v", meds[0])
	}
	notes, err := a2.ListNotes(child.ID)
	if err != nil || len(notes) != 1 || notes[0].Text != "Batuk malam" {
		t.Fatalf("catatan perangkat dua: %+v err=%v", notes, err)
	}
	stock, err := a2.Stock(med.ID)
	if err != nil {
		t.Fatalf("stock 2: %v", err)
	}
	if stock.Balance != "9" {
		t.Fatalf("saldo stok perangkat dua = %s, mau 9", stock.Balance)
	}
	history, err := a2.History(child.ID, 7)
	if err != nil || len(history.Logs) == 0 {
		t.Fatalf("riwayat perangkat dua kosong: %+v err=%v", history, err)
	}
	skippedSeen := false
	for _, item := range history.Logs {
		if item.Status == "skipped" && item.Reason == "Mual" {
			skippedSeen = true
		}
	}
	if !skippedSeen {
		t.Fatalf("supersede dosis tidak tersinkron: %+v", history.Logs)
	}

	// Konflik: perangkat satu mengubah obat lebih dulu, perangkat dua memakai rev basi.
	med1 := medInput(meds[0])
	med1.Name = "Amoxicillin A"
	if _, err := a1.SaveMedication(med1); err != nil {
		t.Fatalf("ubah obat 1: %v", err)
	}
	if _, err := a1.SyncNow(); err != nil {
		t.Fatalf("sync 1 ubah: %v", err)
	}
	med2 := medInput(meds[0])
	med2.Name = "Amoxicillin B"
	if _, err := a2.SaveMedication(med2); err != nil {
		t.Fatalf("ubah obat 2: %v", err)
	}
	if _, err := a2.SyncNow(); err != nil {
		t.Fatalf("sync 2 ubah: %v", err)
	}
	conflicts, err := a2.Conflicts()
	if err != nil {
		t.Fatalf("conflicts: %v", err)
	}
	if len(conflicts) == 0 {
		t.Fatal("konflik rev basi tidak tercatat")
	}
	after, err := a2.GetMedication(med.ID)
	if err != nil {
		t.Fatalf("get obat setelah konflik: %v", err)
	}
	if after.Name != "Amoxicillin A" {
		t.Fatalf("server tidak menang: nama = %s", after.Name)
	}
	if err := a2.Logout(); err != nil {
		t.Fatalf("logout: %v", err)
	}
	afterLogout, err := a2.ListPatients()
	if err != nil {
		t.Fatalf("list setelah logout: %v", err)
	}
	if len(afterLogout) != 1 || afterLogout[0].ID == state.UserID || afterLogout[0].ID == child.ID {
		t.Fatalf("data akun masih ada setelah logout: %+v", afterLogout)
	}
}
