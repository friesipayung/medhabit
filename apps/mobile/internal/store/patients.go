package store

import (
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/friesipayung/medhabit/pkg/domain"
)

// Patient adalah baris tabel patients.
type Patient struct {
	ID          string
	DisplayName string
	BirthDate   string
	Sex         string
	Relation    string
	IsSelf      bool
	Timezone    string
	Rev         int
	CreatedAt   string
	UpdatedAt   string
	DeletedAt   string
}

// Settings adalah preferensi lokal pengguna.
type Settings struct {
	Timezone        string
	QuietStart      string
	QuietEnd        string
	AdvanceMinutes  int
	SnoozeMinutes   string
	RefillReminder  bool
	Onboarded       bool
	ActivePatientID string
	Rev             int
	UpdatedAt       string
}

func scanPatient(sc interface{ Scan(...any) error }) (Patient, error) {
	var p Patient
	var isSelf int
	var deleted sql.NullString
	err := sc.Scan(&p.ID, &p.DisplayName, &p.BirthDate, &p.Sex, &p.Relation, &isSelf,
		&p.Timezone, &p.Rev, &p.CreatedAt, &p.UpdatedAt, &deleted)
	if err != nil {
		return Patient{}, err
	}
	p.DeletedAt = deleted.String
	p.IsSelf = isSelf == 1
	return p, nil
}

// EnsureLocalData membuat baris settings dan profil diri default bila belum ada.
func (s *Store) EnsureLocalData() error {
	if _, err := s.GetSettings(); errors.Is(err, ErrNotFound) {
		now := Now()
		_, err := s.db.Exec(`INSERT INTO settings (id, timezone, updated_at) VALUES ('local', 'Asia/Jakarta', ?)`, now)
		if err != nil {
			return fmt.Errorf("buat pengaturan lokal: %w", err)
		}
	} else if err != nil {
		return err
	}
	var count int
	if err := s.db.QueryRow(`SELECT count(*) FROM patients WHERE is_self = 1 AND deleted_at IS NULL`).Scan(&count); err != nil {
		return fmt.Errorf("hitung profil diri: %w", err)
	}
	if count == 0 {
		now := Now()
		id := domain.NewID()
		_, err := s.db.Exec(`INSERT INTO patients
			(id, display_name, relation, is_self, timezone, rev, created_at, updated_at)
			VALUES (?, ?, 'self', 1, 'Asia/Jakarta', 1, ?, ?)`, id, "Saya", now, now)
		if err != nil {
			return fmt.Errorf("buat profil diri: %w", err)
		}
	}
	return nil
}

// GetSettings membaca preferensi lokal.
func (s *Store) GetSettings() (Settings, error) {
	var st Settings
	var refill, onboarded int
	err := s.db.QueryRow(`SELECT timezone, quiet_start, quiet_end, advance_minutes, snooze_minutes,
		refill_reminder, onboarded, active_patient_id, rev, updated_at FROM settings
		WHERE id = (SELECT id FROM settings LIMIT 1)`).
		Scan(&st.Timezone, &st.QuietStart, &st.QuietEnd, &st.AdvanceMinutes, &st.SnoozeMinutes,
			&refill, &onboarded, &st.ActivePatientID, &st.Rev, &st.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return Settings{}, ErrNotFound
	}
	if err != nil {
		return Settings{}, err
	}
	st.RefillReminder = refill == 1
	st.Onboarded = onboarded == 1
	return st, nil
}

// SetActivePatientID menyimpan pilihan profil aktif tanpa menaikkan rev settings server.
func (s *Store) SetActivePatientID(id string) error {
	_, err := s.db.Exec(`UPDATE settings SET active_patient_id = ?, updated_at = ?
		WHERE id = (SELECT id FROM settings LIMIT 1)`, id, Now())
	return err
}

// UpdateSettings menyimpan preferensi lokal.
func (s *Store) UpdateSettings(st Settings) error {
	_, err := s.db.Exec(`UPDATE settings SET timezone = ?, quiet_start = ?, quiet_end = ?,
		advance_minutes = ?, snooze_minutes = ?, refill_reminder = ?, active_patient_id = ?,
		updated_at = ?, rev = rev + 1
		WHERE id = (SELECT id FROM settings LIMIT 1)`,
		st.Timezone, st.QuietStart, st.QuietEnd, st.AdvanceMinutes, st.SnoozeMinutes,
		Bool(st.RefillReminder), st.ActivePatientID, Now())
	return err
}

