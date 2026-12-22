//go:build !js || !wasm

package charts

import (
	"context"
	"math"
	"strconv"
	"strings"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/i18n"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/testkit"

	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

func attrOf(t *testing.T, el *testkit.TestEl, name string) float64 {
	t.Helper()
	s, _ := el.Attr(name)
	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		t.Fatalf("%s is %q, want a number", name, s)
	}
	return v
}

func mountLine(t *testing.T, o LineOpts) *testkit.TestDOM {
	t.Helper()
	o.ID, o.Title = "m", kit.Lit("Balance")
	return testkit.Mount(t, func(ctx context.Context) h.Node { return Line(ctx, o) })
}

// Points out of order, one missing: a mark's index is the place in Points.
func markedSeries() Series {
	return Series{Name: kit.Lit("Account"), Points: []Point{{X: 4, Y: 40}, {X: 1, Y: 10}, {X: 3, Y: math.NaN()}, {X: 2, Y: 20}}, Marks: []Mark{
		{Index: 3, Label: kit.Lit("Rent"), Tone: ToneDanger},
		{Index: 0, Label: kit.Lit("Pay"), HideLabel: true, Draw: func(context.Context) h.Node { return h.Path(h.Attr("d", "M0 0h9"), h.Attr("data-own", "yes")) }},
		{Index: 2, Label: kit.Lit("Lost")},
		{Index: 9, Label: kit.Lit("Nowhere")},
	}}
}

func TestMarksFollowSourceIndexAndReachText(t *testing.T) {
	dom := mountLine(t, LineOpts{Series: rx.Const([]Series{markedSeries()})})
	marks := dom.QueryAll("#m-plot g[data-mark]")
	if len(marks) != 2 {
		t.Fatalf("got %d marks, want 2: the missing point and the bad index have none", len(marks))
	}
	if got, _ := marks[0].Attr("data-tone"); got != "danger" {
		t.Errorf("got tone %q, want danger", got)
	}
	if n := len(dom.QueryAll(`#m-plot g[data-mark="0"] path[data-own]`)); n != 1 {
		t.Errorf("got %d custom drawings in the mark, want 1", n)
	}
	if n := len(dom.QueryAll("#m-plot text[data-mark-label]")); n != 1 {
		t.Errorf("got %d printed labels, want 1: the other is hidden", n)
	}
	desc := one(t, dom, "#m-auto").Text()
	for _, want := range []string{"Rent (2, Account: 20).", "Pay (4, Account: 40)."} {
		if !strings.Contains(desc, want) {
			t.Errorf("description %q lacks %q", desc, want)
		}
	}
	if strings.Contains(desc, "Lost") || strings.Contains(desc, "Nowhere") {
		t.Errorf("description %q names a mark without a point", desc)
	}
	table := one(t, dom, "#m-table").Text()
	if !strings.Contains(table, "20 (Rent)") || !strings.Contains(table, "40 (Pay)") || strings.Contains(table, "10 (") {
		t.Errorf("table %q does not name the marks at their points", table)
	}
	one(t, dom, "#m-plot").KeyDown("End")
	if got := one(t, dom, `#m [role="status"]`).Text(); got != "4, Account: 40 (Pay)" {
		t.Errorf("announced %q, want the mark after the value", got)
	}
}

// The lowest point is often on a day that has a mark already.
func TestLabelClearsEveryMarkOnItsPoint(t *testing.T) {
	s := Series{Points: []Point{{X: 1, Y: 9}, {X: 2, Y: 5}, {X: 3, Y: 9}}, Marks: []Mark{
		{Index: 1, Label: kit.Lit("Lowest")},
		{Index: 1, Label: kit.Lit("Rent"), HideLabel: true, Draw: func(context.Context) h.Node { return h.Path(h.Attr("d", "M0 0h9")) }},
	}}
	dom := mountLine(t, LineOpts{Series: rx.Const([]Series{s})})
	if n := len(dom.QueryAll("#m-plot text[data-mark-label]")); n != 1 {
		t.Errorf("got %d labels, want the one beside both marks", n)
	}
	if !strings.Contains(one(t, dom, "#m-table").Text(), "5 (Lowest) (Rent)") {
		t.Error("the table does not name both marks")
	}
}

