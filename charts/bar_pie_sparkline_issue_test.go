//go:build !js || !wasm

package charts

import (
	"context"
	"math"
	"strconv"
	"strings"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/testkit"

	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

func TestBarStackTotalsFollowVisibleSeries(t *testing.T) {
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return Bar(ctx, BarOpts{Common: kit.Common{ID: "accept-bar"}, Title: kit.Lit("Totals"), Labels: rx.Const(kit.Lits("Today")), Stacked: true,
			ValueLabels: BarLabelsTotal, Legend: LegendBottom,
			Series: rx.Const([]Values{{Name: kit.Lit("A"), Values: []float64{12}}, {Name: kit.Lit("B"), Values: []float64{8}}, {Name: kit.Lit("C"), Values: []float64{-4}}, {Name: kit.Lit("D"), Values: []float64{-3}}})})
	})
	if html := dom.HTML(); !strings.Contains(html, ">20<") || !strings.Contains(html, ">-7<") {
		t.Fatalf("got stacked labels without totals 20 and -7: %s", html)
	}
	dom.QueryAll("#accept-bar-legend-0")[0].Click()
	if html := dom.HTML(); !strings.Contains(html, ">8<") || !strings.Contains(html, ">-7<") || strings.Contains(html, ">20<") {
		t.Fatalf("totals did not update after hiding a series: %s", html)
	}
}

func TestBarKeepsSeriesPaletteAndDatumState(t *testing.T) {
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return Bar(ctx, BarOpts{Common: kit.Common{ID: "accept-bar-identity"}, Title: kit.Lit("Identity"),
			Labels: rx.Const(kit.Lits("First", "Second")), Keys: rx.Const([]string{"first", "second"}), SelectedKeys: rx.Const([]string{"second"}),
			Series: rx.Const([]Values{{Key: "revenue", Name: kit.Lit("Revenue"), Values: []float64{10, 20}}, {Key: "cost", Name: kit.Lit("Cost"), Values: []float64{4, 8}}})})
	})
	series := dom.QueryAll("#accept-bar-identity-plot g[data-s]")
	if len(series) != 2 {
		t.Fatalf("got %d series palette groups, want 2", len(series))
	}
	for i, key := range []string{"revenue", "cost"} {
		// Keyed series take the palette slots in order, as unkeyed ones do.
		want := strconv.Itoa(i + 1)
		if got, _ := series[i].Attr("data-s"); got != want {
			t.Errorf("series %q palette is %q, want %q", key, got, want)
		}
	}
	datums := dom.QueryAll("#accept-bar-identity-plot g[data-datum]")
	if len(datums) != 4 {
		t.Fatalf("got %d datum groups, want 4", len(datums))
	}
	if got, _ := datums[1].Attr("data-datum"); got != "second" {
		t.Errorf("second category key is %q, want second", got)
	}
	if got := selectedShapeCount(dom, "#accept-bar-identity-plot rect"); got != 2 {
		t.Errorf("got %d selected category bars, want 2", got)
	}
}

func TestSparklineCoincidentAndEmptyMarkers(t *testing.T) {
	for _, tc := range []struct {
		name   string
		values []float64
		want   int
	}{
		{"one finite then missing", []float64{7, math.NaN()}, 1},
		{"empty", nil, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dom := testkit.Mount(t, func(ctx context.Context) h.Node {
				return Sparkline(ctx, SparklineOpts{Common: kit.Common{ID: "accept-spark-" + strings.ReplaceAll(tc.name, " ", "-")}, Title: kit.Lit("Reading"), Values: rx.Const(tc.values), Markers: SparkMarkersLastExtrema})
			})
			if got := strings.Count(dom.HTML(), `data-on="true"`); got != tc.want {
				t.Errorf("got %d markers, want %d", got, tc.want)
			}
		})
	}
}

func TestPieVisibleShareHeadingAndHiddenBlank(t *testing.T) {
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return Pie(ctx, PieOpts{Common: kit.Common{ID: "accept-pie"}, Title: kit.Lit("Shares"), Labels: rx.Const(kit.Lits("A", "B", "C")),
			Values: rx.Const([]float64{2, 3, 5}), Donut: true, ShowPercent: true, TableShares: ShareBasisVisible, Legend: LegendBottom})
	})
	dom.QueryAll("#accept-pie-legend-2")[0].Click()
	html := dom.HTML()
	for _, want := range []string{"Share of visible", "40%", "60%", "aria-pressed=\"false\""} {
		if !strings.Contains(html, want) {
			t.Errorf("visible-share table lacks %q", want)
		}
	}
}

func TestSparklineSharedDomainClipsOnlyDrawingAndCoalescesMarkers(t *testing.T) {
	values := []float64{50, 150, 50, 0, 100}
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return Sparkline(ctx, SparklineOpts{Common: kit.Common{ID: "accept-spark", Size: kit.SizeSm}, Title: kit.Lit("Shared range"),
			Values: rx.Const(values), Domain: Domain{Min: 0, Max: 100}, Markers: SparkMarkersLastExtrema})
	})
	html := dom.HTML()
	if !strings.Contains(html, ">150<") {
		t.Fatal("the outlier was removed from the accessible data table")
	}
	if got := strings.Count(html, `data-on="true"`); got != 3 {
		t.Errorf("got %d markers, want three distinct last/min/max readings", got)
	}
	if !strings.Contains(html, `height="32"`) {
		t.Errorf("small size did not select the compact height: %s", html)
	}
}
