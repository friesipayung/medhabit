package report

import (
	"time"

	"github.com/shopspring/decimal"

	"github.com/friesipayung/medhabit/pkg/domain"
)

// Patient is the report's patient header input. BirthDate is optional.
type Patient struct {
	ID          string
	DisplayName string
	BirthDate   *time.Time
	Sex         string
}

// Medication is the raw medication shape the report needs. Schedule and dates
// are domain data; the remaining fields are display/stock metadata from the
// medications table.
type Medication struct {
	ID                 string
	Name               string
	DoseValue          string
	DoseUnit           string
	StrengthNote       string
	Route              string
	DosageForm         string
	MealRelation       string
	Schedule           domain.Schedule
	StartDate          time.Time
	EndDate            *time.Time
	ArchivedAt         *time.Time
	Status             string // active | stopped | archived (empty = active)
	MustFinish         bool
	IsPRN              bool
	PrivateNote        string
	RefillThresholdQty decimal.Decimal
	StockUnit          string
}

// Note is one patient note (keluhan / efek samping / pertanyaan / lainnya).
type Note struct {
	ID         string
	Date       time.Time
	Kind       string
	Text       string
	Author     string
	AuthorKind string
}

// BuildInput is everything BuildReport needs. It has no IO and never reads
// the environment. Events are accepted for callers that already load the
// timeline; outcomes come from logs.
type BuildInput struct {
	Patient                Patient
	Meds                   []Medication
	Logs                   []domain.Log
	Events                 []domain.Event
	Notes                  []Note
	Stock                  []domain.StockTransaction
	From                   time.Time
	To                     time.Time
	Loc                    *time.Location
	Now                    time.Time
	IncludePatientNotes    bool
	IncludePrivateMedNotes bool
	GeneratedBy            string
	ActorID                string
	ActorKind              string
	GeneratedLocally       bool
}

// Report mirrors docs/design/laporan-dokter.md section 3.
type Report struct {
	Patient               PatientView         `json:"patient"`
	Period                PeriodView          `json:"period"`
	Generated             GeneratedView       `json:"generated"`
	Summary               SummaryView         `json:"summary"`
	Medications           []MedicationView    `json:"medications"`
	AdherenceByMedication []MedAdherence      `json:"adherence_by_medication"`
	Notes                 []NoteView          `json:"notes"`
	Stock                 []StockView         `json:"stock"`
	StoppedMedications    []StoppedMedication `json:"stopped_medications"`
	Privacy               PrivacyView         `json:"privacy"`
}

type PatientView struct {
	ID          string `json:"id"`
	DisplayName string `json:"display_name"`
	BirthDate   string `json:"birth_date,omitempty"`
	Sex         string `json:"sex,omitempty"`
	AgeYears    int    `json:"age_years,omitempty"`
}

type PeriodView struct {
	From     string `json:"from"`
	To       string `json:"to"`
	Days     int    `json:"days"`
	Timezone string `json:"timezone"`
}

type GeneratedView struct {
	At      string `json:"at"`
	By      string `json:"by"`
	ActorID string `json:"actor_id"`
}

type SummaryView struct {
	AdherencePct    *int              `json:"adherence_pct"`
	Scheduled       int               `json:"scheduled"`
	TakenOnTime     int               `json:"taken_on_time"`
	TakenLate       int               `json:"taken_late"`
	Skipped         int               `json:"skipped"`
	Missed          int               `json:"missed"`
	PRNTaken        int               `json:"prn_taken"`
	WeeklyAdherence []WeeklyAdherence `json:"weekly_adherence"`
	MostMissedHours []HourCount       `json:"most_missed_hours"`
}

type WeeklyAdherence struct {
	From string `json:"from"`
	To   string `json:"to"`
	Pct  *int   `json:"pct"`
}

type HourCount struct {
	Hour  int `json:"hour"`
	Count int `json:"count"`
}

type MedicationView struct {
	ID                  string   `json:"id"`
	Name                string   `json:"name"`
	DoseValue           string   `json:"dose_value"`
	DoseUnit            string   `json:"dose_unit"`
	StrengthNote        string   `json:"strength_note"`
	Route               string   `json:"route"`
	DosageForm          string   `json:"dosage_form"`
	MealRelation        string   `json:"meal_relation"`
	FrequencyText       string   `json:"frequency_text"`
	TimesText           []string `json:"times_text"`
	StartDate           string   `json:"start_date"`
	EndDate             *string  `json:"end_date"`
	Status              string   `json:"status"`
	MustFinish          bool     `json:"must_finish"`
	IsPRN               bool     `json:"is_prn"`
	PrivateNoteIncluded bool     `json:"private_note_included"`
	PrivateNote         string   `json:"private_note,omitempty"`
}

type MedAdherence struct {
	MedicationID string      `json:"medication_id"`
	Name         string      `json:"name"`
	Pct          *int        `json:"pct"`
	Scheduled    int         `json:"scheduled"`
	TakenOnTime  int         `json:"taken_on_time"`
	TakenLate    int         `json:"taken_late"`
	Skipped      int         `json:"skipped"`
	Missed       int         `json:"missed"`
	WorstHours   []HourCount `json:"worst_hours"`
	IsPRN        bool        `json:"is_prn,omitempty"`
	PRNTaken     int         `json:"prn_taken,omitempty"`
}

type NoteView struct {
	ID         string `json:"id"`
	Date       string `json:"date"`
	Kind       string `json:"kind"`
	Text       string `json:"text"`
	Author     string `json:"author"`
	AuthorKind string `json:"author_kind"`
}

type StockView struct {
	MedicationID string `json:"medication_id"`
	Name         string `json:"name"`
	CurrentQty   string `json:"current_qty"`
	Unit         string `json:"unit"`
	ThresholdQty string `json:"threshold_qty"`
	RefillNeeded bool   `json:"refill_needed"`
}

type StoppedMedication struct {
	ID      string  `json:"id"`
	Name    string  `json:"name"`
	EndDate *string `json:"end_date"`
	Reason  string  `json:"reason"`
}

type PrivacyView struct {
	IncludesPrivateMedNotes bool `json:"includes_private_med_notes"`
	IncludesPatientNotes    bool `json:"includes_patient_notes"`
	GeneratedLocally        bool `json:"generated_locally"`
}
