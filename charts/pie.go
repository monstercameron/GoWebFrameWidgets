package charts

import (
	"context"
	"math"
	"strconv"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// PieOpts parameterises Pie.
type PieOpts struct {
	kit.Common
	Title       kit.Text
	Labels      rx.Getter[[]kit.Text] // one label for each slice
	Values      rx.Getter[[]float64]  // one value for each slice; negative values are skipped
	Donut       bool                  // cut a hole and print the total in it
	CenterLabel kit.Text              // the caption under the total of a donut; "Total" by default
	ShowPercent bool                  // print each slice's share beside it
	Legend      LegendPos
	DataToggle  bool
	FormatValue func(float64) string
	OnActive    func(Active)
	OnToggle    func(series int, visible bool)
}

// Pie renders shares of a whole as slices, or as a ring with Donut. Each slice
// is a legend entry that can be hidden, which re-divides the rest.
func Pie(ctx context.Context, o PieOpts) h.Node {
	if ds.Dev {
		warn("Pie", o.Common, o.problems())
	}
	kind := "pie"
	if o.Donut {
		kind = "donut"
	}
	return render(ctx, frameSpec{kind: kind, c: o.Common, title: o.Title, legend: legendOr(o.Legend), toggle: o.DataToggle, boxy: true,
		build: o.build, onActive: o.OnActive, onToggle: o.OnToggle})
}

// legendOr shows the legend of a chart whose entries are its slices or stages
// even when there is only one.
func legendOr(l LegendPos) LegendPos {
	if l == LegendAuto {
		return LegendBottom
	}
	return l
}

func (o PieOpts) build(e *env) *model {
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
	m := &model{w: e.w, h: e.height(), hatch: true}
	names := make([]string, len(vals))
	total := 0.0
	for i, v := range vals {
		if i < len(labels) {
			names[i] = e.tx(labels[i])
		} else {
			names[i] = e.msg("ch.series", "n", strconv.Itoa(i+1))
		}
		m.legend = append(m.legend, legendItem{name: names[i], index: i})
		if finite(v) && v > 0 && !e.hiddenAt(i) {
			total += v
		}
	}
	m.table = tableData{corner: e.msg("ch.category"), head: []string{e.msg("ch.value.col"), e.msg("ch.share")}}
	all := 0.0
	for _, v := range vals {
		if finite(v) && v > 0 {
			all += v
		}
	}
	for i, v := range vals {
		share := ""
		if all > 0 && finite(v) && v > 0 {
			share = e.percent(v / all)
		}
		m.table.rows = append(m.table.rows, []string{names[i], fv(v), share})
	}
	m.table.seal()
	kind := "pie"
	if o.Donut {
		kind = "donut"
	}
	m.desc = e.msg("ch.auto", "kind", e.msg("ch.kind."+kind), "n", strconv.Itoa(len(vals)), "min", fv(minOf(vals)), "max", fv(maxOf(vals)))
	if total <= 0 {
		m.empty = true
		m.body = []h.Item{txt(chEmpty.Sheet(), m.w/2, m.h/2, "middle", e.msg("ch.empty"))}
		return m
	}

	cx, cy := m.w/2, m.h/2
	margin := mt.gap
	if o.ShowPercent {
		margin = mt.tick*4 + mt.gap
	}
	r1 := math.Max(math.Min(m.w/2-margin, m.h/2-mt.tick-mt.gap), mt.pad)
	r0 := 0.0
	if o.Donut {
		r0 = r1 * mt.donut
	}
	var row []cell
	body := make([]h.Item, 0, len(vals)+4)
	angle := 0.0
	for i, v := range vals {
		if !finite(v) || v <= 0 || e.hiddenAt(i) {
			continue
		}
		span := v / total * 2 * math.Pi
		a0, a1 := angle, angle+span
		angle = a1
		d := arcPath(cx, cy, r0, r1, a0, a1)
		body = append(body, h.G(chSeries.Sheet(), seriesAttr(i),
			h.Path(chSolid.Sheet(), at("d", d)),
			h.Path(chHatch.Sheet(), at("d", d), at("fill", "url(#"+hatchID(e.id, i)+")"))))
		mid := (a0 + a1) / 2
		anchor := polar(cx, cy, (r0+r1)/2, mid)
		if o.ShowPercent && span/(2*math.Pi) >= 0.04 {
			p := polar(cx, cy, r1+mt.gap, mid)
			side := "middle"
			switch s := math.Sin(mid); {
			case s > 0.15:
				side = "start"
			case s < -0.15:
				side = "end"
			}
			body = append(body, txt(chTick.Sheet(), p.x, p.y, side, e.percent(v/total)))
		}
		share := e.percent(v / total)
		row = append(row, cell{x: anchor.x, y: anchor.y, hl: d, head: names[i], line: fv(v) + " (" + share + ")",
			say: e.say(names[i], "", fv(v)+", "+share), series: i, index: len(row), val: v})
	}
	if o.Donut && r0 > mt.big {
		caption := e.tx(o.CenterLabel)
		if o.CenterLabel.Zero() {
			caption = e.msg("ch.total")
		}
		body = append(body, txt(chBig.Sheet(), cx, cy-mt.tick/2, "middle", fv(total)), txt(chTick.Sheet(), cx, cy+mt.big/2, "middle", caption))
	}
	m.body = body
	m.grid = [][]cell{row}
	return m
}

func minOf(v []float64) float64 {
	out := math.Inf(1)
	for _, x := range v {
		if finite(x) {
			out = math.Min(out, x)
		}
	}
	if math.IsInf(out, 1) {
		return 0
	}
	return out
}

func maxOf(v []float64) float64 {
	out := math.Inf(-1)
	for _, x := range v {
		if finite(x) {
			out = math.Max(out, x)
		}
	}
	if math.IsInf(out, -1) {
		return 0
	}
	return out
}

// ---- Sparkline -----------------------------------------------------------------

// SparklineOpts parameterises Sparkline.
type SparklineOpts struct {
	kit.Common
	Title       kit.Text // its accessible name; a sparkline shows no caption
	Values      rx.Getter[[]float64]
	Area        bool  // fill under the line
	Curve       Curve // CurveLinear, CurveSmooth or CurveStep
	FormatValue func(float64) string
	OnActive    func(Active)
}

// Sparkline renders a small word-sized line with no axes. It fills the width of
// its container, so put it in a cell or a stat. The arrow keys still read each
// value aloud, and the data table is in the page.
func Sparkline(ctx context.Context, o SparklineOpts) h.Node {
	if ds.Dev {
		warn("Sparkline", o.Common, o.problems())
	}
	return render(ctx, frameSpec{kind: "spark", c: o.Common, title: o.Title, legend: LegendNone, compact: true, build: o.build, onActive: o.OnActive})
}

func (o SparklineOpts) build(e *env) *model {
	var vals []float64
	if o.Values != nil {
		vals = o.Values(e.t)
	}
	fv := o.FormatValue
	if fv == nil {
		fv = e.value
	}
	m := &model{w: e.w, h: mt.sparkH, cross: true, flip: e.rtl, near: 'x'}
	name := e.tx(o.Title)
	if o.Title.Zero() {
		name = e.msg("ch.value.col")
	}
	m.legend = []legendItem{{name: name, index: 0}}
	m.table = tableData{corner: e.msg("ch.axis.x"), head: []string{name}}
	pts := make([]Point, 0, len(vals))
	for i, v := range vals {
		if finite(v) {
			pts = append(pts, Point{float64(i + 1), v})
		}
		m.table.rows = append(m.table.rows, []string{strconv.Itoa(i + 1), fv(v)})
	}
	m.table.seal()
	if len(pts) == 0 {
		m.empty = true
		m.desc = e.msg("ch.empty")
		return m
	}
	lo, hi := minOf(vals), maxOf(vals)
	m.desc = e.msg("ch.auto", "kind", e.msg("ch.kind.spark"), "n", strconv.Itoa(len(pts)), "min", fv(lo), "max", fv(hi))
	pad := mt.pointActive + mt.tight
	if hi == lo {
		hi, lo = hi+1, lo-1
	}
	sx := linear{1, math.Max(float64(len(vals)), 2), pad, m.w - pad}
	sy := linear{lo, hi, m.h - pad, pad}
	px := make([]pt, len(pts))
	row := make([]cell, len(pts))
	for j, p := range pts {
		x := sx.at(p.X)
		if e.rtl {
			x = m.w - x
		}
		px[j] = pt{x, sy.at(p.Y)}
		row[j] = cell{x: px[j].x, y: px[j].y, head: strconv.Itoa(int(p.X)), line: fv(p.Y), say: e.say(strconv.Itoa(int(p.X)), name, fv(p.Y)), index: j, val: p.Y}
	}
	g := []h.Item{chSeries.Sheet(), seriesAttr(0)}
	if o.Area {
		g = append(g, h.Path(chArea.Sheet(), at("d", areaPath(px, o.Curve, m.h-pad, nil))))
	}
	last := px[len(px)-1]
	g = append(g, h.Path(chLine.Sheet(), at("d", linePath(px, o.Curve))), h.Path(chMark.Sheet(), at("data-on", "true"), at("d", marker(0, last.x, last.y, mt.point*1.2))))
	m.body = []h.Item{h.G(g...)}
	m.grid = [][]cell{row}
	return m
}

func (o PieOpts) problems() []string {
	p := common(o.Title, o.Common, o.Legend)
	if o.Values == nil {
		return append(p, "Values is nil, so there is no data; pass charts.Const(values) or a getter")
	}
	vals := o.Values(rx.Untracked())
	p = append(p, numbers("Values", vals, true)...)
	if o.Labels != nil && len(o.Labels(rx.Untracked())) < len(vals) {
		p = append(p, "Labels has fewer entries than Values, so the other slices are numbered")
	}
	if !o.Donut && !o.CenterLabel.Zero() {
		p = append(p, "CenterLabel is only drawn with Donut")
	}
	return p
}

func (o SparklineOpts) problems() []string {
	p := unnamed(o.Title, o.Common)
	if o.Values == nil {
		return append(p, "Values is nil, so there is no data; pass charts.Const(values) or a getter")
	}
	p = append(p, numbers("Values", o.Values(rx.Untracked()), false)...)
	return append(p, unknownEnum("Curve", int(o.Curve), int(CurveStep))...)
}
