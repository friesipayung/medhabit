package httpapi

import (
	"net/http"
	"strconv"

	"github.com/friesipayung/medhabit/services/server/internal/apperr"
	"github.com/friesipayung/medhabit/services/server/internal/syncengine"
)

func (s *Server) syncPush(w http.ResponseWriter, r *http.Request) {
	var req syncengine.PushRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	res, err := s.sync.Push(r.Context(), authFromContext(r.Context()).UserID, req)
	if err != nil {
		s.respondError(w, r, err)
		return
	}
	writeData(w, http.StatusOK, res)
}

func (s *Server) syncPull(w http.ResponseWriter, r *http.Request) {
	since := int64(0)
	if raw := r.URL.Query().Get("since"); raw != "" {
		v, err := strconv.ParseInt(raw, 10, 64)
		if err != nil || v < 0 {
			writeError(w, apperr.Validation("since harus bilangan bulat >= 0"))
			return
		}
		since = v
	}
	limit := 0
	if raw := r.URL.Query().Get("limit"); raw != "" {
		v, err := strconv.Atoi(raw)
		if err != nil || v < 1 || v > 500 {
			writeError(w, apperr.Validation("limit harus 1..500"))
			return
		}
		limit = v
	}
	res, err := s.sync.Pull(r.Context(), authFromContext(r.Context()).UserID, since, limit)
	if err != nil {
		s.respondError(w, r, err)
		return
	}
	writeData(w, http.StatusOK, res)
}
