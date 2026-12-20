package pages

import (
	"go/parser"
	"go/token"
	"strings"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/rx"
)

func TestMenuFamilyGeneratedSnippets(t *testing.T) {
	for _, lab := range []*lab{menuLab(), contextMenuLab(), menubarLab()} {
		code := lab.code(rx.Untracked(), lab)
		if _, err := parser.ParseFile(token.NewFileSet(), "", "package p\nfunc _() {\n"+code+"\n}", 0); err != nil {
			t.Fatalf("%s snippet does not parse: %v\n%s", lab.id, err, code)
		}
		switch lab.id {
		case "menu":
			for _, want := range []string{"Children:", `Icon: "◎"`, `Shortcut: "R"`, "MenuSubmenuGapMd", "setMetric", "setImperial"} {
				if !strings.Contains(code, want) {
					t.Errorf("menu snippet is missing %q\n%s", want, code)
				}
			}
		case "contextmenu":
			for _, want := range []string{"TargetStyle: widgets.ContextTargetOutlined", "Placement: a11y.BottomStart", `Offset: "--fw-space-2xs"`} {
				if !strings.Contains(code, want) {
					t.Errorf("context menu snippet is missing %q\n%s", want, code)
				}
			}
		case "menubar":
			for _, want := range []string{"Placement: a11y.BottomStart", "MatchWidth: false", `Label: kit.Lit("New log")`, `Label: kit.Lit("Full scale")`, `TriggerID: "reading-trigger"`, "middleLocked := rx.New(false)", "Disabled: middleLocked.Get"} {
				if !strings.Contains(code, want) {
					t.Errorf("menubar snippet is missing %q\n%s", want, code)
				}
			}
			lab.byKey["lockMiddle"].on.Set(true)
			locked := lab.code(rx.Untracked(), lab)
			if !strings.Contains(locked, "middleLocked := rx.New(true)") || !strings.Contains(locked, "Disabled: middleLocked.Get") {
				t.Errorf("menubar snippet did not bind the live lock setting:\n%s", locked)
			}
			if strings.Contains(code, "fileItems") || strings.Contains(code, "viewItems") {
				t.Errorf("menubar snippet retains placeholder item variables:\n%s", code)
			}
		}
	}
}
