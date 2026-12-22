//go:build !js || !wasm

package kit

import (
	"context"
	"strings"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/testkit"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
)

// A prefix, suffix or reveal button keeps its width and never breaks a word;
// the input gives up the room instead.
func TestTextFieldAffixesDoNotWrap(t *testing.T) {
	for _, tc := range []struct {
		name  string
		sheet *ds.Lazy
		want  []string
	}{
		{"affix", &cAffix, []string{"flex:none", "white-space:nowrap"}},
		{"reveal", &cReveal, []string{"flex:none", "white-space:nowrap"}},
		{"input", &cInput, []string{"min-width:0"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rules := ""
			for _, entry := range tc.sheet.Sheet().StyleEntries() {
				rules += entry.CSS
			}
			for _, w := range tc.want {
				if !strings.Contains(rules, w) {
					t.Errorf("got %s, want it to contain %q", rules, w)
				}
			}
			if strings.Contains(rules, "overflow-wrap:anywhere") {
				t.Errorf("got %s, want no overflow-wrap:anywhere", rules)
			}
		})
	}
}

func TestTextFieldPrefixAndSuffixUseAffixSheet(t *testing.T) {
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return TextField(ctx, TextFieldOpts{Label: Lit("Slug"), Value: rx.New(""),
			Prefix: Lit("/blog/"), Suffix: Lit(".html")})
	})
	want := cAffix.Sheet().ClassName()
	for _, text := range []string{"/blog/", ".html"} {
		found := false
		for _, el := range dom.QueryAll("span") {
			if el.Text() != text {
				continue
			}
			found = true
			if class := attrOf(t, el, "class"); !strings.Contains(class, want) {
				t.Errorf("got class %q on %q, want the affix class %q", class, text, want)
			}
		}
		if !found {
			t.Errorf("got no span holding %q", text)
		}
	}
}
