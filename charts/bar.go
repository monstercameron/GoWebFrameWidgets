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
	kind        string
	labels      rx.Getter[[]kit.Text]
	keys        rx.Getter[[]string]
	series      rx.Getter[[]Values]
	horizontal  bool
	stacked     bool
	flush       bool // bars touch, as in a histogram
	showValues  bool
	valueLabels BarLabels
	categoryGap BarGap
	seriesGap   BarGap
	valueTitle  kit.Text
	catTitle    kit.Text
	domain      Domain
	annots      []Annotation
	format      func(float64) string
	heads       []string // a histogram names its bars by their lower edge
	binEdges    []float64
	sampleFmt   func(float64) string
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
	var datumKeys []string
	if b.keys != nil {
		datumKeys = b.keys(e.t)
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
	keys, pins := valueKeys(data)
	slots := e.seriesSlots(keys, pins)
	for i, s := range data {
		drawable := slices.ContainsFunc(s.Values, finite)
		m.legend = append(m.legend, legendItem{name: e.name(s.Name, i), key: seriesIdentity(s.Key, e.name(s.Name, i), i), stable: s.Key != "", drawable: drawable, slot: slots[i]})
		if drawable && !e.hiddenAt(i) {
			visible = append(visible, i)
		}
	}
	if fv == nil {
		fv = e.value
	}
	m.table = b.table(e, datumKeys, labels, data, fv)
	m.desc = b.describe(e, data)
	c := newCart(e, m.h)
	if n > 0 {
		m.desc += b.describeRefs(e, fv)
	}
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
		from, to := a.span()
		lo, hi = math.Min(lo, from), math.Max(hi, to)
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
	if b.categoryGap != BarGapAuto {
		inner, outer = barGapPixels(b.categoryGap)
	}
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
		c.add(c.annotations(axisAnnots(b.annots, AxisX), &sx, nil, e)...)
		m.plot = [4]float64{c.l, c.t, c.r, c.b}
		b.draw(e, m, c, data, visible, labels, datumKeys, n, fv, val, func(j, k, kn int, v0, v1 float64) (x, y, w, hh float64) {
			subInner, subOuter := 0.0, 0.0
			if !b.stacked && b.seriesGap != BarGapAuto {
				subInner, subOuter = barGapPixels(b.seriesGap)
			}
			sub := newBand(kn, bd.start(j), bd.start(j)+bd.width(), subInner, subOuter)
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
	var sx linear
	if len(b.binEdges) == n+1 {
		sx = linear{b.binEdges[0], b.binEdges[len(b.binEdges)-1], c.l, c.r}
		xTicks := append([]float64(nil), b.binEdges...)
		sampleFmt := b.sampleFmt
		if sampleFmt == nil {
			sampleFmt = b.format
		}
		c.numberAxis(xTicks, sx, sampleFmt, ct, false)
		c.add(c.annotations(axisAnnots(b.annots, AxisX), &sx, nil, e)...)
	} else {
		c.bandAxis(labels, bd, ct)
		c.add(c.annotations(valueAnnots(b.annots, AxisX), nil, nil, e)...)
	}
	if len(b.binEdges) > 0 {
		c.add(c.annotations(axisAnnots(b.annots, AxisY), nil, &sy, e)...)
	} else {
		c.add(c.annotations(valueAnnots(b.annots, AxisY), nil, &sy, e)...)
	}
	m.plot = [4]float64{c.l, c.t, c.r, c.b}
	// Categories run along x, so the band is mirrored in right-to-left locales.
	b.draw(e, m, c, data, visible, labels, datumKeys, n, fv, val, func(j, k, kn int, v0, v1 float64) (x, y, w, hh float64) {
		start, width := bd.start(j), bd.width()
		if len(b.binEdges) == n+1 {
			x0, x1 := sx.at(b.binEdges[j]), sx.at(b.binEdges[j+1])
			start, width = x0, x1-x0
		}
		if e.rtl {
			start = c.fx(start + width)
		}
		subInner, subOuter := 0.0, 0.0
		if !b.stacked && b.seriesGap != BarGapAuto {
			subInner, subOuter = barGapPixels(b.seriesGap)
		}
		sub := newBand(kn, start, start+width, subInner, subOuter)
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

func barGapPixels(g BarGap) (inner, outer float64) {
	switch g {
	case BarGapCompact:
		return mt.gap / 2, mt.gap / 4
	case BarGapStandard:
		return mt.barGap, mt.barGap / 2
	case BarGapWide:
		return mt.gap * 2, mt.gap
	default:
		return mt.barGap, mt.barGap / 2
	}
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

// describeRefs describes the annotations the chart draws. Only the bins of a
// histogram have numbers on the axis across the values.
func (b *barChart) describeRefs(e *env, fv func(float64) string) string {
	list, fx := b.annots, fv
	if b.horizontal {
		list = axisAnnots(list, AxisX)
	} else if b.sampleFmt != nil {
		fx = b.sampleFmt
	}
	return e.describeRefs(list, fx, fv)
}

func axisAnnots(list []Annotation, axis Axis) []Annotation {
	out := make([]Annotation, 0, len(list))
	for _, a := range list {
		if a.Axis == axis {
			out = append(out, a)
		}
	}
	return out
}

// geometry gives the box of the bar of series k (of kn visible) in category j
// between values v0 and v1.
type geometry func(j, k, kn int, v0, v1 float64) (x, y, w, h float64)

// draw puts the bars and their cells on the model.
func (b *barChart) draw(e *env, m *model, c *cart, data []Values, visible []int, labels, datumKeys []string, n int, fv func(float64) string,
	val func(i, j int) float64, box geometry, anchor func(j int) (x, y float64)) {
	rows := make([][]cell, len(visible))
	for k := range rows {
		rows[k] = make([]cell, n)
	}
	groups := make([]*mark, len(visible))
	pos := make([]float64, n)
	neg := make([]float64, n)
	for k, i := range visible {
		name := m.legend[i].name
		slot := m.legend[i].slot
		g := mGroup(st(chSeries.Sheet()), seriesAttr(slot), datumKey(data[i].Key, i), moving)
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
			key := ""
			if j < len(datumKeys) {
				key = datumKeys[j]
			}
			selected := e.selectedKey(key)
			g.put(mGroup(datumKey(key, j), at("data-datum", key),
				mRect(st(chSolid.Sheet()), at("data-selected", strconv.FormatBool(selected)), atf("x", x), atf("y", y), atf("width", math.Max(w, 0)), atf("height", math.Max(hh, 0))),
				mRect(st(chHatch.Sheet()), atf("x", x), atf("y", y), atf("width", math.Max(w, 0)), atf("height", math.Max(hh, 0)), at("fill", "url(#"+hatchID(e.id, slot)+")"))))
			ax, ay := x+w/2, y
			if b.horizontal {
				ax, ay = x+w, y+hh/2
				if e.rtl {
					ax = x
				}
			}
			valueLabelMode := b.valueLabels
			if valueLabelMode == BarLabelsAuto && b.showValues && !b.stacked {
				valueLabelMode = BarLabelsSegments
			}
			if (valueLabelMode == BarLabelsSegments || valueLabelMode == BarLabelsCombined) && w > 0 && hh > 0 {
				s := fv(v)
				if b.horizontal {
					if w > textW(s, mt.tick)+mt.gap {
						g.put(txt(st(chValTx.Sheet()), x+w/2, y+hh/2, "middle", s, datumKey(key, j)))
					}
				} else if w > textW(s, mt.tick) && hh > mt.tick+mt.tight {
					g.put(txt(st(chValTx.Sheet()), x+w/2, y+hh/2, "middle", s, datumKey(key, j)))
				}
			}
			head := labels[j]
			rows[k][j] = cell{x: ax, y: ay, hl: rectPath(x, y, w, hh), head: head, line: name + ": " + fv(v), say: e.say(head, name, fv(v)), series: i, index: j, key: key, seriesKey: data[i].Key, valid: true, val: v}
		}
		groups[k] = g
	}
	if b.stacked && (b.valueLabels == BarLabelsTotal || b.valueLabels == BarLabelsCombined) {
		for j := 0; j < n; j++ {
			posTotal, negTotal := 0.0, 0.0
			for _, i := range visible {
				v := val(i, j)
				if v >= 0 {
					posTotal += v
				} else {
					negTotal += v
				}
			}
			for end, total := range []float64{posTotal, negTotal} {
				if total == 0 {
					continue
				}
				x, y, w, hh := box(j, 0, 1, 0, total)
				key := datumKey("", j)
				if j < len(datumKeys) {
					key = datumKey(datumKeys[j], j)
				}
				key += markKey([]string{"+", "-"}[end])
				if b.horizontal {
					atX, anchor := x+w+mt.gap, "start"
					if total < 0 {
						atX, anchor = x-mt.gap, "end"
					}
					if e.rtl {
						if anchor == "start" {
							anchor = "end"
						} else {
							anchor = "start"
						}
					}
					c.add(txt(st(chValTx.Sheet()), atX, y+hh/2, anchor, fv(total), key, moving))
				} else {
					atY := y - mt.gap
					if total < 0 {
						atY = y + hh + mt.gap
					}
					c.add(txt(st(chValTx.Sheet()), x+w/2, atY, "middle", fv(total), key, moving))
				}
			}
		}
	}
	for _, g := range groups {
		c.add(g)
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

func (b *barChart) table(e *env, keys []string, labels []string, data []Values, fv func(float64) string) tableData {
	t := tableData{corner: e.tx(b.catTitle)}
	if t.corner == "" {
		t.corner = e.msg("ch.category")
	}
	for i, s := range data {
		t.head = append(t.head, e.name(s.Name, i))
	}
	for j, l := range labels {
		row := []string{l}
		cells := make([]cell, 0, len(data))
		for i, s := range data {
			if j < len(s.Values) && finite(s.Values[j]) {
				row = append(row, fv(s.Values[j]))
				key := ""
				if j < len(keys) {
					key = keys[j]
				}
				cells = append(cells, cell{series: i, index: j, key: key, seriesKey: s.Key, selected: e.selectedKey(key), head: l, say: e.say(l, e.name(s.Name, i), fv(s.Values[j])), val: s.Values[j]})
			} else {
				row = append(row, "")
				cells = append(cells, cell{series: i, index: j})
			}
		}
		t.rows = append(t.rows, row)
		t.cells = append(t.cells, cells)
	}
	return t
}

// BarOpts parameterises Bar.
type BarOpts struct {
	kit.Common
	Title         kit.Text
	Labels        rx.Getter[[]kit.Text] // one label for each category
	Keys          rx.Getter[[]string]   // stable category keys shared with other views
	SelectedKeys  rx.Getter[[]string]   // selected category keys, shared with other views
	Series        rx.Getter[[]Values]   // one run of values for each series
	Horizontal    bool                  // bars run left to right and the categories run down
	Stacked       bool                  // stack the series instead of grouping them
	ShowValues    bool                  // print the value on each bar that has room
	ValueLabels   BarLabels             // segment, total or combined labels; zero keeps ShowValues behavior
	CategoryGap   BarGap                // category spacing; zero keeps the current spacing
	SeriesGap     BarGap                // grouped-series spacing; ignored for stacked bars
	ValueTitle    kit.Text
	CategoryTitle kit.Text
	Domain        Domain // the value axis; the zero Domain follows the data
	Annotations   []Annotation
	Legend        LegendPos
	DataToggle    bool
	FormatValue   func(float64) string
	OnActive      func(Active)
	OnActivate    func(Active) // deliberate activation; arrow-key inspection only calls OnActive
	OnToggle      func(series int, visible bool)
}

// Bar renders bars for categories, grouped or stacked, vertical or horizontal.
func Bar(ctx context.Context, o BarOpts) h.Node {
	if ds.Dev {
		warn("Bar", o.Common, o.problems())
	}
	b := &barChart{kind: "bar", labels: o.Labels, keys: o.Keys, series: o.Series, horizontal: o.Horizontal, stacked: o.Stacked, showValues: o.ShowValues,
		valueLabels: o.ValueLabels, categoryGap: o.CategoryGap, seriesGap: o.SeriesGap,
		valueTitle: o.ValueTitle, catTitle: o.CategoryTitle, domain: o.Domain, annots: o.Annotations, format: o.FormatValue}
	return render(ctx, frameSpec{kind: "bar", c: o.Common, title: o.Title, legend: o.Legend, toggle: o.DataToggle, boxy: true,
		build: b.build, onActive: o.OnActive, onActivate: o.OnActivate, selected: o.SelectedKeys, onToggle: o.OnToggle})
}

// HistogramOpts parameterises Histogram.
type HistogramOpts struct {
	kit.Common
	Title         kit.Text
	Samples       rx.Getter[[]float64] // the raw measurements
	Bins          int                  // number of bins; zero picks one from the sample size
	Edges         []float64            // explicit interval boundaries; takes precedence over Bins
	Measure       HistogramMeasure     // count, relative frequency or density
	FormatMeasure func(float64) string // formats the bar measure, independently of sample edges
	ValueTitle    kit.Text             // the horizontal axis; the vertical axis counts samples
	Domain        Domain               // the count axis; the zero Domain follows the data
	Annotations   []Annotation
	DataToggle    bool
	FormatValue   func(float64) string // formats the bin edges
	OnActive      func(Active)
}

// HistogramMeasure selects the quantity represented by each histogram bar.
type HistogramMeasure int

// Histogram measure choices. The zero value preserves count histograms.
const (
	// HistogramCount draws raw sample counts.
	HistogramCount HistogramMeasure = iota
	// HistogramRelativeFrequency draws each bin's fraction of included samples.
	HistogramRelativeFrequency
	// HistogramDensity normalises bar areas to one across included samples.
	HistogramDensity
)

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

func validHistogramEdges(edges []float64) bool {
	if len(edges) < 2 {
		return false
	}
	for i, edge := range edges {
		if !finite(edge) || i > 0 && edge <= edges[i-1] {
			return false
		}
	}
	return true
}

func histogramCounts(samples, edges []float64) []float64 {
	counts := make([]float64, len(edges)-1)
	for _, sample := range samples {
		if !finite(sample) || sample < edges[0] || sample > edges[len(edges)-1] {
			continue
		}
		i := slices.IndexFunc(edges[1:], func(edge float64) bool { return sample < edge })
		if i < 0 {
			i = len(counts) - 1 // the final interval includes its upper edge
		}
		counts[i]++
	}
	return counts
}

func histogramMeasures(counts, edges []float64, kind HistogramMeasure) []float64 {
	out := append([]float64(nil), counts...)
	if kind == HistogramCount {
		return out
	}
	total := 0.0
	for _, count := range counts {
		total += count
	}
	for i, count := range counts {
		if total == 0 {
			out[i] = 0
			continue
		}
		out[i] = count / total
		if kind == HistogramDensity && i+1 < len(edges) && edges[i+1] > edges[i] {
			out[i] /= edges[i+1] - edges[i]
		}
	}
	return out
}

func histogramMeasureTitle(kind HistogramMeasure) kit.Text {
	switch kind {
	case HistogramRelativeFrequency:
		return kit.Msg("ch.frequency")
	case HistogramDensity:
		return kit.Msg("ch.density")
	default:
		return kit.Msg("ch.count")
	}
}

func histogramFormatter(e *env, o HistogramOpts) func(float64) string {
	if o.FormatMeasure != nil {
		return o.FormatMeasure
	}
	return e.value
}

// build draws the bins as touching bars and names each by the range it covers.
func (o HistogramOpts) build(e *env) *model {
	var samples []float64
	if o.Samples != nil {
		samples = o.Samples(e.t)
	}
	edges, counts := bins(samples, o.Bins)
	if validHistogramEdges(o.Edges) {
		edges = append([]float64(nil), o.Edges...)
		counts = histogramCounts(samples, edges)
	}
	measure := histogramMeasures(counts, edges, o.Measure)
	f := o.FormatValue
	if f == nil {
		f = e.value
	}
	heads := make([]string, len(counts))
	for j := range measure {
		heads[j] = f(edges[j])
	}
	b := &barChart{kind: "hist", flush: true, domain: o.Domain, annots: o.Annotations, heads: heads,
		valueTitle: histogramMeasureTitle(o.Measure), catTitle: o.ValueTitle, binEdges: edges, format: histogramFormatter(e, o), sampleFmt: f}
	if len(measure) > 0 {
		b.series = rx.Const([]Values{{Name: histogramMeasureTitle(o.Measure), Values: measure}})
	}
	m := b.build(e)
	for _, row := range m.grid {
		for j := range row {
			row[j].head = e.msg("ch.bin", "from", f(edges[j]), "to", f(edges[j+1]))
			row[j].line = e.tx(histogramMeasureTitle(o.Measure)) + ": " + histogramFormatter(e, o)(row[j].val)
			row[j].say = e.say(row[j].head, e.tx(histogramMeasureTitle(o.Measure)), histogramFormatter(e, o)(row[j].val))
		}
	}
	m.table.corner = e.msg("ch.range")
	for j := range m.table.rows {
		m.table.rows[j][0] = e.msg("ch.bin", "from", f(edges[j]), "to", f(edges[j+1]))
		if o.Measure != HistogramCount && len(m.table.rows[j]) > 1 {
			m.table.rows[j][1] = histogramFormatter(e, o)(measure[j])
		}
	}
	if o.Measure != HistogramCount && len(m.table.head) > 0 {
		m.table.head[0] = e.tx(histogramMeasureTitle(o.Measure))
	}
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
