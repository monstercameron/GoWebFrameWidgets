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

// barChart is the shared description of Bar and Histogram.
type barChart struct {
	kind       string
	labels     rx.Getter[[]kit.Text]
	series     rx.Getter[[]Values]
	horizontal bool
	stacked    bool
	flush      bool // bars touch, as in a histogram
	showValues bool
	valueTitle kit.Text
	catTitle   kit.Text
	domain     Domain
	annots     []Annotation
	format     func(float64) string
	heads      []string // a histogram names its bars by their lower edge
}

func (b *barChart) build(e *env) *model {
	var labels []string
	if b.heads != nil {
		labels = b.heads
	} else if b.labels != nil {
		for _, l := range b.labels(e.t) {
			labels = append(labels, e.tx(l))
		}
	}
	var data []Values
	if b.series != nil {
		data = b.series(e.t)
	}
	n := len(labels)
	for _, s := range data {
		n = max(n, len(s.Values))
	}
	for i := len(labels); i < n; i++ {
		labels = append(labels, strconv.Itoa(i+1))
	}

	m := &model{w: e.w, h: e.height(), flip: e.rtl && !b.horizontal, vkeys: b.horizontal, hatch: true}
	m.near = 'x'
	if b.horizontal {
		m.near = 'y'
	}
	fv := b.format
	visible := make([]int, 0, len(data))
	for i, s := range data {
		drawable := slices.ContainsFunc(s.Values, finite)
		m.legend = append(m.legend, legendItem{name: e.name(s.Name, i), drawable: drawable})
		if drawable && !e.hiddenAt(i) {
			visible = append(visible, i)
		}
	}
	if fv == nil {
		fv = e.value
	}
	m.table = b.table(e, labels, data, fv)
	m.desc = b.describe(e, data)
	c := newCart(e, m.h)
	if n == 0 || len(visible) == 0 {
		m.empty = true
		c.emptyNote(m.w, m.h, e.msg("ch.empty"))
		m.body = c.body
		return m
	}
	val := func(i, j int) float64 {
		if j < len(data[i].Values) && finite(data[i].Values[j]) {
			return data[i].Values[j]
		}
		return 0
	}

	// The value axis covers zero and every bar; stacked bars add up.
	lo, hi := 0.0, 0.0
	for j := 0; j < n; j++ {
		pos, neg := 0.0, 0.0
		for _, i := range visible {
			v := val(i, j)
			if b.stacked {
				if v >= 0 {
					pos += v
				} else {
					neg += v
				}
			} else {
				pos, neg = math.Max(pos, v), math.Min(neg, v)
			}
		}
		lo, hi = math.Min(lo, neg), math.Max(hi, pos)
	}
	for _, a := range b.annots {
		if !finite(a.At) || !finite(a.To) {
			continue
		}
		lo, hi = math.Min(lo, a.At), math.Max(hi, math.Max(a.At, a.To))
	}
	if b.domain.set() {
		lo, hi = b.domain.Min, b.domain.Max
	}
	if hi == lo {
		hi = lo + 1
	}
	span := m.h - mt.pad*3
	if b.horizontal {
		span = e.w - mt.pad*3
	}
	count := max(2, int(span/mt.tickY))
	if b.horizontal {
		count = max(2, int(span/mt.tickX))
	}
	ticks, nlo, nhi, step := niceExtent(lo, hi, count)
	if b.domain.set() {
		nlo, nhi = b.domain.Min, b.domain.Max
		ticks, step = ticksWithin(nlo, nhi, count)
	}
	axisFmt := b.format
	if axisFmt == nil {
		axisFmt = e.tickFormatter(step)
	}
	inner, outer := mt.barGap, mt.barGap/2
	if b.flush {
		inner, outer = 0, 0
	}

	vt, ct := e.tx(b.valueTitle), e.tx(b.catTitle)
	if b.horizontal {
		capW := e.w * 0.35
		ls := make([]string, len(labels))
		for i, s := range labels {
			ls[i] = truncate(s, capW, mt.tick)
		}
		c.margins(ls, ct, vt, m.h)
		sx := linear{nlo, nhi, c.l, c.r}
		bd := newBand(n, c.t, c.b, inner, outer)
		c.bottomAxis(ticks, sx, axisFmt, vt)
		c.rowAxis(labels, bd)
		c.annotations(valueAnnots(b.annots, AxisX), &sx, nil, e)
		m.plot = [4]float64{c.l, c.t, c.r, c.b}
		b.draw(e, m, c, data, visible, labels, n, fv, val, func(j, k, kn int, v0, v1 float64) (x, y, w, hh float64) {
			sub := newBand(kn, bd.start(j), bd.start(j)+bd.width(), 0, 0)
			a, z := c.fx(sx.at(v0)), c.fx(sx.at(v1))
			return math.Min(a, z), sub.start(k), math.Abs(z - a), sub.width()
		}, func(j int) (x, y float64) { return c.l, bd.center(j) })
		m.body = c.body
		return m
	}
	c.margins(axisLabels(ticks, axisFmt), vt, ct, m.h)
	sy := linear{nlo, nhi, c.b, c.t}
	bd := newBand(n, c.l, c.r, inner, outer)
	c.valueAxis(ticks, sy, axisFmt, vt, true)
	c.bandAxis(labels, bd, ct)
	c.annotations(valueAnnots(b.annots, AxisY), nil, &sy, e)
	m.plot = [4]float64{c.l, c.t, c.r, c.b}
	// Categories run along x, so the band is mirrored in right-to-left locales.
	b.draw(e, m, c, data, visible, labels, n, fv, val, func(j, k, kn int, v0, v1 float64) (x, y, w, hh float64) {
		start, width := bd.start(j), bd.width()
		if e.rtl {
			start = c.fx(start + width)
		}
		sub := newBand(kn, start, start+width, 0, 0)
		a, z := sy.at(v0), sy.at(v1)
		sx0, sw := sub.start(k), sub.width()
		if b.stacked {
			sx0, sw = start, width
		}
		return sx0, math.Min(a, z), sw, math.Abs(z - a)
	}, func(j int) (x, y float64) { return c.fx(bd.center(j)), c.b })
	m.body = c.body
	return m
}

