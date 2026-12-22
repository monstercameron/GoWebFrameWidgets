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

func init() {
	kit.Fallback("ch.kind.combo", func(locale string) map[string]string { return ComboWaterfallCatalog(locale) })
	kit.Fallback("ch.kind.waterfall", func(locale string) map[string]string { return ComboWaterfallCatalog(locale) })
	kit.Fallback("ch.waterfall.", func(locale string) map[string]string { return ComboWaterfallCatalog(locale) })
}

// ComboLayerKind selects how a Combo series is drawn.
type ComboLayerKind uint8

const (
	// ComboLine joins observations with a line.
	ComboLine ComboLayerKind = iota
	// ComboArea fills between observations and zero.
	ComboArea
	// ComboBar draws a signed bar at each observation.
	ComboBar
	// ComboTick draws a short signed event mark at each observation.
	ComboTick
)

// ComboPlacement selects whether bars and ticks share the value panel or use
// a band below the line and area panel.
type ComboPlacement uint8

const (
	// ComboOverlay puts all layers on the same plot and value scale.
	ComboOverlay ComboPlacement = iota
	// ComboStackedPanel reserves a lower panel for bars and ticks.
	ComboStackedPanel
)

// ComboAxis selects a series' value scale.
type ComboAxis uint8

const (
	// ComboPrimary uses the left value scale.
	ComboPrimary ComboAxis = iota
	// ComboSecondary uses the optional right value scale.
	ComboSecondary
)

// ComboSeries is a keyed line, area, bar or tick layer on the shared x scale.
// Missing x values are gaps; two series may have observations at the same x.
type ComboSeries struct {
	Key    string
	Name   kit.Text
	Kind   ComboLayerKind
	Axis   ComboAxis
	Points []Point
}

// ComboOpts parameterises Combo.
type ComboOpts struct {
	kit.Common
	Title            kit.Text
	Series           rx.Getter[[]ComboSeries]
	XScale           XScale
	Placement        ComboPlacement
	Curve            Curve
	XTitle           kit.Text
	YTitle           kit.Text
	YDomain          Domain
	SecondaryYTitle  kit.Text
	SecondaryYDomain Domain
	Annotations      []Annotation
	Legend           LegendPos
	DataToggle       bool
	FormatX          func(float64) string
	FormatXFull      func(float64) string // tooltips, announcements and the table; FormatX keeps the axis
	FormatY          func(float64) string
	FormatSecondaryY func(float64) string
	OnActive         func(Active)
	OnActivate       func(Active)
	OnToggle         func(series int, visible bool)
}

// Combo renders time or number aligned line, area, bar and tick layers. It
// keeps missing observations as gaps while preserving same-time events.
func Combo(ctx context.Context, o ComboOpts) h.Node {
	if ds.Dev {
		warn("Combo", o.Common, o.problems())
	}
	return render(ctx, frameSpec{kind: "combo", c: o.Common, title: o.Title, legend: o.Legend, toggle: o.DataToggle,
		boxy: true, build: o.build, onActive: o.OnActive, onActivate: o.OnActivate, onToggle: o.OnToggle})
}

type comboPoint struct {
	Point
	index int
}

