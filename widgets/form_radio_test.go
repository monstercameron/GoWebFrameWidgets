//go:build !js || !wasm

package widgets

import (
	"testing"

	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

func TestFormRadioShowsOptionDescriptions(t *testing.T) {
	dom, _ := mountForm(t, formTestOptions{Fields: []Field{{Name: "split", Kind: FieldRadio, Label: kit.Lit("How to split it"), Options: []kit.Option{
		{Value: "each", Label: kit.Lit("A bit to each"), Description: kit.Lit("What comes first gets the most.")},
		{Value: "turn", Label: kit.Lit("One after the other"), Description: kit.Lit("Each gets all it can take before the next.")},
	}}}})
	for label, want := range map[string]string{
		"A bit to each":       "What comes first gets the most.",
		"One after the other": "Each gets all it can take before the next.",
	} {
		id, _ := dom.ByRole("radio", label).Attr("aria-describedby")
		if id == "" {
			t.Errorf("got no aria-describedby on %q, want its description", label)
			continue
		}
		if got := dom.QueryAll("#" + id); len(got) != 1 || got[0].Text() != want {
			t.Errorf("got %d descriptions of %q in %s, want %q once", len(got), label, dom.HTML(), want)
		}
	}
}
