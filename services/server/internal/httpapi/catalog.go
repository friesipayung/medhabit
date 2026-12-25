package httpapi

import (
	"net/http"
)

func (s *Server) catalogPresets(w http.ResponseWriter, r *http.Request) {
	res, err := s.catalog.ListPublished(r.Context(), r.URL.Query().Get("updated_since"))
	if err != nil {
		s.respondError(w, r, err)
		return
	}
	writeData(w, http.StatusOK, res)
}

func (s *Server) catalogPreset(w http.ResponseWriter, r *http.Request) {
	res, err := s.catalog.GetPublished(r.Context(), r.PathValue("id"))
	if err != nil {
		s.respondError(w, r, err)
		return
	}
	writeData(w, http.StatusOK, res)
}
