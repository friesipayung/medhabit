package app

// PatientView adalah profil pasien untuk ditampilkan di UI.
type PatientView struct {
	ID          string `json:"id"`
	DisplayName string `json:"displayName"`
	BirthDate   string `json:"birthDate"`
	Sex         string `json:"sex"`
	Relation    string `json:"relation"`
	IsSelf      bool   `json:"isSelf"`
	Timezone    string `json:"timezone"`
}

// SettingsView adalah preferensi lokal.
type SettingsView struct {
	Timezone        string `json:"timezone"`
	QuietStart      string `json:"quietStart"`
	QuietEnd        string `json:"quietEnd"`
	AdvanceMinutes  int    `json:"advanceMinutes"`
	RefillReminder  bool   `json:"refillReminder"`
	Onboarded       bool   `json:"onboarded"`
	ActivePatientID string `json:"activePatientId"`
}

// Bootstrap adalah data awal yang dibutuhkan frontend saat aplikasi dibuka.
type Bootstrap struct {
	Onboarded bool          `json:"onboarded"`
	Settings  SettingsView  `json:"settings"`
	Patients  []PatientView `json:"patients"`
	Version   string        `json:"version"`
	ServerURL string        `json:"serverUrl"`
}

// PatientInput adalah masukan tambah/ubah profil.
type PatientInput struct {
	ID          string `json:"id"`
	DisplayName string `json:"displayName"`
	BirthDate   string `json:"birthDate"`
	Sex         string `json:"sex"`
	Relation    string `json:"relation"`
	Timezone    string `json:"timezone"`
}

// TimeView adalah satu jam pada jadwal.
type TimeView struct {
	ID           string `json:"id"`
	Hour         int    `json:"hour"`
	Minute       int    `json:"minute"`
	Label        string `json:"label"`
	Weekdays     int    `json:"weekdays"`
	DoseOverride string `json:"doseOverride"`
	SortOrder    int    `json:"sortOrder"`
}

// ScheduleView adalah aturan jadwal yang dipakai UI dan domain.
type ScheduleView struct {
	Pattern          string     `json:"pattern"`
	ScheduleTimezone string     `json:"scheduleTimezone"`
	ToleranceMinutes int        `json:"toleranceMinutes"`
	StartTime        string     `json:"startTime"`
	TimesPerDay      int        `json:"timesPerDay"`
	IntervalHours    int        `json:"intervalHours"`
	IntervalMinHours int        `json:"intervalMinHours"`
	DaysOfWeek       int        `json:"daysOfWeek"`
	CycleIntakeDays  int        `json:"cycleIntakeDays"`
	CyclePauseDays   int        `json:"cyclePauseDays"`
	CycleAnchor      string     `json:"cycleAnchor"`
	CycleAnchorDOM   int        `json:"cycleAnchorDom"`
	PRNMaxPerDay     int        `json:"prnMaxPerDay"`
	Times            []TimeView `json:"times"`
}

// MedicationView adalah obat lengkap dengan stok terhitung.
type MedicationView struct {
	ID                 string       `json:"id"`
	PatientID          string       `json:"patientId"`
	Name               string       `json:"name"`
	DoseValue          string       `json:"doseValue"`
	DoseUnit           string       `json:"doseUnit"`
	StrengthNote       string       `json:"strengthNote"`
	Route              string       `json:"route"`
	DosageForm         string       `json:"dosageForm"`
	MealRelation       string       `json:"mealRelation"`
	AsNeeded           bool         `json:"asNeeded"`
	MustFinish         bool         `json:"mustFinish"`
	StartDate          string       `json:"startDate"`
	StartTime          string       `json:"startTime"`
	EndDate            string       `json:"endDate"`
	Notes              string       `json:"notes"`
	NotesReminder      string       `json:"notesReminder"`
	ColorTag           string       `json:"colorTag"`
	QtyPerDose         string       `json:"qtyPerDose"`
	RefillThresholdQty string       `json:"refillThresholdQty"`
	RefillReminder     bool         `json:"refillReminder"`
	Active             bool         `json:"active"`
	Schedule           ScheduleView `json:"schedule"`
	Stock              string       `json:"stock"`
	StockLow           bool         `json:"stockLow"`
	Rev                int          `json:"rev"`
}

