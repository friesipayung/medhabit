package httpapi

import (
	"context"
	"net/http"
	"strconv"
	"strings"

	"github.com/friesipayung/medhabit/services/server/internal/admin"
	"github.com/friesipayung/medhabit/services/server/internal/apperr"
)

const (
	adminAccessCookie  = "po_admin_access"
	adminRefreshCookie = "po_admin_refresh"
)

type adminContext struct {
	User      admin.User
	SessionID string
}

func (a adminContext) actor() admin.Actor {
	return admin.Actor{ID: a.User.ID, Role: a.User.Role, Scope: a.User.AdminScope}
}

type adminContextKeyType struct{}

var adminContextKey adminContextKeyType

func adminFromContext(ctx context.Context) adminContext {
	v, _ := ctx.Value(adminContextKey).(adminContext)
	return v
}

func adminActor(r *http.Request) admin.Actor {
	return adminFromContext(r.Context()).actor()
}

func (s *Server) requireAdmin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie(adminAccessCookie)
		if err != nil || strings.TrimSpace(cookie.Value) == "" {
			writeError(w, apperr.Unauthenticated("cookie admin diperlukan"))
			return
		}
		claims, err := s.auth.TokenManager().VerifyAccess(strings.TrimSpace(cookie.Value))
		if err != nil || claims.Role != "admin" {
			writeError(w, apperr.Unauthenticated("sesi admin tidak valid"))
			return
		}
		u, err := s.admin.Authenticate(r.Context(), claims.Subject, claims.SID)
		if err != nil {
			writeError(w, err)
			return
		}
		if !s.apiLimiter.Allow("admin:" + u.ID) {
			writeError(w, apperr.RateLimited("terlalu banyak permintaan admin; coba lagi sebentar"))
			return
		}
		ac := adminContext{User: u, SessionID: claims.SID}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), adminContextKey, ac)))
	})
}

func requireAdminScope(w http.ResponseWriter, r *http.Request, scopes ...string) bool {
	if !adminActor(r).CanAny(scopes...) {
		writeError(w, apperr.Forbidden("scope admin tidak mencukupi"))
		return false
	}
	return true
}

func (s *Server) setAdminCookies(w http.ResponseWriter, r *http.Request, access, refresh string) {
	secure := r.TLS != nil || strings.EqualFold(r.Header.Get("X-Forwarded-Proto"), "https") ||
		strings.Contains(strings.ToLower(r.Header.Get("Forwarded")), "proto=https")
	http.SetCookie(w, &http.Cookie{Name: adminAccessCookie, Value: access, Path: "/",
		HttpOnly: true, Secure: secure, SameSite: http.SameSiteLaxMode, MaxAge: 900})
	http.SetCookie(w, &http.Cookie{Name: adminRefreshCookie, Value: refresh, Path: "/",
		HttpOnly: true, Secure: secure, SameSite: http.SameSiteLaxMode, MaxAge: 7 * 24 * 3600})
}

func (s *Server) clearAdminCookies(w http.ResponseWriter, r *http.Request) {
	secure := r.TLS != nil || strings.EqualFold(r.Header.Get("X-Forwarded-Proto"), "https") ||
		strings.Contains(strings.ToLower(r.Header.Get("Forwarded")), "proto=https")
	for _, name := range []string{adminAccessCookie, adminRefreshCookie} {
		http.SetCookie(w, &http.Cookie{Name: name, Value: "", Path: "/", HttpOnly: true,
			Secure: secure, SameSite: http.SameSiteLaxMode, MaxAge: -1})
	}
}

type adminLoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (s *Server) adminLogin(w http.ResponseWriter, r *http.Request) {
	var req adminLoginRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	if !s.loginLimiter.Allow("admin-login:" + clientIP(r)) {
		writeError(w, apperr.RateLimited("terlalu banyak percobaan masuk admin; coba lagi nanti"))
		return
	}
	res, err := s.admin.Login(r.Context(), req.Email, req.Password)
	if err != nil {
		s.respondError(w, r, err)
		return
	}
	access, err := s.auth.TokenManager().SignAccess(res.User.ID, res.SessionID, "admin")
	if err != nil {
		writeError(w, apperr.Internal("gagal membuat token admin"))
		return
	}
	s.setAdminCookies(w, r, access, res.RefreshToken)
	writeData(w, http.StatusOK, map[string]any{"user": res.User, "access_expires_in": 900})
}

func (s *Server) adminLogout(w http.ResponseWriter, r *http.Request) {
	sessionID := ""
	if cookie, err := r.Cookie(adminAccessCookie); err == nil {
		if claims, err := s.auth.TokenManager().VerifyAccess(cookie.Value); err == nil {
			sessionID = claims.SID
		}
	}
	refresh := ""
	if cookie, err := r.Cookie(adminRefreshCookie); err == nil {
		refresh = cookie.Value
	}
	_ = s.admin.Logout(r.Context(), sessionID, refresh)
	s.clearAdminCookies(w, r)
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) adminRefresh(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie(adminRefreshCookie)
	if err != nil || strings.TrimSpace(cookie.Value) == "" {
		writeError(w, apperr.Unauthenticated("refresh cookie diperlukan"))
		return
	}
	res, err := s.admin.Refresh(r.Context(), cookie.Value)
	if err != nil {
		s.respondError(w, r, err)
		return
	}
	access, err := s.auth.TokenManager().SignAccess(res.User.ID, res.SessionID, "admin")
	if err != nil {
		writeError(w, apperr.Internal("gagal membuat token admin"))
		return
	}
	s.setAdminCookies(w, r, access, res.RefreshToken)
	writeData(w, http.StatusOK, map[string]any{"user": res.User, "access_expires_in": 900})
}

