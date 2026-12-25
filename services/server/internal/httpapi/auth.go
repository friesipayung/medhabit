package httpapi

import (
	"net/http"

	"github.com/friesipayung/medhabit/services/server/internal/apperr"
	"github.com/friesipayung/medhabit/services/server/internal/auth"
)

type registerRequest struct {
	DisplayName string `json:"display_name"`
	Email       string `json:"email"`
	Password    string `json:"password"`
}

func (s *Server) register(w http.ResponseWriter, r *http.Request) {
	var req registerRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	if !s.registerLimiter.Allow("register:" + normalizeEmail(req.Email)) {
		writeError(w, apperr.RateLimited("terlalu banyak pendaftaran untuk email ini; coba lagi nanti"))
		return
	}
	result, err := s.auth.Register(r.Context(), req.DisplayName, req.Email, req.Password)
	if err != nil {
		s.respondError(w, r, err)
		return
	}
	writeData(w, http.StatusCreated, result)
}

type loginRequest struct {
	Email    string       `json:"email"`
	Password string       `json:"password"`
	Device   *auth.Device `json:"device,omitempty"`
}

func (s *Server) login(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	if !s.loginLimiter.Allow("login:" + clientIP(r)) {
		writeError(w, apperr.RateLimited("terlalu banyak percobaan masuk; coba lagi nanti"))
		return
	}
	result, err := s.auth.Login(r.Context(), req.Email, req.Password, req.Device)
	if err != nil {
		s.respondError(w, r, err)
		return
	}
	writeData(w, http.StatusOK, result)
}

type refreshRequest struct {
	RefreshToken string `json:"refresh_token"`
}

func (s *Server) refresh(w http.ResponseWriter, r *http.Request) {
	var req refreshRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	result, err := s.auth.Refresh(r.Context(), req.RefreshToken)
	if err != nil {
		s.respondError(w, r, err)
		return
	}
	writeData(w, http.StatusOK, result)
}

func (s *Server) logout(w http.ResponseWriter, r *http.Request) {
	var req refreshRequest
	if !decodeOptionalJSON(w, r, &req) {
		return
	}
	var userID, sessionID string
	if authCtx, ok := s.authFromRequest(r); ok {
		userID, sessionID = authCtx.UserID, authCtx.SessionID
	}
	if req.RefreshToken == "" && sessionID == "" {
		writeError(w, apperr.Unauthenticated("bearer token atau refresh_token diperlukan"))
		return
	}
	if err := s.auth.Logout(r.Context(), userID, sessionID, req.RefreshToken); err != nil {
		s.respondError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) providers(w http.ResponseWriter, _ *http.Request) {
	writeData(w, http.StatusOK, []map[string]string{
		{"id": "password", "type": "password", "name": "Email & kata sandi"},
	})
}

func (s *Server) me(w http.ResponseWriter, r *http.Request) {
	result, err := s.auth.Me(r.Context(), authFromContext(r.Context()).UserID)
	if err != nil {
		s.respondError(w, r, err)
		return
	}
	writeData(w, http.StatusOK, result)
}

type updateMeRequest struct {
	DisplayName *string `json:"display_name"`
	Timezone    *string `json:"timezone"`
}

func (s *Server) updateMe(w http.ResponseWriter, r *http.Request) {
	var req updateMeRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	result, err := s.auth.UpdateMe(r.Context(), authFromContext(r.Context()).UserID,
		auth.UpdateMeInput{DisplayName: req.DisplayName, Timezone: req.Timezone})
	if err != nil {
		s.respondError(w, r, err)
		return
	}
	writeData(w, http.StatusOK, result)
}

type changePasswordRequest struct {
	CurrentPassword string `json:"current_password"`
	NewPassword     string `json:"new_password"`
}

func (s *Server) changePassword(w http.ResponseWriter, r *http.Request) {
	var req changePasswordRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	ctx := authFromContext(r.Context())
	if err := s.auth.ChangePassword(r.Context(), ctx.UserID, ctx.SessionID,
		req.CurrentPassword, req.NewPassword); err != nil {
		s.respondError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) respondError(w http.ResponseWriter, r *http.Request, err error) {
	if _, ok := apperr.As(err); ok {
		writeError(w, err)
		return
	}
	s.log.Error("request gagal", "method", r.Method, "path", r.URL.Path, "err", err)
	writeError(w, apperr.Internal("terjadi kesalahan pada server"))
}

func normalizeEmail(email string) string {
	// Normalisasi email disamakan dengan auth.Service.Register.
	// Dipakai untuk key rate limit register.
	email = trimLower(email)
	return email
}

func trimLower(s string) string {
	b := []byte(s)
	start := 0
	for start < len(b) && (b[start] == ' ' || b[start] == '\t' || b[start] == '\n' || b[start] == '\r') {
		start++
	}
	end := len(b)
	for end > start && (b[end-1] == ' ' || b[end-1] == '\t' || b[end-1] == '\n' || b[end-1] == '\r') {
		end--
	}
	b = b[start:end]
	for i := range b {
		if b[i] >= 'A' && b[i] <= 'Z' {
			b[i] += 'a' - 'A'
		}
	}
	return string(b)
}
