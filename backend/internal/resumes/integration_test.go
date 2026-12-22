package resumes_test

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
)

func setup(t *testing.T) (*resumes.Service, applications.Application) {
	t.Helper()
	db := dbtest.Open(t)
	apps := applications.NewService(applications.NewPostgresStore(db), companies.NewService(db))
	role := "SRE"
	app, err := apps.Create(context.Background(), applications.CreateInput{
		Company: "Acme", Fields: applications.Fields{Role: &role},
	})
	if err != nil {
		t.Fatal(err)
	}
	return resumes.NewService(resumes.NewPostgresStore(db), apps), app
}

func TestRequestAndSave(t *testing.T) {
	svc, app := setup(t)
	ctx := context.Background()

	base, err := svc.Create(ctx, resumes.ResumeInput{Title: "DevOps", Track: "devops", Language: "en", Content: "# Ana\n"})
	if err != nil {
		t.Fatal(err)
	}

	// Pedir duas vezes atualiza o mesmo pedido.
	first, err := svc.Request(ctx, app.ID, resumes.RequestInput{Track: "go"})
	if err != nil {
		t.Fatal(err)
	}
	second, err := svc.Request(ctx, app.ID, resumes.RequestInput{Track: "devops", JobDescription: " Kubernetes "})
	if err != nil {
		t.Fatal(err)
	}
	if first.ID != second.ID || second.Track != "devops" || *second.JobDescription != "Kubernetes" {
		t.Errorf("pedido repetido: %+v", second)
	}

	pending, err := svc.Pending(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(pending) != 1 || pending[0].Application == nil || pending[0].Application.Company.Name != "Acme" {
		t.Fatalf("pendentes: %+v", pending)
	}

	// Salvar completa o pedido; salvar de novo cria outra versão.
	save := resumes.SaveInput{ApplicationID: app.ID, BaseResumeID: base.ID, Content: "# Ana\nv1", Fit: []resumes.FitItem{{Requirement: "Go", Level: resumes.FitMatch, Required: true, Evidence: "API"}}}
	done, err := svc.Save(ctx, save)
	if err != nil {
		t.Fatal(err)
	}
	if done.ID != first.ID || done.Status != resumes.StatusReady || *done.JobDescription != "Kubernetes" {
		t.Errorf("save deveria completar o pedido: %+v", done)
	}
	save.Content = "# Ana\nv2"
	again, err := svc.Save(ctx, save)
	if err != nil {
		t.Fatal(err)
	}
	if again.ID == done.ID {
		t.Error("segunda versão deveria ser um registro novo")
	}
	all, err := svc.ListTailored(ctx)
	if err != nil || len(all) != 2 || all[0].ID != again.ID {
		t.Errorf("lista deveria trazer a mais nova primeiro: %+v %v", all, err)
	}

	// Apagar o currículo-base não apaga o que já foi montado.
	if err := svc.Delete(ctx, base.ID); err != nil {
		t.Fatal(err)
	}
	if all, _ = svc.ListTailored(ctx); len(all) != 2 || all[0].BaseResumeID != nil {
		t.Errorf("versões após apagar a base: %+v", all)
	}
}

func TestErrors(t *testing.T) {
	svc, app := setup(t)
	ctx := context.Background()

	if _, err := svc.Request(ctx, 999, resumes.RequestInput{Track: "go"}); !errors.Is(err, httpx.ErrNotFound) {
		t.Errorf("vaga inexistente: %v", err)
	}
	if _, err := svc.Request(ctx, app.ID, resumes.RequestInput{Track: "java"}); !errors.Is(err, httpx.ErrValidation) {
		t.Errorf("trilha inválida: %v", err)
	}
	if _, err := svc.Save(ctx, resumes.SaveInput{ApplicationID: app.ID, BaseResumeID: 999, Content: "# Ana", Fit: []resumes.FitItem{{Requirement: "Go", Level: resumes.FitMatch, Required: true, Evidence: "API"}}}); !errors.Is(err, httpx.ErrNotFound) {
		t.Errorf("base inexistente: %v", err)
	}
	if _, err := svc.Save(ctx, resumes.SaveInput{ApplicationID: app.ID, Content: "sem nome"}); !errors.Is(err, httpx.ErrValidation) {
		t.Errorf("conteúdo sem nome: %v", err)
	}
	// Pedido em aberto ainda não tem texto para editar.
	req, err := svc.Request(ctx, app.ID, resumes.RequestInput{Track: "go"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Edit(ctx, req.ID, "# Ana"); !errors.Is(err, httpx.ErrNotFound) {
		t.Errorf("editar pedido em aberto: %v", err)
	}
}

func TestHTTP(t *testing.T) {
	svc, _ := setup(t)
	mux := http.NewServeMux()
	svc.Routes(mux)

	steps := []struct {
		method, path, body string
		want               int
	}{
		{"POST", "/api/resumes", `{"title":"Go","track":"go","language":"pt","content":"# Ana"}`, 201},
		{"POST", "/api/resumes", `{"title":"Go","track":"go","language":"fr","content":"# Ana"}`, 400},
		{"PUT", "/api/resumes/1", `{"title":"Go 2","track":"go","language":"pt","content":"# Ana"}`, 200},
		{"GET", "/api/resumes?track=go", "", 200},
		{"GET", "/api/resumes?track=x", "", 400},
		{"POST", "/api/applications/1/tailored-resumes", `{"track":"go"}`, 201},
		{"POST", "/api/applications/99/tailored-resumes", `{"track":"go"}`, 404},
		{"GET", "/api/tailored-resumes", "", 200},
		{"PATCH", "/api/tailored-resumes/1", `{"content":"# Ana"}`, 404},
		{"DELETE", "/api/tailored-resumes/1", "", 204},
		{"DELETE", "/api/tailored-resumes/1", "", 404},
		{"DELETE", "/api/resumes/1", "", 204},
	}
	for _, s := range steps {
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest(s.method, s.path, strings.NewReader(s.body)))
		if rec.Code != s.want {
			t.Errorf("%s %s = %d, quer %d: %s", s.method, s.path, rec.Code, s.want, rec.Body)
		}
	}
}
