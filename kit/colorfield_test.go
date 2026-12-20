//go:build !js || !wasm

package kit

import (
	"context"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/testkit"
)

func TestColorFieldNamedPaletteAndValidatedText(t *testing.T) {
	value := rx.New("#aabbcc")
	alpha := rx.New(1.0)
	var invalid string
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return ColorField(ctx, ColorFieldOpts{Common: Common{ID: "color"}, Label: Lit("Accent"), Value: value, Editable: true, Columns: 2, Alpha: alpha,
			Palette: []ColorSwatch{{Name: Lit("Soft blue"), Value: "#aabbcc"}, {Name: Lit("Deep blue"), Value: "#112233"}, {Name: Lit("Bad preset"), Value: "#fff"}}, OnInvalid: func(s string) { invalid = s }})
	})
	dom.ByRole("button", "Deep blue").Click()
	if got := value.Peek(); got != "#112233" {
		t.Fatalf("got selected color %q, want #112233", got)
	}
	dom.QueryAll("#color-hex")[0].Input("#12x")
	if got := value.Peek(); got != "#112233" || invalid != "#12x" {
		t.Errorf("got value %q and invalid %q, want #112233 and #12x", got, invalid)
	}
	dom.QueryAll("#color-hex")[0].Input("#abc")
	if got := value.Peek(); got != "#aabbcc" {
		t.Errorf("got expanded hex %q, want #aabbcc", got)
	}
	dom.QueryAll("#color-alpha")[0].Input("0.35")
	if got := alpha.Peek(); got != 0.35 {
		t.Errorf("got alpha %v, want 0.35", got)
	}
	if got := len(dom.QueryAll(`[role="group"] button`)); got != 2 {
		t.Errorf("got %d valid palette options, want 2", got)
	}
}