func TestMarkOfHiddenOrClippedPointIsNotDrawn(t *testing.T) {
	data := []Series{markedSeries(), {Name: kit.Lit("Other"), Points: []Point{{X: 1, Y: 5}, {X: 4, Y: 6}}}}
	dom := mountLine(t, LineOpts{Series: rx.Const(data)})
	one(t, dom, "#m-legend-0").Click()
	if n := len(dom.QueryAll("#m-plot g[data-mark]")); n != 0 {
		t.Errorf("got %d marks of a hidden series, want 0", n)
	}
	dom = mountLine(t, LineOpts{Series: rx.Const(data), YDomain: Domain{Min: 0, Max: 30}})
	if n := len(dom.QueryAll("#m-plot g[data-mark]")); n != 1 {
		t.Errorf("got %d marks with one point above the domain, want 1", n)
	}
	if !strings.Contains(one(t, dom, "#m-table").Text(), "40 (Pay)") {
		t.Error("the table lost the mark that is outside the domain")
	}
}

func TestMarkSitsOnTheStackedEdge(t *testing.T) {
	data := []Series{
		{Name: kit.Lit("a"), Points: []Point{{X: 1, Y: 1}, {X: 2, Y: 1}}},
		{Name: kit.Lit("b"), Points: []Point{{X: 1, Y: 3}, {X: 2, Y: 3}}, Marks: []Mark{{Index: 1, Label: kit.Lit("Here")}}},
	}
	e := &env{ctx: t.Context(), t: rx.Untracked(), w: 640, locale: "en", id: "s"}
	x := &xyChart{kind: xyArea, series: rx.Const(data), stacked: true, normalize: true}
	m := x.build(e)
	if got := m.grid[1][1].line; got != "b: 3 (75%) (Here)" {
		t.Errorf("got tooltip %q, want the share and the mark", got)
	}
	if got := m.table.rows[1][2]; got != "3 (75%) (Here)" {
		t.Errorf("got cell %q, want the share and the mark", got)
	}
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return Area(ctx, AreaOpts{Common: kit.Common{ID: "m"}, Title: kit.Lit("T"), Series: rx.Const(data), Stacked: true, Normalize: true})
	})
	got, _ := one(t, dom, "#m-plot g[data-mark]").Attr("transform")
	if want := "translate(" + num(m.grid[1][1].x) + " " + num(m.grid[1][1].y) + ")"; got != want {
		t.Errorf("got mark at %q, want the stacked point %q", got, want)
	}
}

func TestTooltipOfManyMarksStaysInItsBox(t *testing.T) {
	s := Series{Name: kit.Lit("Balance"), Points: []Point{{X: 1, Y: 320}}, Marks: []Mark{{Label: kit.Lit("Insurance")}, {Label: kit.Lit("The lowest of the month")}}}
	x := &xyChart{series: rx.Const([]Series{s})}
	c := x.build(&env{ctx: t.Context(), t: rx.Untracked(), w: 640, locale: "en", id: "s"}).grid[0][0]
	if !strings.HasPrefix(c.line, "Balance: 320 (") || !strings.HasSuffix(c.line, "\u2026") || textMax(c.line, mt.label) > mt.tipMax-2*mt.tipPd {
		t.Errorf("got tooltip %q, want the value and a cut at the tooltip's width", c.line)
	}
	if !strings.Contains(c.say, "The lowest of the month") {
		t.Errorf("announcement %q is cut too", c.say)
	}
}

func TestPlaceLabel(t *testing.T) {
	plot := box{0, 0, 300, 200}
	mark := func(x, y float64, low bool) placedMark {
		return placedMark{at: pt{x, y}, low: low, clear: 8, label: "Lowest: 310"}
	}
	for _, tc := range []struct {
		name  string
		mark  placedMark
		taken []box
		lines [][]pt
		want  func(b box) bool
	}{
		{"above", mark(150, 100, false), nil, nil, func(b box) bool { return b.y1 < 100 }},
		{"below a low point", mark(150, 100, true), nil, nil, func(b box) bool { return b.y0 > 100 }},
		{"above at the bottom edge", mark(150, 198, true), nil, nil, func(b box) bool { return b.y1 < 198 }},
		{"inside at the start edge", mark(0, 100, false), nil, nil, func(b box) bool { return b.x0 >= 0 && b.y1 < 100 }},
		{"inside at the end edge", mark(300, 100, false), nil, nil, func(b box) bool { return b.x1 <= 300 && b.y1 < 100 }},
		{"off what is taken", mark(150, 100, false), []box{{100, 60, 200, 95}}, nil, func(b box) bool { return b.y0 > 100 }},
		{"off a line", mark(150, 100, false), nil, [][]pt{{{0, 82}, {300, 82}}}, func(b box) bool { return b.y0 > 100 }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b, _, ok := placeLabel(tc.mark, plot, tc.taken, tc.lines, false)
			if !ok || !tc.want(b) {
				t.Errorf("got %+v, %v", b, ok)
			}
		})
	}
	if b, _, ok := placeLabel(mark(150, 100, false), plot, []box{plot}, nil, false); ok {
		t.Errorf("got %+v in a full plot, want no label", b)
	}
}

