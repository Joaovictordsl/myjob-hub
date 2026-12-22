// Package submissions é o módulo de envio de candidaturas: é dono da tabela
// submissions, com as perguntas do formulário de cada vaga e o andamento.
package submissions

import (
	"time"

	"myjob-hub/backend/internal/applications"
)

const (
	StatusDraft      = "draft"       // perguntas em revisão
	StatusRequested  = "requested"   // aprovado na interface, esperando o agente
	StatusNeedsInput = "needs_input" // o agente parou e precisa do usuário
	StatusSubmitted  = "submitted"
)

// Question é uma pergunta do formulário. Sensitive marca dados que o hub não
// guarda (CPF, gênero, raça, saúde): o usuário responde direto na página da vaga.
type Question struct {
	ID        string   `json:"id" jsonschema:"identificador curto e estável, ex.: english_level"`
	Label     string   `json:"label" jsonschema:"texto da pergunta como está no formulário"`
	Required  bool     `json:"required,omitempty" jsonschema:"se o formulário exige resposta"`
	Options   []string `json:"options,omitempty" jsonschema:"opções, quando for de múltipla escolha"`
	Sensitive bool     `json:"sensitive,omitempty" jsonschema:"true para CPF, documentos, gênero, orientação, raça, deficiência, saúde, parentesco e salário"`
	Answer    string   `json:"answer,omitempty" jsonschema:"sugestão, só se os currículos ou respostas anteriores comprovarem; vazio na dúvida"`
}

// Submission é o envio de uma vaga. Application só vem preenchida em Requested.
type Submission struct {
	ApplicationID    int64                     `json:"application_id"`
	Application      *applications.Application `json:"application,omitempty"`
	TailoredResumeID *int64                    `json:"tailored_resume_id,omitempty"`
	Status           string                    `json:"status"`
	Questions        []Question                `json:"questions"`
	Note             *string                   `json:"note,omitempty"`
	CreatedAt        time.Time                 `json:"created_at"`
	UpdatedAt        time.Time                 `json:"updated_at"`
}

type RequestInput struct {
	TailoredResumeID int64             `json:"tailored_resume_id"`
	Answers          map[string]string `json:"answers"` // por id da pergunta
}
