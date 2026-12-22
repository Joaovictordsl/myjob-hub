package submissions

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"myjob-hub/backend/internal/applications"
	"myjob-hub/backend/internal/platform/httpx"
	"myjob-hub/backend/internal/resumes"
	"myjob-hub/backend/internal/status"
)

// Applications é o que este módulo precisa do módulo applications.
type Applications interface {
	Get(ctx context.Context, id int64) (applications.Application, error)
	ChangeStatus(ctx context.Context, id int64, in applications.StatusInput) (applications.Application, error)
}

// Resumes é o que este módulo precisa do módulo resumes.
type Resumes interface {
	GetTailored(ctx context.Context, id int64) (resumes.Tailored, error)
}

type Service struct {
	store Store
	apps  Applications
	cvs   Resumes
}

func NewService(store Store, apps Applications, cvs Resumes) *Service {
	return &Service{store: store, apps: apps, cvs: cvs}
}

func (s *Service) List(ctx context.Context) ([]Submission, error) { return s.store.List(ctx, "") }

// Requested lista as candidaturas aprovadas na interface, com os dados da vaga.
func (s *Service) Requested(ctx context.Context) ([]Submission, error) {
	list, err := s.store.List(ctx, StatusRequested)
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

// SaveForm grava as perguntas do formulário. Respostas que o usuário já deu
// continuam valendo sobre as sugestões do agente.
func (s *Service) SaveForm(ctx context.Context, applicationID int64, questions []Question) (Submission, error) {
	if _, err := s.apps.Get(ctx, applicationID); err != nil {
		return Submission{}, err
	}
	seen := map[string]bool{}
	for i, q := range questions {
		if q.ID == "" || q.Label == "" || seen[q.ID] {
			return Submission{}, &httpx.ValidationError{Field: "questions", Message: "cada pergunta precisa de label e de um id único"}
		}
		seen[q.ID] = true
		if q.Sensitive {
			questions[i].Answer = ""
		}
	}
	current, err := s.store.Get(ctx, applicationID)
	if err != nil && !errors.Is(err, httpx.ErrNotFound) {
		return Submission{}, err
	}
	answers := map[string]string{}
	for _, q := range current.Questions {
		answers[q.ID] = q.Answer
	}
	return s.store.SaveForm(ctx, applicationID, withAnswers(questions, answers))
}

// Request aprova o envio com um currículo específico. É a autorização que o
// agente precisa para enviar, então só passa se nada ficou pela metade.
func (s *Service) Request(ctx context.Context, applicationID int64, in RequestInput) (Submission, error) {
	app, err := s.apps.Get(ctx, applicationID)
	if err != nil {
		return Submission{}, err
	}
	if app.Status != status.Interest {
		return Submission{}, &httpx.ValidationError{Field: "status", Message: "já houve candidatura para esta vaga"}
	}
	if app.JobURL == nil {
		return Submission{}, &httpx.ValidationError{Field: "job_url", Message: "a vaga não tem link"}
	}
	cv, err := s.cvs.GetTailored(ctx, in.TailoredResumeID)
	if err != nil {
		return Submission{}, err
	}
	if cv.ApplicationID != applicationID || cv.Status != resumes.StatusReady || cv.Content == nil {
		return Submission{}, &httpx.ValidationError{Field: "tailored_resume_id", Message: "não é um currículo pronto desta vaga"}
	}
	if strings.Contains(*cv.Content, resumes.EmailPlaceholder) {
		return Submission{}, &httpx.ValidationError{Field: "currículo", Message: "troque " + resumes.EmailPlaceholder + " pelo seu e-mail"}
	}

	current, err := s.store.Get(ctx, applicationID)
	if err != nil && !errors.Is(err, httpx.ErrNotFound) {
		return Submission{}, err
	}
	questions := withAnswers(current.Questions, in.Answers)
	for _, q := range questions {
		if q.Sensitive {
			continue
		}
		if q.Required && q.Answer == "" {
			return Submission{}, &httpx.ValidationError{Field: "resposta", Message: fmt.Sprintf("falta responder %q", q.Label)}
		}
		if q.Answer != "" && len(q.Options) > 0 && !slices.Contains(q.Options, q.Answer) {
			return Submission{}, &httpx.ValidationError{Field: "resposta", Message: fmt.Sprintf("opção inválida em %q", q.Label)}
		}
	}
	return s.store.Request(ctx, applicationID, in.TailoredResumeID, questions)
}

// Cancel tira o pedido da fila.
func (s *Service) Cancel(ctx context.Context, applicationID int64) error {
	_, err := s.store.Finish(ctx, applicationID, StatusDraft, "")
	return err
}

// Report registra o resultado do agente. Só vale para pedidos na fila, então
// uma candidatura nunca é marcada como enviada sem aprovação.
func (s *Service) Report(ctx context.Context, applicationID int64, result, note string) (Submission, error) {
	if result != StatusSubmitted && result != StatusNeedsInput {
		return Submission{}, &httpx.ValidationError{Field: "result", Message: "use submitted ou needs_input"}
	}
	note = strings.TrimSpace(note)
	if result == StatusNeedsInput && note == "" {
		return Submission{}, &httpx.ValidationError{Field: "note", Message: "diga o que falta"}
	}
	out, err := s.store.Finish(ctx, applicationID, result, note)
	if err != nil {
		return Submission{}, err
	}
	if result == StatusSubmitted {
		_, err = s.apps.ChangeStatus(ctx, applicationID, applications.StatusInput{
			Status: string(status.Applied), Note: "Enviada pelo agente. " + note,
		})
	}
	return out, err
}

// withAnswers devolve as perguntas com as respostas não vazias aplicadas.
func withAnswers(questions []Question, answers map[string]string) []Question {
	out := slices.Clone(questions)
	for i, q := range out {
		if a := strings.TrimSpace(answers[q.ID]); a != "" && !q.Sensitive {
			out[i].Answer = a
		}
	}
	return out
}
