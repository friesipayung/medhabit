package app

import (
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/shopspring/decimal"

	"github.com/friesipayung/medhabit/apps/mobile/internal/store"
	"github.com/friesipayung/medhabit/apps/mobile/internal/sync"
	"github.com/friesipayung/medhabit/pkg/domain"
)

// Bootstrap memuat data awal aplikasi.
func (a *App) Bootstrap() (Bootstrap, error) {
	if err := a.st.EnsureLocalData(); err != nil {
		return Bootstrap{}, err
	}
	sv, st, err := a.settingsView()
	if err != nil {
		return Bootstrap{}, err
	}
	patients, err := a.st.ListPatients()
	if err != nil {
		return Bootstrap{}, err
	}
	views := make([]PatientView, 0, len(patients))
	active := st.ActivePatientID
	for _, p := range patients {
		views = append(views, patientView(p))
		if active == "" && p.IsSelf {
			active = p.ID
		}
	}
	if active == "" && len(views) > 0 {
		active = views[0].ID
	}
	if active != "" && active != st.ActivePatientID {
		if err := a.st.SetActivePatientID(active); err != nil {
			return Bootstrap{}, err
		}
		sv.ActivePatientID = active
	}
	return Bootstrap{Onboarded: sv.Onboarded, Settings: sv, Patients: views, Version: Version, ServerURL: a.sess.BaseURL()}, nil
}

// Onboard menyimpan nama pengguna dan zona waktu, lalu menandai onboarding selesai.
func (a *App) Onboard(displayName, timezone string) (Bootstrap, error) {
	name := strings.TrimSpace(displayName)
	if name == "" {
		return Bootstrap{}, errors.New("nama wajib diisi")
	}
	if len([]rune(name)) > 80 {
		return Bootstrap{}, errors.New("nama maksimal 80 karakter")
	}
	if timezone == "" {
		timezone = "Asia/Jakarta"
	}
	if _, err := time.LoadLocation(timezone); err != nil {
		timezone = "Asia/Jakarta"
	}
	oldSettings, err := a.st.GetSettings()
	if err != nil {
		return Bootstrap{}, err
	}
	oldSelfRev := 0
	if list, err := a.st.ListPatients(); err == nil {
		for _, p := range list {
			if p.IsSelf {
				oldSelfRev = p.Rev
			}
		}
	}
	if err := a.st.Onboard(name, timezone); err != nil {
		return Bootstrap{}, err
	}
	if connected, _ := a.st.ConnectedUserID(); connected != "" {
		if list, err := a.st.ListPatients(); err == nil {
			for _, p := range list {
				if p.IsSelf {
					a.track("patient", p.ID, "upsert", oldSelfRev, sync.PatientPayload(p))
				}
			}
		}
		if st, err := a.st.GetSettings(); err == nil {
			a.track("settings", connected, "upsert", oldSettings.Rev, sync.SettingsPayload(st))
		}
	}
	return a.Bootstrap()
}

// ListPatients mengembalikan semua profil aktif.
func (a *App) ListPatients() ([]PatientView, error) {
	list, err := a.st.ListPatients()
	if err != nil {
		return nil, err
	}
	out := make([]PatientView, 0, len(list))
	for _, p := range list {
		out = append(out, patientView(p))
	}
	return out, nil
}

// SetActivePatient menyimpan profil aktif yang dipilih pengguna.
func (a *App) SetActivePatient(id string) error {
	if _, err := a.st.GetPatient(id); err != nil {
		return err
	}
	if _, err := a.st.GetSettings(); err != nil {
		return err
	}
	return a.st.SetActivePatientID(id)
}

