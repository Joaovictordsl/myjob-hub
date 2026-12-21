package applications

import (
	"net/http"
	"strconv"

	"myjob-hub/backend/internal/platform/httpx"
	"myjob-hub/backend/internal/status"
)

// Routes registra os endpoints do módulo.
func (s *Service) Routes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/applications", s.handleList)
	mux.HandleFunc("POST /api/applications", s.handleCreate)
	mux.HandleFunc("GET /api/applications/{id}", s.handleGet)
	mux.HandleFunc("PATCH /api/applications/{id}", s.handleUpdate)
	mux.HandleFunc("DELETE /api/applications/{id}", s.handleDelete)
	mux.HandleFunc("POST /api/applications/{id}/status", s.handleStatus)
	mux.HandleFunc("GET /api/applications/{id}/history", s.handleHistory)
	mux.HandleFunc("GET /api/statuses", handleStatuses)
}

func (s *Service) handleList(w http.ResponseWriter, r *http.Request) {
	var f Filter
	q := r.URL.Query()
	if v := q.Get("status"); v != "" {
		st, err := status.Parse(v)
		if err != nil {
			httpx.Error(w, &httpx.ValidationError{Field: "status", Message: err.Error()})
			return
		}
		f.Status = &st
	}
	if v := q.Get("company_id"); v != "" {
		id, err := strconv.ParseInt(v, 10, 64)
		if err != nil {
			httpx.Error(w, &httpx.ValidationError{Field: "company_id", Message: "id inválido"})
			return
		}
		f.CompanyID = &id
	}
	f.Query = q.Get("q")

	apps, err := s.List(r.Context(), f)
	if err != nil {
		httpx.Error(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, apps)
}

func (s *Service) handleCreate(w http.ResponseWriter, r *http.Request) {
	var in CreateInput
	if err := httpx.Decode(r, &in); err != nil {
		httpx.Error(w, err)
		return
	}
	app, err := s.Create(r.Context(), in)
	if err != nil {
		httpx.Error(w, err)
		return
	}
	httpx.JSON(w, http.StatusCreated, app)
}

func (s *Service) handleGet(w http.ResponseWriter, r *http.Request) {
	id, err := httpx.PathID(r, "id")
	if err != nil {
		httpx.Error(w, err)
		return
	}
	app, err := s.Get(r.Context(), id)
	if err != nil {
		httpx.Error(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, app)
}

func (s *Service) handleUpdate(w http.ResponseWriter, r *http.Request) {
	id, err := httpx.PathID(r, "id")
	if err != nil {
		httpx.Error(w, err)
		return
	}
	var in UpdateInput
	if err := httpx.Decode(r, &in); err != nil {
		httpx.Error(w, err)
		return
	}
	app, err := s.Update(r.Context(), id, in)
	if err != nil {
		httpx.Error(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, app)
}

func (s *Service) handleDelete(w http.ResponseWriter, r *http.Request) {
	id, err := httpx.PathID(r, "id")
	if err != nil {
		httpx.Error(w, err)
		return
	}
	if err := s.Delete(r.Context(), id); err != nil {
		httpx.Error(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Service) handleStatus(w http.ResponseWriter, r *http.Request) {
	id, err := httpx.PathID(r, "id")
	if err != nil {
		httpx.Error(w, err)
		return
	}
	var in StatusInput
	if err := httpx.Decode(r, &in); err != nil {
		httpx.Error(w, err)
		return
	}
	app, err := s.ChangeStatus(r.Context(), id, in)
	if err != nil {
		httpx.Error(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, app)
}

func (s *Service) handleHistory(w http.ResponseWriter, r *http.Request) {
	id, err := httpx.PathID(r, "id")
	if err != nil {
		httpx.Error(w, err)
		return
	}
	h, err := s.History(r.Context(), id)
	if err != nil {
		httpx.Error(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, h)
}

// handleStatuses lista as fases na ordem do funil, para o frontend montar o kanban.
func handleStatuses(w http.ResponseWriter, _ *http.Request) {
	type item struct {
		Value status.Status `json:"value"`
		Label string        `json:"label"`
		Final bool          `json:"final"`
	}
	out := make([]item, 0, len(status.All))
	for _, s := range status.All {
		out = append(out, item{s, s.Label(), s.IsFinal()})
	}
	httpx.JSON(w, http.StatusOK, out)
}
