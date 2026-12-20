package pages

import (
	"go/parser"
	"go/token"
	"reflect"
	"slices"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWidgets/widgets"
)

func TestRepeaterAndEditablePanelLabSourcesAndReferenceRows(t *testing.T) {
	for _, tc := range []struct {
		name string
		lab  *lab
		rows []refRow
		opts any
	}{
		{"Repeater", repeaterLab(), repeaterRef(), widgets.RepeaterOpts[int, struct{}]{}},
		{"EditablePanel", editablePanelLab(), editablePanelRef(), widgets.EditablePanelOpts{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, p := range tc.lab.params {
				if p.kind == pFlag {
					p.on.Set(true)
				}
			}
			code := tc.lab.code(rx.Untracked(), tc.lab)
			if _, err := parser.ParseFile(token.NewFileSet(), "", "package p\nfunc _() {\n"+code+"\n}", 0); err != nil {
				t.Fatalf("generated code does not parse: %v\n%s", err, code)
			}
			var documented []string
			for _, row := range tc.rows {
				documented = append(documented, row.Name)
			}
			for _, name := range fields(reflect.TypeOf(tc.opts)) {
				if !slices.Contains(documented, name) {
					t.Errorf("reference rows omit option %s", name)
				}
			}
			for _, name := range documented {
				if !slices.Contains(fields(reflect.TypeOf(tc.opts)), name) {
					t.Errorf("reference rows include unknown option %s", name)
				}
			}
		})
	}
}