func TestTextMaxCoversWideFonts(t *testing.T) {
	// The advances at 12 px of semibold DejaVu Sans, the default font of many Linux
	// systems, as Chromium measures them.
	for _, tc := range []struct {
		text string
		want float64
	}{{"Mark number 1", 104.0}, {"The very first reading", 148.0}, {"Lowest $320", 84.0}, {"Amount to keep", 109.0}, {"WARMING MAXIMUM", 138.0}, {"illicit 1,111.11", 95.0}} {
		if got := textMax(tc.text, 12); got < tc.want || got > tc.want*1.15 {
			t.Errorf("%q: got room for %v px, want %v to 15%% more", tc.text, got, tc.want)
		}
		short := fit(tc.text, tc.want/2, 12)
		if !strings.HasSuffix(short, "\u2026") || textMax(short, 12) > tc.want/2 {
			t.Errorf("%q: cut to %q, which is wider than %v", tc.text, short, tc.want/2)
		}
	}
	if got := textMax("\u6700\u4f4e", 12); got != 24 {
		t.Errorf("got %v for two East Asian letters, want 24", got)
	}
}

func TestSideLabelStartsAtItsPoint(t *testing.T) {
	plot, above := box{0, 0, 400, 200}, box{100, 0, 300, 92}
	below := box{100, 108, 300, 200}
	m := placedMark{at: pt{200, 100}, label: "Lowest", clear: 6}
	for _, tc := range []struct {
		rtl  bool
		want int
	}{{false, 1}, {true, -1}} {
		b, side, ok := placeLabel(m, plot, []box{above, below}, nil, tc.rtl)
		if !ok || side != tc.want || math.Min(math.Abs(b.x0-200), math.Abs(b.x1-200)) > 6+mt.tight+0.01 {
			t.Errorf("rtl %v: got %+v on side %d, %v, want side %d next to the point", tc.rtl, b, side, ok, tc.want)
		}
	}
}

