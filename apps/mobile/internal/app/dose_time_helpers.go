package app

import "time"

// sameTakenMinute membandingkan waktu diminum pada menit yang sama di zona pasien.
func sameTakenMinute(stored, candidate string, loc *time.Location) bool {
	s, err := time.Parse(time.RFC3339Nano, stored)
	if err != nil {
		return false
	}
	c, err := time.Parse(time.RFC3339Nano, candidate)
	if err != nil {
		return false
	}
	const layout = "2006-01-02 15:04"
	return s.In(loc).Format(layout) == c.In(loc).Format(layout)
}
