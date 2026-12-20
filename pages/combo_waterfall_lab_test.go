package pages

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/monstercameron/GoWebFrameWidgets/charts"
)

func TestStandaloneComboAndWaterfallLabsHaveCopyableCodeAndCompleteReferences(t *testing.T) {
	for _, tc := range []struct {
		lab  *lab
		opts any
		ref  []refRow
		ctor string
	}{
		{ComboLab(), charts.ComboOpts{}, ComboReference(), "charts.Combo(ctx, "},
		{WaterfallLab(), charts.WaterfallOpts{}, WaterfallReference(), "charts.Waterfall(ctx, "},
	} {
		t.Run(tc.lab.id, func(t *testing.T) {
			code := checkCode(t, tc.lab, "defaults")
			if !strings.Contains(code, tc.ctor) {
				t.Errorf("generated code lacks %q", tc.ctor)
			}
			var listed []string
			for _, row := range tc.ref {
				listed = append(listed, row.Name)
			}
			for _, field := range fields(reflect.TypeOf(tc.opts)) {
				if !slices.Contains(listed, field) {
					t.Errorf("API reference omits %s", field)
				}
			}
		})
	}
}
