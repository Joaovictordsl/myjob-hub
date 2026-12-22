package resumes

import (
	"context"
	"net/http"

	"myjob-hub/backend/internal/platform/httpx"
)

// Routes registra os endpoints do módulo.
func (s *Service) Routes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/resumes", func(w http.ResponseWriter, r *http.Request) {
		list, err := s.List(r.Context(), r.URL.Query().Get("track"))
		respond(w, http.StatusOK, list, err)
	})
	mux.HandleFunc("POST /api/resumes", func(w http.ResponseWriter, r *http.Request) {
		var in ResumeInput
		if err := httpx.Decode(r, &in); err != nil {
			httpx.Error(w, err)
			return
		}
		out, err := s.Create(r.Context(), in)
		respond(w, http.StatusCreated, out, err)
	})
	mux.HandleFunc("PUT /api/resumes/{id}", withBody(http.StatusOK, s.Update))
	mux.HandleFunc("DELETE /api/resumes/{id}", remove(s.Delete))

	mux.HandleFunc("GET /api/tailored-resumes", func(w http.ResponseWriter, r *http.Request) {
		list, err := s.ListTailored(r.Context())
		respond(w, http.StatusOK, list, err)
	})
	mux.HandleFunc("POST /api/applications/{id}/tailored-resumes", withBody(http.StatusCreated, s.Request))
	type editInput struct {
		Content string `json:"content"`
	}
	mux.HandleFunc("PATCH /api/tailored-resumes/{id}", withBody(http.StatusOK,
		func(ctx context.Context, id int64, in editInput) (Tailored, error) {
			return s.Edit(ctx, id, in.Content)
		}))
	mux.HandleFunc("DELETE /api/tailored-resumes/{id}", remove(s.DeleteTailored))
}

func respond(w http.ResponseWriter, code int, v any, err error) {
	if err != nil {
		httpx.Error(w, err)
		return
	}
	httpx.JSON(w, code, v)
}

// withBody monta um handler que lê o id do caminho e o corpo JSON.
func withBody[In, Out any](code int, fn func(context.Context, int64, In) (Out, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := httpx.PathID(r, "id")
		if err != nil {
			httpx.Error(w, err)
			return
		}
		var in In
		if err := httpx.Decode(r, &in); err != nil {
			httpx.Error(w, err)
			return
		}
		out, err := fn(r.Context(), id, in)
		respond(w, code, out, err)
	}
}

func remove(fn func(context.Context, int64) error) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := httpx.PathID(r, "id")
		if err == nil {
			err = fn(r.Context(), id)
		}
		if err != nil {
			httpx.Error(w, err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}
