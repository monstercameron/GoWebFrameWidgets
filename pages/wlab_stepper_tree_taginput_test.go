package pages

import (
	"go/parser"
	"go/token"
	"strings"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/rx"
)

func TestStepperTreeAndTagInputLabSnippetsAndReferences(t *testing.T) {
	tests := []struct {
		name string
		lab  *lab
		set  map[string]string
		want []string
		refs []string
	}{
		{"stepper", stepperLab(), map[string]string{"backLabel": "Previous", "nextLabel": "Advance", "skipLabel": "Skip optional", "allowSkip": "true", "actionLayout": "split", "onSkip": "true", "compact": "narrow", "done": "true"}, []string{"BackLabel:", "NextLabel:", "SkipLabel:", "AllowSkip:", "ActionLayout: widgets.StepActionsSplit", "OnSkip:", "Done: zeroSaved", "Compact: widgets.StepperCompactNarrow"}, []string{"AllowSkip", "Compact", "SkipLabel", "ActionLayout", "OnSkip"}},
		{"tree", treeLab(), map[string]string{"indent": "large", "expanded": "true"}, []string{"Gauge blocks", "g10", "g25", "ExpandedIDs:", "SelectedIDs:", "TreeIndentLarge", "Restore a saved path"}, []string{"ExpandedIDs", "SelectedIDs", "Indent"}},
		{"taginput", tagInputLab(), map[string]string{"max": "3", "allowDuplicates": "true", "suggestions": "true", "readOnly": "true", "chipGap": "medium", "validate": "true", "onRemove": "true"}, []string{"AllowDuplicates:", "reference", "retired", "ChipGap: widgets.TagChipGapMedium", "ReadOnly:", "len([]rune(tag)) < 2", "OnRemove:"}, []string{"AllowDuplicates", "ChipGap", "OnRemove"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			for key, value := range tc.set {
				p := tc.lab.byKey[key]
				if p == nil {
					t.Fatalf("lab has no parameter %q", key)
				}
				if p.kind == pFlag {
					p.on.Set(value == "true")
				} else {
					p.str.Set(value)
				}
			}
			code := tc.lab.code(rx.Untracked(), tc.lab)
			if _, err := parser.ParseFile(token.NewFileSet(), "", "package p\nfunc _() {\n"+code+"\n}", 0); err != nil {
				t.Fatalf("generated code does not parse: %v\n%s", err, code)
			}
			for _, text := range tc.want {
				if !strings.Contains(code, text) {
					t.Errorf("generated code omits %q:\n%s", text, code)
				}
			}
			for _, name := range tc.refs {
				found := false
				for _, row := range widgetRef[tc.lab.id] {
					found = found || row.Name == name
				}
				if !found {
					t.Errorf("API reference omits %q", name)
				}
			}
		})
	}
}