func parsePage(r *http.Request) int {
	page, err := strconv.Atoi(strings.TrimSpace(r.URL.Query().Get("page")))
	if err != nil || page < 1 {
		return 1
	}
	return page
}

func (s *Server) adminStats(w http.ResponseWriter, r *http.Request) {
	if !requireAdminScope(w, r, "reports") {
		return
	}
	st, err := s.admin.GetStats(r.Context())
	if err != nil {
		s.respondError(w, r, err)
		return
	}
	writeData(w, http.StatusOK, st)
}

func (s *Server) adminListUsers(w http.ResponseWriter, r *http.Request) {
	if !requireAdminScope(w, r, "users") {
		return
	}
	q := r.URL.Query()
	res, err := s.admin.ListUsers(r.Context(), q.Get("search"), q.Get("status"), q.Get("role"), parsePage(r))
	if err != nil {
		s.respondError(w, r, err)
		return
	}
	writeData(w, http.StatusOK, res)
}

func (s *Server) adminGetUser(w http.ResponseWriter, r *http.Request) {
	if !requireAdminScope(w, r, "users") {
		return
	}
	res, err := s.admin.GetUser(r.Context(), r.PathValue("id"))
	if err != nil {
		s.respondError(w, r, err)
		return
	}
	writeData(w, http.StatusOK, res)
}

type adminUpdateUserRequest struct {
	IsActive *bool  `json:"is_active"`
	Reason   string `json:"reason"`
}

func (s *Server) adminUpdateUser(w http.ResponseWriter, r *http.Request) {
	if !requireAdminScope(w, r, "users") {
		return
	}
	var req adminUpdateUserRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	res, err := s.admin.UpdateUser(r.Context(), adminActor(r), r.PathValue("id"), req.IsActive, req.Reason)
	if err != nil {
		s.respondError(w, r, err)
		return
	}
	writeData(w, http.StatusOK, res)
}

func (s *Server) adminListCatalog(w http.ResponseWriter, r *http.Request) {
	if !requireAdminScope(w, r, "catalog") {
		return
	}
	q := r.URL.Query()
	res, err := s.admin.ListPresets(r.Context(), q.Get("status"), q.Get("q"), parsePage(r))
	if err != nil {
		s.respondError(w, r, err)
		return
	}
	writeData(w, http.StatusOK, res)
}

func (s *Server) adminCreateCatalog(w http.ResponseWriter, r *http.Request) {
	if !requireAdminScope(w, r, "catalog") {
		return
	}
	var req admin.PresetInput
	if !decodeJSON(w, r, &req) {
		return
	}
	res, err := s.admin.CreatePreset(r.Context(), adminActor(r), req)
	if err != nil {
		s.respondError(w, r, err)
		return
	}
	writeData(w, http.StatusCreated, res)
}

func (s *Server) adminUpdateCatalog(w http.ResponseWriter, r *http.Request) {
	if !requireAdminScope(w, r, "catalog") {
		return
	}
	var req admin.PresetInput
	if !decodeJSON(w, r, &req) {
		return
	}
	res, err := s.admin.UpdatePreset(r.Context(), adminActor(r), r.PathValue("id"), req)
	if err != nil {
		s.respondError(w, r, err)
		return
	}
	writeData(w, http.StatusOK, res)
}

type adminReasonRequest struct {
	Reason string `json:"reason"`
}

func (s *Server) adminPublishCatalog(w http.ResponseWriter, r *http.Request) {
	if !requireAdminScope(w, r, "catalog") {
		return
	}
	var req adminReasonRequest
	if !decodeOptionalJSON(w, r, &req) {
		return
	}
	res, err := s.admin.PublishPreset(r.Context(), adminActor(r), r.PathValue("id"), req.Reason)
	if err != nil {
		s.respondError(w, r, err)
		return
	}
	writeData(w, http.StatusOK, res)
}

func (s *Server) adminArchiveCatalog(w http.ResponseWriter, r *http.Request) {
	if !requireAdminScope(w, r, "catalog") {
		return
	}
	var req adminReasonRequest
	if !decodeOptionalJSON(w, r, &req) {
		return
	}
	res, err := s.admin.ArchivePreset(r.Context(), adminActor(r), r.PathValue("id"), req.Reason)
	if err != nil {
		s.respondError(w, r, err)
		return
	}
	writeData(w, http.StatusOK, res)
}

func (s *Server) adminListAudit(w http.ResponseWriter, r *http.Request) {
	if !requireAdminScope(w, r, "reports", "users") {
		return
	}
	q := r.URL.Query()
	res, err := s.admin.ListAudit(r.Context(), q.Get("actor"), q.Get("action"), q.Get("entity"),
		q.Get("from"), q.Get("to"), parsePage(r))
	if err != nil {
		s.respondError(w, r, err)
		return
	}
	writeData(w, http.StatusOK, res)
}

func (s *Server) adminJobs(w http.ResponseWriter, r *http.Request) {
	if !requireAdminScope(w, r, "notifications") {
		return
	}
	writeData(w, http.StatusOK, map[string]any{"jobs": []any{}})
}
