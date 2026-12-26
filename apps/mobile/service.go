package main

import (
	"errors"
	"os"
	"path/filepath"
	"sync"

	"github.com/wailsapp/wails/v3/pkg/application"

	"github.com/friesipayung/medhabit/apps/mobile/internal/app"
	"github.com/friesipayung/medhabit/apps/mobile/internal/session"
	"github.com/friesipayung/medhabit/apps/mobile/internal/store"
	syncengine "github.com/friesipayung/medhabit/apps/mobile/internal/sync"
)

// MedHabitService adalah permukaan binding Wails untuk frontend.
type MedHabitService struct {
	mu      sync.Mutex
	core    *app.App
	dataDir string
}

// NewMedHabitService membuat layanan dengan basis data yang dibuka secara lazy.
func NewMedHabitService() *MedHabitService { return &MedHabitService{} }

// setDataDir menentukan folder data aplikasi (dipanggil setelah application.New).
func (s *MedHabitService) setDataDir(dir string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.dataDir = dir
}

func resolveDataDir() string {
	if p := application.Mobile.StoragePath(); p != "" {
		return filepath.Join(p, "medhabit")
	}
	if base := application.Path(application.PathDataHome); base != "" {
		return filepath.Join(base, "medhabit")
	}
	home, err := os.UserHomeDir()
	if err == nil && home != "" {
		return filepath.Join(home, ".local", "share", "medhabit")
	}
	return filepath.Join(os.TempDir(), "medhabit")
}

// useStore dipakai test untuk menyuntikkan basis data sementara.
func (s *MedHabitService) useStore(st *store.Store) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.core = app.New(st)
}

func (s *MedHabitService) ensure() (*app.App, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.core != nil {
		return s.core, nil
	}
	dir := s.dataDir
	if dir == "" {
		dir = resolveDataDir()
	}
	st, err := store.Open(filepath.Join(dir, "medhabit.db"))
	if err != nil {
		return nil, err
	}
	s.core = app.New(st)
	return s.core, nil
}

func (s *MedHabitService) withApp(fn func(*app.App) error) error {
	a, err := s.ensure()
	if err != nil {
		return err
	}
	return fn(a)
}

// Bootstrap memuat data awal aplikasi.
func (s *MedHabitService) Bootstrap() (app.Bootstrap, error) {
	a, err := s.ensure()
	if err != nil {
		return app.Bootstrap{}, err
	}
	return a.Bootstrap()
}

// Onboard menyimpan nama dan zona waktu, lalu menandai onboarding selesai.
func (s *MedHabitService) Onboard(displayName, timezone string) (app.Bootstrap, error) {
	a, err := s.ensure()
	if err != nil {
		return app.Bootstrap{}, err
	}
	return a.Onboard(displayName, timezone)
}

// ListPatients mengembalikan semua profil.
func (s *MedHabitService) ListPatients() ([]app.PatientView, error) {
	a, err := s.ensure()
	if err != nil {
		return nil, err
	}
	return a.ListPatients()
}

// SetActivePatient mengganti profil aktif.
func (s *MedHabitService) SetActivePatient(id string) error {
	a, err := s.ensure()
	if err != nil {
		return err
	}
	return a.SetActivePatient(id)
}

// SavePatient menambah atau mengubah profil.
func (s *MedHabitService) SavePatient(in app.PatientInput) (app.PatientView, error) {
	a, err := s.ensure()
	if err != nil {
		return app.PatientView{}, err
	}
	return a.SavePatient(in)
}

// DeletePatient menghapus profil terkelola.
func (s *MedHabitService) DeletePatient(id string) error {
	a, err := s.ensure()
	if err != nil {
		return err
	}
	return a.DeletePatient(id)
}

// SaveSettings menyimpan preferensi lokal.
func (s *MedHabitService) SaveSettings(in app.SettingsView) (app.SettingsView, error) {
	a, err := s.ensure()
	if err != nil {
		return app.SettingsView{}, err
	}
	return a.SaveSettings(in)
}

// ListMedications mengembalikan daftar obat.
func (s *MedHabitService) ListMedications(patientID string, includeInactive bool) ([]app.MedicationView, error) {
	a, err := s.ensure()
	if err != nil {
		return nil, err
	}
	return a.ListMedications(patientID, includeInactive)
}

// GetMedication mengembalikan satu obat.
func (s *MedHabitService) GetMedication(id string) (app.MedicationView, error) {
	a, err := s.ensure()
	if err != nil {
		return app.MedicationView{}, err
	}
	return a.GetMedication(id)
}

// SaveMedication menyimpan obat.
func (s *MedHabitService) SaveMedication(in app.MedicationInput) (app.MedicationView, error) {
	a, err := s.ensure()
	if err != nil {
		return app.MedicationView{}, err
	}
	return a.SaveMedication(in)
}

// SetMedicationActive mengarsipkan atau mengaktifkan obat.
func (s *MedHabitService) SetMedicationActive(id string, active bool) error {
	a, err := s.ensure()
	if err != nil {
		return err
	}
	return a.SetMedicationActive(id, active)
}

