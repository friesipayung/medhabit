// Package ratelimit menyediakan rate limiter fixed-window in-memory.
package ratelimit

import (
	"sync"
	"time"
)

type bucket struct {
	start time.Time
	count int
}

// Limiter membatasi sejumlah request per key dalam satu window.
type Limiter struct {
	mu     sync.Mutex
	limit  int
	window time.Duration
	now    func() time.Time
	data   map[string]*bucket
}

// New membuat limiter baru. limit <= 0 berarti nonaktif.
func New(limit int, window time.Duration) *Limiter {
	return &Limiter{limit: limit, window: window, now: time.Now, data: make(map[string]*bucket)}
}

// Allow mengembalikan true bila key masih dalam batas.
func (l *Limiter) Allow(key string) bool {
	if l == nil || l.limit <= 0 {
		return true
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.now()
	b := l.data[key]
	if b == nil || now.Sub(b.start) >= l.window {
		l.data[key] = &bucket{start: now, count: 1}
		return true
	}
	if b.count >= l.limit {
		return false
	}
	b.count++
	return true
}
