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

// HeatmapOpts parameterises Heatmap.
type HeatmapOpts struct {
	kit.Common
	Title       kit.Text
	XLabels     rx.Getter[[]kit.Text]  // one label for each column
	YLabels     rx.Getter[[]kit.Text]  // one label for each row
	Cells       rx.Getter[[][]float64] // rows of values, top row first
	ShowValues  bool                   // print the value in each cell that has room
	Domain      Domain                 // the range the colour covers; the zero Domain follows the data
	DataToggle  bool
	FormatValue func(float64) string
	OnActive    func(Active)
}

// Heatmap renders a grid whose cells are shaded by value. Every cell is also in
// the data table and has a tooltip, so the shade is never the only signal.
func Heatmap(ctx context.Context, o HeatmapOpts) h.Node {
	if ds.Dev {
		warn("Heatmap", o.Common, o.problems())
	}
	return render(ctx, frameSpec{kind: "heat", c: o.Common, title: o.Title, legend: LegendNone, toggle: o.DataToggle, boxy: true,
		build: o.build, onActive: o.OnActive})
}

func (o HeatmapOpts) build(e *env) *model {
	var rows [][]float64
	if o.Cells != nil {
		rows = o.Cells(e.t)
	}
	labels := func(get rx.Getter[[]kit.Text], n int) []string {
		var out []string
		if get != nil {
			for _, l := range get(e.t) {
				out = append(out, e.tx(l))
			}
		}
		for i := len(out); i < n; i++ {
			out = append(out, strconv.Itoa(i+1))
		}
		return out
	}
	cols := 0
	for _, r := range rows {
		cols = max(cols, len(r))
	}
	xl, yl := labels(o.XLabels, cols), labels(o.YLabels, len(rows))
	cols, nrows := len(xl), len(yl)
	fv := o.FormatValue
	if fv == nil {
		fv = e.value
	}
	m := &model{w: e.w, h: e.height(), flip: e.rtl}
	value := func(y, x int) (float64, bool) {
		if y < len(rows) && x < len(rows[y]) && finite(rows[y][x]) {
			return rows[y][x], true
		}
		return 0, false
	}
	lo, hi := math.Inf(1), math.Inf(-1)
	m.table = tableData{corner: e.msg("ch.axis.y") + " / " + e.msg("ch.axis.x"), head: xl}
	for y := 0; y < nrows; y++ {
		line := []string{yl[y]}
		for x := 0; x < cols; x++ {
			if v, ok := value(y, x); ok {
				lo, hi = math.Min(lo, v), math.Max(hi, v)
				line = append(line, fv(v))
			} else {
				line = append(line, "")
			}
		}
		m.table.rows = append(m.table.rows, line)
	}
	m.table.seal()
	if cols == 0 || nrows == 0 || math.IsInf(lo, 1) {
		m.empty = true
		m.desc = e.msg("ch.empty")
		m.body = []h.Item{txt(chEmpty.Sheet(), m.w/2, m.h/2, "middle", e.msg("ch.empty"))}
		return m
	}
	m.desc = e.msg("ch.auto", "kind", e.msg("ch.kind.heat"), "n", strconv.Itoa(cols*nrows), "min", fv(lo), "max", fv(hi))
	if o.Domain.set() {
		lo, hi = o.Domain.Min, o.Domain.Max
	}
	if hi == lo {
		hi = lo + 1
	}

	widest := 0.0
	for _, s := range yl {
		widest = math.Max(widest, textW(s, mt.tick))
	}
	side := math.Min(widest, m.w*0.3) + tickLen() + mt.gap
	keyH := mt.tick + mt.gap
	l, r := side, m.w-mt.tight
	if e.rtl {
		l, r = mt.tight, m.w-side
	}
	t, b := mt.tight, m.h-(mt.tick+mt.gap*2)-keyH-mt.gap
	cw, chh := (r-l)/float64(cols), (b-t)/float64(nrows)
	fx := func(x float64) float64 {
		if e.rtl {
			return l + r - x
		}
		return x
	}
	labelX, labelAnchor := l-tickLen()-mt.tight, "end"
	if e.rtl {
		labelX, labelAnchor = r+tickLen()+mt.tight, "start"
	}
	var body []h.Item
	grid := make([][]cell, nrows)
	for y := 0; y < nrows; y++ {
		body = append(body, txt(chTick.Sheet(), labelX, t+chh*(float64(y)+0.5), labelAnchor, truncate(yl[y], side-tickLen()-mt.gap, mt.tick)))
		grid[y] = make([]cell, cols)
		for x := 0; x < cols; x++ {
			v, ok := value(y, x)
			x0 := l + cw*float64(x)
			cx0 := math.Min(fx(x0), fx(x0+cw))
			share := 0.0
			if ok {
				share = math.Min(math.Max((v-lo)/(hi-lo), 0), 1)
			}
			opacity := mt.heatLow + (1-mt.heatLow)*share
			if !ok {
				opacity = 0
			}
			body = append(body, h.SVGRect(chHeat.Sheet(), atf("x", cx0), atf("y", t+chh*float64(y)), atf("width", cw), atf("height", chh), at("fill-opacity", num(opacity))))
			text := ""
			if ok {
				text = fv(v)
				if o.ShowValues && cw > textW(text, mt.tick)+mt.gap && chh > mt.tick+mt.gap {
					body = append(body, txt(chValTx.Sheet(), cx0+cw/2, t+chh*(float64(y)+0.5), "middle", text))
				}
			}
			head := yl[y] + " / " + xl[x]
			grid[y][x] = cell{x: cx0 + cw/2, y: t + chh*(float64(y)+0.5), hl: rectPath(cx0, t+chh*float64(y), cw, chh), head: head, line: text,
				say: e.say(head, "", text), series: y, index: x, val: v}
		}
	}
	// Column labels, thinned to fit.
	wideX := 0.0
	for _, s := range xl {
		wideX = math.Max(wideX, textW(s, mt.tick))
	}
	stride := max(1, int(math.Ceil((wideX+mt.gap)/cw)))
	for x := 0; x < cols; x += stride {
		body = append(body, txt(chTick.Sheet(), fx(l+cw*(float64(x)+0.5)), b+mt.gap+mt.tick/2, "middle", truncate(xl[x], cw*float64(stride), mt.tick)))
	}
	// The colour key: a ramp from low to high with its end values.
	keyW := math.Min(r-l, mt.pad*10)
	ky := m.h - keyH/2 - mt.tight
	g1, g2 := "0", "1"
	if e.rtl {
		g1, g2 = "1", "0"
	}
	kl := l
	if e.rtl {
		kl = r - keyW
	}
	gid := e.id + "-heatkey"
	body = append(body, h.Defs(el("linearGradient", at("id", gid), at("x1", g1), at("x2", g2), at("y1", "0"), at("y2", "0"),
		h.SVGStop(chStopStyle.Sheet(), at("offset", "0"), at("stop-opacity", num(mt.heatLow))), h.SVGStop(chStopStyle.Sheet(), at("offset", "1"), at("stop-opacity", "1")))),
		h.SVGRect(chHeat.Sheet(), atf("x", kl), atf("y", ky-keyH/4), atf("width", keyW), atf("height", keyH/2), at("fill", "url(#"+gid+")"), at("fill-opacity", "1")))
	lowX, highX, lowA, highA := kl-mt.gap, kl+keyW+mt.gap, "end", "start"
	if e.rtl {
		lowX, highX, lowA, highA = kl+keyW+mt.gap, kl-mt.gap, "start", "end"
	}
	body = append(body, txt(chTick.Sheet(), lowX, ky, lowA, e.msg("ch.heat.low")+" "+fv(lo)), txt(chTick.Sheet(), highX, ky, highA, fv(hi)+" "+e.msg("ch.heat.high")))
	m.body, m.grid, m.plot = body, grid, [4]float64{l, t, r, b}
	return m
}

