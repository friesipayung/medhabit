package domain

import (
	"fmt"
	"time"
)

// ParseClock parses "HH:MM" (a database TIME may carry seconds; they are
// ignored). It is deliberately strict about the minute range.
func ParseClock(s string) (int, int, error) {
	var h, m int
	if len(s) < 4 {
		return 0, 0, fmt.Errorf("%w: jam %q harus berbentuk HH:MM", ErrValidation, s)
	}
	n, err := fmt.Sscanf(s, "%d:%d", &h, &m)
	if err != nil || n != 2 {
		return 0, 0, fmt.Errorf("%w: jam %q tidak bisa diurai", ErrValidation, s)
	}
	if h < 0 || h > 23 || m < 0 || m > 59 {
		return 0, 0, fmt.Errorf("%w: jam %q di luar rentang", ErrValidation, s)
	}
	return h, m, nil
}

// FormatClock formats a local clock time as HH:MM.
func FormatClock(hour, minute int) string {
	return fmt.Sprintf("%02d:%02d", hour, minute)
}

func bitForWeekday(w time.Weekday) int {
	switch w {
	case time.Monday:
		return 1
	case time.Tuesday:
		return 2
	case time.Wednesday:
		return 4
	case time.Thursday:
		return 8
	case time.Friday:
		return 16
	case time.Saturday:
		return 32
	case time.Sunday:
		return 64
	}
	return 0
}

func daysInMonth(year int, month time.Month) int {
	return time.Date(year, month+1, 0, 0, 0, 0, 0, time.UTC).Day()
}

func dateOnly(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}

func daysBetween(from, to time.Time) int {
	return int(dateOnly(to).Sub(dateOnly(from)).Hours() / 24)
}
