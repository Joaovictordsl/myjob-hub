package submissions

import (
	"net/http"

	"myjob-hub/backend/internal/platform/httpx"
)

// Routes registra os endpoints do módulo.
func (s *Service) Routes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/submissions", func(w http.ResponseWriter, r *http.Request) {
		list, err := s.List(r.Context())
		if err != nil {
			httpx.Error(w, err)
			return
		}
		httpx.JSON(w, http.StatusOK, list)
	})
	mux.HandleFunc("POST /api/applications/{id}/submission", s.handleRequest)
	mux.HandleFunc("DELETE /api/applications/{id}/submission", s.handleCancel)
}

func (s *Service) handleRequest(w http.ResponseWriter, r *http.Request) {
	id, err := httpx.PathID(r, "id")
	if err != nil {
		httpx.Error(w, err)
		return
	}
	var in RequestInput
	if err := httpx.Decode(r, &in); err != nil {
		httpx.Error(w, err)
		return
	}
	out, err := s.Request(r.Context(), id, in)
	if err != nil {
		httpx.Error(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, out)
}

func (s *Service) handleCancel(w http.ResponseWriter, r *http.Request) {
	id, err := httpx.PathID(r, "id")
	if err == nil {
		err = s.Cancel(r.Context(), id)
	}
	if err != nil {
		httpx.Error(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
