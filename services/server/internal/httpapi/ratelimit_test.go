package httpapi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/friesipayung/medhabit/services/server/internal/ratelimit"
)

func inviteRequest(userID, ip string) *http.Request {
	r := httptest.NewRequest(http.MethodPost, "/api/v1/care/invites/resolve", nil)
	r.RemoteAddr = ip + ":1234"
	return r.WithContext(context.WithValue(r.Context(), authContextKey, authContext{UserID: userID}))
}

func TestLimitInviteAttempt(t *testing.T) {
	s := &Server{
		inviteAttempt:   ratelimit.New(2, time.Minute),
		inviteAttemptIP: ratelimit.New(10, time.Minute),
	}
	h := s.limitInviteAttempt(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	for i, want := range []int{200, 200, 429} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, inviteRequest("user-1", "203.0.113.10"))
		if rec.Code != want {
			t.Fatalf("percobaan %d: status %d, ingin %d", i+1, rec.Code, want)
		}
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, inviteRequest("user-2", "203.0.113.10"))
	if rec.Code != http.StatusOK {
		t.Fatalf("user lain harus lolos: %d", rec.Code)
	}
}

func TestLimitInviteAttemptIP(t *testing.T) {
	s := &Server{
		inviteAttempt:   ratelimit.New(10, time.Minute),
		inviteAttemptIP: ratelimit.New(2, time.Minute),
	}
	h := s.limitInviteAttempt(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	for i, want := range []int{200, 200, 429} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, inviteRequest("user-"+string(rune('a'+i)), "203.0.113.20"))
		if rec.Code != want {
			t.Fatalf("percobaan %d: status %d, ingin %d", i+1, rec.Code, want)
		}
	}
}

func TestLimitInviteCreate(t *testing.T) {
	s := &Server{inviteCreate: ratelimit.New(2, time.Minute)}
	h := s.limitInviteCreate(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	for i, want := range []int{200, 200, 429} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, inviteRequest("user-1", "203.0.113.30"))
		if rec.Code != want {
			t.Fatalf("percobaan %d: status %d, ingin %d", i+1, rec.Code, want)
		}
	}
}
