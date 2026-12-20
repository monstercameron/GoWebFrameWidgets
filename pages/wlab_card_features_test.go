package pages

import (
	"go/parser"
	"go/token"
	"strings"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/rx"
)

func TestContentCardWidgetLabsGenerateConfiguredCode(t *testing.T) {
	tests := []struct {
		name string
		lab  *lab
		set  func(*lab)
		want []string
	}{
		{"card", cardLab(), func(l *lab) {
			l.byKey["headerActions"].on.Set(true)
			l.byKey["actions"].on.Set(true)
			l.byKey["onAction"].on.Set(true)
			l.byKey["horizontal"].on.Set(true)
			l.byKey["padding"].str.Set("sm")
			l.byKey["mediaSide"].str.Set("end")
			l.byKey["mediaWidth"].str.Set("compact")
		}, []string{"HeaderActions:", "Actions:", "MediaEnd", "MediaWidthCompact", "Padding:"}},
		{"featuregrid", featureGridLab(), func(l *lab) {
			l.byKey["count"].str.Set("6")
			l.byKey["base"].str.Set("1")
			l.byKey["md"].str.Set("2")
			l.byKey["lg"].str.Set("3")
			l.byKey["gap"].str.Set("xl")
			l.byKey["ruled"].on.Set(true)
		}, []string{"ResponsiveColumns{Base: 1, MD: 2, LG: 3}", "GapXL", "Ruled: true"}},
		{"callout", calloutLab(), func(l *lab) {
			l.byKey["hideIcon"].on.Set(true)
			l.byKey["variant"].str.Set("quiet")
			l.byKey["padding"].str.Set("sm")
			l.byKey["actions"].on.Set(true)
			l.byKey["onAction"].on.Set(true)
		}, []string{"HideIcon: true", "CalloutQuiet", "Actions:", "OnAction:"}},
		{"banner", bannerLab(), func(l *lab) {
			l.byKey["sticky"].on.Set(true)
			l.byKey["stickyOffset"].str.Set("wrapped")
			l.byKey["align"].str.Set("start")
			l.byKey["wrapActions"].on.Set(true)
			l.byKey["onDismiss"].on.Set(true)
		}, []string{"StickyBelowWrapped", "Align:", "WrapActions: true", "Open: rx.New(true)", "OnDismiss:"}},
		{"statgrid", statGridLab(), func(l *lab) {
			l.byKey["count"].str.Set("8")
			l.byKey["lamp"].on.Set(true)
			l.byKey["lit"].on.Set(true)
			l.byKey["note"].on.Set(true)
			l.byKey["narrow"].on.Set(true)
			l.byKey["figureSize"].str.Set("large")
			l.byKey["cellPadding"].str.Set("roomy")
		}, []string{"NarrowColumns: true", "FigureSizeLarge", "CellPaddingRoomy", "Lit: rx.New(true).Get", "Note:"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			tc.set(tc.lab)
			code := tc.lab.code(rx.Untracked(), tc.lab)
			if _, err := parser.ParseFile(token.NewFileSet(), "", "package p\nfunc _() {\n"+code+"\n}", 0); err != nil {
				t.Fatalf("generated code does not parse: %v\n%s", err, code)
			}
			for _, want := range tc.want {
				if !strings.Contains(code, want) {
					t.Errorf("generated code %q does not contain %q", code, want)
				}
			}
			if tc.name == "featuregrid" && strings.Count(code, "Title: kit.Lit(") != 6 {
				t.Errorf("got %d generated feature cards, want 6", strings.Count(code, "Title: kit.Lit("))
			}
			if tc.name == "statgrid" && strings.Count(code, "Value: kit.Lit(") != 8 {
				t.Errorf("got %d generated stats, want 8", strings.Count(code, "Value: kit.Lit("))
			}
		})
	}
}

func TestContentCardWidgetReferencesCoverNewOptions(t *testing.T) {
	for _, tc := range []struct {
		lab    string
		fields []string
	}{
		{"card", []string{"HeaderActions", "Padding", "MediaSide", "MediaWidth"}},
		{"featuregrid", []string{"Responsive", "Gap"}},
		{"callout", []string{"HideIcon", "Variant", "Padding", "Actions", "OnAction"}},
		{"banner", []string{"Open", "StickyOffset", "Align", "WrapActions"}},
		{"statgrid", []string{"Items", "NarrowColumns", "FigureSize", "CellPadding"}},
	} {
		rows := map[string]bool{}
		for _, row := range siteRef[tc.lab] {
			rows[row.Name] = true
		}
		for _, field := range tc.fields {
			if !rows[field] {
				t.Errorf("%s API table is missing %s", tc.lab, field)
			}
		}
	}
	if !strings.Contains(siteRef["statgrid"][1].Doc, "Lit is an optional rx.Getter[bool]") {
		t.Error("StatGrid Items reference does not describe the Lit getter")
	}
}
