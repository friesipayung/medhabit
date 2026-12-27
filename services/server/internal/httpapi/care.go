package httpapi

import (
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/friesipayung/medhabit/services/server/internal/apperr"
	"github.com/friesipayung/medhabit/services/server/internal/care"
)

func (s *Server) createCareInvite(w http.ResponseWriter, r *http.Request) {
	var req care.InviteInput
	if !decodeJSON(w, r, &req) {
		return
	}
	res, err := s.care.CreateInvite(r.Context(), authFromContext(r.Context()).UserID, req)
	if err != nil {
		s.respondError(w, r, err)
		return
	}
	writeData(w, http.StatusCreated, res)
}

func (s *Server) resolveCareInvite(w http.ResponseWriter, r *http.Request) {
	var req care.InviteCredential
	if !decodeJSON(w, r, &req) {
		return
	}
	res, err := s.care.ResolveInvite(r.Context(), authFromContext(r.Context()).UserID, req)
	if err != nil {
		s.respondError(w, r, err)
		return
	}
	writeData(w, http.StatusOK, res)
}

func (s *Server) acceptCareInviteBody(w http.ResponseWriter, r *http.Request) {
	var req care.InviteCredential
	if !decodeJSON(w, r, &req) {
		return
	}
	res, err := s.care.AcceptInviteCredential(r.Context(), authFromContext(r.Context()).UserID, req)
	if err != nil {
		s.respondError(w, r, err)
		return
	}
	writeData(w, http.StatusOK, res)
}

func (s *Server) rejectCareInviteBody(w http.ResponseWriter, r *http.Request) {
	var req care.InviteCredential
	if !decodeJSON(w, r, &req) {
		return
	}
	res, err := s.care.RejectInviteCredential(r.Context(), authFromContext(r.Context()).UserID, req)
	if err != nil {
		s.respondError(w, r, err)
		return
	}
	writeData(w, http.StatusOK, res)
}

func (s *Server) listCareInvites(w http.ResponseWriter, r *http.Request) {
	res, err := s.care.ListInvites(r.Context(), authFromContext(r.Context()).UserID)
	if err != nil {
		s.respondError(w, r, err)
		return
	}
	writeData(w, http.StatusOK, res)
}

func (s *Server) acceptCareInvite(w http.ResponseWriter, r *http.Request) {
	res, err := s.care.AcceptInvite(r.Context(), authFromContext(r.Context()).UserID, r.PathValue("code"))
	if err != nil {
		s.respondError(w, r, err)
		return
	}
	writeData(w, http.StatusOK, res)
}

func (s *Server) rejectCareInvite(w http.ResponseWriter, r *http.Request) {
	res, err := s.care.RejectInvite(r.Context(), authFromContext(r.Context()).UserID, r.PathValue("code"))
	if err != nil {
		s.respondError(w, r, err)
		return
	}
	writeData(w, http.StatusOK, res)
}

func (s *Server) listCareLinks(w http.ResponseWriter, r *http.Request) {
	res, err := s.care.ListLinks(r.Context(), authFromContext(r.Context()).UserID)
	if err != nil {
		s.respondError(w, r, err)
		return
	}
	writeData(w, http.StatusOK, res)
}

type updateCareLinkRequest struct {
	Role string `json:"role"`
}

func (s *Server) updateCareLink(w http.ResponseWriter, r *http.Request) {
	var req updateCareLinkRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	res, err := s.care.UpdateLinkRole(r.Context(), authFromContext(r.Context()).UserID,
		r.PathValue("id"), req.Role)
	if err != nil {
		s.respondError(w, r, err)
		return
	}
	writeData(w, http.StatusOK, res)
}

