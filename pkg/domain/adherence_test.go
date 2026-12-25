package domain

import (
	"testing"
	"time"

	"github.com/shopspring/decimal"
)

func strPtr(s string) *string { return &s }

func TestAdherenceCounts(t *testing.T) {
	sched := validDaily()
	sched.MedicationID = "med-1"
	start := mustDate(t, "2026-12-01")
	slots := Occurrences(sched, start, nil, start, mustDate(t, "2026-12-03"), testLoc)
	if len(slots) != 3 {
		t.Fatalf("setup: %d slots", len(slots))
	}
	total := 30
	if got := total; got != 30 {
		t.Fatal("unreachable")
	}
	taken1 := mustDate(t, "2026-12-01 08:00")
	taken2 := mustDate(t, "2026-12-02 12:00")

	base := func(slot Slot, status LogStatus, taken *time.Time) Log {
		l := Log{
			ID:              "l-" + slot.SlotDate,
			MedicationID:    slot.MedicationID,
			ScheduleTimeID:  slot.ScheduleTimeID,
			SlotDate:        slot.SlotDate,
			ScheduledHour:   slot.Hour,
			ScheduledMinute: slot.Minute,
			Status:          status,
			TakenAt:         taken,
			CreatedAt:       taken2,
		}
		return l
	}
	logs := []Log{
		base(slots[0], StatusTaken, &taken1),
		base(slots[1], StatusLate, &taken2),
		base(slots[2], StatusSkipped, nil),
	}
	now := mustDate(t, "2026-12-03 20:00")
	sum := Adherence(slots, logs, start, mustDate(t, "2026-12-03"), now, testLoc)
	if sum.ScheduledDoses != 3 || sum.TakenDoses != 2 || sum.LateDoses != 1 || sum.SkippedDoses != 1 || sum.MissedDoses != 0 || sum.PendingDoses != 0 {
		t.Fatalf("summary: %+v", sum)
	}
	if sum.Ratio == nil || *sum.Ratio != 2.0/3.0 {
		t.Fatalf("ratio: %v", sum.Ratio)
	}

	// Adherence trusts persisted status; a "taken" row stays on time here.
	// TakenStatus is the write-path rule that decides late using tolerance.
	logs[0].Status = StatusTaken
	logs[0].TakenAt = newDate("2026-12-01 09:00")
	sum = Adherence(slots, logs, start, mustDate(t, "2026-12-03"), now, testLoc)
	if sum.LateDoses != 1 || sum.TakenDoses != 2 {
		t.Fatalf("persisted status should be trusted: %+v", sum)
	}
}

func TestTakenStatusAndIsDue(t *testing.T) {
	slot := Slot{ScheduledAt: mustDate(t, "2026-12-01 08:00")}
	if IsDue(slot, mustDate(t, "2026-12-01 07:59")) {
		t.Fatal("not due yet")
	}
	if !IsDue(slot, mustDate(t, "2026-12-01 08:00")) {
		t.Fatal("due exactly at scheduled time")
	}
	if got := TakenStatus(slot, mustDate(t, "2026-12-01 08:30"), 30); got != StatusTaken {
		t.Fatalf("at deadline should be taken: %s", got)
	}
	if got := TakenStatus(slot, mustDate(t, "2026-12-01 08:31"), 30); got != StatusLate {
		t.Fatalf("after deadline should be late: %s", got)
	}
}