func axisLabels(ticks []float64, f func(float64) string) []string {
	out := make([]string, len(ticks))
	for i, v := range ticks {
		out[i] = f(v)
	}
	return out
}

// valueAnnots keeps the annotations of a bar chart and points them at the value
// axis, which is the only one with numbers.
func valueAnnots(list []Annotation, axis Axis) []Annotation {
	out := make([]Annotation, len(list))
	for i, a := range list {
		a.Axis = axis
		out[i] = a
	}
	return out
}

// geometry gives the box of the bar of series k (of kn visible) in category j
// between values v0 and v1.
type geometry func(j, k, kn int, v0, v1 float64) (x, y, w, h float64)

// draw puts the bars and their cells on the model.
func (b *barChart) draw(e *env, m *model, c *cart, data []Values, visible []int, labels []string, n int, fv func(float64) string,
	val func(i, j int) float64, box geometry, anchor func(j int) (x, y float64)) {
	rows := make([][]cell, len(visible))
	for k := range rows {
		rows[k] = make([]cell, n)
	}
	groups := make([][]h.Item, len(visible))
	pos := make([]float64, n)
	neg := make([]float64, n)
	for k, i := range visible {
		name := m.legend[i].name
		g := []h.Item{chSeries.Sheet(), seriesAttr(i)}
		for j := 0; j < n; j++ {
			v := val(i, j)
			v0, v1 := 0.0, v
			if b.stacked {
				if v >= 0 {
					v0, v1 = pos[j], pos[j]+v
					pos[j] = v1
				} else {
					v0, v1 = neg[j], neg[j]+v
					neg[j] = v1
				}
			}
			kk, kn := k, len(visible)
			if b.stacked {
				kk, kn = 0, 1
			}
			x, y, w, hh := box(j, kk, kn, v0, v1)
			g = append(g, h.SVGRect(chSolid.Sheet(), atf("x", x), atf("y", y), atf("width", math.Max(w, 0)), atf("height", math.Max(hh, 0))),
				h.SVGRect(chHatch.Sheet(), atf("x", x), atf("y", y), atf("width", math.Max(w, 0)), atf("height", math.Max(hh, 0)), at("fill", "url(#"+hatchID(e.id, i)+")")))
			ax, ay := x+w/2, y
			if b.horizontal {
				ax, ay = x+w, y+hh/2
				if e.rtl {
					ax = x
				}
			}
			if b.showValues && !b.stacked && w > 0 && hh > 0 {
				s := fv(v)
				if b.horizontal {
					if w > textW(s, mt.tick)+mt.gap {
						g = append(g, txt(chValTx.Sheet(), x+w/2, y+hh/2, "middle", s))
					}
				} else if w > textW(s, mt.tick) && hh > mt.tick+mt.tight {
					g = append(g, txt(chValTx.Sheet(), x+w/2, y+hh/2, "middle", s))
				}
			}
			head := labels[j]
			rows[k][j] = cell{x: ax, y: ay, hl: rectPath(x, y, w, hh), head: head, line: name + ": " + fv(v), say: e.say(head, name, fv(v)), series: i, index: j, val: v}
		}
		groups[k] = g
	}
	for _, g := range groups {
		c.add(h.G(g...))
	}
	m.grid = rows
}

