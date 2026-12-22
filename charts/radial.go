package charts

import (
	"context"
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// RadarOpts parameterises Radar.
type RadarOpts struct {
	kit.Common
	Title       kit.Text
	Axes        rx.Getter[[]kit.Text] // one label for each spoke
	Series      rx.Getter[[]Values]   // one run of values for each series
	Max         float64               // the outer ring; zero follows the data
	Scales      []SpokeScale          // optional per-axis domains and formatters, aligned with Axes
	AxisLabels  LabelLayout           // label wrapping or truncation around the plot
	Legend      LegendPos
	DataToggle  bool
	FormatValue func(float64) string
	OnActive    func(Active)
	OnToggle    func(series int, visible bool)
}

// SpokeScale defines the numeric range and display format for one radar axis.
type SpokeScale struct {
	Domain      Domain
	FormatValue func(float64) string
}

// LabelLayout controls long labels around radial charts.
type LabelLayout int

// Label layout choices. The zero value uses automatic truncation.
const (
	// LabelAutomatic truncates long labels to fit around the plot.
	LabelAutomatic LabelLayout = iota
	// LabelWrap wraps labels at spaces when the available radius is narrow.
	LabelWrap
	// LabelTruncate explicitly truncates long labels.
	LabelTruncate
)

// Radar renders series on spokes around a centre, to compare profiles.
func Radar(ctx context.Context, o RadarOpts) h.Node {
	if ds.Dev {
		warn("Radar", o.Common, o.problems())
	}
	return render(ctx, frameSpec{kind: "radar", c: o.Common, title: o.Title, legend: o.Legend, toggle: o.DataToggle, boxy: true,
		build: o.build, onActive: o.OnActive, onToggle: o.OnToggle})
}

func (o RadarOpts) build(e *env) *model {
	var axes []string
	if o.Axes != nil {
		for _, a := range o.Axes(e.t) {
			axes = append(axes, e.tx(a))
		}
	}
	var data []Values
	if o.Series != nil {
		data = o.Series(e.t)
	}
	n := len(axes)
	for _, s := range data {
		n = max(n, len(s.Values))
	}
	for i := len(axes); i < n; i++ {
		axes = append(axes, strconv.Itoa(i+1))
	}
	fv := o.FormatValue
	if fv == nil {
		fv = e.value
	}
	m := &model{w: e.w, h: e.height(), hatch: true}
	visible := make([]int, 0, len(data))
	hi := 0.0
	keys, pins := valueKeys(data)
	slots := e.seriesSlots(keys, pins)
	for i, s := range data {
		drawable := n >= 3 && slices.ContainsFunc(s.Values, finite)
		m.legend = append(m.legend, legendItem{name: e.name(s.Name, i), key: seriesIdentity(s.Key, e.name(s.Name, i), i), stable: s.Key != "", drawable: drawable, slot: slots[i]})
		if drawable && !e.hiddenAt(i) {
			visible = append(visible, i)
			for _, v := range s.Values {
				if finite(v) {
					hi = math.Max(hi, v)
				}
			}
		}
	}
	bar := barChart{catTitle: kit.Msg("ch.category")}
	m.table = bar.table(e, nil, axes, data, fv)
	for k, scale := range o.Scales {
		if k >= len(m.table.rows) || scale.FormatValue == nil {
			continue
		}
		for i := range data {
			if i+1 < len(m.table.rows[k]) && k < len(data[i].Values) {
				formatted := scale.FormatValue(data[i].Values[k])
				m.table.rows[k][i+1] = formatted
				if k < len(m.table.cells) && i < len(m.table.cells[k]) {
					m.table.cells[k][i].line = e.name(data[i].Name, i) + ": " + formatted
					m.table.cells[k][i].say = e.say(axes[k], e.name(data[i].Name, i), formatted)
				}
			}
		}
	}
	m.table.seal()
	m.desc = (&barChart{kind: "radar"}).describe(e, data)
	if n < 3 || len(visible) == 0 {
		m.empty = true
		m.body = []h.Item{txt(chEmpty.Sheet(), m.w/2, m.h/2, "middle", e.msg("ch.empty"))}
		return m
	}
	if finite(o.Max) && o.Max > 0 {
		hi = o.Max
	}
	if hi <= 0 {
		hi = 1
	}
	rings, _, top, _ := niceExtent(0, hi, 4)
	if finite(o.Max) && o.Max > 0 {
		top = o.Max
	}
	widest := 0.0
	for _, s := range axes {
		widest = math.Max(widest, textW(s, mt.tick))
	}
	cx, cy := m.w/2, m.h/2
	r := math.Max(math.Min(m.w/2-widest-mt.gap*2, m.h/2-mt.tick*2), mt.pad)
	axisDomain := func(k int) Domain {
		if k < len(o.Scales) && o.Scales[k].Domain.set() {
			return o.Scales[k].Domain
		}
		return Domain{Min: 0, Max: top}
	}
	at2 := func(k int, v float64) pt {
		return polar(cx, cy, r*spokeFraction(v, axisDomain(k)), 2*math.Pi*float64(k)/float64(n))
	}

	var body []h.Item
	for _, v := range rings[1:] {
		if v > top {
			continue
		}
		ring := make([]pt, n)
		for k := range ring {
			ring[k] = at2(k, v)
		}
		body = append(body, h.Path(chGrid.Sheet(), at("d", polyPath(ring))))
	}
	for k := 0; k < n; k++ {
		end := at2(k, top)
		body = append(body, h.Line(chGrid.Sheet(), atf("x1", cx), atf("y1", cy), atf("x2", end.x), atf("y2", end.y)))
		lab := polar(cx, cy, r+mt.gap, 2*math.Pi*float64(k)/float64(n))
		anchor := "middle"
		switch s := math.Sin(2 * math.Pi * float64(k) / float64(n)); {
		case s > 0.2:
			anchor = "start"
		case s < -0.2:
			anchor = "end"
		}
		maxLabel := math.Max(mt.tick*4, r/2)
		if o.AxisLabels == LabelWrap {
			lines := radarLabelLines(axes[k], maxLabel, mt.tick)
			for i, line := range lines {
				body = append(body, txt(chTick.Sheet(), lab.x, lab.y+(float64(i)-float64(len(lines)-1)/2)*mt.tick, anchor, line))
			}
		} else {
			body = append(body, txt(chTick.Sheet(), lab.x, lab.y, anchor, truncate(axes[k], maxLabel, mt.tick)))
		}
	}
	rows := make([][]cell, 0, len(visible))
	for _, i := range visible {
		s := data[i]
		pts := make([]pt, n)
		row := make([]cell, n)
		name := m.legend[i].name
		for k := 0; k < n; k++ {
			v := 0.0
			if k < len(s.Values) && finite(s.Values[k]) {
				v = s.Values[k]
			}
			pts[k] = at2(k, v)
			valueFmt := fv
			if k < len(o.Scales) && o.Scales[k].FormatValue != nil {
				valueFmt = o.Scales[k].FormatValue
			}
			row[k] = cell{x: pts[k].x, y: pts[k].y, head: axes[k], line: name + ": " + valueFmt(v), say: e.say(axes[k], name, valueFmt(v)), series: i, index: k, seriesKey: s.Key, valid: true, val: v}
		}
		d := polyPath(pts)
		slot := m.legend[i].slot
		g := []h.Item{chSeries.Sheet(), seriesAttr(slot), h.Path(chPoly.Sheet(), at("d", d)), h.Path(chHatch.Sheet(), at("d", d), at("fill", "url(#"+hatchID(e.id, slot)+")"))}
		for _, p := range pts {
			g = append(g, h.Path(chMark.Sheet(), at("data-on", "true"), at("d", marker(i, p.x, p.y, mt.point*1.2))))
		}
		body = append(body, h.G(g...))
		rows = append(rows, row)
	}
	m.body, m.grid = body, rows
	return m
}

func spokeFraction(value float64, domain Domain) float64 {
	if !domain.set() || !finite(value) {
		return 0
	}
	return math.Max(0, math.Min((value-domain.Min)/(domain.Max-domain.Min), 1))
}

func radarLabelLines(label string, width, fontSize float64) []string {
	words := strings.Fields(label)
	if len(words) == 0 {
		return []string{""}
	}
	var lines []string
	line := words[0]
	if textW(line, fontSize) > width {
		line = truncate(line, width, fontSize)
	}
	for _, word := range words[1:] {
		if textW(word, fontSize) > width {
			lines = append(lines, line)
			line = truncate(word, width, fontSize)
			continue
		}
		candidate := line + " " + word
		if textW(candidate, fontSize) > width {
			lines = append(lines, line)
			line = word
			continue
		}
		line = candidate
	}
	return append(lines, line)
}

func (o RadarOpts) problems() []string {
	p := common(o.Title, o.Common, o.Legend)
	if o.Series == nil {
		return append(p, "Series is nil, so there is no data; pass rx.Const(values) or a getter")
	}
	data := o.Series(rx.Untracked())
	p = append(p, slotProblems(data, "Series", func(s Values) int { return s.Slot })...)
	n := 0
	for i, s := range data {
		n = max(n, len(s.Values))
		for k, v := range s.Values {
			if finite(v) && v < 0 && (k >= len(o.Scales) || !o.Scales[k].Domain.set() || o.Scales[k].Domain.Min >= 0) {
				p = append(p, "Series["+strconv.Itoa(i)+"] has a negative value, which is drawn at the centre")
				break
			}
		}
	}
	if o.Axes != nil {
		n = max(n, len(o.Axes(rx.Untracked())))
	}
	if n > 0 && n < 3 {
		p = append(p, "a radar chart needs at least 3 axes; there are "+strconv.Itoa(n))
	}
	if o.Max < 0 {
		p = append(p, "Max is negative, so the data decides the outer ring")
	}
	for i, scale := range o.Scales {
		if (scale.Domain.Min != 0 || scale.Domain.Max != 0) && !scale.Domain.set() {
			p = append(p, "Scales["+strconv.Itoa(i)+"].Domain is invalid, so this spoke uses the chart range")
		}
	}
	p = append(p, unknownEnum("AxisLabels", int(o.AxisLabels), int(LabelTruncate))...)
	return p
}

// ---- Funnel ---------------------------------------------------------------------

// FunnelOpts parameterises Funnel.
type FunnelOpts struct {
	kit.Common
	Title          kit.Text
	Labels         rx.Getter[[]kit.Text] // one label for each stage, widest first
	Values         rx.Getter[[]float64]  // one value for each stage
	Metric         FunnelMetric
	LabelPlacement FunnelLabelPlacement
	StageGap       StageGap
	DataToggle     bool
	FormatValue    func(float64) string
	OnActive       func(Active)
}

// FunnelMetric selects the denominator shown for each stage.
type FunnelMetric int

// Funnel metric choices. The zero value is each stage's share of the first.
const (
	// FunnelShareOfFirst compares each stage with the first positive stage.
	FunnelShareOfFirst FunnelMetric = iota
	// FunnelConversionFromPrevious compares each stage with the immediately prior stage.
	FunnelConversionFromPrevious
	// FunnelDropOffFromPrevious shows the fraction lost from the prior stage.
	FunnelDropOffFromPrevious
)

// FunnelLabelPlacement controls where stage names and values are shown.
type FunnelLabelPlacement int

// Funnel label placement choices. The zero value selects a readable layout.
const (
	// FunnelLabelAutomatic chooses inside labels when they fit, otherwise a side column.
	FunnelLabelAutomatic FunnelLabelPlacement = iota
	// FunnelLabelInside places stage names and values in the stage shape.
	FunnelLabelInside
	// FunnelLabelOutside reserves a side column for stage names and values.
	FunnelLabelOutside
)

// StageGap selects the token-based space between funnel stages.
type StageGap int

// Funnel stage gap presets. The zero value is compact.
const (
	// StageGapCompact uses the tight spacing token.
	StageGapCompact StageGap = iota
	// StageGapComfortable uses the standard spacing token.
	StageGapComfortable
	// StageGapSpacious uses the panel padding token.
	StageGapSpacious
)

// Funnel renders stages that narrow with their value, such as a signup flow.
// Each stage says how much of the first stage it keeps.
func Funnel(ctx context.Context, o FunnelOpts) h.Node {
	if ds.Dev {
		warn("Funnel", o.Common, o.problems())
	}
	return render(ctx, frameSpec{kind: "funnel", c: o.Common, title: o.Title, legend: LegendNone, toggle: o.DataToggle, boxy: true,
		build: o.build, onActive: o.OnActive})
}

func (o FunnelOpts) build(e *env) *model {
	var labels []kit.Text
	var vals []float64
	if o.Labels != nil {
		labels = o.Labels(e.t)
	}
	if o.Values != nil {
		vals = o.Values(e.t)
	}
	fv := o.FormatValue
	if fv == nil {
		fv = e.value
	}
	m := &model{w: e.w, h: e.height(), vkeys: true, hatch: true}
	names := make([]string, len(vals))
	m.table = tableData{corner: e.msg("ch.category"), head: []string{e.msg("ch.value.col"), funnelMetricName(e, o.Metric)}}
	first := 0.0
	for _, v := range vals {
		if finite(v) && v > 0 {
			first = v
			break
		}
	}
	for i, v := range vals {
		if i < len(labels) {
			names[i] = e.tx(labels[i])
		} else {
			names[i] = e.msg("ch.series", "n", strconv.Itoa(i+1))
		}
		m.table.rows = append(m.table.rows, []string{names[i], fv(v), funnelMetricValue(e, vals, i, o.Metric)})
	}
	m.table.seal()
	m.desc = e.msg("ch.auto", "kind", e.msg("ch.kind.funnel"), "n", strconv.Itoa(len(vals)), "min", fv(minOf(vals)), "max", fv(maxOf(vals)))
	if len(vals) == 0 || first <= 0 {
		m.empty = true
		m.body = []h.Item{txt(chEmpty.Sheet(), m.w/2, m.h/2, "middle", e.msg("ch.empty"))}
		return m
	}
	gap := mt.tight
	switch o.StageGap {
	case StageGapComfortable:
		gap = mt.gap
	case StageGapSpacious:
		gap = mt.pad
	}
	stageH := (m.h - gap*float64(len(vals)-1)) / float64(len(vals))
	stageH = math.Max(stageH, mt.tick*3)
	m.h = math.Max(m.h, stageH*float64(len(vals))+gap*float64(len(vals)-1))
	outside := o.LabelPlacement == FunnelLabelOutside
	if o.LabelPlacement == FunnelLabelAutomatic {
		for i, v := range vals {
			metric := funnelMetricValue(e, vals, i, o.Metric)
			labelWidth := math.Max(textW(names[i], mt.tick), textW(fv(v)+" · "+metric, mt.tick))
			if width := math.Max(math.Min(v/first, 1), 0) * (m.w - 2*mt.gap); width < labelWidth+mt.gap*4 {
				outside = true
				break
			}
		}
	}
	outsideW := 0.0
	if outside {
		outsideW = m.w * 0.32
	}
	plotLeft, plotRight := mt.gap, m.w-mt.gap
	if outside {
		if e.rtl {
			plotRight -= outsideW
		} else {
			plotLeft += outsideW
		}
	}
	maxW := plotRight - plotLeft
	cx := (plotLeft + plotRight) / 2
	widthOf := func(v float64) float64 { return math.Max(math.Min(v/first, 1), 0) * maxW }
	row := make([]cell, len(vals))
	for i, v := range vals {
		top := widthOf(v)
		bottom := top
		if i+1 < len(vals) {
			bottom = widthOf(vals[i+1])
		}
		y0 := float64(i) * (stageH + gap)
		d := polyPath([]pt{{cx - top/2, y0}, {cx + top/2, y0}, {cx + bottom/2, y0 + stageH}, {cx - bottom/2, y0 + stageH}})
		metric := funnelMetricValue(e, vals, i, o.Metric)
		placement := o.LabelPlacement
		if placement == FunnelLabelAutomatic {
			placement = FunnelLabelInside
			if outside {
				placement = FunnelLabelOutside
			}
		}
		labelX, anchor, textMax := cx, "middle", maxW
		if placement == FunnelLabelOutside {
			if e.rtl {
				labelX, anchor = m.w-mt.pad, "end"
			} else {
				labelX, anchor = mt.pad, "start"
			}
			textMax = maxW / 2
		}
		labelItems := []h.Item{h.Path(chSolid.Sheet(), at("d", d)), h.Path(chHatch.Sheet(), at("d", d), at("fill", "url(#"+hatchID(e.id, i)+")"))}
		if placement == FunnelLabelOutside {
			lines := radarLabelLines(names[i], textMax, mt.tick)
			if len(lines) > 2 {
				lines = []string{truncate(names[i], textMax, mt.tick)}
			}
			for lineIndex, line := range lines {
				labelItems = append(labelItems, txt(chValTx.Sheet(), labelX, y0+stageH/2+(float64(lineIndex)-float64(len(lines))/2)*mt.tick, anchor, line))
			}
			labelItems = append(labelItems, txt(chValTx.Sheet(), labelX, y0+stageH/2+mt.tick, anchor, truncate(fv(v)+" · "+metric, textMax, mt.tick)))
		} else {
			labelItems = append(labelItems,
				txt(chValTx.Sheet(), labelX, y0+stageH/2-mt.tick/2, anchor, truncate(names[i], textMax, mt.tick)),
				txt(chValTx.Sheet(), labelX, y0+stageH/2+mt.tick/2+mt.tight, anchor, fv(v)+" · "+metric))
		}
		m.body = append(m.body, h.G(append([]h.Item{chSeries.Sheet(), seriesAttr(i)}, labelItems...)...))
		row[i] = cell{x: cx, y: y0 + stageH/2, hl: d, head: names[i], line: fv(v) + " (" + metric + ")",
			say: e.say(names[i], "", fv(v)+", "+metric), series: i, index: i, valid: true, val: v}
	}
	m.grid = [][]cell{row}
	return m
}

func (o FunnelOpts) problems() []string {
	p := unnamed(o.Title, o.Common)
	if o.Values == nil {
		return append(p, "Values is nil, so there is no data; pass rx.Const(values) or a getter")
	}
	vals := o.Values(rx.Untracked())
	p = append(p, numbers("Values", vals, true)...)
	p = append(p, unknownEnum("Metric", int(o.Metric), int(FunnelDropOffFromPrevious))...)
	p = append(p, unknownEnum("LabelPlacement", int(o.LabelPlacement), int(FunnelLabelOutside))...)
	p = append(p, unknownEnum("StageGap", int(o.StageGap), int(StageGapSpacious))...)
	for i := 1; i < len(vals); i++ {
		if vals[i] > vals[i-1] {
			p = append(p, "Values["+strconv.Itoa(i)+"] is larger than the stage before it, so the funnel widens; list the stages widest first")
			break
		}
	}
	return p
}

func funnelMetricName(e *env, metric FunnelMetric) string {
	switch metric {
	case FunnelConversionFromPrevious:
		return e.msg("ch.funnel.conversion")
	case FunnelDropOffFromPrevious:
		return e.msg("ch.funnel.dropoff")
	default:
		return e.msg("ch.share")
	}
}

func funnelMetricValue(e *env, values []float64, i int, metric FunnelMetric) string {
	if i < 0 || i >= len(values) || !finite(values[i]) {
		return e.msg("ch.funnel.unavailable")
	}
	if metric == FunnelShareOfFirst {
		first := 0.0
		for _, v := range values {
			if finite(v) && v > 0 {
				first = v
				break
			}
		}
		if first <= 0 {
			return e.msg("ch.funnel.unavailable")
		}
		return e.percent(values[i] / first)
	}
	if i == 0 || !finite(values[i-1]) || values[i-1] == 0 {
		return e.msg("ch.funnel.unavailable")
	}
	if metric == FunnelDropOffFromPrevious {
		return e.percent((values[i-1] - values[i]) / values[i-1])
	}
	return e.percent(values[i] / values[i-1])
}
