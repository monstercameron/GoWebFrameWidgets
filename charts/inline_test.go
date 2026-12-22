//go:build !js || !wasm

package charts

import (
	"context"
	"math"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/i18n"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/testkit"

	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

func TestSpreadLabels(t *testing.T) {
	const gap = 10.0
	tests := []struct {
		name   string
		want   []float64
		lo, hi float64
		out    []float64
	}{
		{"apart already", []float64{20, 50, 90}, 0, 100, []float64{20, 50, 90}},
		{"two together centre on their wish", []float64{50, 50}, 0, 100, []float64{45, 55}},
		{"order kept whatever the input order", []float64{52, 48}, 0, 100, []float64{55, 45}},
		{"a chain pushes its neighbour", []float64{40, 50, 52}, 0, 100, []float64{112.0/3 + 0, 112.0/3 + 10, 112.0/3 + 20}},
		{"kept inside at the top", []float64{2, 2}, 0, 100, []float64{0, 10}},
		{"kept inside at the bottom", []float64{99, 100, 100}, 0, 100, []float64{80, 90, 100}},
		{"one label stays within", []float64{140}, 0, 100, []float64{100}},
		{"none", nil, 0, 100, []float64{}},
	}
	for _, tc := range tests {
		got := spreadLabels(tc.want, gap, tc.lo, tc.hi)
		if len(got) != len(tc.out) {
			t.Errorf("%s: got %v, want %v", tc.name, got, tc.out)
			continue
		}
		for i := range got {
			if math.Abs(got[i]-tc.out[i]) > 1e-9 {
				t.Errorf("%s: got %v, want %v", tc.name, got, tc.out)
				break
			}
		}
	}
}

func TestSpreadLabelsNeverOverlapOrLeave(t *testing.T) {
	want := []float64{12, 13, 14, 15, 90, 91}
	got := spreadLabels(want, 10, 5, 95)
	sorted := slices.Clone(got)
	slices.Sort(sorted)
	for i, v := range sorted {
		if v < 5 || v > 95 || i > 0 && v-sorted[i-1] < 10-1e-9 {
			t.Fatalf("got %v: overlap or outside 5..95", got)
		}
	}
}

func inlineSeries(names ...string) []Series {
	out := make([]Series, len(names))
	for i, n := range names {
		out[i] = Series{Name: kit.Lit(n), Points: []Point{{X: 1, Y: float64(10 * (i + 1))}, {X: 2, Y: float64(12000 * (i + 1))}}}
	}
	return out
}

func TestLegendInlineLabelsLineEndsAndDropsTheLegend(t *testing.T) {
	data := inlineSeries("Owned", "Owed")
	data[1].Points = append(data[1].Points, Point{X: 3, Y: math.NaN()}) // the last reading is missing
	money := func(v float64) string { return "$" + strconv.FormatFloat(v, 'f', 0, 64) }
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return Line(ctx, LineOpts{Common: kit.Common{ID: "inl"}, Title: kit.Lit("Money"), Series: rx.Const(data), Legend: LegendInline, FormatY: money})
	})
	html := dom.HTML()
	for _, want := range []string{"Owned $12000", "Owed $24000"} {
		if !strings.Contains(html, ">"+want+"<") {
			t.Errorf("markup lacks the end label %q", want)
		}
	}
	if n := len(dom.QueryAll("#inl button")); n != 0 {
		t.Errorf("got %d legend buttons, want none while the labels show", n)
	}
	if !strings.Contains(html, `text-anchor="start"`) {
		t.Error("got no label anchored at the start in a left-to-right locale")
	}
}

