// Package resumes é o módulo de currículos: é dono das tabelas resumes (os
// currículos-base) e tailored_resumes (as versões adaptadas a cada vaga).
package resumes

import (
	"time"

	"myjob-hub/backend/internal/applications"
)

const (
	StatusPending = "pending" // pedido feito na interface, esperando o agente
	StatusReady   = "ready"
)

// EmailPlaceholder ocupa o lugar do e-mail até o usuário preenchê-lo.
const EmailPlaceholder = "SEU_EMAIL"

// Resume é um currículo-base, em Markdown.
type Resume struct {
	ID        int64     `json:"id"`
	Title     string    `json:"title"`
	Track     string    `json:"track"`    // go ou devops
	Language  string    `json:"language"` // pt ou en
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type ResumeInput struct {
	Title    string `json:"title"`
	Track    string `json:"track"`
	Language string `json:"language"`
	Content  string `json:"content"`
}

// Tailored é o currículo de uma vaga. Application só vem preenchida em Pending.
type Tailored struct {
	ID             int64                     `json:"id"`
	ApplicationID  int64                     `json:"application_id"`
	Application    *applications.Application `json:"application,omitempty"`
	BaseResumeID   *int64                    `json:"base_resume_id,omitempty"`
	Track          string                    `json:"track"`
	Status         string                    `json:"status"`
	JobDescription *string                   `json:"job_description,omitempty"`
	Content        *string                   `json:"content,omitempty"`
	Notes          *string                   `json:"notes,omitempty"`
	Fit            *Fit                      `json:"fit,omitempty"`
	CreatedAt      time.Time                 `json:"created_at"`
	UpdatedAt      time.Time                 `json:"updated_at"`
}

type RequestInput struct {
	Track          string `json:"track"`
	JobDescription string `json:"job_description"` // opcional; sem ela o agente usa o link da vaga
}

type SaveInput struct {
	ApplicationID int64
	BaseResumeID  int64
	Content       string
	Notes         string
	Fit           []FitItem
}
