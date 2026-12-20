//go:build !js || !wasm

package kit

import (
	"context"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/h"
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