func TestThresholdShadesToTheAxisEdge(t *testing.T) {
	line := Series{Name: kit.Lit("a"), Points: []Point{{X: 0, Y: -20}, {X: 10, Y: 40}}}
	draw := func(t *testing.T, a Annotation, d Domain, locale string) (bands, refs []*testkit.TestEl, plot [4]float64, dom *testkit.TestDOM) {
		t.Helper()
		o := LineOpts{Common: kit.Common{ID: "m"}, Title: kit.Lit("T"), Series: rx.Const([]Series{line}), YDomain: d, Annotations: []Annotation{a}}
		dom = testkit.Mount(t, func(ctx context.Context) h.Node { return Line(i18n.WithLocale(ctx, locale), o) })
		x := &xyChart{series: o.Series, yDomain: d, annotations: o.Annotations}
		m := x.build(&env{ctx: t.Context(), t: rx.Untracked(), w: 640, locale: locale, rtl: locale == "ar", id: "s"})
		return dom.QueryAll("#m-plot rect[data-tone]"), dom.QueryAll("#m-plot line[data-tone]"), m.plot, dom
	}
	for _, d := range []Domain{{}, {Min: -100, Max: 100}, {Min: 0, Max: 30}} {
		for _, shade := range []Shade{ShadeBelow, ShadeAbove} {
			bands, refs, plot, _ := draw(t, Annotation{At: 10, Shade: shade, Tone: ToneWarning, Label: kit.Lit("Keep")}, d, "en")
			if len(bands) != 1 || len(refs) != 1 {
				t.Fatalf("got %d bands and %d lines, want 1 and 1", len(bands), len(refs))
			}
			top, bot, y := attrOf(t, bands[0], "y"), attrOf(t, bands[0], "y")+attrOf(t, bands[0], "height"), attrOf(t, refs[0], "y1")
			want := [2]float64{y, plot[3]}
			if shade == ShadeAbove {
				want = [2]float64{plot[1], y}
			}
			if math.Abs(top-want[0]) > 0.02 || math.Abs(bot-want[1]) > 0.02 {
				t.Errorf("domain %v shade %d: band from %v to %v, want %v", d, shade, top, bot, want)
			}
		}
	}
	// Outside a fixed domain the line goes; the side that is all in view stays shaded.
	for _, tc := range []struct {
		at    float64
		shade Shade
		bands int
	}{{90, ShadeBelow, 1}, {90, ShadeAbove, 0}, {-90, ShadeBelow, 0}, {-90, ShadeAbove, 1}} {
		bands, refs, plot, dom := draw(t, Annotation{At: tc.at, Shade: tc.shade, Tone: ToneDanger, Label: kit.Lit("Keep")}, Domain{Min: 0, Max: 50}, "en")
		if len(bands) != tc.bands || len(refs) != 0 {
			t.Errorf("at %v shade %d: got %d bands and %d lines, want %d and 0", tc.at, tc.shade, len(bands), len(refs), tc.bands)
		}
		if len(bands) == 1 && math.Abs(attrOf(t, bands[0], "height")-(plot[3]-plot[1])) > 0.02 {
			t.Errorf("at %v: the band does not fill the plot", tc.at)
		}
		if !strings.Contains(one(t, dom, "#m-auto").Text(), "Keep: shaded") {
			t.Error("the description lacks the threshold")
		}
	}
	// On the x axis "below" is earlier, which is to the right in Arabic.
	bands, _, plot, _ := draw(t, Annotation{Axis: AxisX, At: 2, Shade: ShadeBelow, Tone: ToneGood, Label: kit.Lit("Past")}, Domain{}, "ar")
	if got := attrOf(t, bands[0], "x") + attrOf(t, bands[0], "width"); math.Abs(got-plot[2]) > 0.02 {
		t.Errorf("got the shaded side ending at %v, want the right edge %v", got, plot[2])
	}
}

// The label must stay readable where a filled line runs through it.
func TestThresholdLabelIsAboveTheData(t *testing.T) {
	html := mountLine(t, LineOpts{Series: rx.Const(samplePoints()), Styles: []LineStyle{{Fill: LineFillStandard}},
		Annotations: []Annotation{{At: 4, Shade: ShadeBelow, Label: kit.Lit("Keep this")}}}).HTML()
	if label, data := strings.Index(html, ">Keep this<"), strings.LastIndex(html, "m-hatch-1)"); label < data {
		t.Errorf("the label at %d comes before the fill at %d", label, data)
	}
}

func TestDescribeRefs(t *testing.T) {
	e := &env{ctx: t.Context(), t: rx.Untracked(), locale: "en"}
	f := func(v float64) string { return "$" + num(v) }
	x := func(v float64) string { return "day " + num(v) }
	for _, tc := range []struct {
		a    Annotation
		want string
	}{
		{Annotation{At: 5, Label: kit.Lit("Target")}, " Target: line at $5."},
		{Annotation{At: 5, To: 8, Label: kit.Lit("Normal")}, " Normal: from $5 to $8."},
		{Annotation{At: -5, Shade: ShadeBelow, Label: kit.Lit("Keep")}, " Keep: shaded up to $-5."},
		{Annotation{Axis: AxisX, At: 3, Shade: ShadeAbove}, " Reference: shaded from day 3."},
		{Annotation{At: math.NaN()}, ""},
	} {
		if got := e.describeRefs([]Annotation{tc.a}, x, f); got != tc.want {
			t.Errorf("got %q, want %q", got, tc.want)
		}
	}
}

