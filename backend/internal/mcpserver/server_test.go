package mcpserver

import (
	"context"
	"encoding/json"
	"reflect"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"myjob-hub/backend/internal/applications"
	"myjob-hub/backend/internal/companies"
	"myjob-hub/backend/internal/platform/httpx"
	"myjob-hub/backend/internal/resumes"
	"myjob-hub/backend/internal/status"
	"myjob-hub/backend/internal/submissions"
)

// fakeApps guarda a última entrada recebida e devolve dados fixos.
type fakeApps struct {
	created applications.CreateInput
	updated applications.UpdateInput
	changed applications.StatusInput
	filter  applications.Filter
}

func app(id int64, company string) applications.Application {
	return applications.Application{ID: id, Role: "Backend", Status: status.Applied, Company: &companies.Company{Name: company}}
}

func (f *fakeApps) List(_ context.Context, fl applications.Filter) ([]applications.Application, error) {
	f.filter = fl
	return []applications.Application{app(1, "Nubank"), app(2, "Acme")}, nil
}

func (f *fakeApps) Get(_ context.Context, id int64) (applications.Application, error) {
	if id != 1 {
		return applications.Application{}, httpx.ErrNotFound
	}
	return app(1, "Nubank"), nil
}

func (f *fakeApps) History(context.Context, int64) ([]applications.HistoryEntry, error) {
	return []applications.HistoryEntry{{ID: 1, ToStatus: status.Applied}}, nil
}

func (f *fakeApps) Create(_ context.Context, in applications.CreateInput) (applications.Application, error) {
	f.created = in
	return app(3, in.Company), nil
}

func (f *fakeApps) Update(_ context.Context, id int64, in applications.UpdateInput) (applications.Application, error) {
	f.updated = in
	return app(id, "Nubank"), nil
}

func (f *fakeApps) ChangeStatus(_ context.Context, id int64, in applications.StatusInput) (applications.Application, error) {
	f.changed = in
	return app(id, "Nubank"), nil
}

// fakeResumes guarda o último currículo salvo.
type fakeResumes struct{ saved resumes.SaveInput }

func (f *fakeResumes) List(_ context.Context, track string) ([]resumes.Resume, error) {
	return []resumes.Resume{{ID: 1, Track: track, Content: "# Ana"}}, nil
}

func (f *fakeResumes) Pending(context.Context) ([]resumes.Tailored, error) {
	return []resumes.Tailored{{ID: 7, ApplicationID: 1, Status: resumes.StatusPending}}, nil
}

func (f *fakeResumes) Save(_ context.Context, in resumes.SaveInput) (resumes.Tailored, error) {
	f.saved = in
	return resumes.Tailored{ID: 7, ApplicationID: in.ApplicationID, Status: resumes.StatusReady}, nil
}

// fakeSubmissions guarda o que o agente gravou.
type fakeSubmissions struct {
	form   []submissions.Question
	result string
}

func (f *fakeSubmissions) List(context.Context) ([]submissions.Submission, error) {
	return []submissions.Submission{}, nil
}

func (f *fakeSubmissions) Requested(context.Context) ([]submissions.Submission, error) {
	return []submissions.Submission{{ApplicationID: 1, Status: submissions.StatusRequested}}, nil
}

func (f *fakeSubmissions) SaveForm(_ context.Context, id int64, q []submissions.Question) (submissions.Submission, error) {
	f.form = q
	return submissions.Submission{ApplicationID: id, Questions: q}, nil
}

func (f *fakeSubmissions) Report(_ context.Context, id int64, result, _ string) (submissions.Submission, error) {
	f.result = result
	return submissions.Submission{ApplicationID: id, Status: result}, nil
}

func connect(t *testing.T, f *fakeApps) *mcp.ClientSession {
	return connectWith(t, f, &fakeResumes{}, &fakeSubmissions{})
}

func connectWith(t *testing.T, f *fakeApps, cvs *fakeResumes, subs *fakeSubmissions) *mcp.ClientSession {
	t.Helper()
	ctx := context.Background()
	ct, st := mcp.NewInMemoryTransports()
	if _, err := New(f, cvs, subs).Connect(ctx, st, nil); err != nil {
		t.Fatal(err)
	}
	cs, err := mcp.NewClient(&mcp.Implementation{Name: "test", Version: "0"}, nil).Connect(ctx, ct, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { cs.Close() })
	return cs
}

func call(t *testing.T, cs *mcp.ClientSession, name string, args map[string]any) (map[string]any, bool) {
	t.Helper()
	res, err := cs.CallTool(context.Background(), &mcp.CallToolParams{Name: name, Arguments: args})
	if err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	if res.IsError {
		return nil, true
	}
	var out map[string]any
	if err := json.Unmarshal([]byte(res.Content[0].(*mcp.TextContent).Text), &out); err != nil {
		t.Fatal(err)
	}
	return out, false
}

