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

func TestBoxPlotRendersSummaryAndEmptyDistribution(t *testing.T) {
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return BoxPlot(ctx, BoxPlotOpts{Title: kit.Lit("Latency"), Labels: rx.Const(kit.Lits("Current", "Empty")), Samples: rx.Const([][]float64{{1, 2, 3, 4, 5, 6, 100}, {math.NaN()}}), DataToggle: true})
	})
	html := dom.HTML()
	for _, want := range []string{"<figure", "<table", "<svg", "Outliers", "100"} {
		if !strings.Contains(html, want) {
			t.Errorf("got no %q in rendered BoxPlot", want)
		}
	}
}