func TestAdherenceMissedAndPending(t *testing.T) {
	sched := validDaily()
	sched.MedicationID = "m"
	start := mustDate(t, "2026-12-01")
	slots := Occurrences(sched, start, nil, start, mustDate(t, "2026-12-03"), testLoc)
	log := Log{
		ID: "l1", MedicationID: "m", ScheduleTimeID: "t1", SlotDate: "2026-12-01",
		ScheduledHour: 8, ScheduledMinute: 0, Status: StatusTaken,
		TakenAt: newDate("2026-12-01 08:01"), CreatedAt: mustDate(t, "2026-12-01 08:01"),
	}
	sum := Adherence(slots, []Log{log}, start, mustDate(t, "2026-12-03"), mustDate(t, "2026-12-02 08:30"), testLoc)
	// Dec 2 at 08:00 is already past scheduled time, so it is missed, not
	// pending; only Dec 3 is pending.
	if sum.ScheduledDoses != 3 || sum.TakenDoses != 1 || sum.MissedDoses != 1 || sum.PendingDoses != 1 {
		t.Fatalf("summary: %+v", sum)
	}
	if sum.Ratio == nil || *sum.Ratio != 0.5 {
		t.Fatalf("ratio=%v", sum.Ratio)
	}

	// No dose has come due yet: ratio is nil, not 100% or 0%.
	future := Adherence(slots, nil, start, mustDate(t, "2026-12-03"), mustDate(t, "2026-12-01 07:00"), testLoc)
	if future.PendingDoses != 3 || future.Ratio != nil {
		t.Fatalf("future summary: %+v", future)
	}
}

func TestAdherenceLogResolutionAndFiltering(t *testing.T) {
	sched := validDaily()
	sched.MedicationID = "m"
	start := mustDate(t, "2026-12-01")
	slots := Occurrences(sched, start, nil, start, mustDate(t, "2026-12-02"), testLoc)

	mk := func(id, date string, status LogStatus, created string) Log {
		return Log{
			ID: id, MedicationID: "m", ScheduleTimeID: "t1", SlotDate: date,
			ScheduledHour: 8, Status: status, CreatedAt: mustDate(t, created),
		}
	}
	logs := []Log{
		// soft-deleted correction target must be ignored
		func() Log {
			deleted := mk("old", "2026-12-01", StatusSkipped, "2026-12-01 08:30")
			deleted.DeletedAt = newDate("2026-12-01 08:31")
			return deleted
		}(),
		mk("new", "2026-12-01", StatusTaken, "2026-12-01 08:31"),
		mk("older", "2026-12-02", StatusSkipped, "2026-12-02 08:10"),
		mk("newer", "2026-12-02", StatusTaken, "2026-12-02 08:20"),
		// same CreatedAt ties break by larger ID deterministically
		mk("tie-a", "2026-12-02", StatusSkipped, "2026-12-02 08:20"),
		// PRN and incomplete rows are not occurrence logs
		{ID: "prn", MedicationID: "m", Status: StatusTaken, SlotDate: "2026-12-01", CreatedAt: mustDate(t, "2026-12-01 09:00")},
		{ID: "empty-date", MedicationID: "m", ScheduleTimeID: "t1", Status: StatusTaken, CreatedAt: mustDate(t, "2026-12-01 09:00")},
	}
	now := mustDate(t, "2026-12-03")
	sum := Adherence(slots, logs, start, mustDate(t, "2026-12-02"), now, testLoc)
	// Dec 1 taken (deleted skipped ignored); Dec 2 newest row at 08:20 is
	// "tie-a" (only one CreatedAt tie at 08:20) which is skipped.
	if sum.ScheduledDoses != 2 || sum.TakenDoses != 1 || sum.SkippedDoses != 1 || sum.MissedDoses != 0 {
		t.Fatalf("resolution summary: %+v", sum)
	}

	byKey := activeLogMap(logs)
	if len(byKey) != 2 {
		t.Fatalf("active map keys: %d", len(byKey))
	}
	if _, ok := byKey["m|t1|2026-12-02|08|00"]; !ok {
		t.Fatalf("expected date key in map: %v", byKey)
	}

	// Slots outside [from,to] are excluded by Adherence even when passed in.
	filtered := Adherence(slots, logs, mustDate(t, "2026-12-02"), mustDate(t, "2026-12-02"), now, testLoc)
	if filtered.ScheduledDoses != 1 {
		t.Fatalf("range filter: %+v", filtered)
	}
	// A slot with neither SlotDate nor ScheduledAt cannot be range-filtered
	// but is still counted.
	odd := Adherence([]Slot{{MedicationID: "m", ScheduledAt: mustDate(t, "2026-12-02 08:00")}}, nil, start, mustDate(t, "2026-12-02"), now, testLoc)
	if odd.ScheduledDoses != 1 || odd.MissedDoses != 1 {
		t.Fatalf("slot without date: %+v", odd)
	}
	zero := Adherence([]Slot{{MedicationID: "m"}}, nil, start, mustDate(t, "2026-12-02"), now, testLoc)
	if zero.ScheduledDoses != 1 {
		t.Fatalf("undated slot: %+v", zero)
	}
	// Invalid slot_date is not filtered.
	bad := Adherence([]Slot{{MedicationID: "m", SlotDate: "not-a-date", ScheduledAt: mustDate(t, "2026-12-02 08:00")}}, nil, start, start, now, testLoc)
	if bad.ScheduledDoses != 1 {
		t.Fatalf("invalid date: %+v", bad)
	}
	// Nil location falls back to UTC, so date boundaries are UTC dates.
	if s := Adherence(slots, nil, start, mustDate(t, "2026-12-02 23:59"), now, nil); s.ScheduledDoses != 2 {
		t.Fatalf("nil loc: %+v", s)
	}
}

