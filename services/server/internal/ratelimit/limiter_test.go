package ratelimit

import (
	"testing"
	"time"
)

func TestLimiterWindow(t *testing.T) {
	now := time.Date(2026, 12, 25, 10, 0, 0, 0, time.UTC)
	l := New(2, time.Minute)
	l.now = func() time.Time { return now }
	if !l.Allow("a") || !l.Allow("a") {
		t.Fatal("dua request pertama harus lolos")
	}
	if l.Allow("a") {
		t.Fatal("request ketiga harus ditolak")
	}
	if !l.Allow("b") {
		t.Fatal("key lain harus lolos")
	}
	now = now.Add(time.Minute)
	if !l.Allow("a") {
		t.Fatal("setelah window baru harus lolos")
	}
	if !(&Limiter{}).Allow("x") {
		t.Fatal("limiter nil harus nonaktif")
	}
}
