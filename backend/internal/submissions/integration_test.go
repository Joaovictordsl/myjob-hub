package submissions_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"myjob-hub/backend/internal/applications"
	"myjob-hub/backend/internal/companies"
	"myjob-hub/backend/internal/platform/dbtest"
	"myjob-hub/backend/internal/platform/httpx"
	"myjob-hub/backend/internal/resumes"
	"myjob-hub/backend/internal/status"
	"myjob-hub/backend/internal/submissions"
)

type env struct {
	svc  *submissions.Service
	apps *applications.Service
	cvs  *resumes.Service
	app  applications.Application
	cv   resumes.Tailored
}

func setup(t *testing.T) env {
	t.Helper()
	db, ctx := dbtest.Open(t), context.Background()
	apps := applications.NewService(applications.NewPostgresStore(db), companies.NewService(db))
	cvs := resumes.NewService(resumes.NewPostgresStore(db), apps)
	role, url := "SRE", "https://acme.dev/jobs/1"
	app, err := apps.Create(ctx, applications.CreateInput{Company: "Acme", Fields: applications.Fields{Role: &role, JobURL: &url}})
	if err != nil {
		t.Fatal(err)
	}
	base, err := cvs.Create(ctx, resumes.ResumeInput{Title: "Base", Track: "go", Language: "pt", Content: "# Ana"})
	if err != nil {
		t.Fatal(err)
	}
	cv, err := cvs.Save(ctx, resumes.SaveInput{ApplicationID: app.ID, BaseResumeID: base.ID, Content: "# Ana",
		Fit: []resumes.FitItem{{Requirement: "Go", Level: resumes.FitMatch, Required: true, Evidence: "API"}}})
	if err != nil {
		t.Fatal(err)
	}
	return env{submissions.NewService(submissions.NewPostgresStore(db), apps, cvs), apps, cvs, app, cv}
}

func TestFlow(t *testing.T) {
	e, ctx := setup(t), context.Background()
	form := []submissions.Question{
		{ID: "english", Label: "Inglês?", Required: true, Options: []string{"Yes", "No"}},
		{ID: "cpf", Label: "CPF", Required: true, Sensitive: true, Answer: "123"},
	}
	saved, err := e.svc.SaveForm(ctx, e.app.ID, form)
	if err != nil {
		t.Fatal(err)
	}
	if saved.Questions[1].Answer != "" {
		t.Error("resposta sensível não pode ser guardada")
	}

	// Sem aprovação, o agente não consegue marcar como enviada.
	if _, err := e.svc.Report(ctx, e.app.ID, submissions.StatusSubmitted, ""); !errors.Is(err, httpx.ErrNotFound) {
		t.Errorf("envio sem aprovação: %v", err)
	}

	in := submissions.RequestInput{TailoredResumeID: e.cv.ID}
	if _, err := e.svc.Request(ctx, e.app.ID, in); !errors.Is(err, httpx.ErrValidation) {
		t.Errorf("faltava resposta obrigatória: %v", err)
	}
	in.Answers = map[string]string{"english": "Talvez"}
	if _, err := e.svc.Request(ctx, e.app.ID, in); !errors.Is(err, httpx.ErrValidation) {
		t.Errorf("opção inválida: %v", err)
	}
	in.Answers = map[string]string{"english": "Yes", "cpf": "123"}
	got, err := e.svc.Request(ctx, e.app.ID, in)
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != submissions.StatusRequested || got.Questions[0].Answer != "Yes" || got.Questions[1].Answer != "" {
		t.Errorf("pedido: %+v", got)
	}
	if _, err := e.svc.SaveForm(ctx, e.app.ID, form); !errors.Is(err, httpx.ErrNotFound) {
		t.Errorf("formulário aprovado não pode mudar: %v", err)
	}

	queue, err := e.svc.Requested(ctx)
	if err != nil || len(queue) != 1 || queue[0].Application.Company.Name != "Acme" {
		t.Fatalf("fila: %+v %v", queue, err)
	}

	// O agente para, o usuário aprova de novo e a resposta dada continua lá.
	if _, err := e.svc.Report(ctx, e.app.ID, submissions.StatusNeedsInput, "CAPTCHA"); err != nil {
		t.Fatal(err)
	}
	saved, err = e.svc.SaveForm(ctx, e.app.ID, form)
	if err != nil || saved.Questions[0].Answer != "Yes" {
		t.Errorf("resposta do usuário perdida: %+v %v", saved, err)
	}
	if _, err := e.svc.Request(ctx, e.app.ID, submissions.RequestInput{TailoredResumeID: e.cv.ID}); err != nil {
		t.Fatal(err)
	}
	if _, err := e.svc.Report(ctx, e.app.ID, submissions.StatusSubmitted, "ok"); err != nil {
		t.Fatal(err)
	}
	app, _ := e.apps.Get(ctx, e.app.ID)
	if app.Status != status.Applied {
		t.Errorf("fase = %s, quer applied", app.Status)
	}
	if _, err := e.svc.Request(ctx, e.app.ID, in); !errors.Is(err, httpx.ErrValidation) {
		t.Errorf("segunda candidatura: %v", err)
	}
}

func TestRequestRejectsPlaceholder(t *testing.T) {
	e, ctx := setup(t), context.Background()
	if _, err := e.cvs.Edit(ctx, e.cv.ID, "# Ana\n"+resumes.EmailPlaceholder); err != nil {
		t.Fatal(err)
	}
	_, err := e.svc.Request(ctx, e.app.ID, submissions.RequestInput{TailoredResumeID: e.cv.ID})
	if !errors.Is(err, httpx.ErrValidation) {
		t.Errorf("currículo com marcador: %v", err)
	}
}

func TestHTTP(t *testing.T) {
	e := setup(t)
	mux := http.NewServeMux()
	e.svc.Routes(mux)
	for _, s := range []struct {
		method, path, body string
		want               int
	}{
		{"DELETE", "/api/applications/1/submission", "", 404},
		{"POST", "/api/applications/1/submission", `{"tailored_resume_id":99}`, 404},
		{"POST", "/api/applications/1/submission", `{"tailored_resume_id":1}`, 200},
		{"GET", "/api/submissions", "", 200},
		{"DELETE", "/api/applications/1/submission", "", 204},
	} {
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest(s.method, s.path, strings.NewReader(s.body)))
		if rec.Code != s.want {
			t.Errorf("%s %s = %d, quer %d: %s", s.method, s.path, rec.Code, s.want, rec.Body)
		}
	}
}
