//go:build !js || !wasm

package charts

import (
	"context"
	"math"
	"strings"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/testkit"

	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

func TestRangeBandRendersMissingGapAndIntervals(t *testing.T) {
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return RangeBand(ctx, RangeBandOpts{Title: kit.Lit("Forecast"), Series: rx.Const([]RangeSeries{{Name: kit.Lit("Range"), Points: []RangePoint{{X: 1, Low: 2, High: 4, Center: 3, HasCenter: true}, {X: 2, Low: 3, High: 5}, {X: 3, Low: math.NaN(), High: 6}, {X: 4, Low: 4, High: 8}}}})})
	})
	html := dom.HTML()
	for _, want := range []string{"<figure", "<table", "<svg", "Range low", "Range high", "center 3"} {
		if !strings.Contains(html, want) {
			t.Errorf("got no %q in rendered RangeBand", want)
		}
	}
	if got := strings.Count(html, "Z"); got < 4 {
		t.Errorf("got %d closed band paths, want separate fills on both sides of the missing interval", got)
	}
}