func (o ComboOpts) build(e *env) *model {
	var data []ComboSeries
	if o.Series != nil {
		data = o.Series(e.t)
	}
	// The shared time axis includes hidden layers so toggling a series
	// never moves the other layers horizontally.
	xlo, xhi := math.Inf(1), math.Inf(-1)
	points := make([][]comboPoint, len(data))
	m := &model{w: e.w, h: e.height(), cross: true, flip: e.rtl, hatch: true, near: 'x'}
	visible := make([]int, 0, len(data))
	keys := make([]string, len(data))
	for i, s := range data {
		keys[i] = s.Key
	}
	slots := e.seriesSlots(keys, nil)
	for i, s := range data {
		for j, p := range s.Points {
			if finite(p.X) && finite(p.Y) {
				xlo, xhi = math.Min(xlo, p.X), math.Max(xhi, p.X)
				points[i] = append(points[i], comboPoint{Point: p, index: j})
			}
		}
		slices.SortStableFunc(points[i], func(a, b comboPoint) int {
			if a.X < b.X {
				return -1
			}
			if a.X > b.X {
				return 1
			}
			return 0
		})
		name := e.name(s.Name, i)
		m.legend = append(m.legend, legendItem{name: name, key: seriesIdentity(s.Key, name, i), stable: s.Key != "", drawable: len(points[i]) > 0, slot: slots[i]})
		if len(points[i]) > 0 && !e.hiddenAt(i) {
			visible = append(visible, i)
		}
	}
	fy := o.FormatY
	if fy == nil {
		fy = e.value
	}
	var xs []float64
	for _, pts := range points {
		for _, p := range pts {
			xs = append(xs, p.X)
		}
	}
	fx := e.fullX(o.FormatXFull, o.FormatX, o.XScale == XTime, xs)
	fs := o.FormatSecondaryY
	if fs == nil {
		fs = fy
	}
	m.table = comboTable(e, data, points, fx, fy, fs)
	if len(visible) == 0 {
		m.empty = true
		c := newCart(e, m.h)
		c.emptyNote(m.w, m.h, e.msg("ch.empty"))
		m.body = c.body
		return m
	}
	ylo, yhi := math.Inf(1), math.Inf(-1)
	sylo, syhi := math.Inf(1), math.Inf(-1)
	for _, i := range visible {
		for _, p := range points[i] {
			if data[i].Axis == ComboSecondary {
				sylo, syhi = math.Min(sylo, p.Y), math.Max(syhi, p.Y)
			} else {
				ylo, yhi = math.Min(ylo, p.Y), math.Max(yhi, p.Y)
			}
		}
	}
	if o.YDomain.set() {
		ylo, yhi = o.YDomain.Min, o.YDomain.Max
	}
	if !finite(ylo) {
		ylo, yhi = 0, 1
	}
	if !finite(sylo) {
		sylo, syhi = ylo, yhi
	}
	if o.SecondaryYDomain.set() {
		sylo, syhi = o.SecondaryYDomain.Min, o.SecondaryYDomain.Max
	}
	if xlo == xhi {
		xlo--
		xhi++
	}
	if o.XScale == XTime && xhi-xlo < day {
		xlo -= day / 2
		xhi += day / 2
	}
	if ylo == yhi {
		yhi = ylo + 1
	}
	if hasComboBars(data, visible) {
		ylo, yhi = math.Min(ylo, 0), math.Max(yhi, 0)
	}
	count := max(2, int((m.h-mt.pad*3)/mt.tickY))
	yTicks, nlo, nhi, ystep := niceExtent(ylo, yhi, count)
	if o.YDomain.set() {
		nlo, nhi = o.YDomain.Min, o.YDomain.Max
		yTicks, ystep = ticksWithin(nlo, nhi, count)
	}
	fyAxis := fy
	if o.FormatY == nil {
		fyAxis = e.tickFormatter(ystep)
	}
	c := newCart(e, m.h)
	c.margins(axisLabels(yTicks, fyAxis), e.tx(o.YTitle), e.tx(o.XTitle), m.h)
	sy := linear{nlo, nhi, c.b, c.t}
	secondaryY := sy
	if hasSecondaryCombo(data, visible) {
		secTicks, secLo, secHi, secStep := niceExtent(sylo, syhi, count)
		if o.SecondaryYDomain.set() {
			secLo, secHi = sylo, syhi
			secTicks, secStep = ticksWithin(secLo, secHi, count)
		}
		secFormat := o.FormatSecondaryY
		if secFormat == nil {
			secFormat = e.tickFormatter(secStep)
		}
		wide := 0.0
		for _, v := range secTicks {
			wide = math.Max(wide, textW(secFormat(v), mt.tick))
		}
		side := wide + tickLen() + mt.gap
		if e.rtl {
			c.l += side
		} else {
			c.r -= side
		}
		secondaryY = linear{secLo, secHi, c.b, c.t}
		axisX, anchor, dir := c.r, "start", 1.0
		if e.rtl {
			axisX, anchor, dir = c.l, "end", -1
		}
		for _, v := range secTicks {
			y := secondaryY.at(v)
			c.add(mLine(st(chAxis.Sheet()), atf("x1", axisX), atf("x2", axisX+dir*tickLen()), atf("y1", y), atf("y2", y)), txt(st(chTick.Sheet()), axisX+dir*(tickLen()+mt.tight), y, anchor, secFormat(v)))
		}
		if title := e.tx(o.SecondaryYTitle); title != "" {
			c.add(txt(st(chAxisTx.Sheet()), axisX, c.t-mt.tight, anchor, title))
		}
	}
	xTicks, xstep := ticksWithin(xlo, xhi, max(2, int((c.r-c.l)/mt.tickX)))
	if o.XScale == XTime {
		xTicks, xstep = timeTicks(xlo, xhi, max(2, int((c.r-c.l)/mt.tickX)))
	}
	sx := linear{xlo, xhi, c.l, c.r}
	fxAxis := o.FormatX
	if fxAxis == nil {
		if o.XScale == XTime {
			fxAxis = func(v float64) string { return e.timeLabel(v, xstep) }
		} else {
			fxAxis = e.tickFormatter(xstep)
		}
	}
	c.valueAxis(yTicks, sy, fyAxis, e.tx(o.YTitle), true)
	c.numberAxis(xTicks, sx, fxAxis, e.tx(o.XTitle), false)
	c.add(c.annotations(o.Annotations, &sx, &sy, e)...)
	if o.Placement == ComboStackedPanel {
		panelY := c.t + (c.b-c.t)*0.68
		c.add(mLine(st(chGrid.Sheet()), atf("x1", c.l), atf("x2", c.r), atf("y1", panelY), atf("y2", panelY)))
	}
	m.plot = [4]float64{c.l, c.t, c.r, c.b}
	for _, i := range visible {
		s := data[i]
		row := make([]cell, 0, len(points[i]))
		name := m.legend[i].name
		slot := m.legend[i].slot
		series := mGroup(st(chSeries.Sheet()), seriesAttr(slot), datumKey(s.Key, i), moving)
		seriesY := sy
		if s.Axis == ComboSecondary {
			seriesY = secondaryY
		}
		if o.Placement == ComboStackedPanel && (s.Kind == ComboBar || s.Kind == ComboTick) {
			seriesY = linear{math.Min(0, ylo), math.Max(0, yhi), c.b, c.t + (c.b-c.t)*0.68}
		}
		px := make([]pt, len(points[i]))
		for j, p := range points[i] {
			px[j] = pt{c.fx(sx.at(p.X)), seriesY.at(p.Y)}
		}
		switch s.Kind {
		case ComboArea:
			d := areaPath(px, o.Curve, seriesY.at(0), nil)
			series.put(mPath(st(chArea.Sheet()), at("d", d)), mPath(st(chHatch.Sheet()), at("d", d), at("fill", "url(#"+hatchID(e.id, slot)+")")), mPath(st(chLine.Sheet()), at("d", linePath(px, o.Curve))))
		case ComboLine:
			series.put(mPath(st(chLine.Sheet()), at("d", linePath(px, o.Curve))))
		case ComboBar, ComboTick:
			base := seriesY.at(0)
			bw := math.Max(mt.gap, (c.r-c.l)/float64(max(len(points[i]), 1))*0.6)
			for j := range points[i] {
				x := px[j].x - bw/2
				y := math.Min(px[j].y, base)
				hh := math.Abs(base - px[j].y)
				if s.Kind == ComboTick {
					x = px[j].x - mt.gap/2
					bw = mt.gap
					y = px[j].y - mt.tick/2
					hh = mt.tick
				}
				series.put(mRect(st(chSolid.Sheet()), indexKey("i", points[i][j].index), atf("x", x), atf("y", y), atf("width", bw), atf("height", math.Max(hh, mt.tight))))
			}
		}
		if s.Kind == ComboLine || s.Kind == ComboArea {
			for j, p := range px {
				series.put(mPath(st(chMark.Sheet()), indexKey("i", points[i][j].index), at("data-on", "true"), at("d", marker(i, p.x, p.y, mt.point))))
			}
		}
		c.add(series)
		for j, p := range points[i] {
			value, xText := fy(p.Y), fx(p.X)
			row = append(row, cell{x: px[j].x, y: px[j].y, head: xText, line: name + ": " + value, say: e.say(xText, name, value), series: i, index: p.index, seriesKey: s.Key, valid: true, val: p.Y, xval: p.X})
		}
		m.grid = append(m.grid, row)
	}
	m.desc = e.msg("ch.auto.series", "kind", e.msg("ch.kind.combo"), "series", strconv.Itoa(len(visible)), "n", strconv.Itoa(comboCount(points, visible)), "min", fy(ylo), "max", fy(yhi)) + e.describeRefs(o.Annotations, fx, fy)
	m.body = c.body
	return m
}