// MedicationInput adalah masukan tambah/ubah obat.
type MedicationInput struct {
	ID                 string       `json:"id"`
	PatientID          string       `json:"patientId"`
	Name               string       `json:"name"`
	DoseValue          string       `json:"doseValue"`
	DoseUnit           string       `json:"doseUnit"`
	StrengthNote       string       `json:"strengthNote"`
	Route              string       `json:"route"`
	DosageForm         string       `json:"dosageForm"`
	MealRelation       string       `json:"mealRelation"`
	AsNeeded           bool         `json:"asNeeded"`
	MustFinish         bool         `json:"mustFinish"`
	StartDate          string       `json:"startDate"`
	StartTime          string       `json:"startTime"`
	EndDate            string       `json:"endDate"`
	Notes              string       `json:"notes"`
	NotesReminder      string       `json:"notesReminder"`
	ColorTag           string       `json:"colorTag"`
	QtyPerDose         string       `json:"qtyPerDose"`
	RefillThresholdQty string       `json:"refillThresholdQty"`
	RefillReminder     bool         `json:"refillReminder"`
	Active             bool         `json:"active"`
	Schedule           ScheduleView `json:"schedule"`
}

// DoseView adalah satu dosis terjadwal pada hari terpilih.
type DoseView struct {
	Key              string `json:"key"`
	MedicationID     string `json:"medicationId"`
	Name             string `json:"name"`
	StrengthNote     string `json:"strengthNote"`
	DoseText         string `json:"doseText"`
	TimeID           string `json:"timeId"`
	Time             string `json:"time"`
	Label            string `json:"label"`
	Status           string `json:"status"`
	ScheduledAt      string `json:"scheduledAt"`
	TakenAt          string `json:"takenAt"`
	RecordedBy       string `json:"recordedBy"`
	Reason           string `json:"reason"`
	Note             string `json:"note"`
	ToleranceMinutes int    `json:"toleranceMinutes"`
}

// PRNView adalah obat sesuai kebutuhan pada hari terpilih.
type PRNView struct {
	MedicationID string `json:"medicationId"`
	Name         string `json:"name"`
	StrengthNote string `json:"strengthNote"`
	DoseText     string `json:"doseText"`
	UsedToday    int    `json:"usedToday"`
	MaxPerDay    int    `json:"maxPerDay"`
	CanRecord    bool   `json:"canRecord"`
	Stock        string `json:"stock"`
	StockLow     bool   `json:"stockLow"`
}

// TodayView adalah seluruh data layar Hari ini.
type TodayView struct {
	Patient   PatientView      `json:"patient"`
	Date      string           `json:"date"`
	DateLabel string           `json:"dateLabel"`
	Now       string           `json:"now"`
	Items     []DoseView       `json:"items"`
	PRN       []PRNView        `json:"prn"`
	Taken     int              `json:"taken"`
	TotalDue  int              `json:"totalDue"`
	Percent   int              `json:"percent"`
	Missed    int              `json:"missed"`
	Skipped   int              `json:"skipped"`
	Late      int              `json:"late"`
	Due       int              `json:"due"`
	Later     int              `json:"later"`
	Next      *DoseView        `json:"next"`
	LowStock  []MedicationView `json:"lowStock"`
}

// DoseActionInput mencatat satu dosis (terjadwal atau PRN).
type DoseActionInput struct {
	PatientID    string `json:"patientId"`
	MedicationID string `json:"medicationId"`
	TimeID       string `json:"timeId"`
	SlotDate     string `json:"slotDate"`
	Hour         int    `json:"hour"`
	Minute       int    `json:"minute"`
	Action       string `json:"action"` // taken | skipped | undo
	Reason       string `json:"reason"`
	Note         string `json:"note"`
	TakenTime    string `json:"takenTime"` // HH:MM waktu diminum sebenarnya, opsional
	PRN          bool   `json:"prn"`
}

// StockInput menambah atau mengurangi stok.
type StockInput struct {
	PatientID    string `json:"patientId"`
	MedicationID string `json:"medicationId"`
	Kind         string `json:"kind"` // restock | adjust | expire
	Amount       string `json:"amount"`
	Reason       string `json:"reason"`
}

