package applications_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"myjob-hub/backend/internal/applications"
	"myjob-hub/backend/internal/companies"
	"myjob-hub/backend/internal/platform/database"
)

// Testes de ponta a ponta contra um Postgres real. Rodam só quando
// TEST_DATABASE_URL está definida (o docker compose sobe o banco myjob_test).
func setup(t *testing.T) *httptest.Server {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL não definida")
	}
	ctx := context.Background()
	db, err := database.Open(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(db.Close)
	if err := database.Migrate(ctx, db); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(ctx, `TRUNCATE status_history, applications, companies RESTART IDENTITY CASCADE`); err != nil {
		t.Fatal(err)
	}

	companySvc := companies.NewService(db)
	appSvc := applications.NewService(applications.NewPostgresStore(db), companySvc)
	mux := http.NewServeMux()
	companySvc.Routes(mux)
	appSvc.Routes(mux)
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv
}

func do(t *testing.T, method, url string, body any, out any) int {
	t.Helper()
	var buf bytes.Buffer
	if body != nil {
		if err := json.NewEncoder(&buf).Encode(body); err != nil {
			t.Fatal(err)
		}
	}
	req, _ := http.NewRequest(method, url, &buf)
	req.Header.Set("Content-Type", "application/json")
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if out != nil && res.StatusCode < 300 && res.StatusCode != http.StatusNoContent {
		if err := json.NewDecoder(res.Body).Decode(out); err != nil {
			t.Fatal(err)
		}
	}
	return res.StatusCode
}

func TestApplicationLifecycle(t *testing.T) {
	srv := setup(t)
	base := srv.URL + "/api/applications"

	var app applications.Application
	code := do(t, "POST", base, map[string]any{
		"company": "Acme", "role": "Backend Engineer (Go)",
		"work_model": "remote", "salary_min": 10000, "salary_max": 15000, "currency": "brl",
	}, &app)
	if code != http.StatusCreated {
		t.Fatalf("create: status %d", code)
	}
	if app.Status != "interest" || app.Company == nil || app.Company.Name != "Acme" || app.AppliedAt != nil {
		t.Fatalf("create devolveu %+v", app)
	}

	// Mesma empresa com outra caixa reaproveita o registro.
	var second applications.Application
	do(t, "POST", base, map[string]any{"company": "ACME", "role": "SRE", "status": "applied"}, &second)
	if second.Company.ID != app.Company.ID {
		t.Errorf("empresa duplicada: %d != %d", second.Company.ID, app.Company.ID)
	}
	if second.AppliedAt == nil {
		t.Error("criar já como applied deveria preencher applied_at")
	}

	// Mudança de fase preenche applied_at e grava histórico.
	var moved applications.Application
	if code := do(t, "POST", base+"/1/status", map[string]any{"status": "applied", "note": "via LinkedIn"}, &moved); code != http.StatusOK {
		t.Fatalf("status: %d", code)
	}
	if moved.Status != "applied" || moved.AppliedAt == nil {
		t.Errorf("depois de applied: %+v", moved)
	}
	do(t, "POST", base+"/1/status", map[string]any{"status": "interview"}, nil)
	do(t, "POST", base+"/1/status", map[string]any{"status": "interview"}, nil) // repetida, não entra no histórico

	var history []applications.HistoryEntry
	do(t, "GET", base+"/1/history", nil, &history)
	if len(history) != 3 {
		t.Fatalf("histórico com %d entradas, quer 3: %+v", len(history), history)
	}
	if history[0].FromStatus != nil || history[1].Note == nil || *history[1].Note != "via LinkedIn" {
		t.Errorf("histórico inesperado: %+v", history)
	}

	// Filtros.
	var list []applications.Application
	do(t, "GET", base+"?status=interview", nil, &list)
	if len(list) != 1 || list[0].ID != 1 {
		t.Errorf("filtro por status: %+v", list)
	}
	do(t, "GET", base+"?q=sre", nil, &list)
	if len(list) != 1 || list[0].Role != "SRE" {
		t.Errorf("busca por cargo: %+v", list)
	}

	// Edição parcial mantém o resto.
	var edited applications.Application
	do(t, "PATCH", base+"/1", map[string]any{"notes": "Recrutadora: Ana"}, &edited)
	if edited.Notes == nil || *edited.Notes != "Recrutadora: Ana" || edited.Role != "Backend Engineer (Go)" {
		t.Errorf("patch: %+v", edited)
	}

	// Erros.
	if code := do(t, "POST", base, map[string]any{"company": "X"}, nil); code != http.StatusBadRequest {
		t.Errorf("sem cargo: %d", code)
	}
	if code := do(t, "GET", base+"/999", nil, nil); code != http.StatusNotFound {
		t.Errorf("inexistente: %d", code)
	}

	// Exclusão.
	if code := do(t, "DELETE", base+"/2", nil, nil); code != http.StatusNoContent {
		t.Errorf("delete: %d", code)
	}
	if code := do(t, "GET", base+"/2", nil, nil); code != http.StatusNotFound {
		t.Errorf("depois do delete: %d", code)
	}
}