func comboCount(points [][]comboPoint, visible []int) int {
	n := 0
	for _, i := range visible {
		n += len(points[i])
	}
	return n
}
func hasComboBars(data []ComboSeries, visible []int) bool {
	for _, i := range visible {
		if data[i].Kind == ComboBar || data[i].Kind == ComboTick || data[i].Kind == ComboArea {
			return true
		}
	}
	return false
}

func hasSecondaryCombo(data []ComboSeries, visible []int) bool {
	for _, i := range visible {
		if data[i].Axis == ComboSecondary {
			return true
		}
	}
	return false
}

func comboTable(e *env, data []ComboSeries, points [][]comboPoint, fx, fy, fs func(float64) string) tableData {
	xs := make([]float64, 0)
	for _, row := range points {
		for _, p := range row {
			xs = append(xs, p.X)
		}
	}
	slices.Sort(xs)
	aligned := make([]float64, 0, len(xs))
	for first := 0; first < len(xs); {
		last := first + 1
		for last < len(xs) && xs[last] == xs[first] {
			last++
		}
		maxCount := 1
		for _, series := range points {
			count := 0
			for _, p := range series {
				if p.X == xs[first] {
					count++
				}
			}
			maxCount = max(maxCount, count)
		}
		for range maxCount {
			aligned = append(aligned, xs[first])
		}
		first = last
	}
	xs = aligned
	t := tableData{corner: e.msg("ch.axis.x")}
	for i, s := range data {
		t.head = append(t.head, e.name(s.Name, i))
	}
	seen := make(map[float64]int)
	for _, x := range xs {
		occurrence := seen[x]
		seen[x]++
		row := []string{fx(x)}
		cells := make([]cell, 0, len(data))
		for i := range data {
			found := false
			at := 0
			for _, p := range points[i] {
				if p.X == x {
					if at != occurrence {
						at++
						continue
					}
					format := fy
					if data[i].Axis == ComboSecondary {
						format = fs
					}
					row = append(row, format(p.Y))
					cells = append(cells, cell{head: fx(x), line: e.name(data[i].Name, i) + ": " + format(p.Y), say: e.say(fx(x), e.name(data[i].Name, i), format(p.Y)), series: i, index: p.index, seriesKey: data[i].Key, val: p.Y, xval: x, valid: true})
					found = true
					break
				}
			}
			if !found {
				row = append(row, e.msg("ch.heat.missing"))
				cells = append(cells, cell{})
			}
		}
		t.rows = append(t.rows, row)
		t.cells = append(t.cells, cells)
	}
	return t
}

