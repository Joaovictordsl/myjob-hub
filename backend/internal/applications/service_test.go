package applications

import (
	"context"
	"errors"
	"testing"

	"myjob-hub/backend/internal/companies"
	"myjob-hub/backend/internal/platform/httpx"
	"myjob-hub/backend/internal/status"
)

// fakeDirectory e fakeStore deixam testar as regras do Service sem banco.
type fakeDirectory struct{ created []string }

func (d *fakeDirectory) FindOrCreate(_ context.Context, name string) (companies.Company, error) {
	if name == "" {
		return companies.Company{}, &httpx.ValidationError{Field: "company", Message: "obrigatório"}
	}
	d.created = append(d.created, name)
	return companies.Company{ID: 1, Name: name}, nil
}

func (d *fakeDirectory) ByIDs(_ context.Context, ids []int64) (map[int64]companies.Company, error) {
	out := map[int64]companies.Company{}
	for _, id := range ids {
		out[id] = companies.Company{ID: id, Name: "Acme"}
	}
	return out, nil
}

type fakeStore struct {
	Store     // métodos não usados entram em pânico se chamados
	gotStatus status.Status
	gotFields Fields
}

func (s *fakeStore) Create(_ context.Context, companyID int64, st status.Status, f Fields) (Application, error) {
	s.gotStatus, s.gotFields = st, f
	return Application{ID: 10, CompanyID: companyID, Role: *f.Role, Status: st}, nil
}

func ptr[T any](v T) *T { return &v }

func TestCreateDefaultsAndNormalizes(t *testing.T) {
	store, dir := &fakeStore{}, &fakeDirectory{}
	svc := NewService(store, dir)

	app, err := svc.Create(context.Background(), CreateInput{
		Company: "Acme",
		Fields:  Fields{Role: ptr("  Backend Engineer "), Currency: ptr("brl")},
	})
	if err != nil {
		t.Fatal(err)
	}
	if store.gotStatus != status.Interest {
		t.Errorf("status padrão = %q, quer interest", store.gotStatus)
	}
	if *store.gotFields.Role != "Backend Engineer" || *store.gotFields.Currency != "BRL" {
		t.Errorf("campos não normalizados: %q %q", *store.gotFields.Role, *store.gotFields.Currency)
	}
	if app.Company == nil || app.Company.Name != "Acme" {
		t.Errorf("empresa não anexada: %+v", app.Company)
	}
}

func TestCreateValidation(t *testing.T) {
	cases := map[string]CreateInput{
		"sem cargo":       {Company: "Acme"},
		"sem empresa":     {Fields: Fields{Role: ptr("Dev")}},
		"status inválido": {Company: "Acme", Status: "hired", Fields: Fields{Role: ptr("Dev")}},
		"modelo inválido": {Company: "Acme", Fields: Fields{Role: ptr("Dev"), WorkModel: ptr("moon")}},
		"faixa invertida": {Company: "Acme", Fields: Fields{Role: ptr("Dev"), SalaryMin: ptr[int32](9), SalaryMax: ptr[int32](1)}},
		"moeda inválida":  {Company: "Acme", Fields: Fields{Role: ptr("Dev"), Currency: ptr("REAL")}},
		"url inválida":    {Company: "Acme", Fields: Fields{Role: ptr("Dev"), JobURL: ptr("not a url")}},
		"data inválida":   {Company: "Acme", Fields: Fields{Role: ptr("Dev"), AppliedAt: ptr("17/12/2026")}},
	}
	for name, in := range cases {
		t.Run(name, func(t *testing.T) {
			svc := NewService(&fakeStore{}, &fakeDirectory{})
			_, err := svc.Create(context.Background(), in)
			if !errors.Is(err, httpx.ErrValidation) {
				t.Fatalf("esperava erro de validação, veio %v", err)
			}
		})
	}
}

func TestChangeStatusRejectsUnknown(t *testing.T) {
	svc := NewService(&fakeStore{}, &fakeDirectory{})
	_, err := svc.ChangeStatus(context.Background(), 1, StatusInput{Status: "hired"})
	if !errors.Is(err, httpx.ErrValidation) {
		t.Fatalf("esperava erro de validação, veio %v", err)
	}
}
