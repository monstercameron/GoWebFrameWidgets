package pages

import (
	"strings"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/rx"
)

func TestExpressionEditorStandaloneLabAndReference(t *testing.T) {
	l := expressionEditorLab()
	if l.category != "input" {
		t.Errorf("got category %q, want input", l.category)
	}
	code := l.code(rx.Untracked(), l)
	for _, field := range []string{"widgets.ExpressionEditor", "Draft", "Identifiers", "Diagnostics", "Preview"} {
		if !strings.Contains(code, field) {
			t.Errorf("generated code %q does not contain %q", code, field)
		}
	}
	rows := expressionEditorRef()
	for _, field := range []string{"Draft", "Identifiers", "Diagnostics", "Preview", "OnDraft", "OnInsert", "OnUndo"} {
		if !expressionEditorRefHas(rows, field) {
			t.Errorf("reference is missing %s", field)
		}
	}
}

func expressionEditorRefHas(rows []refRow, name string) bool {
	for _, row := range rows {
		if row.Name == name {
			return true
		}
	}
	return false
}
