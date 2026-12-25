package domain

import (
	"testing"
	"time"
)

func TestMain(m *testing.M) {
	jakarta, err := time.LoadLocation("Asia/Jakarta")
	if err != nil {
		panic(err)
	}
	testLoc = jakarta
	m.Run()
}

var testLoc *time.Location

func mustDate(t *testing.T, s string) time.Time {
	t.Helper()
	d, err := time.ParseInLocation("2006-01-02 15:04", s, testLoc)
	if err != nil {
		d, err = time.ParseInLocation(DateLayout, s, testLoc)
	}
	if err != nil {
		t.Fatalf("bad date %q: %v", s, err)
	}
	return d
}

func newDate(s string) *time.Time {
	d := mustDateNoT(s)
	return &d
}

func mustDateNoT(s string) time.Time {
	d, err := time.ParseInLocation("2006-01-02 15:04", s, testLoc)
	if err != nil {
		d, err = time.ParseInLocation(DateLayout, s, testLoc)
	}
	if err != nil {
		panic(err)
	}
	return d
}

func timeZero() time.Time { return time.Time{} }

func slotDates(slots []Slot) []string {
	out := make([]string, len(slots))
	for i, s := range slots {
		out[i] = s.SlotDate
	}
	return out
}
