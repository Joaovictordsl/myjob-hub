package resumes

import (
	"context"
	"strings"

	"myjob-hub/backend/internal/applications"
	"myjob-hub/backend/internal/platform/httpx"
)

// Applications é o que este módulo precisa do módulo applications.
type Applications interface {
	Get(ctx context.Context, id int64) (applications.Application, error)
}

type Service struct {
	store Store
	apps  Applications
}

func NewService(store Store, apps Applications) *Service {
	return &Service{store: store, apps: apps}
}

// List devolve os currículos-base. Track vazio traz todos.
func (s *Service) List(ctx context.Context, track string) ([]Resume, error) {
	if track != "" {
		if err := validateTrack(track); err != nil {
			return nil, err
		}
	}
	return s.store.List(ctx, track)
}

func (s *Service) Create(ctx context.Context, in ResumeInput) (Resume, error) {
	in, err := cleanResume(in)
	if err != nil {
		return Resume{}, err
	}
	return s.store.Create(ctx, in)
}

func (s *Service) Update(ctx context.Context, id int64, in ResumeInput) (Resume, error) {
	in, err := cleanResume(in)
	if err != nil {
		return Resume{}, err
	}
	return s.store.Update(ctx, id, in)
}

func (s *Service) Delete(ctx context.Context, id int64) error { return s.store.Delete(ctx, id) }

// Request abre o pedido de currículo de uma vaga. Se já houver um em aberto,
// atualiza esse pedido em vez de criar outro.
func (s *Service) Request(ctx context.Context, applicationID int64, in RequestInput) (Tailored, error) {
	if err := validateTrack(in.Track); err != nil {
		return Tailored{}, err
	}
	if _, err := s.apps.Get(ctx, applicationID); err != nil {
		return Tailored{}, err
	}
	in.JobDescription = strings.TrimSpace(in.JobDescription)
	return s.store.Request(ctx, applicationID, in)
}

// Pending lista os pedidos em aberto, do mais antigo ao mais novo, com os dados da vaga.
func (s *Service) Pending(ctx context.Context) ([]Tailored, error) {
	list, err := s.store.ListTailored(ctx, StatusPending)
	if err != nil {
		return nil, err
	}
	for i := range list {
		app, err := s.apps.Get(ctx, list[i].ApplicationID)
		if err != nil {
			return nil, err
		}
		list[i].Application = &app
	}
	return list, nil
}

func (s *Service) ListTailored(ctx context.Context) ([]Tailored, error) {
	return s.store.ListTailored(ctx, "")
}

func (s *Service) GetTailored(ctx context.Context, id int64) (Tailored, error) {
	return s.store.GetTailored(ctx, id)
}

// Save grava o currículo montado para a vaga: completa o pedido em aberto ou,
// se não houver, cria um já pronto. A trilha é a do currículo-base usado.
func (s *Service) Save(ctx context.Context, in SaveInput) (Tailored, error) {
	content, err := cleanContent(in.Content)
	if err != nil {
		return Tailored{}, err
	}
	in.Content, in.Notes = content, strings.TrimSpace(in.Notes)
	if in.Fit, err = cleanFit(in.Fit); err != nil {
		return Tailored{}, err
	}
	if _, err := s.apps.Get(ctx, in.ApplicationID); err != nil {
		return Tailored{}, err
	}
	base, err := s.store.Get(ctx, in.BaseResumeID)
	if err != nil {
		return Tailored{}, err
	}
	return s.store.Save(ctx, in, base.Track)
}

// Edit troca o texto de um currículo pronto.
func (s *Service) Edit(ctx context.Context, id int64, content string) (Tailored, error) {
	content, err := cleanContent(content)
	if err != nil {
		return Tailored{}, err
	}
	return s.store.EditTailored(ctx, id, content)
}

func (s *Service) DeleteTailored(ctx context.Context, id int64) error {
	return s.store.DeleteTailored(ctx, id)
}

func validateTrack(track string) error {
	if track != "go" && track != "devops" {
		return &httpx.ValidationError{Field: "track", Message: "use go ou devops"}
	}
	return nil
}

func cleanResume(in ResumeInput) (ResumeInput, error) {
	if in.Title = strings.TrimSpace(in.Title); in.Title == "" {
		return in, &httpx.ValidationError{Field: "title", Message: "obrigatório"}
	}
	if err := validateTrack(in.Track); err != nil {
		return in, err
	}
	if in.Language != "pt" && in.Language != "en" {
		return in, &httpx.ValidationError{Field: "language", Message: "use pt ou en"}
	}
	content, err := cleanContent(in.Content)
	in.Content = content
	return in, err
}

// cleanContent exige o nome na primeira linha ("# Nome"), que a interface usa
// como cabeçalho do documento.
func cleanContent(content string) (string, error) {
	content = strings.TrimSpace(strings.ReplaceAll(content, "\r\n", "\n"))
	if !strings.HasPrefix(content, "# ") {
		return "", &httpx.ValidationError{Field: "content", Message: `deve começar com "# " e o nome`}
	}
	return content, nil
}