func (b *barChart) describe(e *env, data []Values) string {
	n, lo, hi := 0, math.Inf(1), math.Inf(-1)
	for _, s := range data {
		n = max(n, len(s.Values))
		for _, v := range s.Values {
			if finite(v) {
				lo, hi = math.Min(lo, v), math.Max(hi, v)
			}
		}
	}
	if n == 0 || !finite(lo) {
		return e.msg("ch.empty")
	}
	return e.msg("ch.auto.series", "kind", e.msg("ch.kind."+b.kind), "series", strconv.Itoa(len(data)), "n", strconv.Itoa(n), "min", e.value(lo), "max", e.value(hi))
}

func (b *barChart) table(e *env, labels []string, data []Values, fv func(float64) string) tableData {
	t := tableData{corner: e.tx(b.catTitle)}
	if t.corner == "" {
		t.corner = e.msg("ch.category")
	}
	for i, s := range data {
		t.head = append(t.head, e.name(s.Name, i))
	}
	for j, l := range labels {
		row := []string{l}
		for _, s := range data {
			if j < len(s.Values) && finite(s.Values[j]) {
				row = append(row, fv(s.Values[j]))
			} else {
				row = append(row, "")
			}
		}
		t.rows = append(t.rows, row)
	}
	t.seal()
	return t
}

// BarOpts parameterises Bar.
type BarOpts struct {
	kit.Common
	Title         kit.Text
	Labels        rx.Getter[[]kit.Text] // one label for each category
	Series        rx.Getter[[]Values]   // one run of values for each series
	Horizontal    bool                  // bars run left to right and the categories run down
	Stacked       bool                  // stack the series instead of grouping them
	ShowValues    bool                  // print the value on each bar that has room
	ValueTitle    kit.Text
	CategoryTitle kit.Text
	Domain        Domain // the value axis; the zero Domain follows the data
	Annotations   []Annotation
	Legend        LegendPos
	DataToggle    bool
	FormatValue   func(float64) string
	OnActive      func(Active)
	OnToggle      func(series int, visible bool)
}

// Bar renders bars for categories, grouped or stacked, vertical or horizontal.
func Bar(ctx context.Context, o BarOpts) h.Node {
	if ds.Dev {
		warn("Bar", o.Common, o.problems())
	}
	b := &barChart{kind: "bar", labels: o.Labels, series: o.Series, horizontal: o.Horizontal, stacked: o.Stacked, showValues: o.ShowValues,
		valueTitle: o.ValueTitle, catTitle: o.CategoryTitle, domain: o.Domain, annots: o.Annotations, format: o.FormatValue}
	return render(ctx, frameSpec{kind: "bar", c: o.Common, title: o.Title, legend: o.Legend, toggle: o.DataToggle, boxy: true,
		build: b.build, onActive: o.OnActive, onToggle: o.OnToggle})
}

