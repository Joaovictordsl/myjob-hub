// Package status define as fases de uma candidatura. Não acessa o banco:
// é vocabulário compartilhado pelos outros módulos.
package status

import "fmt"

type Status string

const (
	Interest      Status = "interest"
	Applied       Status = "applied"
	Screening     Status = "screening"
	Interview     Status = "interview"
	TechnicalTest Status = "technical_test"
	Offer         Status = "offer"
	Rejected      Status = "rejected"
	Withdrawn     Status = "withdrawn"
)

// All lista as fases na ordem do funil, que é a ordem das colunas do kanban.
var All = []Status{Interest, Applied, Screening, Interview, TechnicalTest, Offer, Rejected, Withdrawn}

var labels = map[Status]string{
	Interest:      "Interesse",
	Applied:       "Candidatado",
	Screening:     "Triagem",
	Interview:     "Entrevista",
	TechnicalTest: "Teste técnico",
	Offer:         "Oferta",
	Rejected:      "Rejeitado",
	Withdrawn:     "Desistiu",
}

// Parse valida uma string vinda da API.
func Parse(s string) (Status, error) {
	st := Status(s)
	if _, ok := labels[st]; !ok {
		return "", fmt.Errorf("status inválido %q", s)
	}
	return st, nil
}

// Label devolve o nome da fase em português.
func (s Status) Label() string { return labels[s] }

// IsFinal indica uma fase que encerra o processo.
func (s Status) IsFinal() bool { return s == Offer || s == Rejected || s == Withdrawn }