// WaterfallKind selects how a Waterfall step affects its running balance.
type WaterfallKind uint8

const (
	// WaterfallDelta adds Value to the known running balance.
	WaterfallDelta WaterfallKind = iota
	// WaterfallSubtotal draws the current balance without changing it.
	WaterfallSubtotal
	// WaterfallReset sets the balance to Value and restores known state.
	WaterfallReset
	// WaterfallMissing records an unknown valuation and makes the balance unknown.
	WaterfallMissing
)

// WaterfallStep is a labelled change, subtotal, reset or missing valuation.
type WaterfallStep struct {
	Key   string
	Label kit.Text
	Value float64
	Kind  WaterfallKind
}

// WaterfallOpts parameterises Waterfall.
type WaterfallOpts struct {
	kit.Common
	Title        kit.Text
	Opening      float64
	OpeningLabel kit.Text
	Steps        rx.Getter[[]WaterfallStep]
	ClosingLabel kit.Text
	Legend       LegendPos
	DataToggle   bool
	FormatValue  func(float64) string
	OnActive     func(Active)
	OnActivate   func(Active)
}

type waterfallSegment struct {
	start, end float64
	known      bool
	kind       WaterfallKind
	value      float64
}

// Waterfall renders signed deltas between opening and closing balances.
// Missing valuations break continuity until a reset establishes a new total.
func Waterfall(ctx context.Context, o WaterfallOpts) h.Node {
	if ds.Dev {
		warn("Waterfall", o.Common, o.problems())
	}
	return render(ctx, frameSpec{kind: "waterfall", c: o.Common, title: o.Title, legend: o.Legend, toggle: o.DataToggle, boxy: true,
		build: o.build, onActive: o.OnActive, onActivate: o.OnActivate})
}

