package domain

import (
	"time"

	"github.com/shopspring/decimal"
)

// Schedule is the complete rule stored as JSON on a medication row.
type Schedule struct {
	// MedicationID is not part of the JSON contract. Callers set it before
	// generating occurrences so slots carry the key used in occurrence keys.
	MedicationID string `json:"-"`

	Pattern          Pattern     `json:"pattern"`
	ScheduleTimezone string      `json:"schedule_timezone"`
	ToleranceMinutes int         `json:"tolerance_minutes"`
	StartTime        string      `json:"start_time"`
	TimesPerDay      int         `json:"times_per_day"`
	IntervalHours    int         `json:"interval_hours"`
	IntervalMinHours int         `json:"interval_min_hours"`
	DaysOfWeek       int         `json:"days_of_week"`
	CycleIntakeDays  int         `json:"cycle_intake_days"`
	CyclePauseDays   int         `json:"cycle_pause_days"`
	CycleAnchor      CycleAnchor `json:"cycle_anchor"`
	CycleAnchorDOM   int         `json:"cycle_anchor_dom"`
	PRNMaxPerDay     int         `json:"prn_max_per_day"`
	Times            []TimeSpec  `json:"times"`
}

// TimeSpec is one clock time of a schedule. Weekdays is an optional bitmask
// override (Monday=1 ... Sunday=64); 0 means every day.
type TimeSpec struct {
	ID           string    `json:"id"`
	Hour         int       `json:"hour"`
	Minute       int       `json:"minute"`
	Label        TimeLabel `json:"label"`
	Weekdays     int       `json:"weekdays"`
	DoseOverride string    `json:"dose_override"`
	SortOrder    int       `json:"sort_order"`
}

// Medication is the aggregate used by domain functions that need therapy
// bounds. The schedule itself remains embedded so one rev covers both.
type Medication struct {
	ID          string     `json:"id"`
	Name        string     `json:"name"`
	StartDate   time.Time  `json:"start_date"`
	EndDate     *time.Time `json:"end_date"`
	Schedule    Schedule   `json:"schedule"`
	Active      bool       `json:"is_active"`
	PrivateNote string     `json:"notes"`
}

// Log is one append-only medication log row. Corrections insert a new row with
// SupersedesID and soft-delete the target; domain calculations only consider
// active rows.
type Log struct {
	ID              string     `json:"id"`
	MedicationID    string     `json:"medication_id"`
	ScheduleTimeID  string     `json:"schedule_time_id"`
	SlotDate        string     `json:"slot_date"`
	ScheduledHour   int        `json:"scheduled_hour"`
	ScheduledMinute int        `json:"scheduled_minute"`
	ScheduledAt     *time.Time `json:"scheduled_at"`
	Status          LogStatus  `json:"status"`
	TakenAt         *time.Time `json:"taken_at"`
	SkippedReason   string     `json:"skipped_reason"`
	Source          Source     `json:"source"`
	SupersedesID    string     `json:"supersedes_id"`
	CreatedAt       time.Time  `json:"created_at"`
	DeletedAt       *time.Time `json:"deleted_at"`
}

// StockTransaction is a signed change to a medication's derived stock.
type StockTransaction struct {
	ID           string
	MedicationID string
	Kind         StockKind
	Delta        decimal.Decimal
	OccurredAt   time.Time
	Source       Source
	RecordedBy   string
}
