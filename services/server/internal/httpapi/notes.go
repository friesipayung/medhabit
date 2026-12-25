package httpapi

import (
	"net/http"
	"strconv"

	"github.com/friesipayung/medhabit/services/server/internal/apperr"
	"github.com/friesipayung/medhabit/services/server/internal/patients"
)

func (s *Server) listPatientNotes(w http.ResponseWriter, r *http.Request) {
	list, err := s.patients.ListNotes(r.Context(), authFromContext(r.Context()).UserID,
		r.PathValue("id"), r.URL.Query().Get("from"), r.URL.Query().Get("to"))
	if err != nil {
		s.respondError(w, r, err)
		return
	}
	writeData(w, http.StatusOK, list)
}

type createNoteRequest struct {
	NoteDate string `json:"note_date"`
	Kind     string `json:"kind"`
	Text     string `json:"text"`
}

func (s *Server) createPatientNote(w http.ResponseWriter, r *http.Request) {
	var req createNoteRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	n, err := s.patients.CreateNote(r.Context(), authFromContext(r.Context()).UserID,
		r.PathValue("id"), patients.NoteInput{NoteDate: req.NoteDate, Kind: req.Kind, Text: req.Text})
	if err != nil {
		s.respondError(w, r, err)
		return
	}
	writeData(w, http.StatusCreated, n)
}

type updateNoteRequest struct {
	NoteDate *string `json:"note_date"`
	Kind     *string `json:"kind"`
	Text     *string `json:"text"`
	BaseRev  *int    `json:"base_rev"`
}

func (s *Server) updatePatientNote(w http.ResponseWriter, r *http.Request) {
	var req updateNoteRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	if req.BaseRev == nil {
		writeError(w, apperr.Validation("base_rev wajib diisi"))
		return
	}
	n, err := s.patients.UpdateNote(r.Context(), authFromContext(r.Context()).UserID,
		r.PathValue("id"), r.PathValue("noteId"), patients.NoteUpdate{
			NoteDate: req.NoteDate, Kind: req.Kind, Text: req.Text, BaseRev: *req.BaseRev,
		})
	if err != nil {
		s.respondError(w, r, err)
		return
	}
	writeData(w, http.StatusOK, n)
}

func (s *Server) deletePatientNote(w http.ResponseWriter, r *http.Request) {
	baseRev, err := strconv.Atoi(r.URL.Query().Get("base_rev"))
	if err != nil {
		writeError(w, apperr.Validation("base_rev wajib diisi sebagai angka"))
		return
	}
	if err := s.patients.DeleteNote(r.Context(), authFromContext(r.Context()).UserID,
		r.PathValue("id"), r.PathValue("noteId"), baseRev); err != nil {
		s.respondError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