func waterfallSegments(opening float64, steps []WaterfallStep) ([]waterfallSegment, float64, bool) {
	segments := make([]waterfallSegment, 0, len(steps))
	run, known := opening, finite(opening)
	for _, s := range steps {
		seg := waterfallSegment{kind: s.Kind, value: s.Value, known: known}
		switch s.Kind {
		case WaterfallDelta:
			if known && finite(s.Value) {
				seg.start = run
				end := run + s.Value
				if finite(end) {
					run, seg.end = end, end
				} else {
					known, seg.known = false, false
				}
			} else {
				known = false
				seg.known = false
			}
		case WaterfallSubtotal:
			if known {
				seg.start = 0
				seg.end = run
			} else {
				seg.known = false
			}
		case WaterfallReset:
			if finite(s.Value) {
				seg.start = 0
				seg.end = s.Value
				run = s.Value
				known = true
				seg.known = true
			} else {
				known = false
				seg.known = false
			}
		case WaterfallMissing:
			known = false
			seg.known = false
		default:
			known = false
			seg.known = false
		}
		segments = append(segments, seg)
	}
	return segments, run, known
}

func (o WaterfallOpts) build(e *env) *model {
	var steps []WaterfallStep
	if o.Steps != nil {
		steps = o.Steps(e.t)
	}
	fv := o.FormatValue
	if fv == nil {
		fv = e.value
	}
	labels := make([]string, 0, len(steps)+2)
	labels = append(labels, waterfallLabel(e, o.OpeningLabel, "Opening"))
	for i, s := range steps {
		labels = append(labels, e.name(s.Label, i))
	}
	closeLabel := waterfallLabel(e, o.ClosingLabel, "Closing")
	labels = append(labels, closeLabel)
	segs, final, finalKnown := waterfallSegments(o.Opening, steps)
	lo, hi := math.Min(0, o.Opening), math.Max(0, o.Opening)
	for _, s := range segs {
		if s.known {
			lo = math.Min(lo, math.Min(s.start, s.end))
			hi = math.Max(hi, math.Max(s.start, s.end))
		}
	}
	if finalKnown {
		lo = math.Min(lo, final)
		hi = math.Max(hi, final)
	}
	if hi == lo {
		hi = lo + 1
	}
	m := &model{w: e.w, h: e.height(), flip: e.rtl, vkeys: false, near: 'x'}
	c := newCart(e, m.h)
	yt, _, _, ystep := niceExtent(lo, hi, max(2, int((m.h-mt.pad*3)/mt.tickY)))
	fAxis := e.tickFormatter(ystep)
	c.margins(axisLabels(yt, fAxis), "", "", m.h)
	sy := linear{lo, hi, c.b, c.t}
	c.valueAxis(yt, sy, fAxis, "", true)
	band := newBand(len(labels), c.l, c.r, mt.barGap, mt.barGap/2)
	c.bandAxis(labels, band, "")
	rows := make([][]string, 0, len(labels))
	activeCells := make([]cell, 0, len(labels))
	grid := make([]cell, 0, len(labels))
	add := func(i int, start, end float64, known bool, kind WaterfallKind, source int, key string) {
		if !known {
			rows = append(rows, []string{labels[i], e.msg("ch.heat.missing"), "", e.msg("ch.heat.missing")})
			activeCells = append(activeCells, cell{})
			grid = append(grid, cell{})
			return
		}
		x, w := band.start(i), band.width()
		if e.rtl {
			x = c.fx(x + w)
		} else {
			x = c.fx(x)
		}
		y0, y1 := sy.at(start), sy.at(end)
		y := math.Min(y0, y1)
		hh := math.Max(math.Abs(y1-y0), mt.tight)
		style := chSeries.Sheet()
		styleIdx := 1
		if kind == WaterfallReset {
			styleIdx = 2
		}
		if kind == WaterfallSubtotal {
			styleIdx = 3
		}
		c.add(mGroup(st(style), at("data-s", strconv.Itoa(styleIdx)), datumKey(key, i), moving, mRect(st(chSolid.Sheet()), atf("x", x), atf("y", y), atf("width", w), atf("height", hh))))
		value := end - start
		if kind == WaterfallSubtotal {
			value = end
		}
		if kind == WaterfallReset {
			value = end
		}
		label := fv(value)
		name := labels[i]
		active := cell{x: c.fx(band.center(i)), y: (y0 + y1) / 2, hl: rectPath(x, y, w, hh), head: name, line: label, say: e.say(name, "Balance", label), index: source, key: key, valid: true, val: value}
		startText, changeText, endText := "", "", ""
		switch kind {
		case WaterfallDelta:
			startText, changeText, endText = fv(start), signedWaterfall(value, fv), fv(end)
		case WaterfallSubtotal:
			endText = fv(end)
		case WaterfallReset:
			endText = fv(end)
		}
		rows = append(rows, []string{name, startText, changeText, endText})
		activeCells = append(activeCells, active)
		grid = append(grid, active)
	}
	add(0, 0, o.Opening, finite(o.Opening), WaterfallReset, -1, "")
	for i, s := range steps {
		previousKnown, previous := finite(o.Opening), o.Opening
		if i > 0 {
			previousKnown, previous = segs[i-1].known, segs[i-1].end
		}
		if previousKnown && segs[i].known && s.Kind == WaterfallDelta {
			y := sy.at(previous)
			x0, x1 := c.fx(band.center(i)), c.fx(band.center(i+1))
			c.add(mLine(st(chRef.Sheet()), datumKey(s.Key, i+1), moving, atf("x1", x0), atf("x2", x1), atf("y1", y), atf("y2", y)))
		}
		add(i+1, segs[i].start, segs[i].end, segs[i].known, s.Kind, i, s.Key)
	}
	add(len(labels)-1, 0, final, finalKnown, WaterfallReset, len(steps), "")
	t := tableData{corner: e.msg("ch.category"), head: []string{e.msg("ch.waterfall.start"), e.msg("ch.waterfall.change"), e.msg("ch.waterfall.end")}, rows: rows, cells: make([][]cell, 0, len(labels))}
	for i, active := range activeCells {
		rowCells := []cell{{}, {}, {}}
		if active.valid {
			rowCells[2] = active
			if i > 0 && i <= len(steps) && steps[i-1].Kind == WaterfallDelta {
				rowCells[0] = cell{valid: true, val: segs[i-1].start}
				rowCells[1] = cell{valid: true, val: segs[i-1].value}
			}
		}
		t.cells = append(t.cells, rowCells)
	}
	m.table = t
	m.grid = [][]cell{grid}
	m.desc = e.msg("ch.waterfall.desc", "opening", labels[0]+" "+fv(o.Opening), "steps", strconv.Itoa(len(steps)))
	if finalKnown {
		m.desc += ", " + closeLabel + " " + fv(final)
	} else {
		m.desc += ", " + closeLabel + " " + e.msg("ch.heat.missing")
	}
	m.plot = [4]float64{c.l, c.t, c.r, c.b}
	m.body = c.body
	return m
}

