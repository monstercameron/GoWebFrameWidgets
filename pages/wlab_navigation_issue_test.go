package pages

import (
	"go/parser"
	"go/token"
	"strings"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/rx"
)

func TestNavigationWidgetLabsGenerateTheirNewOptions(t *testing.T) {
	labs := []*lab{tabsLab(), breadcrumbsLab(), paginationLab()}
	want := map[string][]string{
		"tabs":        {"Overflow", "PanelInset"},
		"breadcrumbs": {"Collapse", "Gap"},
		"pagination":  {"PagesFn", "SyncBounds", "Jump", "JumpLabel"},
	}
	for _, l := range labs {
		t.Run(l.id, func(t *testing.T) {
			for key, value := range map[string]string{
				"overflow": "wrap", "panelInset": "md", "variant": "boxed", "manual": "true", "keepMounted": "true",
				"collapse": "menu", "gap": "sm", "maxItems": "3", "syncBounds": "true", "jump": "true", "compact": "true",
			} {
				if p := l.byKey[key]; p != nil {
					if p.kind == pFlag {
						p.on.Set(value == "true")
					} else {
						p.str.Set(value)
					}
				}
			}
			code := l.code(rx.Untracked(), l)
			if _, err := parser.ParseFile(token.NewFileSet(), "", "package p\nfunc _() {\n"+code+"\n}", 0); err != nil {
				t.Fatalf("generated Go does not parse: %v\n%s", err, code)
			}
			for _, field := range want[l.id] {
				if !strings.Contains(code, field+":") {
					t.Errorf("generated Go omits %s:\n%s", field, code)
				}
				found := false
				for _, row := range widgetRef[l.id] {
					found = found || row.Name == field
				}
				if !found {
					t.Errorf("API reference omits %s", field)
				}
			}
		})
	}
}