func TestClassifyAndTolerance(t *testing.T) {
	slot := Slot{ScheduledAt: mustDate(t, "2026-12-01 08:00")}
	now := mustDate(t, "2026-12-01 07:00")
	if got := ClassifySlot(slot, nil, 30, now); got != StatePending {
		t.Fatalf("future: %s", got)
	}
	if got := ClassifySlot(slot, nil, 30, mustDate(t, "2026-12-01 08:01")); got != StateMissed {
		t.Fatalf("no log past due: %s", got)
	}
	at := mustDate(t, "2026-12-01 08:10")
	taken := &Log{Status: StatusTaken, TakenAt: &at}
	if got := ClassifySlot(slot, taken, 30, now); got != StateTaken {
		t.Fatalf("persisted taken status should stay taken: %s", got)
	}
	if got := ClassifySlot(slot, &Log{Status: StatusLate, TakenAt: &at}, 30, now); got != StateLate {
		t.Fatalf("late status: %s", got)
	}
	onTime := mustDate(t, "2026-12-01 08:00")
	if got := ClassifySlot(slot, &Log{Status: StatusTaken, TakenAt: &onTime}, 30, now); got != StateTaken {
		t.Fatalf("taken on time: %s", got)
	}
	if got := ClassifySlot(slot, &Log{Status: StatusTaken}, 30, now); got != StateTaken {
		t.Fatalf("taken without timestamp: %s", got)
	}
	if got := ClassifySlot(slot, &Log{Status: StatusLate}, 30, now); got != StateLate {
		t.Fatalf("late status: %s", got)
	}
	if got := ClassifySlot(slot, &Log{Status: StatusSkipped}, 30, now); got != StateSkipped {
		t.Fatalf("skipped: %s", got)
	}

	// Tolerance-aware helper.
	if got := SlotStateAt(slot, nil, 30, mustDate(t, "2026-12-01 08:20")); got != StatePending {
		t.Fatalf("inside tolerance: %s", got)
	}
	if got := SlotStateAt(slot, nil, 30, mustDate(t, "2026-12-01 08:31")); got != StateMissed {
		t.Fatalf("after tolerance: %s", got)
	}
	if got := SlotStateAt(slot, &Log{Status: StatusSkipped}, 30, now); got != StateSkipped {
		t.Fatalf("logged state: %s", got)
	}
	// Unknown persisted status falls through to time classification.
	if got := ClassifySlot(slot, &Log{Status: "bogus"}, 30, now); got != StatePending {
		t.Fatalf("unknown future: %s", got)
	}
}

func TestComputeRatioBounds(t *testing.T) {
	if r := ComputeRatio(0, 0, 0); r != nil {
		t.Fatalf("empty denominator: %v", *r)
	}
	if r := ComputeRatio(1, 1, 1); r != nil {
		t.Fatalf("all pending: %v", *r)
	}
	if r := ComputeRatio(5, 2, 0); r == nil || *r != 1 {
		t.Fatalf("ratio should cap at 1: %v", r)
	}
	if r := ComputeRatio(-1, 2, 0); r == nil || *r != 0 {
		t.Fatalf("negative ratio should floor at 0: %v", r)
	}
	if r := ComputeRatio(2, 3, 1); r == nil || *r != 1 {
		t.Fatalf("ratio should be 1 when all decided taken: %v", r)
	}
}

