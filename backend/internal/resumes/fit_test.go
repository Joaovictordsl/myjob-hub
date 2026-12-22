package resumes

import (
	"errors"
	"testing"

	"myjob-hub/backend/internal/platform/httpx"
)

func TestNewFit(t *testing.T) {
	if newFit(nil) != nil {
		t.Error("sem itens não há nota")
	}
	for _, c := range []struct {
		name  string
		items []FitItem
		want  int
	}{
		{"tudo bate", []FitItem{{Level: FitMatch, Required: true}, {Level: FitMatch}}, 100},
		{"nada bate", []FitItem{{Level: FitMiss, Required: true}}, 0},
		{"em parte vale metade", []FitItem{{Level: FitGap}}, 50},
		{"obrigatório pesa o dobro", []FitItem{{Level: FitMatch, Required: true}, {Level: FitMiss}}, 67},
	} {
		if got := newFit(c.items).Score; got != c.want {
			t.Errorf("%s: %d, quer %d", c.name, got, c.want)
		}
	}
}

func TestCleanFit(t *testing.T) {
	for name, items := range map[string][]FitItem{
		"vazio":          nil,
		"nível inválido": {{Requirement: "Go", Level: "talvez", Evidence: "API"}},
		"sem evidência":  {{Requirement: "Go", Level: FitMatch, Evidence: " "}},
	} {
		if _, err := cleanFit(items); !errors.Is(err, httpx.ErrValidation) {
			t.Errorf("%s: %v", name, err)
		}
	}
}
