package applications

import (
	"context"
	"net/url"
	"strings"
	"time"

	"myjob-hub/backend/internal/companies"
	"myjob-hub/backend/internal/platform/httpx"
	"myjob-hub/backend/internal/status"
)

// CompanyDirectory é o que este módulo precisa do módulo companies.
type CompanyDirectory interface {
	FindOrCreate(ctx context.Context, name string) (companies.Company, error)
	ByIDs(ctx context.Context, ids []int64) (map[int64]companies.Company, error)
}

type Service struct {
	store     Store
	companies CompanyDirectory
}

func NewService(store Store, companies CompanyDirectory) *Service {
	return &Service{store: store, companies: companies}
}

func (s *Service) Create(ctx context.Context, in CreateInput) (Application, error) {
	if in.Role == nil || strings.TrimSpace(*in.Role) == "" {
		return Application{}, &httpx.ValidationError{Field: "role", Message: "obrigatório"}
	}
	st := status.Interest
	if in.Status != "" {
		var err error
		if st, err = status.Parse(in.Status); err != nil {
			return Application{}, &httpx.ValidationError{Field: "status", Message: err.Error()}
		}
	}
	if err := validate(in.Fields); err != nil {
		return Application{}, err
	}
	company, err := s.companies.FindOrCreate(ctx, in.Company)
	if err != nil {
		return Application{}, err
	}
	app, err := s.store.Create(ctx, company.ID, st, normalize(in.Fields))
	if err != nil {
		return Application{}, err
	}
	app.Company = &company
	return app, nil
}

func (s *Service) Get(ctx context.Context, id int64) (Application, error) {
	app, err := s.store.Get(ctx, id)
	if err != nil {
		return Application{}, err
	}
	return s.withCompany(ctx, app)
}

func (s *Service) List(ctx context.Context, f Filter) ([]Application, error) {
	apps, err := s.store.List(ctx, f)
	if err != nil {
		return nil, err
	}
	if err := s.attachCompanies(ctx, apps); err != nil {
		return nil, err
	}
	return apps, nil
}

func (s *Service) Update(ctx context.Context, id int64, in UpdateInput) (Application, error) {
	if in.Role != nil && strings.TrimSpace(*in.Role) == "" {
		return Application{}, &httpx.ValidationError{Field: "role", Message: "não pode ser vazio"}
	}
	if err := validate(in.Fields); err != nil {
		return Application{}, err
	}
	var companyID *int64
	if in.Company != nil {
		c, err := s.companies.FindOrCreate(ctx, *in.Company)
		if err != nil {
			return Application{}, err
		}
		companyID = &c.ID
	}
	app, err := s.store.Update(ctx, id, companyID, normalize(in.Fields))
	if err != nil {
		return Application{}, err
	}
	return s.withCompany(ctx, app)
}

func (s *Service) Delete(ctx context.Context, id int64) error { return s.store.Delete(ctx, id) }

func (s *Service) ChangeStatus(ctx context.Context, id int64, in StatusInput) (Application, error) {
	st, err := status.Parse(in.Status)
	if err != nil {
		return Application{}, &httpx.ValidationError{Field: "status", Message: err.Error()}
	}
	app, err := s.store.ChangeStatus(ctx, id, st, strings.TrimSpace(in.Note))
	if err != nil {
		return Application{}, err
	}
	return s.withCompany(ctx, app)
}

func (s *Service) History(ctx context.Context, id int64) ([]HistoryEntry, error) {
	return s.store.History(ctx, id)
}

func (s *Service) withCompany(ctx context.Context, app Application) (Application, error) {
	apps := []Application{app}
	if err := s.attachCompanies(ctx, apps); err != nil {
		return Application{}, err
	}
	return apps[0], nil
}

// attachCompanies busca as empresas pelo módulo companies, sem JOIN na
// tabela de outro módulo.
func (s *Service) attachCompanies(ctx context.Context, apps []Application) error {
	ids := make([]int64, 0, len(apps))
	for _, a := range apps {
		ids = append(ids, a.CompanyID)
	}
	byID, err := s.companies.ByIDs(ctx, ids)
	if err != nil {
		return err
	}
	for i := range apps {
		if c, ok := byID[apps[i].CompanyID]; ok {
			apps[i].Company = &c
		}
	}
	return nil
}

var workModels = map[string]bool{"remote": true, "hybrid": true, "onsite": true}

func validate(f Fields) error {
	if f.WorkModel != nil && !workModels[*f.WorkModel] {
		return &httpx.ValidationError{Field: "work_model", Message: "use remote, hybrid ou onsite"}
	}
	if f.SalaryMin != nil && *f.SalaryMin < 0 || f.SalaryMax != nil && *f.SalaryMax < 0 {
		return &httpx.ValidationError{Field: "salary", Message: "não pode ser negativo"}
	}
	if f.SalaryMin != nil && f.SalaryMax != nil && *f.SalaryMin > *f.SalaryMax {
		return &httpx.ValidationError{Field: "salary", Message: "salary_min maior que salary_max"}
	}
	if f.Currency != nil && len(strings.TrimSpace(*f.Currency)) != 3 {
		return &httpx.ValidationError{Field: "currency", Message: "use o código de 3 letras, ex.: BRL"}
	}
	if f.JobURL != nil {
		u, err := url.Parse(*f.JobURL)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
			return &httpx.ValidationError{Field: "job_url", Message: "URL inválida"}
		}
	}
	if f.AppliedAt != nil {
		if _, err := time.Parse(time.DateOnly, *f.AppliedAt); err != nil {
			return &httpx.ValidationError{Field: "applied_at", Message: "use o formato AAAA-MM-DD"}
		}
	}
	return nil
}

func normalize(f Fields) Fields {
	if f.Role != nil {
		r := strings.TrimSpace(*f.Role)
		f.Role = &r
	}
	if f.Currency != nil {
		c := strings.ToUpper(strings.TrimSpace(*f.Currency))
		f.Currency = &c
	}
	return f
}