// ComboWaterfallCatalog returns translated messages used by Combo and Waterfall.
// Merge it with Catalog(locale) when an application includes these chart types.
func ComboWaterfallCatalog(locale string) map[string]string {
	switch locale {
	case "es":
		return map[string]string{"ch.kind.combo": "gráfico combinado", "ch.kind.waterfall": "gráfico de cascada", "ch.waterfall.start": "Saldo inicial", "ch.waterfall.change": "Cambio", "ch.waterfall.end": "Saldo final", "ch.waterfall.desc": "Saldo inicial {opening}; {steps} pasos"}
	case "ar":
		return map[string]string{"ch.kind.combo": "مخطط مركب", "ch.kind.waterfall": "مخطط شلالي", "ch.waterfall.start": "الرصيد الابتدائي", "ch.waterfall.change": "التغيير", "ch.waterfall.end": "الرصيد النهائي", "ch.waterfall.desc": "الرصيد الابتدائي {opening}؛ {steps} خطوات"}
	default:
		return map[string]string{"ch.kind.combo": "combo chart", "ch.kind.waterfall": "waterfall chart", "ch.waterfall.start": "Start balance", "ch.waterfall.change": "Change", "ch.waterfall.end": "End balance", "ch.waterfall.desc": "Opening {opening}; {steps} steps"}
	}
}

