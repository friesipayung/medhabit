package httpapi

import (
	"net/http"

	"github.com/friesipayung/medhabit/services/server/internal/patients"
)

func (s *Server) listPatients(w http.ResponseWriter, r *http.Request) {
	list, err := s.patients.List(r.Context(), authFromContext(r.Context()).UserID)
	if err != nil {
		s.respondError(w, r, err)
		return
	}
	writeData(w, http.StatusOK, list)
}

type createPatientRequest struct {
	DisplayName string  `json:"display_name"`
	BirthDate   *string `json:"birth_date"`
	Sex         *string `json:"sex"`
	Relation    string  `json:"relation"`
	Timezone    *string `json:"timezone"`
}

func (s *Server) createPatient(w http.ResponseWriter, r *http.Request) {
	var req createPatientRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	p, err := s.patients.Create(r.Context(), authFromContext(r.Context()).UserID, patients.CreateInput{
		DisplayName: req.DisplayName,
		BirthDate:   req.BirthDate,
		Sex:         req.Sex,
		Relation:    req.Relation,
		Timezone:    req.Timezone,
	})
	if err != nil {
		s.respondError(w, r, err)
		return
	}
	writeData(w, http.StatusCreated, p)
}

func (s *Server) getPatient(w http.ResponseWriter, r *http.Request) {
	p, err := s.patients.Get(r.Context(), authFromContext(r.Context()).UserID, r.PathValue("id"))
	if err != nil {
		s.respondError(w, r, err)
		return
	}
	writeData(w, http.StatusOK, p)
}

type updatePatientRequest struct {
	DisplayName *string `json:"display_name"`
	BirthDate   *string `json:"birth_date"`
	Sex         *string `json:"sex"`
	Timezone    *string `json:"timezone"`
}

func (s *Server) updatePatient(w http.ResponseWriter, r *http.Request) {
	var req updatePatientRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	p, err := s.patients.Update(r.Context(), authFromContext(r.Context()).UserID, r.PathValue("id"),
		patients.UpdateInput{DisplayName: req.DisplayName, BirthDate: req.BirthDate, Sex: req.Sex, Timezone: req.Timezone})
	if err != nil {
		s.respondError(w, r, err)
		return
	}
	writeData(w, http.StatusOK, p)
}

func (s *Server) archivePatient(w http.ResponseWriter, r *http.Request) {
	if err := s.patients.Archive(r.Context(), authFromContext(r.Context()).UserID, r.PathValue("id")); err != nil {
		s.respondError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
