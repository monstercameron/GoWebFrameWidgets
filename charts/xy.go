package charts

import (
	"context"
	"math"
	"slices"
	"strconv"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/web/intl"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

type xyKind int

const (
	xyLine xyKind = iota
	xyArea
	xyScatter
)

func (k xyKind) name() string { return [...]string{"line", "area", "scatter"}[k] }

// xyChart is the shared description of Line, Area and Scatter.
type xyChart struct {
	kind        xyKind
	series      rx.Getter[[]Series]
	xscale      XScale
	curve       Curve
	markers     bool
	stacked     bool
	xTitle      kit.Text
	yTitle      kit.Text
	yDomain     Domain
	annotations []Annotation
	fmtX, fmtY  func(float64) string
}

// indexedPoint keeps OnActive tied to the source after filtering and sorting.
type indexedPoint struct {
	Point
	index int
}

// clean returns the drawable points of a series, in x order for lines.
func (x *xyChart) clean(s Series) []indexedPoint {
	pts := make([]indexedPoint, 0, len(s.Points))
	for i, p := range s.Points {
		if finite(p.X) && finite(p.Y) {
			pts = append(pts, indexedPoint{Point: p, index: i})
		}
	}
	if x.kind != xyScatter {
		slices.SortStableFunc(pts, func(a, b indexedPoint) int {
			switch {
			case a.X < b.X:
				return -1
			case a.X > b.X:
				return 1
			}
			return 0
		})
	}
	return pts
}

// timeFull is a time to the minute, for tooltips and the table.
func (e *env) timeFull(v float64) string {
	return intl.FormatDateTime(e.locale, time0(v), intl.DateTimeOptions{DateStyle: "medium", TimeStyle: "short", TimeZone: "UTC"})
}

func (x *xyChart) build(e *env) *model {
	data := x.series(e.t)
	m := &model{w: e.w, h: e.height(), cross: x.kind != xyScatter, flip: e.rtl, hatch: true}
	if x.kind != xyScatter {
		m.near = 'x'
	}
	all := make([][]indexedPoint, len(data))
	visible := make([]int, 0, len(data))
	for i, s := range data {
		all[i] = x.clean(s)
		m.legend = append(m.legend, legendItem{name: e.name(s.Name, i), drawable: len(all[i]) > 0})
		if !e.hiddenAt(i) && len(all[i]) > 0 {
			visible = append(visible, i)
		}
	}
	m.table = x.table(e, data, all)
	m.desc = x.describe(e, all)
	c := newCart(e, m.h)
	if len(visible) == 0 {
		m.empty = true
		c.emptyNote(m.w, m.h, e.msg("ch.empty"))
		m.body = c.body
		return m
	}

	// Stacked areas add each series to the ones below it, by position.
	tops := make(map[int][]float64, len(visible))
	lows := make(map[int][]float64, len(visible))
	if x.kind == xyArea && x.stacked {
		var run []float64
		for _, i := range visible {
			n := len(all[i])
			if len(run) < n {
				run = append(run, make([]float64, n-len(run))...)
			}
			low := slices.Clone(run[:n])
			top := make([]float64, n)
			for j := range top {
				run[j] += all[i][j].Y
				top[j] = run[j]
			}
			lows[i], tops[i] = low, top
		}
	}
	yAt := func(i, j int) float64 {
		if t, ok := tops[i]; ok {
			return t[j]
		}
		return all[i][j].Y
	}

	xlo, xhi := math.Inf(1), math.Inf(-1)
	ylo, yhi := math.Inf(1), math.Inf(-1)
	for _, i := range visible {
		for j, p := range all[i] {
			xlo, xhi = math.Min(xlo, p.X), math.Max(xhi, p.X)
			ylo, yhi = math.Min(ylo, yAt(i, j)), math.Max(yhi, yAt(i, j))
		}
	}
	if x.kind == xyArea {
		ylo, yhi = math.Min(ylo, 0), math.Max(yhi, 0)
	}
	for _, a := range x.annotations {
		if a.Axis == AxisY && finite(a.At) && finite(a.To) {
			ylo, yhi = math.Min(ylo, a.At), math.Max(yhi, math.Max(a.At, a.To))
		}
	}
	if x.yDomain.set() {
		ylo, yhi = x.yDomain.Min, x.yDomain.Max
	}
	if xhi == xlo {
		span := 1.0
		if x.xscale == XTime {
			span = day / 2
		}
		xlo, xhi = xlo-span, xhi+span
	}

	// Value axis first: its labels decide the left margin.
	yCount := max(2, int((m.h-mt.pad*3)/mt.tickY))
	yTicks, nlo, nhi, ystep := niceExtent(ylo, yhi, yCount)
	if x.yDomain.set() {
		nlo, nhi = x.yDomain.Min, x.yDomain.Max
		yTicks, ystep = ticksWithin(nlo, nhi, yCount)
	}
	fy := x.fmtY
	axisY := fy
	if fy == nil {
		axisY, fy = e.tickFormatter(ystep), e.value
	}
	labels := make([]string, len(yTicks))
	for i, v := range yTicks {
		labels[i] = axisY(v)
	}
	c.margins(labels, e.tx(x.yTitle), e.tx(x.xTitle), m.h)
	sy := linear{nlo, nhi, c.b, c.t}

	xCount := max(2, int((c.r-c.l)/mt.tickX))
	var xTicks []float64
	var xstep float64
	if x.xscale == XTime {
		xTicks, xstep = timeTicks(xlo, xhi, xCount)
	} else if x.kind == xyScatter {
		var nxlo, nxhi float64
		xTicks, nxlo, nxhi, xstep = niceExtent(xlo, xhi, xCount)
		xlo, xhi = nxlo, nxhi
	} else {
		xTicks, xstep = ticksWithin(xlo, xhi, xCount)
	}
	sx := linear{xlo, xhi, c.l, c.r}
	fx := x.fmtX
	axisX := fx
	if fx == nil {
		if x.xscale == XTime {
			fx = e.timeFull
			axisX = func(v float64) string { return e.timeLabel(v, xstep) }
		} else {
			axisX, fx = e.tickFormatter(xstep), e.value
		}
	}

	c.valueAxis(yTicks, sy, axisY, e.tx(x.yTitle), true)
	c.numberAxis(xTicks, sx, axisX, e.tx(x.xTitle), x.kind == xyScatter)
	c.annotations(x.annotations, &sx, &sy, e)
	m.plot = [4]float64{c.l, c.t, c.r, c.b}

	base := sy.at(math.Max(math.Min(0, nhi), nlo))
	for _, i := range visible {
		pts := all[i]
		px := make([]pt, len(pts))
		for j, p := range pts {
			px[j] = pt{c.fx(sx.at(p.X)), sy.at(yAt(i, j))}
		}
		g := []h.Item{chSeries.Sheet(), seriesAttr(i)}
		switch x.kind {
		case xyArea:
			var low []pt
			if lw, ok := lows[i]; ok {
				low = make([]pt, len(pts))
				for j := range pts {
					low[j] = pt{px[j].x, sy.at(lw[j])}
				}
			}
			d := areaPath(px, x.curve, base, low)
			g = append(g, h.Path(chArea.Sheet(), at("d", d)), h.Path(chHatch.Sheet(), at("d", d), at("fill", "url(#"+hatchID(f0(e), i)+")")), h.Path(chLine.Sheet(), at("d", linePath(px, x.curve))))
		case xyLine:
			g = append(g, h.Path(chLine.Sheet(), at("d", linePath(px, x.curve))))
		}
		if len(px) <= 80 || x.markers || x.kind == xyScatter {
			shown := strconv.FormatBool(len(px) == 1 || x.markers || x.kind == xyScatter)
			for _, q := range px {
				g = append(g, h.Path(chMark.Sheet(), at("data-on", shown), at("d", marker(i, q.x, q.y, mt.point*1.2))))
			}
		}
		c.add(h.G(g...))

		row := make([]cell, len(pts))
		name := m.legend[i].name
		for j, p := range pts {
			y := yAt(i, j)
			head, val := fx(p.X), fy(p.Y)
			if x.kind == xyScatter {
				head = fx(p.X) + ", " + val
				val = fy(p.Y)
			}
			row[j] = cell{x: px[j].x, y: sy.at(y), head: head, line: name + ": " + val, say: e.say(head, name, val), series: i, index: p.index, val: p.Y}
		}
		m.grid = append(m.grid, row)
	}
	m.body = c.body
	return m
}

// f0 is the figure id the hatch patterns live under; builders get it through
// the environment so patterns resolve inside the right figure.
func f0(e *env) string { return e.id }

// describe is the automatic description: what kind of chart, how much data and
// the range of the values.
func (x *xyChart) describe(e *env, all [][]indexedPoint) string {
	n, lo, hi := 0, math.Inf(1), math.Inf(-1)
	for _, pts := range all {
		n = max(n, len(pts))
		for _, p := range pts {
			lo, hi = math.Min(lo, p.Y), math.Max(hi, p.Y)
		}
	}
	if n == 0 {
		return e.msg("ch.empty")
	}
	return e.msg("ch.auto.series", "kind", e.msg("ch.kind."+x.kind.name()), "series", strconv.Itoa(len(all)), "n", strconv.Itoa(n), "min", e.value(lo), "max", e.value(hi))
}

// table is the data table: one row for each x when every series shares its x
// values, otherwise a row for each point.
func (x *xyChart) table(e *env, data []Series, all [][]indexedPoint) tableData {
	fx, fy := x.fmtX, x.fmtY
	if fx == nil {
		fx = e.value
		if x.xscale == XTime {
			fx = e.timeFull
		}
	}
	if fy == nil {
		fy = e.value
	}
	var t tableData
	shared := len(all) > 0 && x.kind != xyScatter
	for _, pts := range all {
		if len(pts) != len(all[0]) {
			shared = false
			break
		}
		for j, p := range pts {
			if p.X != all[0][j].X {
				shared = false
			}
		}
	}
	if shared {
		t.corner = e.msg("ch.axis.x")
		for i, s := range data {
			t.head = append(t.head, e.name(s.Name, i))
		}
		for j, p := range all[0] {
			row := []string{fx(p.X)}
			for _, pts := range all {
				row = append(row, fy(pts[j].Y))
			}
			t.rows = append(t.rows, row)
		}
	} else {
		t.corner = e.msg("ch.kind." + x.kind.name())
		t.head = []string{e.msg("ch.axis.x"), e.msg("ch.axis.y")}
		for i, s := range data {
			for _, p := range all[i] {
				t.rows = append(t.rows, []string{e.name(s.Name, i), fx(p.X), fy(p.Y)})
			}
		}
	}
	t.seal()
	return t
}

// ---- Line, Area, Scatter -------------------------------------------------------

// LineOpts parameterises Line.
type LineOpts struct {
	kit.Common
	Title       kit.Text // the chart's name; Common.Description describes it
	Series      rx.Getter[[]Series]
	XScale      XScale // XLinear (default) or XTime
	Curve       Curve  // CurveLinear, CurveSmooth or CurveStep
	Markers     bool   // always draw a marker on every point
	XTitle      kit.Text
	YTitle      kit.Text
	YDomain     Domain
	Annotations []Annotation
	Legend      LegendPos
	DataToggle  bool // offer the "Show data" switch
	FormatX     func(float64) string
	FormatY     func(float64) string
	OnActive    func(Active)
	OnToggle    func(series int, visible bool)
}

// Line renders a line chart of one or more series.
func Line(ctx context.Context, o LineOpts) h.Node {
	return xyRender(ctx, o.Common, o.Title, o.Legend, o.DataToggle, o.OnActive, o.OnToggle, o.problems, &xyChart{
		kind: xyLine, series: o.Series, xscale: o.XScale, curve: o.Curve, markers: o.Markers, xTitle: o.XTitle, yTitle: o.YTitle,
		yDomain: o.YDomain, annotations: o.Annotations, fmtX: o.FormatX, fmtY: o.FormatY})
}

// AreaOpts parameterises Area.
type AreaOpts struct {
	kit.Common
	Title       kit.Text
	Series      rx.Getter[[]Series]
	XScale      XScale
	Curve       Curve
	Stacked     bool // add each series to the ones before it (they share x values)
	Markers     bool
	XTitle      kit.Text
	YTitle      kit.Text
	YDomain     Domain
	Annotations []Annotation
	Legend      LegendPos
	DataToggle  bool
	FormatX     func(float64) string
	FormatY     func(float64) string
	OnActive    func(Active)
	OnToggle    func(series int, visible bool)
}

// Area renders an area chart: lines filled down to zero, or stacked.
func Area(ctx context.Context, o AreaOpts) h.Node {
	return xyRender(ctx, o.Common, o.Title, o.Legend, o.DataToggle, o.OnActive, o.OnToggle, o.problems, &xyChart{
		kind: xyArea, series: o.Series, xscale: o.XScale, curve: o.Curve, markers: o.Markers, stacked: o.Stacked, xTitle: o.XTitle, yTitle: o.YTitle,
		yDomain: o.YDomain, annotations: o.Annotations, fmtX: o.FormatX, fmtY: o.FormatY})
}

// ScatterOpts parameterises Scatter.
type ScatterOpts struct {
	kit.Common
	Title       kit.Text
	Series      rx.Getter[[]Series]
	XScale      XScale
	XTitle      kit.Text
	YTitle      kit.Text
	YDomain     Domain
	Annotations []Annotation
	Legend      LegendPos
	DataToggle  bool
	FormatX     func(float64) string
	FormatY     func(float64) string
	OnActive    func(Active)
	OnToggle    func(series int, visible bool)
}

// Scatter renders points on two numeric axes. Each series has its own marker
// shape, so the series differ without colour.
func Scatter(ctx context.Context, o ScatterOpts) h.Node {
	return xyRender(ctx, o.Common, o.Title, o.Legend, o.DataToggle, o.OnActive, o.OnToggle, o.problems, &xyChart{
		kind: xyScatter, series: o.Series, xscale: o.XScale, xTitle: o.XTitle, yTitle: o.YTitle,
		yDomain: o.YDomain, annotations: o.Annotations, fmtX: o.FormatX, fmtY: o.FormatY})
}

func xyRender(ctx context.Context, c kit.Common, title kit.Text, legend LegendPos, toggle bool, onActive func(Active), onToggle func(int, bool), problems func() []string, x *xyChart) h.Node {
	if ds.Dev {
		warn(x.kind.name(), c, problems())
	}
	if x.series == nil {
		x.series = rx.Const[[]Series](nil)
	}
	return render(ctx, frameSpec{kind: x.kind.name(), c: c, title: title, legend: legend, toggle: toggle, boxy: x.kind == xyArea,
		build: x.build, onActive: onActive, onToggle: onToggle})
}