func (o HeatmapOpts) problems() []string {
	p := unnamed(o.Title, o.Common)
	if o.Cells == nil {
		return append(p, "Cells is nil, so there is no data; pass charts.Const(rows) or a getter")
	}
	rows := o.Cells(rx.Untracked())
	width := 0
	for i, r := range rows {
		if width != 0 && len(r) != width {
			p = append(p, "Cells["+strconv.Itoa(i)+"] has "+strconv.Itoa(len(r))+" values but the rows before it have "+strconv.Itoa(width)+", so the grid is ragged")
			break
		}
		width = len(r)
		p = append(p, numbers("Cells["+strconv.Itoa(i)+"]", r, false)...)
	}
	if o.XLabels != nil && width > 0 && len(o.XLabels(rx.Untracked())) != width {
		p = append(p, "XLabels has "+strconv.Itoa(len(o.XLabels(rx.Untracked())))+" labels for "+strconv.Itoa(width)+" columns")
	}
	if o.YLabels != nil && len(rows) > 0 && len(o.YLabels(rx.Untracked())) != len(rows) {
		p = append(p, "YLabels has "+strconv.Itoa(len(o.YLabels(rx.Untracked())))+" labels for "+strconv.Itoa(len(rows))+" rows")
	}
	return append(p, domainProblems(o.Domain)...)
}
