//go:build !js || !wasm

package kit

import (
	"context"
	"slices"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/i18n"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/testkit"
)

func TestRatingFractionalScaleAndReadOnly(t *testing.T) {
	value := rx.New(4.5)
	var changed []float64
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return Rating(ctx, RatingOpts{Common: Common{ID: "fractional"}, Label: Lit("Comfort"), Fractional: value, Max: 5, Step: 0.5, Symbol: RatingHearts, OnFractionalChange: func(v float64) { changed = append(changed, v) }})
	})
	if got := len(dom.QueryAll(`[role="radio"]`)); got != 10 {
		t.Fatalf("got %d choices, want 10", got)
	}
	dom.ByRole("radio", "4 of 5").Click()
	if got := value.Peek(); got != 4 {
		t.Errorf("got value %v, want 4", got)
	}
	if len(changed) != 1 || changed[0] != 4 {
		t.Errorf("got callbacks %v, want [4]", changed)
	}
	readonly := testkit.Mount(t, func(ctx context.Context) h.Node {
		return Rating(ctx, RatingOpts{Label: Lit("Review"), Fractional: rx.New(4.5), ReadOnly: func(*rx.Track) bool { return true }})
	})
	if got := len(readonly.QueryAll(`[role="radio"]`)); got != 10 {
		t.Errorf("got %d choices, want 10", got)
	}
	readonly.ByRole("radio", "5 of 5").Click()
}

func TestFractionalRatingInteraction(t *testing.T) {
	value := rx.New(1.5)
	integer := rx.New(4)
	var changes []float64
	o := RatingOpts{Common: Common{ID: "score"}, Label: Lit("Score"), Fractional: value, Clearable: true, Required: true,
		Symbol: RatingHearts, OnFractionalChange: func(v float64) { changes = append(changes, v) }}
	if got := o.problems(); len(got) != 0 {
		t.Errorf("got warnings %v for fractional state, want none", got)
	}
	o.Value = integer
	dom := testkit.Mount(t, func(ctx context.Context) h.Node { return Rating(ctx, o) })
	if got := attrOf(t, dom.QueryAll("#score")[0], "aria-required"); got != "true" {
		t.Errorf("got aria-required %q, want true", got)
	}
	third := dom.ByRole("radio", "1.5 of 5")
	third.KeyDown("ArrowLeft")
	if got := value.Peek(); got != 1 {
		t.Fatalf("got %v after Left, want 1", got)
	}
	if got := third.Text(); got != "\u2661" {
		t.Errorf("got %q after decrement, want an empty heart", got)
	}
	dom.ByRole("radio", "1 of 5").KeyDown("ArrowRight")
	third.KeyDown("Delete")
	if !slices.Equal(changes, []float64{1, 1.5, 0}) || integer.Peek() != 4 {
		t.Errorf("got fractional changes %v and integer %d, want [1 1.5 0] and 4", changes, integer.Peek())
	}
	value.Set(2)
	dom.Flush()
	if got := third.Text(); got != "\u2665" {
		t.Errorf("got %q after external update, want a filled heart", got)
	}
	dom.ByRole("radio", "2 of 5").Click()
	if value.Peek() != 0 {
		t.Errorf("got %v after repeated selection, want 0", value.Peek())
	}
}

func TestFractionalRatingRTLAndDecimalSteps(t *testing.T) {
	value := rx.New(0.3)
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return Rating(i18n.WithLocale(ctx, "ar"), RatingOpts{
			Label: Lit("Rating"), Fractional: value, Max: 1, Step: 0.1,
			RenderSymbol: func(i int, active bool) h.Node {
				if active {
					return h.Span(h.T("on"))
				}
				return h.Span(h.T("off"))
			},
		})
	})
	choices := dom.QueryAll(`[role="radio"]`)
	if len(choices) != 10 {
		t.Fatalf("got %d choices, want 10", len(choices))
	}
	if got := attrOf(t, choices[2], "aria-checked"); got != "true" {
		t.Fatalf("got checked %q at 0.3, want true", got)
	}
	choices[2].KeyDown("ArrowRight")
	if got := value.Peek(); got != 0.2 || choices[2].Text() != "off" {
		t.Fatalf("got %v and %q, want 0.2 and off", got, choices[2].Text())
	}
	choices[1].KeyDown("ArrowLeft")
	if got := value.Peek(); got != 0.3 || choices[2].Text() != "on" {
		t.Errorf("got %v and %q, want 0.3 and on", got, choices[2].Text())
	}
}