// SavePatient menambah atau mengubah profil pasien.
func (a *App) SavePatient(in PatientInput) (PatientView, error) {
	in.DisplayName = strings.TrimSpace(in.DisplayName)
	if in.DisplayName == "" {
		return PatientView{}, errors.New("nama pasien wajib diisi")
	}
	if len([]rune(in.DisplayName)) > 80 {
		return PatientView{}, errors.New("nama pasien maksimal 80 karakter")
	}
	if in.BirthDate != "" {
		if _, err := parseDate(in.BirthDate); err != nil {
			return PatientView{}, errors.New("tanggal lahir harus berformat YYYY-MM-DD")
		}
	}
	if in.Sex != "" && in.Sex != "male" && in.Sex != "female" && in.Sex != "unknown" {
		return PatientView{}, errors.New("jenis kelamin tidak dikenal")
	}
	allowed := map[string]bool{"self": true, "child": true, "parent": true, "spouse": true,
		"sibling": true, "friend": true, "cadre": true, "other": true}
	if in.Relation == "" {
		in.Relation = "other"
	}
	if !allowed[in.Relation] {
		return PatientView{}, errors.New("hubungan keluarga tidak dikenal")
	}
	if in.Timezone == "" {
		in.Timezone = "Asia/Jakarta"
	}
	// Pakai zona waktu pengaturan sebagai default profil baru.
	if st, err := a.st.GetSettings(); err == nil && st.Timezone != "" && in.Timezone == "Asia/Jakarta" {
		in.Timezone = st.Timezone
	}
	if _, err := time.LoadLocation(in.Timezone); err != nil {
		return PatientView{}, errors.New("zona waktu tidak dikenal")
	}
	if in.ID == "" {
		created, err := a.st.InsertPatient(store.Patient{
			DisplayName: in.DisplayName, BirthDate: in.BirthDate, Sex: in.Sex,
			Relation: in.Relation, Timezone: in.Timezone,
		})
		if err != nil {
			return PatientView{}, err
		}
		a.track("patient", created.ID, "upsert", 0, sync.PatientPayload(created))
		return patientView(created), nil
	}
	old, err := a.st.GetPatient(in.ID)
	if err != nil {
		return PatientView{}, err
	}
	updated, err := a.st.UpdatePatient(store.Patient{
		ID: in.ID, DisplayName: in.DisplayName, BirthDate: in.BirthDate, Sex: in.Sex,
		Relation: in.Relation, Timezone: in.Timezone,
	})
	if err != nil {
		return PatientView{}, err
	}
	a.track("patient", updated.ID, "upsert", old.Rev, sync.PatientPayload(updated))
	return patientView(updated), nil
}

// DeletePatient menghapus profil terkelola.
func (a *App) DeletePatient(id string) error {
	old, err := a.st.GetPatient(id)
	if err != nil {
		return err
	}
	if err := a.st.DeletePatient(id); err != nil {
		return err
	}
	a.track("patient", id, "delete", old.Rev, map[string]any{})
	return nil
}

// SaveSettings menyimpan preferensi lokal.
func (a *App) SaveSettings(in SettingsView) (SettingsView, error) {
	old, err := a.st.GetSettings()
	if err != nil {
		return SettingsView{}, err
	}
	if in.Timezone == "" {
		in.Timezone = old.Timezone
	}
	if _, err := time.LoadLocation(in.Timezone); err != nil {
		return SettingsView{}, errors.New("zona waktu tidak dikenal")
	}
	if _, _, err := parseClock(in.QuietStart); err != nil {
		return SettingsView{}, errors.New("jam mulai istirahat harus HH:MM")
	}
	if _, _, err := parseClock(in.QuietEnd); err != nil {
		return SettingsView{}, errors.New("jam selesai istirahat harus HH:MM")
	}
	if in.AdvanceMinutes < 0 || in.AdvanceMinutes > 120 {
		return SettingsView{}, errors.New("pengingat awal harus 0–120 menit")
	}
	old.Timezone = in.Timezone
	old.QuietStart = in.QuietStart
	old.QuietEnd = in.QuietEnd
	old.AdvanceMinutes = in.AdvanceMinutes
	old.RefillReminder = in.RefillReminder
	oldRev := old.Rev
	if err := a.st.UpdateSettings(old); err != nil {
		return SettingsView{}, err
	}
	if connected, _ := a.st.ConnectedUserID(); connected != "" {
		if updated, err := a.st.GetSettings(); err == nil {
			a.track("settings", connected, "upsert", oldRev, sync.SettingsPayload(updated))
		}
	}
	sv, _, err := a.settingsView()
	return sv, err
}

