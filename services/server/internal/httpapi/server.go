package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/friesipayung/medhabit/services/server/internal/apperr"
	"github.com/friesipayung/medhabit/services/server/internal/auth"
	"github.com/friesipayung/medhabit/services/server/internal/config"
	"github.com/friesipayung/medhabit/services/server/internal/patients"
	"github.com/friesipayung/medhabit/services/server/internal/ratelimit"
	"github.com/friesipayung/medhabit/services/server/internal/syncengine"
)

// Server membungkus dependency HTTP API.
type Server struct {
	pool            *pgxpool.Pool
	cfg             config.Config
	log             *slog.Logger
	mux             *http.ServeMux
	auth            *auth.Service
	patients        *patients.Service
	sync            *syncengine.Service
	loginLimiter    *ratelimit.Limiter
	registerLimiter *ratelimit.Limiter
}

// New membuat handler API baru.
func New(pool *pgxpool.Pool, cfg config.Config, logger *slog.Logger) *Server {
	s := &Server{
		pool:            pool,
		cfg:             cfg,
		log:             logger,
		mux:             http.NewServeMux(),
		auth:            auth.NewService(pool, cfg.JWTSecret),
		patients:        patients.NewService(pool),
		sync:            syncengine.NewService(pool),
		loginLimiter:    ratelimit.New(cfg.RateLimitLogin, time.Minute),
		registerLimiter: ratelimit.New(cfg.RateLimitRegister, time.Hour),
	}
	s.routes()
	return s
}

// Handler mengembalikan http.Handler yang siap dipakai.
func (s *Server) Handler() http.Handler {
	return s.withCommonHeaders(s.mux)
}

func (s *Server) routes() {
	s.mux.HandleFunc("GET /healthz", s.healthz)
	s.mux.HandleFunc("GET /readyz", s.readyz)

	s.mux.HandleFunc("POST /api/v1/auth/register", s.register)
	s.mux.HandleFunc("POST /api/v1/auth/login", s.login)
	s.mux.HandleFunc("POST /api/v1/auth/refresh", s.refresh)
	s.mux.HandleFunc("POST /api/v1/auth/logout", s.logout)
	s.mux.HandleFunc("GET /api/v1/auth/providers", s.providers)

	s.mux.Handle("GET /api/v1/me", s.requireAuth(http.HandlerFunc(s.me)))
	s.mux.Handle("PATCH /api/v1/me", s.requireAuth(http.HandlerFunc(s.updateMe)))
	s.mux.Handle("POST /api/v1/me/password", s.requireAuth(http.HandlerFunc(s.changePassword)))

	s.mux.Handle("GET /api/v1/patients", s.requireAuth(http.HandlerFunc(s.listPatients)))
	s.mux.Handle("POST /api/v1/patients", s.requireAuth(http.HandlerFunc(s.createPatient)))
	s.mux.Handle("GET /api/v1/patients/{id}", s.requireAuth(http.HandlerFunc(s.getPatient)))
	s.mux.Handle("PATCH /api/v1/patients/{id}", s.requireAuth(http.HandlerFunc(s.updatePatient)))
	s.mux.Handle("DELETE /api/v1/patients/{id}", s.requireAuth(http.HandlerFunc(s.archivePatient)))

	s.mux.Handle("GET /api/v1/patients/{id}/notes", s.requireAuth(http.HandlerFunc(s.listPatientNotes)))
	s.mux.Handle("POST /api/v1/patients/{id}/notes", s.requireAuth(http.HandlerFunc(s.createPatientNote)))
	s.mux.Handle("PATCH /api/v1/patients/{id}/notes/{noteId}", s.requireAuth(http.HandlerFunc(s.updatePatientNote)))
	s.mux.Handle("DELETE /api/v1/patients/{id}/notes/{noteId}", s.requireAuth(http.HandlerFunc(s.deletePatientNote)))

	s.mux.Handle("POST /api/v1/sync/push", s.requireAuth(http.HandlerFunc(s.syncPush)))
	s.mux.Handle("GET /api/v1/sync/pull", s.requireAuth(http.HandlerFunc(s.syncPull)))
}

func (s *Server) healthz(w http.ResponseWriter, _ *http.Request) {
	writeData(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) readyz(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()
	if err := s.pool.Ping(ctx); err != nil {
		s.log.Warn("readyz gagal", "err", err)
		writeError(w, apperr.New(http.StatusServiceUnavailable, "INTERNAL", "database belum siap", nil))
		return
	}
	writeData(w, http.StatusOK, map[string]string{"status": "ready", "database": "ok"})
}

func (s *Server) withCommonHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Cache-Control", "no-store")
		next.ServeHTTP(w, r)
	})
}

func writeData(w http.ResponseWriter, status int, data any) {
	writeJSON(w, status, map[string]any{"data": data})
}

func writeError(w http.ResponseWriter, err error) {
	appErr, ok := apperr.As(err)
	if !ok {
		appErr = apperr.Internal("terjadi kesalahan pada server")
	}
	body := map[string]any{
		"error": map[string]any{
			"code":    appErr.Code,
			"message": appErr.Message,
		},
	}
	if len(appErr.Details) > 0 {
		body["error"].(map[string]any)["details"] = appErr.Details
	}
	writeJSON(w, appErr.Status, body)
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

type authContext struct {
	UserID    string
	SessionID string
	Role      string
}

type contextKey string

const authContextKey contextKey = "auth"

func (s *Server) requireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authCtx, ok := s.authFromRequest(r)
		if !ok {
			writeError(w, apperr.Unauthenticated("bearer token diperlukan"))
			return
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), authContextKey, authCtx)))
	})
}

func (s *Server) authFromRequest(r *http.Request) (authContext, bool) {
	header := strings.TrimSpace(r.Header.Get("Authorization"))
	if len(header) < 8 || !strings.EqualFold(header[:7], "bearer ") {
		return authContext{}, false
	}
	claims, err := s.auth.TokenManager().VerifyAccess(strings.TrimSpace(header[7:]))
	if err != nil {
		return authContext{}, false
	}
	return authContext{UserID: claims.Subject, SessionID: claims.SID, Role: claims.Role}, true
}

func authFromContext(ctx context.Context) authContext {
	v, _ := ctx.Value(authContextKey).(authContext)
	return v
}

func decodeJSON(w http.ResponseWriter, r *http.Request, dst any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	dec := json.NewDecoder(r.Body)
	if err := dec.Decode(dst); err != nil {
		writeError(w, apperr.Validation("body JSON tidak valid"))
		return false
	}
	return true
}

func decodeOptionalJSON(w http.ResponseWriter, r *http.Request, dst any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	dec := json.NewDecoder(r.Body)
	if err := dec.Decode(dst); err != nil {
		if errors.Is(err, io.EOF) {
			return true
		}
		writeError(w, apperr.Validation("body JSON tidak valid"))
		return false
	}
	return true
}

func clientIP(r *http.Request) string {
	if ip := strings.TrimSpace(r.Header.Get("CF-Connecting-IP")); ip != "" {
		return ip
	}
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		if first := strings.TrimSpace(strings.Split(xff, ",")[0]); first != "" {
			return first
		}
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err == nil {
		return host
	}
	return r.RemoteAddr
}
