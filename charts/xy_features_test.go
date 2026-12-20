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

func TestLineSegmentsBreakAtMissingReadings(t *testing.T) {
	series := Series{Name: kit.Lit("sensor"), Points: []Point{{X: 4, Y: 8}, {X: 1, Y: 2}, {X: 3, Y: math.NaN()}, {X: 2, Y: 5}}}
	got := lineSegments(series)
	if len(got) != 2 {
		t.Fatalf("got %d segments, want 2", len(got))
	}
	if len(got[0]) != 2 || got[0][0].index != 1 || got[0][1].index != 3 {
		t.Fatalf("got first segment source indices %#v, want [1 3]", got[0])
	}
	if len(got[1]) != 1 || got[1][0].index != 0 {
		t.Fatalf("got isolated segment %#v, want source index 0", got[1])
	}
}

func TestUnionPointsAlignsByXAndKeepsSyntheticIndices(t *testing.T) {
	all := [][]indexedPoint{
		{{Point: Point{X: 1, Y: 2}, index: 0}, {Point: Point{X: 3, Y: 2}, index: 1}},
		{{Point: Point{X: 2, Y: 6}, index: 0}, {Point: Point{X: 3, Y: 6}, index: 1}},
	}
	got, ok := unionPoints(all, []int{0, 1})
	if !ok {
		t.Fatal("unionPoints returned invalid for distinct X values")
	}
	if len(got[0]) != 3 || got[0][0].X != 1 || got[0][1].X != 2 || got[0][2].Y != 2 {
		t.Fatalf("got aligned X/Y values %#v, want X [1 2 3] and retained Y 2", got[0])
	}
	if got[0][1].index != -1 {
		t.Fatalf("got synthetic source index %d, want -1", got[0][1].index)
	}
}

func TestUnionPointsRejectsDuplicateX(t *testing.T) {
	all := [][]indexedPoint{{{Point: Point{X: 1, Y: 2}, index: 0}, {Point: Point{X: 1, Y: 3}, index: 1}}}
	if _, ok := unionPoints(all, []int{0}); ok {
		t.Fatal("unionPoints accepted duplicate X values")
	}
}

func TestStrictStackAlignmentRejectsFilteredXMismatch(t *testing.T) {
	all := [][]indexedPoint{
		{{Point: Point{X: 1, Y: 2}, index: 0}, {Point: Point{X: 3, Y: 2}, index: 2}},
		{{Point: Point{X: 2, Y: 6}, index: 0}, {Point: Point{X: 3, Y: 6}, index: 1}},
	}
	if sharedX(all, []int{0, 1}) {
		t.Fatal("sharedX accepted mismatched finite X coordinates after filtering")
	}
	if !sharedX([][]indexedPoint{all[0], all[0]}, []int{0, 1}) {
		t.Fatal("sharedX rejected matching X coordinates")
	}
}

func TestMarkerRadiusTracksWeightArea(t *testing.T) {
	style := MarkerStyle{Shape: MarkerCircle}
	r1 := markerRadius(1, style, mt.point*1.2)
	r4 := markerRadius(4, style, mt.point*1.2)
	if got := r4 / r1; got != 2 {
		t.Fatalf("got radius ratio %v, want 2", got)
	}
	for _, weight := range []float64{0, -1, math.NaN(), math.Inf(1)} {
		if got := markerRadius(weight, style, mt.point*1.2); got != mt.point*1.2 {
			t.Errorf("weight %v got radius %v, want default %v", weight, got, mt.point*1.2)
		}
	}
}

