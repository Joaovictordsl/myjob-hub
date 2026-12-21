package status

import "testing"

func TestParse(t *testing.T) {
	for _, s := range All {
		got, err := Parse(string(s))
		if err != nil || got != s {
			t.Errorf("Parse(%q) = %q, %v", s, got, err)
		}
		if s.Label() == "" {
			t.Errorf("status %q sem label", s)
		}
	}
	if _, err := Parse("hired"); err == nil {
		t.Error("esperava erro para status desconhecido")
	}
}

func TestIsFinal(t *testing.T) {
	if Interview.IsFinal() {
		t.Error("interview não é final")
	}
	if !Rejected.IsFinal() {
		t.Error("rejected é final")
	}
}