func waterfallLabel(e *env, t kit.Text, fallback string) string {
	if t.Zero() {
		return fallback
	}
	return e.tx(t)
}

func signedWaterfall(v float64, format func(float64) string) string {
	if v > 0 {
		return "+" + format(v)
	}
	return format(v)
}

func (o ComboOpts) problems() []string {
	p := common(o.Title, o.Common, o.Legend)
	if o.Series == nil {
		p = append(p, "Series is nil, so there is no data; pass rx.Const(series) or a getter")
	}
	p = append(p, unknownEnum("XScale", int(o.XScale), int(XTime))...)
	p = append(p, unknownEnum("Placement", int(o.Placement), int(ComboStackedPanel))...)
	p = append(p, unknownEnum("Curve", int(o.Curve), int(CurveStep))...)
	p = append(p, domainProblems(o.YDomain)...)
	p = append(p, annotationProblems(o.Annotations, AxisX, AxisY)...)
	p = append(p, domainProblems(o.SecondaryYDomain)...)
	if o.Series != nil {
		for i, s := range o.Series(rx.Untracked()) {
			if s.Kind > ComboTick {
				p = append(p, "Series["+strconv.Itoa(i)+"].Kind is unknown")
			}
			if s.Axis > ComboSecondary {
				p = append(p, "Series["+strconv.Itoa(i)+"].Axis is unknown")
			}
			for _, point := range s.Points {
				if !finite(point.X) || !finite(point.Y) {
					p = append(p, "Series["+strconv.Itoa(i)+"] has an observation that is not a number, which is skipped")
					break
				}
			}
		}
	}
	if o.SecondaryYDomain.set() && o.SecondaryYTitle.Zero() {
		p = append(p, "SecondaryYDomain has no SecondaryYTitle, so readers cannot identify its unit")
	}
	return p
}

func (o WaterfallOpts) problems() []string {
	p := common(o.Title, o.Common, o.Legend)
	if !finite(o.Opening) {
		p = append(p, "Opening is not a number, so the initial balance is unknown")
	}
	if o.Steps == nil {
		p = append(p, "Steps is nil, so there is no data; pass rx.Const(steps) or a getter")
		return p
	}
	for i, s := range o.Steps(rx.Untracked()) {
		if s.Kind > WaterfallMissing {
			p = append(p, "Steps["+strconv.Itoa(i)+"].Kind is unknown")
		}
		if s.Kind != WaterfallMissing && !finite(s.Value) {
			p = append(p, "Steps["+strconv.Itoa(i)+"].Value is not a number")
		}
	}
	return p
}
