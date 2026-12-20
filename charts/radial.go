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

// RadarOpts parameterises Radar.
type RadarOpts struct {
	kit.Common
	Title       kit.Text
	Axes        rx.Getter[[]kit.Text] // one label for each spoke
	Series      rx.Getter[[]Values]   // one run of values for each series
	Max         float64               // the outer ring; zero follows the data
	Legend      LegendPos
	DataToggle  bool
	FormatValue func(float64) string
	OnActive    func(Active)
	OnToggle    func(series int, visible bool)
}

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
	for i, s := range data {
		drawable := n >= 3 && slices.ContainsFunc(s.Values, finite)
		m.legend = append(m.legend, legendItem{name: e.name(s.Name, i), drawable: drawable})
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
	m.table = bar.table(e, axes, data, fv)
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
	at2 := func(k int, v float64) pt { return polar(cx, cy, r*v/top, 2*math.Pi*float64(k)/float64(n)) }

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
		body = append(body, txt(chTick.Sheet(), lab.x, lab.y, anchor, axes[k]))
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
			pts[k] = at2(k, math.Max(0, math.Min(v, top)))
			row[k] = cell{x: pts[k].x, y: pts[k].y, head: axes[k], line: name + ": " + fv(v), say: e.say(axes[k], name, fv(v)), series: i, index: k, val: v}
		}
		d := polyPath(pts)
		g := []h.Item{chSeries.Sheet(), seriesAttr(i), h.Path(chPoly.Sheet(), at("d", d)), h.Path(chHatch.Sheet(), at("d", d), at("fill", "url(#"+hatchID(e.id, i)+")"))}
		for _, p := range pts {
			g = append(g, h.Path(chMark.Sheet(), at("data-on", "true"), at("d", marker(i, p.x, p.y, mt.point*1.2))))
		}
		body = append(body, h.G(g...))
		rows = append(rows, row)
	}
	m.body, m.grid = body, rows
	return m
}

func (o RadarOpts) problems() []string {
	p := common(o.Title, o.Common, o.Legend)
	if o.Series == nil {
		return append(p, "Series is nil, so there is no data; pass rx.Const(values) or a getter")
	}
	data := o.Series(rx.Untracked())
	n := 0
	for i, s := range data {
		n = max(n, len(s.Values))
		for _, v := range s.Values {
			if finite(v) && v < 0 {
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
	return p
}

// ---- Funnel ---------------------------------------------------------------------

// FunnelOpts parameterises Funnel.
type FunnelOpts struct {
	kit.Common
	Title       kit.Text
	Labels      rx.Getter[[]kit.Text] // one label for each stage, widest first
	Values      rx.Getter[[]float64]  // one value for each stage
	DataToggle  bool
	FormatValue func(float64) string
	OnActive    func(Active)
}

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
	m.table = tableData{corner: e.msg("ch.category"), head: []string{e.msg("ch.value.col"), e.msg("ch.share")}}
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
		share := ""
		if first > 0 && finite(v) {
			share = e.percent(v / first)
		}
		m.table.rows = append(m.table.rows, []string{names[i], fv(v), share})
	}
	m.table.seal()
	m.desc = e.msg("ch.auto", "kind", e.msg("ch.kind.funnel"), "n", strconv.Itoa(len(vals)), "min", fv(minOf(vals)), "max", fv(maxOf(vals)))
	if len(vals) == 0 || first <= 0 {
		m.empty = true
		m.body = []h.Item{txt(chEmpty.Sheet(), m.w/2, m.h/2, "middle", e.msg("ch.empty"))}
		return m
	}
	gap := mt.tight
	stageH := (m.h - gap*float64(len(vals)-1)) / float64(len(vals))
	maxW := m.w - 2*mt.gap
	cx := m.w / 2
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
		share := e.percent(v / first)
		m.body = append(m.body, h.G(chSeries.Sheet(), seriesAttr(i), h.Path(chSolid.Sheet(), at("d", d)),
			h.Path(chHatch.Sheet(), at("d", d), at("fill", "url(#"+hatchID(e.id, i)+")"))),
			txt(chValTx.Sheet(), cx, y0+stageH/2-mt.tick/2, "middle", truncate(names[i], maxW, mt.tick)),
			txt(chValTx.Sheet(), cx, y0+stageH/2+mt.tick/2+mt.tight, "middle", fv(v)+" · "+share))
		row[i] = cell{x: cx, y: y0 + stageH/2, hl: d, head: names[i], line: fv(v) + " (" + share + ")",
			say: e.say(names[i], "", fv(v)+", "+e.msg("ch.funnel.pct", "pct", share)), series: i, index: i, val: v}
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
	for i := 1; i < len(vals); i++ {
		if vals[i] > vals[i-1] {
			p = append(p, "Values["+strconv.Itoa(i)+"] is larger than the stage before it, so the funnel widens; list the stages widest first")
			break
		}
	}
	return p
}