func TestOneFilledLineBesideAPlainOne(t *testing.T) {
	data := []Series{{Name: kit.Lit("a"), Slot: 3, Points: []Point{{X: 1, Y: 100}, {X: 2, Y: 120}, {X: 3, Y: math.NaN()}, {X: 4, Y: 90}, {X: 5, Y: 95}}},
		{Name: kit.Lit("b"), Slot: 3, Points: []Point{{X: 1, Y: 110}, {X: 5, Y: 130}}}}
	styles := []LineStyle{{Fill: LineFillStrong, FillFade: true}, {Weight: StrokeThin}}
	dom := mountLine(t, LineOpts{Series: rx.Const(data), Styles: styles, Gaps: GapBreak})
	fills := dom.QueryAll("#m-plot path[data-fade]")
	if len(fills) != 1 {
		t.Fatalf("got %d fading fills, want 1", len(fills))
	}
	if got, _ := fills[0].Attr("fill"); got != "url(#m-fade-0)" {
		t.Errorf("got fill %q, want the chart's own gradient", got)
	}
	if d, _ := fills[0].Attr("d"); strings.Count(d, "Z") != 2 {
		t.Errorf("got area %q, want one piece on each side of the gap", d)
	}
	if n := len(dom.QueryAll("#m-fade-0")); n != 1 {
		t.Errorf("got %d gradients, want 1", n)
	}
	ticks := one(t, dom, "#m-plot svg").Text()
	if !strings.HasPrefix(ticks, "0") {
		t.Errorf("the value axis %q does not start at zero under a filled line", ticks)
	}
	if plain := mountLine(t, LineOpts{Series: rx.Const(data)}); strings.HasPrefix(one(t, plain, "#m-plot svg").Text(), "0") || strings.Contains(plain.HTML(), "linearGradient") {
		t.Error("a plain line chart changed its axis or got a gradient")
	}
}

func TestFadeIsClearAtZeroOnBothSides(t *testing.T) {
	data := []Series{{Name: kit.Lit("a"), Points: []Point{{X: 1, Y: 30}, {X: 2, Y: -10}}}}
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return Area(ctx, AreaOpts{Common: kit.Common{ID: "m"}, Title: kit.Lit("T"), Series: rx.Const(data), FillFade: true})
	})
	stops := dom.QueryAll("#m-fade-0 stop")
	if len(stops) != 3 {
		t.Fatalf("got %d stops, want 3 around zero", len(stops))
	}
	if got := attrOf(t, stops[1], "offset"); math.Abs(got-0.75) > 0.001 {
		t.Errorf("got the clear stop at %v, want 0.75, where zero is", got)
	}
	if end, _ := stops[1].Attr("data-end"); end != "true" {
		t.Error("the stop at zero is not the clear one")
	}
}

func TestMarkAndThresholdMisuse(t *testing.T) {
	with := func(m Mark) []string {
		return LineOpts{Title: kit.Lit("T"), Series: rx.Const([]Series{{Points: []Point{{X: 1, Y: 1}, {X: 2, Y: math.NaN()}}, Marks: []Mark{m}}})}.problems()
	}
	note := func(a Annotation) []string {
		return LineOpts{Title: kit.Lit("T"), Series: rx.Const(samplePoints()), Annotations: []Annotation{a}}.problems()
	}
	label := kit.Lit("L")
	for _, tc := range []struct {
		name string
		got  []string
		want string
	}{
		{"index", with(Mark{Index: 7, Label: label}), "Marks[0].Index 7"},
		{"missing point", with(Mark{Index: 1, Label: label}), "not a number, so it is not drawn"},
		{"no label", with(Mark{}), "has no Label"},
		{"tone without label", with(Mark{Tone: ToneGood}), "Tone but no Label"},
		{"unknown tone", with(Mark{Tone: "loud", Label: label}), `.Tone "loud"`},
		{"unknown shade", note(Annotation{At: 1, Shade: 7}), "Annotations[0].Shade 7"},
		{"shade and to", note(Annotation{At: 1, To: 2, Shade: ShadeAbove}), "both Shade and To"},
		{"annotation tone without label", note(Annotation{At: 1, Tone: ToneGood}), "Tone but no Label"},
		{"unknown fill", LineOpts{Title: label, Series: rx.Const(samplePoints()), Styles: []LineStyle{{Fill: 9}}}.problems(), "Fill 9"},
		{"fade without fill", LineOpts{Title: label, Series: rx.Const(samplePoints()), Styles: []LineStyle{{FillFade: true}}}.problems(), "no fill to fade"},
	} {
		if !strings.Contains(strings.Join(tc.got, "\n"), tc.want) {
			t.Errorf("%s: got %q, want a problem mentioning %q", tc.name, tc.got, tc.want)
		}
	}
	if p := note(Annotation{At: -5, Shade: ShadeBelow, Tone: ToneWarning, Label: label}); len(p) != 0 {
		t.Errorf("a correct threshold reports %q", p)
	}
}