func TestTools(t *testing.T) {
	cs := connect(t, &fakeApps{})
	res, err := cs.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]bool{}
	for _, tool := range res.Tools {
		got[tool.Name] = true
	}
	for _, name := range []string{"list_applications", "get_application", "create_application", "update_application", "change_status",
		"list_resumes", "list_resume_requests", "save_tailored_resume",
		"save_application_form", "list_submissions", "list_submission_requests", "report_submission"} {
		if !got[name] {
			t.Errorf("faltou a ferramenta %s", name)
		}
	}
	if len(got) != 12 {
		t.Errorf("ferramentas inesperadas: %v", got)
	}
}

func TestListFilters(t *testing.T) {
	f := &fakeApps{}
	cs := connect(t, f)
	out, _ := call(t, cs, "list_applications", map[string]any{"company": "nu", "status": "applied", "role": "back"})
	if out["count"] != float64(1) {
		t.Errorf("filtro por empresa: %v", out)
	}
	if f.filter.Status == nil || *f.filter.Status != status.Applied || f.filter.Query != "back" {
		t.Errorf("filtro repassado: %+v", f.filter)
	}
	if _, isErr := call(t, cs, "list_applications", map[string]any{"status": "xpto"}); !isErr {
		t.Error("fase inválida deveria dar erro")
	}
}

func TestGet(t *testing.T) {
	cs := connect(t, &fakeApps{})
	out, _ := call(t, cs, "get_application", map[string]any{"id": 1})
	if out["application"] == nil || len(out["history"].([]any)) != 1 {
		t.Errorf("get: %v", out)
	}
	if _, isErr := call(t, cs, "get_application", map[string]any{"id": 9}); !isErr {
		t.Error("id inexistente deveria dar erro")
	}
}

func TestWrites(t *testing.T) {
	f := &fakeApps{}
	cs := connect(t, f)

	call(t, cs, "create_application", map[string]any{"company": "Acme", "role": "SRE", "salary_min": 100})
	if f.created.Company != "Acme" || *f.created.Role != "SRE" || *f.created.SalaryMin != 100 {
		t.Errorf("create: %+v", f.created)
	}
	call(t, cs, "update_application", map[string]any{"id": 1, "notes": "oi"})
	if f.updated.Role != nil || f.updated.Company != nil || *f.updated.Notes != "oi" {
		t.Errorf("update deveria repassar só notes: %+v", f.updated)
	}
	call(t, cs, "change_status", map[string]any{"id": 1, "status": "interview", "note": "convite"})
	if f.changed.Status != "interview" || f.changed.Note != "convite" {
		t.Errorf("change_status: %+v", f.changed)
	}
}

func TestResumes(t *testing.T) {
	cvs := &fakeResumes{}
	cs := connectWith(t, &fakeApps{}, cvs, &fakeSubmissions{})

	out, _ := call(t, cs, "list_resumes", map[string]any{"track": "go"})
	if out["count"] != float64(1) {
		t.Errorf("list_resumes: %v", out)
	}
	out, _ = call(t, cs, "list_resume_requests", map[string]any{})
	if out["count"] != float64(1) {
		t.Errorf("list_resume_requests: %v", out)
	}
	out, _ = call(t, cs, "save_tailored_resume", map[string]any{"application_id": 1, "base_resume_id": 2, "content": "# Ana", "notes": "ok",
		"fit": []map[string]any{{"requirement": "Go", "level": "match", "required": true, "evidence": "API"}}})
	if out["status"] != "ready" || !reflect.DeepEqual(cvs.saved, resumes.SaveInput{ApplicationID: 1, BaseResumeID: 2, Content: "# Ana", Notes: "ok",
		Fit: []resumes.FitItem{{Requirement: "Go", Level: resumes.FitMatch, Required: true, Evidence: "API"}}}) {
		t.Errorf("save_tailored_resume: %v %+v", out, cvs.saved)
	}
}

func TestSubmissions(t *testing.T) {
	subs := &fakeSubmissions{}
	cs := connectWith(t, &fakeApps{}, &fakeResumes{}, subs)

	call(t, cs, "save_application_form", map[string]any{"application_id": 1, "questions": []map[string]any{{"id": "en", "label": "Inglês?"}}})
	if len(subs.form) != 1 || subs.form[0].ID != "en" {
		t.Errorf("save_application_form: %+v", subs.form)
	}
	out, _ := call(t, cs, "list_submission_requests", map[string]any{})
	if out["count"] != float64(1) {
		t.Errorf("list_submission_requests: %v", out)
	}
	if out, _ = call(t, cs, "list_submissions", map[string]any{}); out["count"] != float64(0) {
		t.Errorf("list_submissions: %v", out)
	}
	call(t, cs, "report_submission", map[string]any{"application_id": 1, "result": "submitted"})
	if subs.result != "submitted" {
		t.Errorf("report_submission: %q", subs.result)
	}
}
