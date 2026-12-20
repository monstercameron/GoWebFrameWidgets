package pages

import (
	"reflect"
	"slices"
	"strings"
	"testing"
)

func TestSiteWidgetLabsGenerateTheirSelectedOptions(t *testing.T) {
	for _, tc := range []struct {
		name string
		lab  *lab
	}{
		{"navbar", navBarLab()},
		{"navrail", navRailLab()},
		{"footer", footerLab()},
		{"appshell", appShellLab()},
	} {
		t.Run(tc.name, func(t *testing.T) {
			l := tc.lab
			if tc.name == "navbar" {
				for _, count := range []string{"0", "2", "5"} {
					l.byKey["links"].str.Set(count)
					code := checkCode(t, l, "links="+count)
					want := 0
					if count != "0" {
						want = l.num("links") + 2 // Common ID plus the callback after the selected destinations
					} else {
						want = 1 // Common ID
					}
					if got := strings.Count(code, "ID: "); got != want {
						t.Errorf("generated %d link IDs, want %d for %s links", got, want, count)
					}
				}
				l.byKey["noMark"].on.Set(true)
				l.byKey["customMark"].on.Set(true)
				if code := checkCode(t, l, "NoMark and Mark"); strings.Contains(code, "Mark: func") {
					t.Errorf("generated a Mark field with NoMark enabled:\n%s", code)
				}
				l.byKey["linkGap"].str.Set("sm")
				if code := checkCode(t, l, "pointer LinkGap"); !strings.Contains(code, "LinkGap: &[]widgets.Gap{widgets.GapSM}[0]") {
					t.Errorf("generated LinkGap is not a *widgets.Gap:\n%s", code)
				}
			}
			if tc.name == "navrail" {
				l.byKey["collapsible"].on.Set(false)
				if code := checkCode(t, l, "not collapsible"); strings.Contains(code, "Collapsed:") {
					t.Errorf("generated Collapsed without Collapsible:\n%s", code)
				}
			}
			if tc.name == "footer" {
				l.byKey["noMark"].on.Set(true)
				l.byKey["cellPadding"].str.Set("sm")
				code := checkCode(t, l, "body and no mark")
				for _, want := range []string{"Body:", "DirectionColumn", "NoMark: true", "CellPadding: &[]widgets.Padding{widgets.PaddingSm}[0]"} {
					if !strings.Contains(code, want) {
						t.Errorf("generated code lacks %s:\n%s", want, code)
					}
				}
			}
			if tc.name == "appshell" {
				l.byKey["narrowSide"].str.Set("drawer")
				l.byKey["mainPadding"].str.Set("lg")
				code := checkCode(t, l, "drawer side")
				for _, want := range []string{"sideOpen := rx.New(false)", "SideOpen: sideOpen", "SideLabel:", "MainPadding: &[]widgets.Padding{widgets.PaddingLg}[0]"} {
					if !strings.Contains(code, want) {
						t.Errorf("generated code lacks %s:\n%s", want, code)
					}
				}
			}
		})
	}
}

func TestSiteWidgetReferenceRowsMatchOptions(t *testing.T) {
	for _, id := range []string{"navbar", "navrail", "footer", "appshell"} {
		opts, ok := optsTypes[id]
		if !ok {
			t.Fatalf("%s has no registered options type", id)
		}
		var listed []string
		for _, row := range widgetRef[id] {
			listed = append(listed, row.Name)
		}
		for _, field := range fields(reflect.TypeOf(opts)) {
			if !slices.Contains(listed, field) {
				t.Errorf("%s reference leaves out option field %s", id, field)
			}
		}
	}
	for _, row := range widgetRef["footer"] {
		if row.Name == "Cells" && (!strings.Contains(row.Doc, "FooterCell.Body") || !strings.Contains(row.Doc, "FooterLink.NoMark")) {
			t.Errorf("Footer Cells description omits nested content fields: %q", row.Doc)
		}
	}
}
