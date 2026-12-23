package charts

import (
	"context"
	"maps"
	"math"
	"strconv"
	"strings"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

func init() {
	maps.Copy(messagesEN, map[string]string{"ch.kind.rangeband": "range band chart", "ch.range.center": "center"})
	maps.Copy(messagesES, map[string]string{"ch.kind.rangeband": "gráfico de banda de rango", "ch.range.center": "centro"})
	maps.Copy(messagesAR, map[string]string{"ch.kind.rangeband": "مخطط نطاق القيم", "ch.range.center": "القيمة المركزية"})
}

// RangePoint is one low-to-high interval, optionally with a central estimate.
// A non-finite Low or High marks a missing interval and breaks the band.
type RangePoint struct {
	X, Low, High float64
	Center       float64
	HasCenter    bool
}

// RangeSeries is a named run of uncertainty intervals.
type RangeSeries struct {
	Key    string
	Name   kit.Text
	Points []RangePoint
}

// RangeBandOpts parameterises RangeBand.
type RangeBandOpts struct {
	kit.Common
	Title       kit.Text
	Series      rx.Getter[[]RangeSeries]
	XScale      XScale
	XTitle      kit.Text
	YTitle      kit.Text
	YDomain     Domain
	Legend      LegendPos
	DataToggle  bool
	FormatX     func(float64) string
	FormatXFull func(float64) string // tooltips, announcements and the table; FormatX keeps the axis
	FormatY     func(float64) string
	OnActive    func(Active)
	OnToggle    func(series int, visible bool)
}

// RangeBand renders uncertainty or min/max envelopes and breaks at missing intervals.
func RangeBand(ctx context.Context, o RangeBandOpts) h.Node {
	if ds.Dev {
		warn("RangeBand", o.Common, o.problems())
	}
	return render(ctx, frameSpec{kind: "rangeband", c: o.Common, title: o.Title, legend: o.Legend, toggle: o.DataToggle,
		build: o.build, onActive: o.OnActive, onToggle: o.OnToggle})
}

type rangePoint struct {
	RangePoint
	index int
}

func (o RangeBandOpts) build(e *env) *model {
	var data []RangeSeries
	if o.Series != nil {
		data = o.Series(e.t)
	}
	m := &model{w: e.w, h: e.height(), cross: true, flip: e.rtl, near: 'x', hatch: true}
	cleaned := make([][]rangePoint, len(data))
	visible := make([]int, 0, len(data))
	keys := make([]string, len(data))
	for i, s := range data {
		keys[i] = s.Key
	}
	slots := e.seriesSlots(keys, nil)
	xlo, xhi, ylo, yhi := math.Inf(1), math.Inf(-1), math.Inf(1), math.Inf(-1)
	for i, s := range data {
		for j, p := range s.Points {
			if !finite(p.X) || !finite(p.Low) || !finite(p.High) || p.High < p.Low {
				cleaned[i] = append(cleaned[i], rangePoint{RangePoint: RangePoint{X: p.X, Low: math.NaN(), High: math.NaN()}, index: j})
				continue
			}
			cleaned[i] = append(cleaned[i], rangePoint{RangePoint: p, index: j})
			xlo, xhi = math.Min(xlo, p.X), math.Max(xhi, p.X)
			ylo, yhi = math.Min(ylo, p.Low), math.Max(yhi, p.High)
			if p.HasCenter && finite(p.Center) {
				ylo, yhi = math.Min(ylo, p.Center), math.Max(yhi, p.Center)
			}
		}
		name := e.name(s.Name, i)
		m.legend = append(m.legend, legendItem{name: name, key: seriesIdentity(s.Key, name, i), stable: s.Key != "", drawable: hasRangePoint(cleaned[i]), slot: slots[i]})
		if !e.hiddenAt(i) && hasRangePoint(cleaned[i]) {
			visible = append(visible, i)
		}
	}
	m.table = rangeBandTable(e, data, cleaned, o)
	said := o.FormatY
	if said == nil {
		said = e.value
	}
	m.desc = e.msg("ch.auto.series", "kind", e.msg("ch.kind.rangeband"), "series", strconv.Itoa(len(visible)), "n", strconv.Itoa(maxRangeLen(cleaned)), "min", said(ylo), "max", said(yhi))
	c := newCart(e, m.h)
	if len(visible) == 0 {
		m.empty = true
		c.emptyNote(m.w, m.h, e.msg("ch.empty"))
		m.body = c.body
		return m
	}
	if xhi == xlo {
		span := 1.0
		if o.XScale == XTime {
			span = day / 2
		}
		xlo, xhi = xlo-span, xhi+span
	}
	if o.YDomain.set() {
		ylo, yhi = o.YDomain.Min, o.YDomain.Max
	}
	yCount := max(2, int((m.h-mt.pad*3)/mt.tickY))
	yTicks, nlo, nhi, ystep := niceExtent(ylo, yhi, yCount)
	if o.YDomain.set() {
		nlo, nhi = o.YDomain.Min, o.YDomain.Max
		yTicks, ystep = ticksWithin(nlo, nhi, yCount)
	}
	fy := o.FormatY
	axisY := fy
	if fy == nil {
		axisY, fy = e.tickFormatter(ystep), e.value
	}
	yLabels := axisLabels(yTicks, axisY)
	c.margins(yLabels, e.tx(o.YTitle), e.tx(o.XTitle), m.h)
	sy := linear{nlo, nhi, c.b, c.t}
	xCount := max(2, int((c.r-c.l)/mt.tickX))
	var xTicks []float64
	var xstep float64
	if o.XScale == XTime {
		xTicks, xstep = timeTicks(xlo, xhi, xCount)
	} else {
		var a, b float64
		xTicks, a, b, xstep = niceExtent(xlo, xhi, xCount)
		xlo, xhi = a, b
	}
	sx := linear{xlo, xhi, c.l, c.r}
	axisX := o.FormatX
	if axisX == nil {
		if o.XScale == XTime {
			axisX = func(v float64) string { return e.timeLabel(v, xstep) }
		} else {
			axisX = e.tickFormatter(xstep)
		}
	}
	fx := rangeFullX(e, cleaned, o)
	c.valueAxis(yTicks, sy, axisY, e.tx(o.YTitle), true)
	c.numberAxis(xTicks, sx, axisX, e.tx(o.XTitle), false)
	m.plot = [4]float64{c.l, c.t, c.r, c.b}
	for _, i := range visible {
		series := data[i]
		points := cleaned[i]
		group := mGroup(st(chSeries.Sheet()), seriesAttr(m.legend[i].slot), datumKey(series.Key, i), moving, drawing)
		row := make([]cell, 0, len(points))
		for start := 0; start < len(points); {
			for start < len(points) && !validRangePoint(points[start].RangePoint) {
				row = append(row, cell{series: i, index: points[start].index})
				start++
			}
			end := start
			for end < len(points) && validRangePoint(points[end].RangePoint) {
				end++
			}
			if end == start {
				continue
			}
			segment := points[start:end]
			top := make([]pt, len(segment))
			bottom := make([]pt, len(segment))
			middleRuns := make([][]pt, 0, 1)
			middle := make([]pt, 0, len(segment))
			for j, p := range segment {
				top[j] = pt{c.fx(sx.at(p.X)), sy.at(p.High)}
				bottom[j] = pt{c.fx(sx.at(p.X)), sy.at(p.Low)}
				if p.HasCenter && finite(p.Center) {
					middle = append(middle, pt{c.fx(sx.at(p.X)), sy.at(p.Center)})
				} else if len(middle) > 0 {
					middleRuns = append(middleRuns, middle)
					middle = make([]pt, 0, len(segment)-j-1)
				}
			}
			if len(middle) > 0 {
				middleRuns = append(middleRuns, middle)
			}
			group.put(mPath(st(chArea.Sheet()), at("d", rangeAreaPath(top, bottom))), mPath(st(chHatch.Sheet()), at("d", rangeAreaPath(top, bottom)), at("fill", "url(#"+hatchID(e.id, m.legend[i].slot)+")")))
			for _, run := range middleRuns {
				if len(run) > 1 {
					group.put(mPath(st(chLine.Sheet()), at("d", linePath(run, CurveLinear))))
				}
			}
			for j, p := range segment {
				center := p.Center
				if !p.HasCenter || !finite(center) {
					center = (p.Low + p.High) / 2
				}
				x, y := c.fx(sx.at(p.X)), sy.at(center)
				name := m.legend[i].name
				interval := fy(p.Low) + " to " + fy(p.High)
				if p.HasCenter && finite(p.Center) {
					interval += ", center " + fy(p.Center)
				}
				row = append(row, cell{x: x, y: y, head: fx(p.X), line: name + ": " + interval, say: e.say(fx(p.X), name, interval), series: i, index: p.index, seriesKey: series.Key, valid: true, val: center, xval: p.X})
				if len(segment) <= 80 || p.HasCenter {
					group.put(mCircle(st(chMark.Sheet()), indexKey("i", p.index), atf("cx", top[j].x), atf("cy", y), atf("r", mt.point)))
				}
			}
			start = end
		}
		c.add(group)
		m.grid = append(m.grid, row)
	}
	m.body = c.body
	return m
}

func rangeAreaPath(top, bottom []pt) string {
	if len(top) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString("M" + num(top[0].x) + " " + num(top[0].y))
	for _, p := range top[1:] {
		b.WriteString("L" + num(p.x) + " " + num(p.y))
	}
	for i := len(bottom) - 1; i >= 0; i-- {
		b.WriteString("L" + num(bottom[i].x) + " " + num(bottom[i].y))
	}
	b.WriteByte('Z')
	return b.String()
}

func validRangePoint(p RangePoint) bool {
	return finite(p.X) && finite(p.Low) && finite(p.High) && p.High >= p.Low
}
func hasRangePoint(points []rangePoint) bool {
	for _, p := range points {
		if validRangePoint(p.RangePoint) {
			return true
		}
	}
	return false
}
func maxRangeLen(data [][]rangePoint) int {
	n := 0
	for _, p := range data {
		n = max(n, len(p))
	}
	return n
}

// rangeFullX is the format of x in tooltips, announcements and the table.
func rangeFullX(e *env, cleaned [][]rangePoint, o RangeBandOpts) func(float64) string {
	var xs []float64
	for _, pts := range cleaned {
		for _, p := range pts {
			xs = append(xs, p.X)
		}
	}
	return e.fullX(o.FormatXFull, o.FormatX, o.XScale == XTime, xs)
}

func rangeBandTable(e *env, data []RangeSeries, cleaned [][]rangePoint, o RangeBandOpts) tableData {
	fx, fy := rangeFullX(e, cleaned, o), o.FormatY
	if fy == nil {
		fy = e.value
	}
	t := tableData{corner: e.msg("ch.axis.x")}
	for i, s := range data {
		t.head = append(t.head, e.name(s.Name, i)+" low", e.name(s.Name, i)+" high", e.name(s.Name, i)+" center")
	}
	n := maxRangeLen(cleaned)
	for j := 0; j < n; j++ {
		row := []string{""}
		cells := make([]cell, 0, len(data))
		for i := range data {
			if j >= len(cleaned[i]) || !validRangePoint(cleaned[i][j].RangePoint) {
				row = append(row, "", "", "")
				cells = append(cells, cell{series: i, index: j})
				continue
			}
			p := cleaned[i][j]
			row[0] = fx(p.X)
			row = append(row, fy(p.Low), fy(p.High), "")
			if p.HasCenter && finite(p.Center) {
				row[len(row)-1] = e.msg("ch.range.center") + " " + fy(p.Center)
			}
			cells = append(cells, cell{series: i, index: p.index})
		}
		t.rows = append(t.rows, row)
		t.cells = append(t.cells, cells)
	}
	return t
}

func (o RangeBandOpts) problems() []string {
	p := common(o.Title, o.Common, o.Legend)
	if o.Series == nil {
		p = append(p, "Series is nil, so there is no data; pass rx.Const(series) or a getter")
	} else {
		for i, s := range o.Series(rx.Untracked()) {
			for _, v := range s.Points {
				if !finite(v.X) || !finite(v.Low) || !finite(v.High) || v.High < v.Low {
					p = append(p, "Series["+strconv.Itoa(i)+"] contains a missing or inverted interval, which is skipped or breaks the band")
					break
				}
			}
		}
	}
	p = append(p, unknownEnum("XScale", int(o.XScale), int(XTime))...)
	p = append(p, domainProblems(o.YDomain)...)
	return p
}
