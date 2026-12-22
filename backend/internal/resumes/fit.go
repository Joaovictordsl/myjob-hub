package resumes

import (
	"math"
	"strings"

	"myjob-hub/backend/internal/platform/httpx"
)

const (
	FitMatch = "match" // o currículo comprova
	FitGap   = "gap"   // atende em parte ou falta comprovar
	FitMiss  = "miss"  // não atende
)

// FitItem compara um requisito da vaga com o currículo.
type FitItem struct {
	Requirement string `json:"requirement" jsonschema:"requisito da vaga, curto"`
	Level       string `json:"level" jsonschema:"match (os currículos-base comprovam), gap (atende em parte ou falta comprovar) ou miss (não atende)"`
	Required    bool   `json:"required,omitempty" jsonschema:"true se a vaga exige; false se é desejável"`
	Evidence    string `json:"evidence" jsonschema:"o fato do currículo que comprova, ou o que falta; uma frase"`
}

// Fit é o resultado mostrado na página da vaga.
type Fit struct {
	Score int       `json:"score"` // 0 a 100
	Items []FitItem `json:"items"`
}

// newFit calcula a nota: requisito obrigatório pesa 2 e desejável pesa 1;
// match vale o peso inteiro, gap vale metade e miss vale zero.
func newFit(items []FitItem) *Fit {
	if len(items) == 0 {
		return nil
	}
	var got, total float64
	for _, it := range items {
		weight := 1.0
		if it.Required {
			weight = 2
		}
		total += weight
		switch it.Level {
		case FitMatch:
			got += weight
		case FitGap:
			got += weight / 2
		}
	}
	return &Fit{Score: int(math.Round(100 * got / total)), Items: items}
}

func cleanFit(items []FitItem) ([]FitItem, error) {
	if len(items) == 0 {
		return nil, &httpx.ValidationError{Field: "fit", Message: "compare o currículo com os requisitos da vaga"}
	}
	out := make([]FitItem, len(items))
	for i, it := range items {
		it.Requirement, it.Evidence = strings.TrimSpace(it.Requirement), strings.TrimSpace(it.Evidence)
		if it.Requirement == "" || it.Evidence == "" {
			return nil, &httpx.ValidationError{Field: "fit", Message: "cada item precisa de requirement e evidence"}
		}
		if it.Level != FitMatch && it.Level != FitGap && it.Level != FitMiss {
			return nil, &httpx.ValidationError{Field: "fit", Message: "level deve ser match, gap ou miss"}
		}
		out[i] = it
	}
	return out, nil
}