// AdherenceView merangkum kepatuhan.
type AdherenceView struct {
	Scheduled int    `json:"scheduled"`
	Taken     int    `json:"taken"`
	Late      int    `json:"late"`
	Skipped   int    `json:"skipped"`
	Missed    int    `json:"missed"`
	Pending   int    `json:"pending"`
	Ratio     string `json:"ratio"`
	Percent   int    `json:"percent"`
}

// HistoryDoseView adalah satu dosis pada timeline riwayat harian.
type HistoryDoseView struct {
	MedicationID string `json:"medicationId"`
	Name         string `json:"name"`
	DoseText     string `json:"doseText"`
	Time         string `json:"time"`
	Status       string `json:"status"`
	TakenTime    string `json:"takenTime"`
	RecordedBy   string `json:"recordedBy"`
	Reason       string `json:"reason"`
	Note         string `json:"note"`
	PRN          bool   `json:"prn"`
}

// DayAdherenceView adalah kepatuhan per hari.
type DayAdherenceView struct {
	Date      string            `json:"date"`
	Weekday   string            `json:"weekday"`
	Scheduled int               `json:"scheduled"`
	Taken     int               `json:"taken"`
	Late      int               `json:"late"`
	Skipped   int               `json:"skipped"`
	Missed    int               `json:"missed"`
	Pending   int               `json:"pending"`
	Percent   int               `json:"percent"`
	Items     []HistoryDoseView `json:"items"`
}

// MedAdherenceView adalah kepatuhan per obat.
type MedAdherenceView struct {
	MedicationID string `json:"medicationId"`
	Name         string `json:"name"`
	DoseText     string `json:"doseText"`
	Scheduled    int    `json:"scheduled"`
	Taken        int    `json:"taken"`
	Late         int    `json:"late"`
	Skipped      int    `json:"skipped"`
	Missed       int    `json:"missed"`
	Pending      int    `json:"pending"`
	Percent      int    `json:"percent"`
}

// HistoryLogView adalah baris riwayat catatan dosis.
type HistoryLogView struct {
	ID           string `json:"id"`
	MedicationID string `json:"medicationId"`
	Name         string `json:"name"`
	DoseText     string `json:"doseText"`
	Date         string `json:"date"`
	Time         string `json:"time"`
	Status       string `json:"status"`
	Reason       string `json:"reason"`
	Note         string `json:"note"`
	TakenAt      string `json:"takenAt"`
	RecordedBy   string `json:"recordedBy"`
	PRN          bool   `json:"prn"`
}

// HistoryView adalah data layar Riwayat.
type HistoryView struct {
	Patient     PatientView        `json:"patient"`
	From        string             `json:"from"`
	To          string             `json:"to"`
	Days        int                `json:"days"`
	Summary     AdherenceView      `json:"summary"`
	Daily       []DayAdherenceView `json:"daily"`
	Medications []MedAdherenceView `json:"medications"`
	Logs        []HistoryLogView   `json:"logs"`
}

// NoteView adalah catatan pasien.
type NoteView struct {
	ID        string `json:"id"`
	PatientID string `json:"patientId"`
	Date      string `json:"date"`
	Kind      string `json:"kind"`
	Text      string `json:"text"`
	CreatedAt string `json:"createdAt"`
}

// NoteInput adalah masukan catatan.
type NoteInput struct {
	ID        string `json:"id"`
	PatientID string `json:"patientId"`
	Date      string `json:"date"`
	Kind      string `json:"kind"`
	Text      string `json:"text"`
}

// StockView adalah riwayat stok dan saldo.
type StockView struct {
	MedicationID string        `json:"medicationId"`
	Balance      string        `json:"balance"`
	Threshold    string        `json:"threshold"`
	Low          bool          `json:"low"`
	Transactions []StockTxView `json:"transactions"`
}

// StockTxView adalah satu transaksi stok.
type StockTxView struct {
	ID         string `json:"id"`
	Kind       string `json:"kind"`
	Delta      string `json:"delta"`
	Reason     string `json:"reason"`
	OccurredAt string `json:"occurredAt"`
}
