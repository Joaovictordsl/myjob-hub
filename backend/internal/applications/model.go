// Package applications é o módulo de candidaturas: é dono das tabelas
// applications e status_history.
package applications

import (
	"time"

	"myjob-hub/backend/internal/companies"
	"myjob-hub/backend/internal/status"
)

type Application struct {
	ID          int64              `json:"id"`
	CompanyID   int64              `json:"-"`
	Company     *companies.Company `json:"company,omitempty"`
	Role        string             `json:"role"`
	JobURL      *string            `json:"job_url,omitempty"`
	Location    *string            `json:"location,omitempty"`
	WorkModel   *string            `json:"work_model,omitempty"`
	SalaryMin   *int32             `json:"salary_min,omitempty"`
	SalaryMax   *int32             `json:"salary_max,omitempty"`
	Currency    *string            `json:"currency,omitempty"`
	Source      *string            `json:"source,omitempty"`
	Notes       *string            `json:"notes,omitempty"`
	Description *string            `json:"description,omitempty"` // texto da vaga, em Markdown
	Status      status.Status      `json:"status"`
	AppliedAt   *string            `json:"applied_at,omitempty"` // AAAA-MM-DD
	CreatedAt   time.Time          `json:"created_at"`
	UpdatedAt   time.Time          `json:"updated_at"`
}

// Fields são os campos editáveis. Ponteiro nil significa "não informado".
type Fields struct {
	Role        *string `json:"role"`
	JobURL      *string `json:"job_url"`
	Location    *string `json:"location"`
	WorkModel   *string `json:"work_model"`
	SalaryMin   *int32  `json:"salary_min"`
	SalaryMax   *int32  `json:"salary_max"`
	Currency    *string `json:"currency"`
	Source      *string `json:"source"`
	Notes       *string `json:"notes"`
	Description *string `json:"description"`
	AppliedAt   *string `json:"applied_at"`
}

type CreateInput struct {
	Company string `json:"company"`
	Status  string `json:"status"` // opcional, padrão "interest"
	Fields
}

type UpdateInput struct {
	Company *string `json:"company"`
	Fields
}

type StatusInput struct {
	Status string `json:"status"`
	Note   string `json:"note"`
}

type Filter struct {
	Status    *status.Status
	CompanyID *int64
	Query     string // busca no cargo
}

type HistoryEntry struct {
	ID         int64          `json:"id"`
	FromStatus *status.Status `json:"from_status"`
	ToStatus   status.Status  `json:"to_status"`
	Note       *string        `json:"note,omitempty"`
	ChangedAt  time.Time      `json:"changed_at"`
}