// ListMedications mengembalikan daftar obat pasien.
func (a *App) ListMedications(patientID string, includeInactive bool) ([]MedicationView, error) {
	if _, err := a.st.GetPatient(patientID); err != nil {
		return nil, err
	}
	meds, err := a.st.ListMedications(patientID, includeInactive)
	if err != nil {
		return nil, err
	}
	out := make([]MedicationView, 0, len(meds))
	for _, m := range meds {
		v, err := a.medicationView(m)
		if err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, nil
}

// GetMedication mengembalikan satu obat.
func (a *App) GetMedication(id string) (MedicationView, error) {
	m, err := a.st.GetMedication(id)
	if err != nil {
		return MedicationView{}, err
	}
	return a.medicationView(m)
}

// SaveMedication memvalidasi lalu menyimpan obat baru atau perubahan.
func (a *App) SaveMedication(in MedicationInput) (MedicationView, error) {
	in.Name = strings.TrimSpace(in.Name)
	if in.Name == "" {
		return MedicationView{}, errors.New("nama obat wajib diisi")
	}
	if _, err := a.st.GetPatient(in.PatientID); err != nil {
		return MedicationView{}, errors.New("pasien tidak ditemukan")
	}
	in.DoseValue = strings.TrimSpace(in.DoseValue)
	dose, err := decimal.NewFromString(in.DoseValue)
	if err != nil || !dose.IsPositive() {
		return MedicationView{}, errors.New("dosis harus lebih dari 0")
	}
	in.DoseUnit = strings.TrimSpace(in.DoseUnit)
	if in.DoseUnit == "" {
		return MedicationView{}, errors.New("satuan dosis wajib diisi")
	}
	if in.StartDate == "" {
		in.StartDate = time.Now().In(loadLoc("Asia/Jakarta")).Format(domain.DateLayout)
	}
	start, err := parseDate(in.StartDate)
	if err != nil {
		return MedicationView{}, errors.New("tanggal mulai harus YYYY-MM-DD")
	}
	if in.EndDate != "" {
		end, err := parseDate(in.EndDate)
		if err != nil {
			return MedicationView{}, errors.New("tanggal akhir harus YYYY-MM-DD")
		}
		if end.Before(start) {
			return MedicationView{}, errors.New("tanggal akhir tidak boleh sebelum tanggal mulai")
		}
	}
	if in.QtyPerDose == "" {
		in.QtyPerDose = "1"
	}
	qty, err := decimal.NewFromString(in.QtyPerDose)
	if err != nil || !qty.IsPositive() {
		return MedicationView{}, errors.New("jumlah per dosis harus lebih dari 0")
	}
	if strings.TrimSpace(in.RefillThresholdQty) != "" {
		th, err := decimal.NewFromString(in.RefillThresholdQty)
		if err != nil || th.IsNegative() {
			return MedicationView{}, errors.New("ambang stok tidak valid")
		}
	}
	if in.Schedule.Pattern == "prn" || in.AsNeeded {
		in.Schedule.Pattern = "prn"
		in.AsNeeded = true
	} else {
		in.AsNeeded = false
	}
	tz := in.Schedule.ScheduleTimezone
	if tz == "" {
		if p, err := a.st.GetPatient(in.PatientID); err == nil {
			tz = p.Timezone
		}
	}
	sched, err := buildSchedule(in.Schedule, tz)
	if err != nil {
		return MedicationView{}, err
	}
	raw, err := jsonMarshalSchedule(sched)
	if err != nil {
		return MedicationView{}, err
	}
	active := true
	oldRev := 0
	if in.ID != "" {
		old, err := a.st.GetMedication(in.ID)
		if err != nil {
			return MedicationView{}, err
		}
		active = old.Active
		oldRev = old.Rev
	}
	m := store.Medication{
		ID: in.ID, PatientID: in.PatientID, Name: in.Name, DoseValue: dose.String(),
		DoseUnit: in.DoseUnit, StrengthNote: strings.TrimSpace(in.StrengthNote), Route: in.Route,
		DosageForm: in.DosageForm, MealRelation: in.MealRelation, AsNeeded: in.AsNeeded,
		MustFinish: in.MustFinish, StartDate: in.StartDate, StartTime: sched.StartTime,
		EndDate: in.EndDate, Notes: strings.TrimSpace(in.Notes), NotesReminder: in.NotesReminder,
		ColorTag: in.ColorTag, QtyPerDose: qty.String(), RefillThresholdQty: in.RefillThresholdQty,
		RefillReminder: in.RefillReminder, Active: active, ScheduleJSON: raw,
	}
	if in.ID == "" {
		m.ID = domain.NewID()
		m.Active = true
		saved, err := a.st.InsertMedication(m)
		if err != nil {
			return MedicationView{}, err
		}
		a.track("medication", saved.ID, "upsert", 0, sync.MedicationPayload(saved))
		return a.medicationView(saved)
	}
	saved, err := a.st.UpdateMedication(m)
	if err != nil {
		return MedicationView{}, err
	}
	a.track("medication", saved.ID, "upsert", oldRev, sync.MedicationPayload(saved))
	return a.medicationView(saved)
}

func jsonMarshalSchedule(s domain.Schedule) (string, error) {
	// MedicationID tidak masuk JSON (json:"-"), jadi payload hanya aturan jadwal.
	b, err := json.Marshal(s)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

// SetMedicationActive mengaktifkan atau mengarsipkan obat.
func (a *App) SetMedicationActive(id string, active bool) error {
	old, err := a.st.GetMedication(id)
	if err != nil {
		return err
	}
	if err := a.st.SetMedicationActive(id, active); err != nil {
		return err
	}
	if saved, err := a.st.GetMedication(id); err == nil {
		a.track("medication", id, "upsert", old.Rev, sync.MedicationPayload(saved))
	}
	return nil
}

// DeleteMedication menghapus obat.
func (a *App) DeleteMedication(id string) error {
	old, err := a.st.GetMedication(id)
	if err != nil {
		return err
	}
	if err := a.st.DeleteMedication(id); err != nil {
		return err
	}
	a.track("medication", id, "delete", old.Rev, map[string]any{})
	return nil
}

// Stock mengembalikan saldo dan riwayat stok satu obat.
func (a *App) Stock(medID string) (StockView, error) {
	m, err := a.st.GetMedication(medID)
	if err != nil {
		return StockView{}, err
	}
	balance, txs, err := a.stockBalance(medID)
	if err != nil {
		return StockView{}, err
	}
	low := false
	threshold := strings.TrimSpace(m.RefillThresholdQty)
	if threshold != "" {
		if th, err := decimal.NewFromString(threshold); err == nil && balance.LessThanOrEqual(th) {
			low = true
		}
	}
	out := StockView{MedicationID: medID, Balance: balance.String(), Threshold: threshold, Low: low}
	for _, tx := range txs {
		out.Transactions = append(out.Transactions, StockTxView{
			ID: tx.ID, Kind: tx.Kind, Delta: tx.Delta, Reason: tx.Reason, OccurredAt: tx.OccurredAt,
		})
	}
	return out, nil
}

// AddStock menambah stok (restock), mencatat kadaluarsa, atau penyesuaian.
func (a *App) AddStock(in StockInput) (StockView, error) {
	m, err := a.st.GetMedication(in.MedicationID)
	if err != nil {
		return StockView{}, err
	}
	amount, err := decimal.NewFromString(strings.TrimSpace(in.Amount))
	if err != nil {
		return StockView{}, errors.New("jumlah stok tidak valid")
	}
	var delta decimal.Decimal
	switch in.Kind {
	case "restock":
		if !amount.IsPositive() {
			return StockView{}, errors.New("jumlah restock harus lebih dari 0")
		}
		delta = amount
	case "expire":
		if !amount.IsPositive() {
			return StockView{}, errors.New("jumlah kadaluarsa harus lebih dari 0")
		}
		delta = amount.Neg()
	case "adjust":
		if amount.IsZero() {
			return StockView{}, errors.New("penyesuaian tidak boleh 0")
		}
		delta = amount
	default:
		return StockView{}, errors.New("jenis perubahan stok tidak dikenal")
	}
	balance, _, err := a.stockBalance(in.MedicationID)
	if err != nil {
		return StockView{}, err
	}
	if balance.Add(delta).IsNegative() {
		return StockView{}, errors.New("stok tidak boleh negatif")
	}
	tx, err := a.st.InsertStockTransaction(store.StockTransaction{
		PatientID: m.PatientID, MedicationID: m.ID, Kind: in.Kind, Delta: delta.String(),
		Reason: strings.TrimSpace(in.Reason), OccurredAt: time.Now().UTC().Format(time.RFC3339Nano),
	})
	if err != nil {
		return StockView{}, err
	}
	a.track("stock_tx", tx.ID, "append", 0, sync.StockPayload(tx))
	return a.Stock(in.MedicationID)
}
