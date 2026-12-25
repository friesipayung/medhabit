package domain

// Pattern is the schedule recurrence rule (ADR-005).
type Pattern string

const (
	PatternDaily        Pattern = "daily"
	PatternInterval     Pattern = "interval"
	PatternWeekly       Pattern = "weekly"
	PatternMonthlyCycle Pattern = "monthly_cycle"
	PatternPRN          Pattern = "prn"
)

// Valid reports whether p is one of the supported patterns.
func (p Pattern) Valid() bool {
	switch p {
	case PatternDaily, PatternInterval, PatternWeekly, PatternMonthlyCycle, PatternPRN:
		return true
	}
	return false
}

// CycleAnchor defines where a monthly cycle restarts.
type CycleAnchor string

const (
	AnchorFromStart  CycleAnchor = "from_start"
	AnchorDOM        CycleAnchor = "dom"
	AnchorEndOfMonth CycleAnchor = "end_of_month"
)

// TimeLabel is the human-facing meal/clock label of a dose time.
type TimeLabel string

const (
	LabelMorning   TimeLabel = "morning"
	LabelAfternoon TimeLabel = "afternoon"
	LabelEvening   TimeLabel = "evening"
	LabelDawn      TimeLabel = "dawn"
	LabelOther     TimeLabel = "other"
)

// Valid reports whether l is a supported label.
func (l TimeLabel) Valid() bool {
	switch l {
	case LabelMorning, LabelAfternoon, LabelEvening, LabelDawn, LabelOther:
		return true
	}
	return false
}

// LogStatus is the recorded outcome of a scheduled dose.
type LogStatus string

const (
	StatusTaken   LogStatus = "taken"
	StatusLate    LogStatus = "late"
	StatusSkipped LogStatus = "skipped"
)

// Source identifies whether the patient or a caregiver recorded a row.
type Source string

const (
	SourceSelf      Source = "self"
	SourceCaregiver Source = "caregiver"
)

// StockKind is the reason a stock transaction changed the balance.
type StockKind string

const (
	StockDose    StockKind = "dose"
	StockRestock StockKind = "restock"
	StockAdjust  StockKind = "adjust"
	StockExpire  StockKind = "expire"
)

// SlotState is derived at read time for a scheduled occurrence.
type SlotState string

const (
	StateTaken   SlotState = "taken"
	StateLate    SlotState = "late"
	StateSkipped SlotState = "skipped"
	StateMissed  SlotState = "missed"
	StatePending SlotState = "pending"
)