func TestLegendInlineFallsBackToTopLegend(t *testing.T) {
	long := inlineSeries("A rather long series name", "Another long series name")
	cases := []struct {
		name   string
		data   []Series
		width  float64
		hidden []bool
	}{
		{"too narrow for the labels", long, 320, nil},
		{"more than four series", inlineSeries("a", "b", "c", "d", "e"), 640, nil},
		{"a series was hidden while the legend was there", inlineSeries("a", "b"), 640, []bool{false, true}},
	}
	for _, tc := range cases {
		m := (&xyChart{kind: xyLine, series: rx.Const(tc.data), inline: true}).build(&env{w: tc.width, size: kit.SizeMd, locale: "en", hidden: tc.hidden})
		if m.inline {
			t.Errorf("%s: got inline labels, want the fallback", tc.name)
		}
	}
	m := (&xyChart{kind: xyLine, series: rx.Const(inlineSeries("a", "b")), inline: true}).build(&env{w: 640, size: kit.SizeMd, locale: "en"})
	if !m.inline {
		t.Error("got no inline labels for two short series at 640px")
	}
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return Line(ctx, LineOpts{Common: kit.Common{ID: "fall"}, Title: kit.Lit("Many"), Series: rx.Const(inlineSeries("a", "b", "c", "d", "e")), Legend: LegendInline})
	})
	if n := len(dom.QueryAll("#fall button")); n != 5 {
		t.Errorf("got %d legend buttons, want the 5 of the LegendTop fallback", n)
	}
	html := dom.HTML()
	if strings.Index(html, "button") > strings.Index(html, "-plot") {
		t.Error("got the fallback legend below the plot, want it above")
	}
}

func TestLegendInlineKeepsRoomAndMirrorsInRTL(t *testing.T) {
	data := inlineSeries("Owned", "Owed")
	plot := func(inline bool, locale string) [4]float64 {
		return (&xyChart{kind: xyLine, series: rx.Const(data), inline: inline}).build(&env{w: 640, size: kit.SizeMd, locale: locale, rtl: locale == "ar"}).plot
	}
	plain, inl := plot(false, "en"), plot(true, "en")
	if inl[2] >= plain[2] || inl[0] != plain[0] {
		t.Errorf("got plot %v, want the right edge pulled in from %v", inl, plain)
	}
	plainAr, inlAr := plot(false, "ar"), plot(true, "ar")
	if inlAr[0] <= plainAr[0] || inlAr[2] != plainAr[2] {
		t.Errorf("got Arabic plot %v, want the left edge pushed in from %v", inlAr, plainAr)
	}
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		ctx = i18n.WithLocale(ctx, "ar")
		ctx = i18n.WithBundle(ctx, candlestickTestBundle())
		return Line(ctx, LineOpts{Common: kit.Common{ID: "inl-ar"}, Title: kit.Lit("المال"), Series: rx.Const(data), Legend: LegendInline})
	})
	if html := dom.HTML(); !strings.Contains(html, `text-anchor="end"`) || !strings.Contains(html, ">Owned ") {
		t.Error("got no end-anchored label in Arabic")
	}
}

func TestLegendInlineOnOtherChartsActsAsAuto(t *testing.T) {
	scatter := func(legend LegendPos) string {
		return testkit.Mount(t, func(ctx context.Context) h.Node {
			return Scatter(ctx, ScatterOpts{Common: kit.Common{ID: "sc"}, Title: kit.Lit("S"), Series: rx.Const(inlineSeries("a", "b")), Legend: legend})
		}).HTML()
	}
	if scatter(LegendInline) != scatter(LegendAuto) {
		t.Error("got different markup for a Scatter with LegendInline and with LegendAuto")
	}
	if got := (ScatterOpts{Title: kit.Lit("S"), Legend: LegendInline}).problems(); !slices.ContainsFunc(got, func(s string) bool { return strings.Contains(s, "LegendInline") }) {
		t.Errorf("got problems %v, want one about LegendInline", got)
	}
	if got := (LineOpts{Title: kit.Lit("L"), Series: rx.Const(inlineSeries("a", "b", "c", "d", "e")), Legend: LegendInline}).problems(); !slices.ContainsFunc(got, func(s string) bool { return strings.Contains(s, "at most 4") }) {
		t.Errorf("got problems %v, want one about more than four series", got)
	}
	if got := (LineOpts{Title: kit.Lit("L"), Series: rx.Const(inlineSeries("a")), Legend: LegendInline}).problems(); len(got) != 0 {
		t.Errorf("got problems %v, want none for Line with LegendInline", got)
	}
}
