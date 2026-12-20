package pages

import (
	"go/parser"
	"reflect"
	"slices"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/widgets"
)

func TestFilterBarAndRecordRowLabSnippetsAndReferences(t *testing.T) {
	for _, tc := range []struct {
		name string
		lab  *lab
		opts any
		rows []refRow
	}{
		{name: "filterbar", lab: FilterBarLab(), opts: widgets.FilterBarOpts{}, rows: FilterBarReference()},
		{name: "recordrow", lab: RecordRowLab(), opts: widgets.RecordRowOpts{}, rows: RecordRowReference()},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := parser.ParseExpr(tc.lab.code(rx.Untracked(), tc.lab)); err != nil {
				t.Fatalf("generated Go failed to parse: %v", err)
			}
			listed := make([]string, 0, len(tc.rows))
			for _, row := range tc.rows {
				listed = append(listed, row.Name)
			}
			for _, field := range fields(reflect.TypeOf(tc.opts)) {
				if !slices.Contains(listed, field) {
					t.Errorf("API reference omits %s", field)
				}
			}
			for _, p := range tc.lab.params {
				if p.key == "size" || p.key == "mode" || p.key == "disabled" || p.key == "description" || p.key == "ariaLabel" || slices.Contains([]string{"attrFocus", "attrKey", "attrClick", "attrPointer"}, p.key) {
					continue
				}
				listedKey := slices.Contains(listed, p.key)
				for _, row := range tc.rows {
					listedKey = listedKey || row.Key == p.key
				}
				if !slices.Contains(listed, p.label) && !listedKey {
					t.Errorf("lab parameter %q is not documented", p.key)
				}
			}
		})
	}
}