func (s *Server) revokeCareLink(w http.ResponseWriter, r *http.Request) {
	if err := s.care.RevokeLink(r.Context(), authFromContext(r.Context()).UserID,
		r.PathValue("id")); err != nil {
		s.respondError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) listCarePatients(w http.ResponseWriter, r *http.Request) {
	res, err := s.care.ListPatients(r.Context(), authFromContext(r.Context()).UserID)
	if err != nil {
		s.respondError(w, r, err)
		return
	}
	writeData(w, http.StatusOK, res)
}

func (s *Server) carePatientOverview(w http.ResponseWriter, r *http.Request) {
	res, err := s.care.PatientOverview(r.Context(), authFromContext(r.Context()).UserID,
		r.PathValue("id"), r.URL.Query().Get("range"))
	if err != nil {
		s.respondError(w, r, err)
		return
	}
	writeData(w, http.StatusOK, res)
}

func (s *Server) carePatientMedications(w http.ResponseWriter, r *http.Request) {
	res, err := s.care.Medications(r.Context(), authFromContext(r.Context()).UserID, r.PathValue("id"))
	if err != nil {
		s.respondError(w, r, err)
		return
	}
	writeData(w, http.StatusOK, res)
}

func (s *Server) carePatientLogs(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	res, err := s.care.Logs(r.Context(), authFromContext(r.Context()).UserID,
		r.PathValue("id"), q.Get("from"), q.Get("to"))
	if err != nil {
		s.respondError(w, r, err)
		return
	}
	writeData(w, http.StatusOK, res)
}

func (s *Server) createCareLog(w http.ResponseWriter, r *http.Request) {
	var req care.LogInput
	if !decodeJSON(w, r, &req) {
		return
	}
	res, err := s.care.CreateLog(r.Context(), authFromContext(r.Context()).UserID,
		r.PathValue("id"), req)
	if err != nil {
		s.respondError(w, r, err)
		return
	}
	writeData(w, http.StatusCreated, res)
}

func (s *Server) carePatientNotes(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	res, err := s.care.Notes(r.Context(), authFromContext(r.Context()).UserID,
		r.PathValue("id"), q.Get("from"), q.Get("to"))
	if err != nil {
		s.respondError(w, r, err)
		return
	}
	writeData(w, http.StatusOK, res)
}

func (s *Server) createCareNote(w http.ResponseWriter, r *http.Request) {
	var req care.NoteInput
	if !decodeJSON(w, r, &req) {
		return
	}
	res, err := s.care.CreateNote(r.Context(), authFromContext(r.Context()).UserID,
		r.PathValue("id"), req)
	if err != nil {
		s.respondError(w, r, err)
		return
	}
	writeData(w, http.StatusCreated, res)
}

func (s *Server) updateCareNote(w http.ResponseWriter, r *http.Request) {
	var req care.NotePatch
	if !decodeJSON(w, r, &req) {
		return
	}
	res, err := s.care.UpdateNote(r.Context(), authFromContext(r.Context()).UserID,
		r.PathValue("id"), r.PathValue("noteId"), req)
	if err != nil {
		s.respondError(w, r, err)
		return
	}
	writeData(w, http.StatusOK, res)
}

func (s *Server) careReportData(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	includeNotes := true
	if raw := strings.TrimSpace(q.Get("include_notes")); raw != "" {
		v, err := strconv.ParseBool(raw)
		if err != nil {
			writeError(w, apperr.Validation("include_notes harus boolean"))
			return
		}
		includeNotes = v
	}
	res, err := s.care.ReportData(r.Context(), authFromContext(r.Context()).UserID,
		r.PathValue("id"), q.Get("from"), q.Get("to"), includeNotes)
	if err != nil {
		s.respondError(w, r, err)
		return
	}
	writeData(w, http.StatusOK, res)
}

func (s *Server) createCareMedication(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	raw, err := io.ReadAll(r.Body)
	if err != nil {
		writeError(w, apperr.Validation("body JSON tidak valid"))
		return
	}
	res, err := s.care.ApplyMedication(r.Context(), authFromContext(r.Context()).UserID,
		r.PathValue("id"), "", string(raw))
	if err != nil {
		s.respondError(w, r, err)
		return
	}
	writeData(w, http.StatusCreated, res)
}

func (s *Server) updateCareMedication(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	raw, err := io.ReadAll(r.Body)
	if err != nil {
		writeError(w, apperr.Validation("body JSON tidak valid"))
		return
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(raw, &fields); err != nil {
		writeError(w, apperr.Validation("body JSON tidak valid"))
		return
	}
	if _, ok := fields["base_rev"]; !ok {
		writeError(w, apperr.Validation("base_rev wajib diisi"))
		return
	}
	res, err := s.care.ApplyMedication(r.Context(), authFromContext(r.Context()).UserID,
		r.PathValue("id"), r.PathValue("medId"), string(raw))
	if err != nil {
		s.respondError(w, r, err)
		return
	}
	writeData(w, http.StatusOK, res)
}

func (s *Server) createCareStock(w http.ResponseWriter, r *http.Request) {
	var req care.StockInput
	if !decodeJSON(w, r, &req) {
		return
	}
	res, err := s.care.AddStock(r.Context(), authFromContext(r.Context()).UserID,
		r.PathValue("id"), req)
	if err != nil {
		s.respondError(w, r, err)
		return
	}
	writeData(w, http.StatusCreated, res)
}

func (s *Server) listCareAlerts(w http.ResponseWriter, r *http.Request) {
	unread := strings.TrimSpace(r.URL.Query().Get("unread"))
	unreadOnly := unread == "1" || strings.EqualFold(unread, "true")
	res, err := s.care.ListAlerts(r.Context(), authFromContext(r.Context()).UserID, unreadOnly)
	if err != nil {
		s.respondError(w, r, err)
		return
	}
	writeData(w, http.StatusOK, res)
}

func (s *Server) markCareAlertRead(w http.ResponseWriter, r *http.Request) {
	res, err := s.care.MarkAlertRead(r.Context(), authFromContext(r.Context()).UserID, r.PathValue("id"))
	if err != nil {
		s.respondError(w, r, err)
		return
	}
	writeData(w, http.StatusOK, res)
}