func TestLineBreakKeepsKeyboardSourceIndicesAndStyledLegend(t *testing.T) {
	data := []Series{
		{Name: kit.Lit("first"), Points: []Point{{X: 4, Y: 8}, {X: 1, Y: 2}, {X: 3, Y: math.NaN()}, {X: 2, Y: 5}}},
		{Name: kit.Lit("second"), Points: []Point{{X: 1, Y: 3}, {X: 2, Y: 6}}},
	}
	var active Active
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return Line(ctx, LineOpts{Common: kit.Common{ID: "xy-gap"}, Title: kit.Lit("Sensors"), Series: rx.Const(data), Gaps: GapBreak,
			Styles: []LineStyle{{Palette: 2, Weight: StrokeStrong, Dash: LineDashShort}, {Palette: 5, Weight: StrokeThin, Dash: LineDashDotted}},
			Legend: LegendBottom, OnActive: func(a Active) { active = a }})
	})
	paths := dom.QueryAll(`#xy-gap-plot g[data-s="2"] path`)
	markers := dom.QueryAll(`#xy-gap-plot g[data-s="2"] path[data-on]`)
	if got := len(paths) - len(markers); got != 2 {
		t.Fatalf("got %d line paths, want 2 segments around the gap", got)
	}
	plot := one(t, dom, "#xy-gap-plot")
	plot.KeyDown("Home")
	if active.Index != 1 {
		t.Errorf("got Home source index %d, want 1", active.Index)
	}
	plot.KeyDown("End")
	if active.Index != 0 {
		t.Errorf("got End source index %d, want 0", active.Index)
	}
	html := dom.HTML()
	if !strings.Contains(html, `data-dash="2"`) || !strings.Contains(html, `data-dash="3"`) {
		t.Error("got no styled line and legend dash attributes")
	}
}

func TestAreaUnionNormalizationAndFillOptions(t *testing.T) {
	data := []Series{
		{Name: kit.Lit("baseline"), Points: []Point{{X: 1, Y: 2}, {X: 3, Y: 2}}},
		{Name: kit.Lit("additional"), Points: []Point{{X: 2, Y: 6}, {X: 3, Y: 6}}},
	}
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return Area(ctx, AreaOpts{Common: kit.Common{ID: "xy-area"}, Title: kit.Lit("Share"), Series: rx.Const(data), Stacked: true, StackAlignment: StackUnion, Normalize: true, Fill: FillStrong})
	})
	html := dom.HTML()
	if !strings.Contains(html, "25%") || !strings.Contains(html, "75%") {
		t.Errorf("got table without 25%% and 75%% shares: %s", html)
	}
	if !strings.Contains(html, `data-fill="2"`) {
		t.Error("got no strong fill token preset on area geometry")
	}
}

func TestScatterPointActivationReturnsRawPointAndWeightUpdates(t *testing.T) {
	series := rx.Const([]Series{{Name: kit.Lit("samples"), Points: []Point{{X: 1.234, Y: 7}, {X: 1.235, Y: 9}}}})
	weights := rx.NewEqual([][]float64{{1, 4}}, nil)
	var got ScatterPoint
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return Scatter(ctx, ScatterOpts{Common: kit.Common{ID: "xy-bubble"}, Title: kit.Lit("Samples"), Series: series,
			Weights: weights.Get, WeightTitle: kit.Lit("Load"), MarkerStyles: []MarkerStyle{{Shape: MarkerCircle}},
			FormatX: func(float64) string { return "rounded" }, OnPoint: func(p ScatterPoint) { got = p }})
	})
	buttons := dom.QueryAll("#xy-bubble-table button")
	if len(buttons) == 0 {
		t.Fatal("got no point activation buttons in the accessible data table")
	}
	buttons[0].Click()
	if got.X != 1.234 || got.Y != 7 || got.Index != 0 || !got.HasWeight || got.Weight != 1 {
		t.Errorf("got point %#v, want source coordinates (1.234, 7), index 0 and weight 1", got)
	}
	before := dom.HTML()
	weights.Set([][]float64{{10, 20}})
	after := dom.HTML()
	if before == after || !strings.Contains(after, `10`) || !strings.Contains(after, `20`) || !strings.Contains(after, "Load") {
		t.Error("changing the weights did not refresh the table and chart")
	}
}
