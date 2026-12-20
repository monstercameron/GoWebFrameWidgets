//go:build !js || !wasm

package charts

import (
	"context"
	"strings"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/testkit"

	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

func samplePoints() []Series {
	return []Series{
		{Name: kit.Lit("alpha"), Points: []Point{{1, 2}, {2, 5}, {3, 3}, {4, 8}}},
		{Name: kit.Lit("beta"), Points: []Point{{1, 1}, {2, 2}, {3, 6}, {4, 4}}},
	}
}

func TestEveryChartRenders(t *testing.T) {
	labels := rx.Const(kit.Lits("Mon", "Tue", "Wed"))
	values := rx.Const([]Values{{Name: kit.Lit("a"), Values: []float64{3, 5, 2}}, {Name: kit.Lit("b"), Values: []float64{1, 4, 6}}})
	charts := map[string]func(ctx context.Context) h.Node{
		"line": func(ctx context.Context) h.Node {
			return Line(ctx, LineOpts{Title: kit.Lit("T"), Series: rx.Const(samplePoints())})
		},
		"area": func(ctx context.Context) h.Node {
			return Area(ctx, AreaOpts{Title: kit.Lit("T"), Series: rx.Const(samplePoints()), Stacked: true})
		},
		"scatter": func(ctx context.Context) h.Node {
			return Scatter(ctx, ScatterOpts{Title: kit.Lit("T"), Series: rx.Const(samplePoints())})
		},
		"bar": func(ctx context.Context) h.Node {
			return Bar(ctx, BarOpts{Title: kit.Lit("T"), Labels: labels, Series: values})
		},
		"barh": func(ctx context.Context) h.Node {
			return Bar(ctx, BarOpts{Title: kit.Lit("T"), Labels: labels, Series: values, Horizontal: true, Stacked: true})
		},
		"pie": func(ctx context.Context) h.Node {
			return Pie(ctx, PieOpts{Title: kit.Lit("T"), Labels: labels, Values: rx.Const([]float64{3, 4, 5}), Donut: true, ShowPercent: true})
		},
		"spark": func(ctx context.Context) h.Node {
			return Sparkline(ctx, SparklineOpts{Title: kit.Lit("T"), Values: rx.Const([]float64{1, 3, 2, 5})})
		},
		"gauge": func(ctx context.Context) h.Node {
			return Gauge(ctx, GaugeOpts{Title: kit.Lit("T"), Value: rx.Const(42.0)})
		},
		"arc": func(ctx context.Context) h.Node {
			return Gauge(ctx, GaugeOpts{Title: kit.Lit("T"), Style: GaugeArc, Value: rx.Const(42.0)})
		},
		"heat": func(ctx context.Context) h.Node {
			return Heatmap(ctx, HeatmapOpts{Title: kit.Lit("T"), Cells: rx.Const([][]float64{{1, 2}, {3, 4}})})
		},
		"hist": func(ctx context.Context) h.Node {
			return Histogram(ctx, HistogramOpts{Title: kit.Lit("T"), Samples: rx.Const([]float64{1, 2, 2, 3, 3, 3, 4, 8})})
		},
		"radar": func(ctx context.Context) h.Node {
			return Radar(ctx, RadarOpts{Title: kit.Lit("T"), Axes: rx.Const(kit.Lits("a", "b", "c", "d")), Series: rx.Const([]Values{{Values: []float64{1, 2, 3, 4}}})})
		},
		"funnel": func(ctx context.Context) h.Node {
			return Funnel(ctx, FunnelOpts{Title: kit.Lit("T"), Labels: labels, Values: rx.Const([]float64{10, 6, 2})})
		},
	}
	for name, build := range charts {
		t.Run(name, func(t *testing.T) {
			dom := testkit.Mount(t, build)
			html := dom.HTML()
			for _, want := range []string{"<figure", "<table", "<svg"} {
				if !strings.Contains(html, want) {
					t.Errorf("got no %s in the output", want)
				}
			}
			if testing.Verbose() && name == "line" {
				t.Log(html)
			}
		})
	}
}
