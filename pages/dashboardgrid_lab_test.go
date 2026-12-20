package pages

import (
	"go/parser"
	"go/token"
	"strings"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/rx"
)

func TestDashboardGridLabSnippetIncludesCallbacksAndAttrs(t *testing.T) {
	l := dashboardGridLab()
	l.byKey["onLayoutChange"].on.Set(true)
	l.byKey["attrs"].on.Set(true)
	code := l.code(rx.Untracked(), l)
	for _, want := range []string{"OnLayoutChange:", "Attrs: []h.Item{", "data-dashboard-example"} {
		if !strings.Contains(code, want) {
			t.Errorf("generated code missing %q:\n%s", want, code)
		}
	}
	if _, err := parser.ParseFile(token.NewFileSet(), "", "package example\nfunc build() {\n"+code+"\n}", 0); err != nil {
		t.Fatalf("generated code does not parse: %v\n%s", err, code)
	}
}