// HistogramOpts parameterises Histogram.
type HistogramOpts struct {
	kit.Common
	Title       kit.Text
	Samples     rx.Getter[[]float64] // the raw measurements
	Bins        int                  // number of bins; zero picks one from the sample size
	ValueTitle  kit.Text             // the horizontal axis; the vertical axis counts samples
	Domain      Domain               // the count axis; the zero Domain follows the data
	Annotations []Annotation
	DataToggle  bool
	FormatValue func(float64) string // formats the bin edges
	OnActive    func(Active)
}

// bins splits samples into equal, round-numbered bins and returns the edges and
// the counts.
func bins(samples []float64, want int) (edges []float64, counts []float64) {
	kept := make([]float64, 0, len(samples))
	for _, v := range samples {
		if finite(v) {
			kept = append(kept, v)
		}
	}
	if len(kept) == 0 {
		return nil, nil
	}
	lo, hi := slices.Min(kept), slices.Max(kept)
	if want <= 0 {
		want = min(max(int(math.Ceil(math.Log2(float64(len(kept)))))+1, 4), 30)
	}
	want = min(want, 200)
	if hi == lo {
		hi = lo + 1
	}
	step := niceStep(hi-lo, want)
	start := clean(math.Floor(lo/step)*step, step)
	// At large offsets even a finite step can round back to the same edge.
	// Fall back to a single bin if the requested precision is unavailable.
	edges = []float64{start}
	for v := start; v < hi; {
		next := clean(v+step, step)
		if !finite(next) || next <= v || len(edges) > 2*want+1 {
			return []float64{lo, hi}, []float64{float64(len(kept))}
		}
		edges = append(edges, next)
		v = next
	}
	if len(edges) < 2 {
		return []float64{lo, hi}, []float64{float64(len(kept))}
	}
	counts = make([]float64, len(edges)-1)
	for _, v := range kept {
		k := int(math.Floor((v - start) / step))
		if k >= len(counts) {
			k = len(counts) - 1
		}
		counts[max(k, 0)]++
	}
	return edges, counts
}

// build draws the bins as touching bars and names each by the range it covers.
func (o HistogramOpts) build(e *env) *model {
	var samples []float64
	if o.Samples != nil {
		samples = o.Samples(e.t)
	}
	edges, counts := bins(samples, o.Bins)
	f := o.FormatValue
	if f == nil {
		f = e.value
	}
	heads := make([]string, len(counts))
	for j := range counts {
		heads[j] = f(edges[j])
	}
	b := &barChart{kind: "hist", flush: true, domain: o.Domain, annots: o.Annotations, heads: heads,
		valueTitle: kit.Msg("ch.count"), catTitle: o.ValueTitle}
	if len(counts) > 0 {
		b.series = rx.Const([]Values{{Name: kit.Msg("ch.count"), Values: counts}})
	}
	m := b.build(e)
	for _, row := range m.grid {
		for j := range row {
			row[j].head = e.msg("ch.bin", "from", f(edges[j]), "to", f(edges[j+1]))
			row[j].say = e.say(row[j].head, e.msg("ch.count"), e.value(row[j].val))
		}
	}
	m.table.corner = e.msg("ch.range")
	for j := range m.table.rows {
		m.table.rows[j][0] = e.msg("ch.bin", "from", f(edges[j]), "to", f(edges[j+1]))
	}
	m.table.seal()
	return m
}

// Histogram renders the distribution of samples as touching bars.
func Histogram(ctx context.Context, o HistogramOpts) h.Node {
	if ds.Dev {
		warn("Histogram", o.Common, o.problems())
	}
	return render(ctx, frameSpec{kind: "hist", c: o.Common, title: o.Title, legend: LegendNone, toggle: o.DataToggle, boxy: true,
		build: o.build, onActive: o.OnActive})
}
