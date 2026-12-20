package pages

import (
	"strings"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/rx"
)

func TestTokenFieldStandaloneLabAndReference(t *testing.T) {
	l := tokenFieldLab()
	if l.category != "input" {
		t.Errorf("got category %q, want input", l.category)
	}
	code := l.code(rx.Untracked(), l)
	for _, field := range []string{"widgets.TokenField", "Value", "Suggestions", "Encode", "Decode"} {
		if !strings.Contains(code, field) {
			t.Errorf("generated code %q does not contain %q", code, field)
		}
	}
	rows := tokenFieldRef()
	for _, field := range []string{"Value", "Suggestions", "Encode", "Decode", "OnInput", "OnChange", "OnRemove"} {
		if !tokenFieldRefHas(rows, field) {
			t.Errorf("reference is missing %s", field)
		}
	}
}

func tokenFieldRefHas(rows []refRow, name string) bool {
	for _, row := range rows {
		if row.Name == name {
			return true
		}
	}
	return false
}
