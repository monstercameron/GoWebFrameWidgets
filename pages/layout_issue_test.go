package pages

import (
	"reflect"
	"strings"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/rx"
)

func TestLayoutIssueGeneratedConstants(t *testing.T) {
	for _, tc := range []struct {
		name  string
		build func() *lab
		key   string
		value string
		want  string
	}{
		{"hero visual start", heroLab, "layout", "visual-start", "widgets.HeroVisualStart"},
		{"hero visual end", heroLab, "layout", "visual-end", "widgets.HeroVisualEnd"},
		{"hero copy gap", heroLab, "copyGap", "sm", "widgets.GapSM"},
		{"stack row gap", stackLab, "rowGap", "sm", "widgets.GapSM"},
		{"stack column gap", stackLab, "columnGap", "xs", "widgets.GapXS"},
		{"divider label gap", dividerLab, "labelGap", "sm", "widgets.GapSM"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			l := tc.build()
			l.byKey[tc.key].str.Set(tc.value)
			if code := l.code(rx.Untracked(), l); !strings.Contains(code, tc.want) {
				t.Errorf("generated code %q does not include %q", code, tc.want)
			}
		})
	}
}

func TestLayoutIssueSpecSectionHasUniqueParameters(t *testing.T) {
	l := specSectionLab()
	if got, want := len(l.byKey), len(l.params); got != want {
		t.Fatalf("got %d distinct keys for %d parameters", got, want)
	}
}

func TestLayoutIssueReferenceRowsCoverOptions(t *testing.T) {
	for _, id := range []string{"hero", "pageheader", "specsection", "container", "stack", "divider"} {
		typ := reflect.TypeOf(optsTypes[id])
		var listed []string
		for _, row := range widgetRef[id] {
			listed = append(listed, row.Name)
		}
		for _, name := range fields(typ) {
			if !slicesContains(listed, name) {
				t.Errorf("%s API reference omits %s", id, name)
			}
		}
	}
}

func slicesContains(values []string, want string) bool {
	for _, value := range values {
		if value == want {
			return true
		}
	}
	return false
}