// DeleteMedication menghapus obat.
func (s *MedHabitService) DeleteMedication(id string) error {
	a, err := s.ensure()
	if err != nil {
		return err
	}
	return a.DeleteMedication(id)
}

// Stock mengembalikan saldo dan riwayat stok.
func (s *MedHabitService) Stock(medID string) (app.StockView, error) {
	a, err := s.ensure()
	if err != nil {
		return app.StockView{}, err
	}
	return a.Stock(medID)
}

// AddStock menambah/menyesuaikan stok.
func (s *MedHabitService) AddStock(in app.StockInput) (app.StockView, error) {
	a, err := s.ensure()
	if err != nil {
		return app.StockView{}, err
	}
	return a.AddStock(in)
}

// Today mengembalikan data layar Hari ini.
func (s *MedHabitService) Today(patientID, date string) (app.TodayView, error) {
	a, err := s.ensure()
	if err != nil {
		return app.TodayView{}, err
	}
	return a.Today(patientID, date)
}

// RecordDose mencatat dosis diminum atau dilewati.
func (s *MedHabitService) RecordDose(in app.DoseActionInput) (app.TodayView, error) {
	a, err := s.ensure()
	if err != nil {
		return app.TodayView{}, err
	}
	return a.RecordDose(in)
}

// History mengembalikan ringkasan kepatuhan dan riwayat.
func (s *MedHabitService) History(patientID string, days int) (app.HistoryView, error) {
	a, err := s.ensure()
	if err != nil {
		return app.HistoryView{}, err
	}
	return a.History(patientID, days)
}

// AuthState mengembalikan status sesi tanpa jaringan.
func (s *MedHabitService) AuthState() session.State {
	a, err := s.ensure()
	if err != nil {
		return session.State{}
	}
	return a.AuthState()
}

// RestoreSession memuat sesi tersimpan lalu mencoba refresh token.
func (s *MedHabitService) RestoreSession() (session.State, error) {
	a, err := s.ensure()
	if err != nil {
		return session.State{}, err
	}
	return a.RestoreSession()
}

// Register membuat akun dan menghubungkan data lokal.
func (s *MedHabitService) Register(displayName, email, password string) (session.State, error) {
	a, err := s.ensure()
	if err != nil {
		return session.State{}, err
	}
	return a.Register(displayName, email, password)
}

// Login masuk ke akun dan menggabungkan data lokal.
func (s *MedHabitService) Login(email, password string) (session.State, error) {
	a, err := s.ensure()
	if err != nil {
		return session.State{}, err
	}
	return a.Login(email, password)
}

// Logout keluar dan membersihkan data akun dari perangkat.
func (s *MedHabitService) Logout() error {
	a, err := s.ensure()
	if err != nil {
		return err
	}
	return a.Logout()
}

// SyncStatus mengembalikan ringkasan sinkronisasi.
func (s *MedHabitService) SyncStatus() (syncengine.Status, error) {
	a, err := s.ensure()
	if err != nil {
		return syncengine.Status{}, err
	}
	return a.SyncStatus()
}

// SyncNow menjalankan push dan pull.
func (s *MedHabitService) SyncNow() (syncengine.Status, error) {
	a, err := s.ensure()
	if err != nil {
		return syncengine.Status{}, err
	}
	return a.SyncNow()
}

// HasLocalData menandakan ada data lokal untuk dikonfirmasi saat klaim.
func (s *MedHabitService) HasLocalData() bool {
	a, err := s.ensure()
	if err != nil {
		return false
	}
	return a.HasLocalData()
}

// Conflicts membaca konflik yang belum ditutup.
func (s *MedHabitService) Conflicts() ([]store.Conflict, error) {
	a, err := s.ensure()
	if err != nil {
		return nil, err
	}
	return a.Conflicts()
}

// DismissConflict menutup satu konflik.
func (s *MedHabitService) DismissConflict(id string) error {
	a, err := s.ensure()
	if err != nil {
		return err
	}
	return a.DismissConflict(id)
}

// ListNotes mengembalikan catatan pasien.
func (s *MedHabitService) ListNotes(patientID string) ([]app.NoteView, error) {
	a, err := s.ensure()
	if err != nil {
		return nil, err
	}
	return a.ListNotes(patientID)
}

// SaveNote menambah atau mengubah catatan.
func (s *MedHabitService) SaveNote(in app.NoteInput) (app.NoteView, error) {
	a, err := s.ensure()
	if err != nil {
		return app.NoteView{}, err
	}
	return a.SaveNote(in)
}

// DeleteNote menghapus catatan.
func (s *MedHabitService) DeleteNote(id string) error {
	a, err := s.ensure()
	if err != nil {
		return err
	}
	return a.DeleteNote(id)
}

// Version mengembalikan versi aplikasi.
func (s *MedHabitService) Version() string { return app.Version }

var errServiceNotReady = errors.New("layanan belum siap")

func (s *MedHabitService) withAppErr(fn func(*app.App) error) error {
	if fn == nil {
		return errServiceNotReady
	}
	return s.withApp(fn)
}
