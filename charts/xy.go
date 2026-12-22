package charts

import (
	"context"
	"math"
	"slices"
	"strconv"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"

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
	kind         xyKind
	series       rx.Getter[[]Series]
	xscale       XScale
	curve        Curve
	markers      bool
	stacked      bool
	gapPolicy    GapPolicy
	lineStyles   []LineStyle
	stackAlign   StackAlignment
	normalize    bool
	fill         FillStrength
	fillFade     bool
	weights      rx.Getter[[][]float64]
	weightTitle  kit.Text
	markerStyles []MarkerStyle
	onPoint      func(ScatterPoint)
	xTitle       kit.Text
	yTitle       kit.Text
	yDomain      Domain
	annotations  []Annotation
	fmtX, fmtY   func(float64) string
	fmtXFull     func(float64) string
	inline       bool // LegendInline: label each line at its end where it fits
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

// fullX is the format of an x value in tooltips, announcements and the table.
func (x *xyChart) fullX(e *env, all [][]indexedPoint) func(float64) string {
	var xs []float64
	for _, pts := range all {
		for _, p := range pts {
			xs = append(xs, p.X)
		}
	}
	return e.fullX(x.fmtXFull, x.fmtX, x.xscale == XTime, xs)
}

func (x *xyChart) build(e *env) *model {
	data := x.series(e.t)
	var weights [][]float64
	if x.weights != nil {
		weights = x.weights(e.t)
	}
	m := &model{w: e.w, h: e.height(), cross: x.kind != xyScatter, flip: e.rtl, hatch: true}
	if x.kind != xyScatter {
		m.near = 'x'
	}
	all := make([][]indexedPoint, len(data))
	visible := make([]int, 0, len(data))
	keys, pins := pointKeys(data, x.stylePalettes(len(data)))
	slots := e.seriesSlots(keys, pins)
	for i, s := range data {
		all[i] = x.clean(s)
		it := legendItem{name: e.name(s.Name, i), key: seriesIdentity(s.Key, e.name(s.Name, i), i), stable: s.Key != "", drawable: len(all[i]) > 0, slot: slots[i]}
		if x.kind == xyLine && i < len(x.lineStyles) {
			it.lineStyle, it.hasLineStyle = x.lineStyles[i], true
		}
		if x.kind == xyScatter && i < len(x.markerStyles) {
			it.markerStyle, it.hasMarkerStyle = x.markerStyles[i], true
		}
		m.legend = append(m.legend, it)
		if !e.hiddenAt(i) && len(all[i]) > 0 {
			visible = append(visible, i)
		}
	}
	fy, fx := x.fmtY, x.fullX(e, all)
	if fy == nil {
		fy = e.value
	}
	m.table = x.table(e, data, all, weights, fx, fy)
	if m.desc = x.describe(e, all); slices.ContainsFunc(all, func(p []indexedPoint) bool { return len(p) > 0 }) {
		m.desc += x.describeMarks(e, data, all, fx, fy) + e.describeRefs(x.annotations, fx, fy)
	}
	c := newCart(e, m.h)
	if len(visible) == 0 {
		m.empty = true
		c.emptyNote(m.w, m.h, e.msg("ch.empty"))
		m.body = c.body
		x.markTable(e, &m.table, data)
		return m
	}

	// Stacked areas add each series to the ones below it after validating or
	// explicitly aligning their X coordinates.
	tops := make(map[int][]float64, len(visible))
	lows := make(map[int][]float64, len(visible))
	stacked := x.kind == xyArea && x.stacked
	if stacked && x.stackAlign == StackUnion {
		aligned, ok := unionPoints(all, visible)
		if !ok {
			stacked = false
			if ds.Dev {
				ds.Warn("charts.area: duplicate X values make union stacking ambiguous; drawing unstacked areas")
			}
		} else {
			for _, i := range visible {
				all[i] = aligned[i]
			}
		}
	} else if stacked && !sharedX(all, visible) {
		stacked = false
		if ds.Dev {
			ds.Warn("charts.area: stacked series must share finite X values; drawing unstacked areas")
		}
	}
	shares := make(map[[2]int]float64)
	normalized := false
	if stacked {
		var run []float64
		canNormalize := x.normalize
		if canNormalize {
			for _, i := range visible {
				for _, p := range all[i] {
					if p.Y < 0 {
						canNormalize = false
						if ds.Dev {
							ds.Warn("charts.area: Normalize requires nonnegative values; drawing raw stacked values")
						}
						break
					}
				}
			}
		}
		normalized = canNormalize
		for _, i := range visible {
			n := len(all[i])
			if len(run) < n {
				run = append(run, make([]float64, n-len(run))...)
			}
			low := slices.Clone(run[:n])
			top := make([]float64, n)
			for j := range top {
				v := all[i][j].Y
				if all[i][j].index < 0 {
					v = 0
				}
				if canNormalize {
					total := v
					for _, k := range visible {
						if k != i && j < len(all[k]) && all[k][j].index >= 0 {
							total += all[k][j].Y
						}
					}
					share := 0.0
					if total > 0 {
						share = v / total
					}
					if total > 0 {
						shares[[2]int{i, all[i][j].index}] = share
					}
					v = share
				}
				run[j] += v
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
	if slices.ContainsFunc(visible, func(i int) bool { return x.fillOf(i).on }) {
		ylo, yhi = math.Min(ylo, 0), math.Max(yhi, 0)
		if normalized {
			ylo, yhi = 0, 1
		}
	}
	for _, a := range x.annotations {
		if a.Axis == AxisY && finite(a.At) && finite(a.To) {
			lo, hi := a.span()
			ylo, yhi = math.Min(ylo, lo), math.Max(yhi, hi)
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
	axisY := x.fmtY
	if axisY == nil {
		axisY = e.tickFormatter(ystep)
	}
	labels := make([]string, len(yTicks))
	for i, v := range yTicks {
		labels[i] = axisY(v)
	}
	c.margins(labels, e.tx(x.yTitle), e.tx(x.xTitle), m.h)
	sy := linear{nlo, nhi, c.b, c.t}
	// Inline labels keep room at the end of the lines. They need every series
	// shown, because without a legend nothing could bring one back.
	var ends []endLabel
	if x.inline && !slices.Contains(e.hidden, true) {
		ends = endLabels(m.legend, all, visible, yAt, fy, sy)
		if room, ok := inlineRoom(ends, e.w, c.b-c.t); ok {
			m.inline = true
			if e.rtl {
				c.l += room
			} else {
				c.r -= room
			}
		}
	}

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
	axisX := x.fmtX
	if axisX == nil {
		if x.xscale == XTime {
			axisX = func(v float64) string { return e.timeLabel(v, xstep) }
		} else {
			axisX = e.tickFormatter(xstep)
		}
	}

	c.valueAxis(yTicks, sy, axisY, e.tx(x.yTitle), true)
	c.numberAxis(xTicks, sx, axisX, e.tx(x.xTitle), x.kind == xyScatter)
	refs := c.annotations(x.annotations, &sx, &sy, e)
	m.plot = [4]float64{c.l, c.t, c.r, c.b}

	base := sy.at(math.Max(math.Min(0, nhi), nlo))
	var marks []placedMark
	var lines [][]pt
	for _, i := range visible {
		pts := all[i]
		px := make([]pt, len(pts))
		for j, p := range pts {
			px[j] = pt{c.fx(sx.at(p.X)), sy.at(yAt(i, j))}
		}
		slot := m.legend[i].slot
		fill := x.fillOf(i)
		g := []h.Item{chSeries.Sheet(), seriesAttr(slot)}
		if x.kind == xyArea && (x.fill == FillSubtle || x.fill == FillStrong) {
			g = append(g, at("data-fill", strconv.Itoa(int(x.fill))))
		}
		if x.kind == xyLine && i < len(x.lineStyles) {
			g = []h.Item{chSeries.Sheet()}
			g = append(g, styleSeriesAttr(x.lineStyles[i], slot)...)
		}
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
			g = append(g, fill.nodes(f0(e), i, slot, d, px, low, base)...)
			g = append(g, h.Path(chLine.Sheet(), at("d", linePath(px, x.curve))))
		case xyLine:
			if fill.on {
				g = append(g, fill.nodes(f0(e), i, slot, x.underLine(c, data[i], px, sx, sy, base), px, nil, base)...)
			}
			if x.gapPolicy == GapBreak {
				for _, segment := range lineSegments(data[i]) {
					sp := make([]pt, 0, len(segment))
					for _, p := range segment {
						sp = append(sp, pt{c.fx(sx.at(p.X)), sy.at(p.Y)})
					}
					if len(sp) > 0 {
						lineAttrs := []h.Item{at("d", linePath(sp, x.curve))}
						if i < len(x.lineStyles) {
							lineAttrs = append(lineAttrs, styleLineAttrs(x.lineStyles[i])...)
						}
						g = append(g, h.Path(append([]h.Item{chLine.Sheet()}, lineAttrs...)...))
					}
				}
			} else {
				lineAttrs := []h.Item{at("d", linePath(px, x.curve))}
				if i < len(x.lineStyles) {
					lineAttrs = append(lineAttrs, styleLineAttrs(x.lineStyles[i])...)
				}
				g = append(g, h.Path(append([]h.Item{chLine.Sheet()}, lineAttrs...)...))
			}
		}
		if len(px) <= 80 || x.markers || x.kind == xyScatter || x.kind == xyLine && x.gapPolicy == GapBreak {
			shown := strconv.FormatBool(len(px) == 1 || x.markers || x.kind == xyScatter || x.kind == xyLine && x.gapPolicy == GapBreak)
			for j, q := range px {
				if pts[j].index < 0 {
					continue
				}
				radius := mt.point * 1.2
				style := x.markerStylesAt(i)
				if i < len(weights) && pts[j].index < len(weights[i]) {
					radius = markerRadius(weights[i][pts[j].index], style, radius)
				}
				g = append(g, h.Path(chMark.Sheet(), at("data-on", shown), at("d", markerStylePath(i, style.Shape, q.x, q.y, radius))))
			}
		}
		c.add(h.G(g...))
		marks = append(marks, placeMarks(e, c, data[i], slot, pts, px)...)
		if x.kind != xyScatter {
			lines = append(lines, flatten(px, x.curve))
		}

		row := make([]cell, 0, len(pts))
		name := m.legend[i].name
		for j, p := range pts {
			if p.index < 0 {
				continue
			}
			y := yAt(i, j)
			head, val := fx(p.X), fy(p.Y)
			if x.kind == xyScatter {
				head = fx(p.X) + ", " + val
				val = fy(p.Y)
			}
			if share, ok := shares[[2]int{i, p.index}]; ok {
				val += " (" + strconv.FormatFloat(share*100, 'f', 0, 64) + "%)"
			}
			weight, hasWeight := 0.0, false
			if i < len(weights) && p.index < len(weights[i]) {
				weight, hasWeight = weights[i][p.index], true
				if finite(weight) && weight > 0 {
					weightTitle := e.msg("ch.weight")
					if !x.weightTitle.Zero() {
						weightTitle = e.tx(x.weightTitle)
					}
					val += " (" + weightTitle + ": " + e.value(weight) + ")"
				}
			}
			val = e.marked(data[i], p.index, val)
			row = append(row, cell{x: px[j].x, y: sy.at(y), head: head, line: name + ": " + val, say: e.say(head, name, val), series: i, index: p.index, seriesKey: data[i].Key, valid: true, val: p.Y, xval: p.X, weight: weight, hasWeight: hasWeight})
		}
		m.grid = append(m.grid, row)
	}
	c.add(refs...)
	c.add(markNodes(e, c, marks, lines)...)
	if m.inline {
		c.add(inlineNodes(c, ends)...)
	}
	m.body = c.body
	if x.kind == xyScatter && weights != nil {
		label := e.msg("ch.weight")
		if !x.weightTitle.Zero() {
			label = e.tx(x.weightTitle)
		}
		keyY := m.h - mt.tick - mt.tight
		keyX := m.w - mt.pad*7
		items := []h.Item{chTick.Sheet(), txt(chTick.Sheet(), keyX, keyY, "start", label)}
		for j, weight := range []float64{1, 4, 9} {
			r := markerRadius(weight, MarkerStyle{}, mt.point*1.2)
			cx := keyX + mt.tickX*float64(j+1)/2
			items = append(items, h.Path(chMark.Sheet(), at("data-on", "true"), at("d", marker(0, cx, keyY-mt.tick, r))), txt(chTick.Sheet(), cx, keyY-mt.tick*2, "middle", strconv.FormatFloat(weight, 'f', 0, 64)))
		}
		m.body = append(m.body, h.G(items...))
	}
	if len(shares) > 0 {
		x.decorateTable(e, &m.table, data, func(i, index int, text string) string {
			if share, ok := shares[[2]int{i, index}]; ok {
				text += " (" + strconv.FormatFloat(share*100, 'f', 0, 64) + "%)"
			}
			return text
		})
	}
	x.markTable(e, &m.table, data)
	return m
}

// underLine is the path of the area under a line, in one piece for each run of
// readings when the gaps are left open.
func (x *xyChart) underLine(c *cart, s Series, px []pt, sx, sy linear, base float64) string {
	if x.gapPolicy != GapBreak {
		return areaPath(px, x.curve, base, nil)
	}
	d := ""
	for _, segment := range lineSegments(s) {
		run := make([]pt, len(segment))
		for j, p := range segment {
			run[j] = pt{c.fx(sx.at(p.X)), sy.at(p.Y)}
		}
		d += areaPath(run, x.curve, base, nil)
	}
	return d
}

// markTable adds the labels of the marks to their cells.
func (x *xyChart) markTable(e *env, table *tableData, data []Series) {
	if slices.ContainsFunc(data, func(s Series) bool { return len(s.Marks) > 0 }) {
		x.decorateTable(e, table, data, func(i, index int, text string) string { return e.marked(data[i], index, text) })
	}
}

func sharedX(all [][]indexedPoint, visible []int) bool {
	if len(visible) < 2 {
		return true
	}
	first := all[visible[0]]
	for _, i := range visible[1:] {
		pts := all[i]
		if len(pts) != len(first) {
			return false
		}
		for j := range first {
			if pts[j].X != first[j].X {
				return false
			}
		}
	}
	return true
}

func unionPoints(all [][]indexedPoint, visible []int) (map[int][]indexedPoint, bool) {
	var xs []float64
	for _, i := range visible {
		for _, p := range all[i] {
			xs = append(xs, p.X)
		}
	}
	slices.Sort(xs)
	xs = slices.Compact(xs)
	out := make(map[int][]indexedPoint, len(visible))
	for _, i := range visible {
		values := make(map[float64]indexedPoint, len(all[i]))
		for _, p := range all[i] {
			if _, exists := values[p.X]; exists {
				return nil, false
			}
			values[p.X] = p
		}
		aligned := make([]indexedPoint, len(xs))
		for j, xv := range xs {
			if p, ok := values[xv]; ok {
				aligned[j] = p
			} else {
				aligned[j] = indexedPoint{Point: Point{X: xv}, index: -1}
			}
		}
		out[i] = aligned
	}
	return out, true
}

// decorateTable rewrites the value cell of every point: write gets the source
// series, the source index and the text so far.
func (x *xyChart) decorateTable(e *env, table *tableData, data []Series, write func(series, index int, text string) string) {
	shared := table.corner == e.msg("ch.axis.x")
	row := 0
	for i, s := range data {
		for j, p := range x.clean(s) {
			// Shared x values make a row for each x, otherwise each point has its own.
			r, column := row, 2
			if shared {
				r, column = j, i+1
			}
			row++
			if r < len(table.rows) && column < len(table.rows[r]) {
				table.rows[r][column] = write(i, p.index, table.rows[r][column])
			}
		}
	}
	table.seal()
}

// stylePalettes is the palette each series' line or marker style pins, 0 for
// none. The style of the chart's kind is the one that counts.
func (x *xyChart) stylePalettes(n int) []int {
	out := make([]int, n)
	for i := range out {
		switch {
		case x.kind == xyLine && i < len(x.lineStyles):
			out[i] = x.lineStyles[i].Palette
		case x.kind == xyScatter && i < len(x.markerStyles):
			out[i] = x.markerStyles[i].Palette
		}
	}
	return out
}

func (x *xyChart) markerStylesAt(i int) MarkerStyle {
	if i < len(x.markerStyles) {
		return x.markerStyles[i]
	}
	return MarkerStyle{}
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
func (x *xyChart) table(e *env, data []Series, all [][]indexedPoint, weights [][]float64, fx, fy func(float64) string) tableData {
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
		if x.kind == xyScatter && weights != nil {
			weightTitle := e.msg("ch.weight")
			if !x.weightTitle.Zero() {
				weightTitle = e.tx(x.weightTitle)
			}
			t.head = append(t.head, weightTitle)
		}
		for i, s := range data {
			for _, p := range all[i] {
				row := []string{e.name(s.Name, i), fx(p.X), fy(p.Y)}
				weight := 0.0
				hasWeight := false
				if x.kind == xyScatter && weights != nil {
					w := ""
					if i < len(weights) && p.index < len(weights[i]) && finite(weights[i][p.index]) && weights[i][p.index] > 0 {
						weight, hasWeight = weights[i][p.index], true
						w = e.value(weight)
					}
					row = append(row, w)
				}
				t.rows = append(t.rows, row)
				if x.kind == xyScatter {
					active := cell{head: fx(p.X) + ", " + fy(p.Y), say: e.say(fx(p.X)+", "+fy(p.Y), e.name(s.Name, i), e.marked(s, p.index, fy(p.Y))), series: i, index: p.index, val: p.Y, xval: p.X, weight: weight, hasWeight: hasWeight, seriesKey: s.Key, valid: true}
					cells := make([]cell, len(row)-1)
					for j := range cells {
						cells[j] = active
					}
					t.cells = append(t.cells, cells)
				}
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
	Gaps        GapPolicy
	Styles      []LineStyle // indexed by source series; Fill fills the area under one
	Markers     bool        // always draw a marker on every point
	XTitle      kit.Text
	YTitle      kit.Text
	YDomain     Domain
	Annotations []Annotation
	Legend      LegendPos
	DataToggle  bool // offer the "Show data" switch
	FormatX     func(float64) string
	// FormatXFull formats x in tooltips, announcements and the data table;
	// FormatX keeps the axis. Without it FormatX serves both. With XTime and
	// neither set, the time is left out when every point is at midnight UTC.
	FormatXFull func(float64) string
	FormatY     func(float64) string
	OnActive    func(Active)
	OnToggle    func(series int, visible bool)
}

// Line renders a line chart of one or more series.
func Line(ctx context.Context, o LineOpts) h.Node {
	return xyRender(ctx, o.Common, o.Title, o.Legend, o.DataToggle, o.OnActive, o.OnToggle, o.problems, &xyChart{
		kind: xyLine, series: o.Series, xscale: o.XScale, curve: o.Curve, markers: o.Markers, gapPolicy: o.Gaps, lineStyles: o.Styles, xTitle: o.XTitle, yTitle: o.YTitle,
		yDomain: o.YDomain, annotations: o.Annotations, fmtX: o.FormatX, fmtXFull: o.FormatXFull, fmtY: o.FormatY})
}

// AreaOpts parameterises Area.
type AreaOpts struct {
	kit.Common
	Title          kit.Text
	Series         rx.Getter[[]Series]
	XScale         XScale
	Curve          Curve
	Stacked        bool // add each series to the ones before it (they share x values)
	StackAlignment StackAlignment
	Normalize      bool
	Fill           FillStrength
	FillFade       bool // let the fill fade out towards zero, or towards the foot of a stacked band
	Markers        bool
	XTitle         kit.Text
	YTitle         kit.Text
	YDomain        Domain
	Annotations    []Annotation
	Legend         LegendPos
	DataToggle     bool
	FormatX        func(float64) string
	FormatXFull    func(float64) string // tooltips, announcements and the table; see LineOpts.FormatXFull
	FormatY        func(float64) string
	OnActive       func(Active)
	OnToggle       func(series int, visible bool)
}

// Area renders an area chart: lines filled down to zero, or stacked.
func Area(ctx context.Context, o AreaOpts) h.Node {
	return xyRender(ctx, o.Common, o.Title, o.Legend, o.DataToggle, o.OnActive, o.OnToggle, o.problems, &xyChart{
		kind: xyArea, series: o.Series, xscale: o.XScale, curve: o.Curve, markers: o.Markers, stacked: o.Stacked || o.Normalize, stackAlign: o.StackAlignment, normalize: o.Normalize, fill: o.Fill, fillFade: o.FillFade, xTitle: o.XTitle, yTitle: o.YTitle,
		yDomain: o.YDomain, annotations: o.Annotations, fmtX: o.FormatX, fmtXFull: o.FormatXFull, fmtY: o.FormatY})
}

// ScatterOpts parameterises Scatter.
type ScatterOpts struct {
	kit.Common
	Title        kit.Text
	Series       rx.Getter[[]Series]
	Weights      rx.Getter[[][]float64]
	WeightTitle  kit.Text
	MarkerStyles []MarkerStyle
	XScale       XScale
	XTitle       kit.Text
	YTitle       kit.Text
	YDomain      Domain
	Annotations  []Annotation
	Legend       LegendPos
	DataToggle   bool
	FormatX      func(float64) string
	FormatXFull  func(float64) string // tooltips, announcements and the table; see LineOpts.FormatXFull
	FormatY      func(float64) string
	OnActive     func(Active)
	OnToggle     func(series int, visible bool)
	OnPoint      func(ScatterPoint)
}

// Scatter renders points on two numeric axes. Each series has its own marker
// shape, so the series differ without colour.
func Scatter(ctx context.Context, o ScatterOpts) h.Node {
	return xyRender(ctx, o.Common, o.Title, o.Legend, o.DataToggle, o.OnActive, o.OnToggle, o.problems, &xyChart{
		kind: xyScatter, series: o.Series, xscale: o.XScale, weights: o.Weights, weightTitle: o.WeightTitle, markerStyles: o.MarkerStyles, onPoint: o.OnPoint, xTitle: o.XTitle, yTitle: o.YTitle,
		yDomain: o.YDomain, annotations: o.Annotations, fmtX: o.FormatX, fmtXFull: o.FormatXFull, fmtY: o.FormatY})
}

func xyRender(ctx context.Context, c kit.Common, title kit.Text, legend LegendPos, toggle bool, onActive func(Active), onToggle func(int, bool), problems func() []string, x *xyChart) h.Node {
	if ds.Dev {
		warn(x.kind.name(), c, problems())
	}
	if x.series == nil {
		x.series = rx.Const[[]Series](nil)
	}
	x.inline = legend == LegendInline && x.kind != xyScatter
	return render(ctx, frameSpec{kind: x.kind.name(), c: c, title: title, legend: legend, inline: x.inline, toggle: toggle, boxy: x.kind == xyArea,
		build: x.build, onActive: onActive, onToggle: onToggle, onPoint: x.onPoint})
}