// Onboard menyimpan nama profil diri dan menandai onboarding selesai.
func (s *Store) Onboard(displayName, timezone string) error {
	if timezone == "" {
		timezone = "Asia/Jakarta"
	}
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.Exec(`UPDATE patients SET display_name = ?, timezone = ?, updated_at = ?, rev = rev + 1
		WHERE is_self = 1 AND deleted_at IS NULL`, displayName, timezone, Now()); err != nil {
		return err
	}
	if _, err := tx.Exec(`UPDATE settings SET timezone = ?, onboarded = 1, updated_at = ?, rev = rev + 1
		WHERE id = (SELECT id FROM settings LIMIT 1)`,
		timezone, Now()); err != nil {
		return err
	}
	return tx.Commit()
}

// ListPatients mengembalikan semua profil aktif (termasuk diri sendiri).
func (s *Store) ListPatients() ([]Patient, error) {
	rows, err := s.db.Query(`SELECT id, display_name, birth_date, sex, relation, is_self, timezone,
		rev, created_at, updated_at, deleted_at FROM patients WHERE deleted_at IS NULL
		ORDER BY is_self DESC, display_name COLLATE NOCASE`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Patient
	for rows.Next() {
		p, err := scanPatient(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

// GetPatient membaca satu profil.
func (s *Store) GetPatient(id string) (Patient, error) {
	p, err := scanPatient(s.db.QueryRow(`SELECT id, display_name, birth_date, sex, relation, is_self,
		timezone, rev, created_at, updated_at, deleted_at FROM patients WHERE id = ? AND deleted_at IS NULL`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return Patient{}, ErrNotFound
	}
	return p, err
}

// InsertPatient menambah profil terkelola.
func (s *Store) InsertPatient(p Patient) (Patient, error) {
	if p.ID == "" {
		p.ID = domain.NewID()
	}
	if p.Timezone == "" {
		p.Timezone = "Asia/Jakarta"
	}
	if p.Relation == "" {
		p.Relation = "other"
	}
	now := Now()
	_, err := s.db.Exec(`INSERT INTO patients
		(id, display_name, birth_date, sex, relation, is_self, timezone, rev, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, 0, ?, 1, ?, ?)`,
		p.ID, p.DisplayName, p.BirthDate, p.Sex, p.Relation, p.Timezone, now, now)
	if err != nil {
		return Patient{}, err
	}
	p.IsSelf = false
	p.Rev = 1
	p.CreatedAt, p.UpdatedAt = now, now
	return p, nil
}

// UpdatePatient mengubah profil terkelola. Profil diri hanya boleh ganti nama/tanggal.
func (s *Store) UpdatePatient(p Patient) (Patient, error) {
	old, err := s.GetPatient(p.ID)
	if err != nil {
		return Patient{}, err
	}
	if old.IsSelf {
		p.Relation = "self"
		p.IsSelf = true
	} else if p.Relation == "" || p.Relation == "self" {
		p.Relation = "other"
	}
	_, err = s.db.Exec(`UPDATE patients SET display_name = ?, birth_date = ?, sex = ?, relation = ?,
		timezone = ?, updated_at = ?, rev = rev + 1 WHERE id = ?`,
		p.DisplayName, p.BirthDate, p.Sex, p.Relation, p.Timezone, Now(), p.ID)
	if err != nil {
		return Patient{}, err
	}
	return s.GetPatient(p.ID)
}

// DeletePatient menghapus lunak profil terkelola.
func (s *Store) DeletePatient(id string) error {
	p, err := s.GetPatient(id)
	if err != nil {
		return err
	}
	if p.IsSelf {
		return errors.New("profil diri tidak dapat dihapus")
	}
	_, err = s.db.Exec(`UPDATE patients SET deleted_at = ?, updated_at = ? WHERE id = ?`, Now(), Now(), id)
	if err == nil {
		_, _ = s.db.Exec(`UPDATE settings SET active_patient_id = '' WHERE active_patient_id = ?`, id)
	}
	return err
}

// CountPatients menghitung profil aktif.
func (s *Store) CountPatients() (int, error) {
	var n int
	err := s.db.QueryRow(`SELECT count(*) FROM patients WHERE deleted_at IS NULL`).Scan(&n)
	return n, err
}

// TodayRange mengembalikan rentang hari lokal untuk zona waktu tertentu.
func TodayRange(now time.Time, loc *time.Location) (time.Time, time.Time) {
	local := now.In(loc)
	start := time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, loc)
	return start, start.AddDate(0, 0, 1)
}