func TestAdherenceByMedication(t *testing.T) {
	a := validDaily()
	a.MedicationID = "a-med"
	start := mustDate(t, "2026-12-01")
	slotsA := Occurrences(a, start, nil, start, start, testLoc)
	bDaily := validDaily()
	bDaily.MedicationID = "b-med"
	slots := append(slotsA, Occurrences(bDaily, start, nil, start, start, testLoc)...)

	names := map[string]string{"a-med": "A", "b-med": "B"}
	logs := []Log{{
		ID: "l", MedicationID: "a-med", ScheduleTimeID: "t1", SlotDate: "2026-12-01",
		ScheduledHour: 8, Status: StatusTaken, TakenAt: newDate("2026-12-01 08:01"),
		CreatedAt: mustDate(t, "2026-12-01 08:01"),
	}}
	rows := AdherenceByMedication(slots, logs, names, start, start, mustDate(t, "2026-12-02"), testLoc)
	if len(rows) != 2 || rows[0].MedicationID != "a-med" || rows[1].MedicationID != "b-med" {
		t.Fatalf("rows: %+v", rows)
	}
	if rows[0].MedicationName != "A" || rows[0].Ratio == nil || *rows[0].Ratio != 1 || rows[0].ScheduledDoses != 1 {
		t.Fatalf("A row: %+v", rows[0])
	}
	if rows[1].ScheduledDoses != 1 || rows[1].Ratio == nil || *rows[1].Ratio != 0 {
		t.Fatalf("B row: %+v", rows[1])
	}
	empty := AdherenceByMedication(nil, nil, nil, start, start, mustDate(t, "2026-12-02"), testLoc)
	if len(empty) != 0 {
		t.Fatalf("empty: %+v", empty)
	}
}

func TestStock(t *testing.T) {
	txs := []StockTransaction{
		{ID: "tx1", MedicationID: "m", Kind: StockRestock, Delta: decimal.RequireFromString("30")},
		{ID: "tx2", MedicationID: "m", Kind: StockDose, Delta: decimal.RequireFromString("-1")},
		{ID: "tx3", MedicationID: "m", Kind: StockAdjust, Delta: decimal.RequireFromString("-2.5")},
	}
	if got := StockBalance(txs); !got.Equal(decimal.RequireFromString("26.5")) {
		t.Fatalf("balance: %s", got)
	}
	if StockBalance(nil).Sign() != 0 {
		t.Fatalf("empty balance: %s", StockBalance(nil))
	}
	if !CanApply(txs, decimal.RequireFromString("-26.5")) {
		t.Fatal("exactly zero should be allowed")
	}
	if CanApply(txs, decimal.RequireFromString("-26.501")) {
		t.Fatal("negative balance must be rejected")
	}
	next, err := ApplyStock(txs, decimal.RequireFromString("-5"))
	if err != nil || !next.Equal(decimal.RequireFromString("21.5")) {
		t.Fatalf("apply: %s err=%v", next, err)
	}
	if _, err := ApplyStock(txs, decimal.RequireFromString("-100")); err != ErrStockNegative {
		t.Fatalf("negative apply err: %v", err)
	}
	for _, k := range []StockKind{StockDose, StockRestock, StockAdjust, StockExpire} {
		if !IsStockKindValid(k) {
			t.Fatalf("%s should be valid", k)
		}
	}
	if IsStockKindValid("gift") {
		t.Fatal("unknown stock kind must be invalid")
	}
}

func TestIDs(t *testing.T) {
	id := NewID()
	if len(id) != 36 {
		t.Fatalf("id length: %s", id)
	}
	if NewID() == id {
		t.Fatal("ids should not collide")
	}
	a := DeterministicID("same")
	b := DeterministicID("same")
	if a != b {
		t.Fatalf("deterministic ids differ: %s %s", a, b)
	}
	if a == DeterministicID("other") {
		t.Fatal("different keys collided")
	}
	occ := OccurrenceUUID("med|t|2026-12-01|08|00")
	if occ != OccurrenceUUID("med|t|2026-12-01|08|00") || occ == a {
		t.Fatalf("occurrence uuid scoping: %s", occ)
	}
}
