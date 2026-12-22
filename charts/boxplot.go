package charts

import (
	"context"
	"maps"
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

func init() {
	maps.Copy(messagesEN, map[string]string{"ch.kind.boxplot": "box plot", "ch.box.min": "min", "ch.box.q1": "Q1", "ch.box.median": "median", "ch.box.q3": "Q3", "ch.box.max": "max", "ch.box.outliers": "Outliers"})
	maps.Copy(messagesES, map[string]string{"ch.kind.boxplot": "diagrama de caja", "ch.box.min": "mínimo", "ch.box.q1": "Q1", "ch.box.median": "mediana", "ch.box.q3": "Q3", "ch.box.max": "máximo", "ch.box.outliers": "Valores atípicos"})
	maps.Copy(messagesAR, map[string]string{"ch.kind.boxplot": "مخطط صندوقي", "ch.box.min": "الأدنى", "ch.box.q1": "الربع الأول", "ch.box.median": "الوسيط", "ch.box.q3": "الربع الثالث", "ch.box.max": "الأعلى", "ch.box.outliers": "القيم المتطرفة"})
}

// QuartileRule selects how BoxPlot divides an ordered raw sample into halves.
type QuartileRule uint8

const (
	// QuartileExclusive excludes the overall median from both halves for odd samples.
	QuartileExclusive QuartileRule = iota
	// QuartileInclusive includes the overall median in both halves for odd samples.
	QuartileInclusive
)

// FiveNumberSummary contains a box plot's ordered minimum, quartiles and maximum.
type FiveNumberSummary struct {
	Min, Q1, Median, Q3, Max float64
	Outliers                 []float64
}

// BoxPlotOpts parameterises BoxPlot.
type BoxPlotOpts struct {
	kit.Common
	Title        kit.Text
	Labels       rx.Getter[[]kit.Text]
	Samples      rx.Getter[[][]float64] // raw samples, one distribution per label
	Summaries    rx.Getter[[]FiveNumberSummary]
	QuartileRule QuartileRule // used for raw Samples; zero excludes the median
	ValueTitle   kit.Text
	Domain       Domain
	DataToggle   bool
	FormatValue  func(float64) string
	OnActive     func(Active)
}

// BoxPlot compares medians, quartiles, whiskers and outliers across distributions.
func BoxPlot(ctx context.Context, o BoxPlotOpts) h.Node {
	if ds.Dev {
		warn("BoxPlot", o.Common, o.problems())
	}
	return render(ctx, frameSpec{kind: "boxplot", c: o.Common, title: o.Title, legend: LegendNone, toggle: o.DataToggle, boxy: true,
		build: o.build, onActive: o.OnActive})
}

func (o BoxPlotOpts) build(e *env) *model {
	var data []FiveNumberSummary
	if o.Summaries != nil {
		data = o.Summaries(e.t)
	} else if o.Samples != nil {
		for _, sample := range o.Samples(e.t) {
			summary := summarize(sample, o.QuartileRule)
			if !hasFiniteSample(sample) {
				summary = FiveNumberSummary{Min: math.NaN()}
			}
			data = append(data, summary)
		}
	}
	labels := make([]string, len(data))
	if o.Labels != nil {
		for i, label := range o.Labels(e.t) {
			if i == len(labels) {
				break
			}
			labels[i] = e.tx(label)
		}
	}
	for i := range labels {
		if labels[i] == "" {
			labels[i] = strconv.Itoa(i + 1)
		}
	}
	fv := o.FormatValue
	if fv == nil {
		fv = e.value
	}
	m := &model{w: e.w, h: e.height()}
	c := newCart(e, m.h)
	valid := make([]int, 0, len(data))
	lo, hi := math.Inf(1), math.Inf(-1)
	for i, s := range data {
		if !validSummary(s) {
			continue
		}
		valid = append(valid, i)
		lo, hi = math.Min(lo, s.Min), math.Max(hi, s.Max)
		for _, v := range s.Outliers {
			if finite(v) {
				lo, hi = math.Min(lo, v), math.Max(hi, v)
			}
		}
	}
	m.table = boxPlotTable(e, data, labels, fv)
	m.desc = e.msg("ch.auto", "kind", e.msg("ch.kind.boxplot"), "n", strconv.Itoa(len(valid)), "min", fv(lo), "max", fv(hi))
	if len(valid) == 0 {
		m.empty = true
		c.emptyNote(m.w, m.h, e.msg("ch.empty"))
		m.body = c.body
		return m
	}
	if o.Domain.set() {
		lo, hi = o.Domain.Min, o.Domain.Max
	}
	count := max(2, int(m.h/mt.tickY))
	ticks, nlo, nhi, step := niceExtent(lo, hi, count)
	if o.Domain.set() {
		nlo, nhi = o.Domain.Min, o.Domain.Max
		ticks, step = ticksWithin(nlo, nhi, count)
	}
	fmt := o.FormatValue
	if fmt == nil {
		fmt = e.tickFormatter(step)
	}
	c.margins(axisLabels(ticks, fmt), e.tx(o.ValueTitle), "", m.h)
	sx := linear{nlo, nhi, c.l, c.r}
	c.valueAxis(ticks, linear{nlo, nhi, c.b, c.t}, fmt, e.tx(o.ValueTitle), true)
	cat := newBand(len(data), c.t, c.b, mt.gap/mt.barGap, mt.gap/mt.barGap/2)
	c.bandAxis(labels, cat, "")
	m.plot = [4]float64{c.l, c.t, c.r, c.b}
	row := make([]cell, 0, len(valid))
	for _, i := range valid {
		s := data[i]
		y := cat.center(i)
		x0, x1 := c.fx(sx.at(s.Min)), c.fx(sx.at(s.Max))
		q1, med, q3 := c.fx(sx.at(s.Q1)), c.fx(sx.at(s.Median)), c.fx(sx.at(s.Q3))
		c.add(mGroup(st(chSeries.Sheet()), seriesAttr(i), indexKey("box", i), moving,
			mLine(st(chLine.Sheet()), atf("x1", x0), atf("x2", x1), atf("y1", y), atf("y2", y)),
			mLine(st(chLine.Sheet()), atf("x1", x0), atf("x2", x0), atf("y1", y-mt.point*2), atf("y2", y+mt.point*2)),
			mLine(st(chLine.Sheet()), atf("x1", x1), atf("x2", x1), atf("y1", y-mt.point*2), atf("y2", y+mt.point*2)),
			mRect(st(chSolid.Sheet()), atf("x", math.Min(q1, q3)), atf("y", y-mt.point*3), atf("width", math.Abs(q3-q1)), atf("height", mt.point*6)),
			mLine(st(chNeedle.Sheet()), atf("x1", med), atf("x2", med), atf("y1", y-mt.point*3), atf("y2", y+mt.point*3))))
		for j, outlier := range s.Outliers {
			if finite(outlier) {
				c.add(mCircle(st(chMark.Sheet()), indexKey("out"+strconv.Itoa(i)+".", j), moving, atf("cx", c.fx(sx.at(outlier))), atf("cy", y), atf("r", mt.point)))
			}
		}
		value := e.msg("ch.box.min") + " " + fv(s.Min) + ", " + e.msg("ch.box.q1") + " " + fv(s.Q1) + ", " + e.msg("ch.box.median") + " " + fv(s.Median) + ", " + e.msg("ch.box.q3") + " " + fv(s.Q3) + ", " + e.msg("ch.box.max") + " " + fv(s.Max)
		row = append(row, cell{x: med, y: y, hl: rectPath(math.Min(q1, q3), y-mt.point*3, math.Abs(q3-q1), mt.point*6), head: labels[i], line: value, say: e.say(labels[i], e.msg("ch.kind.boxplot"), value), series: 0, index: i, valid: true, val: s.Median})
	}
	m.grid = [][]cell{row}
	m.body = c.body
	return m
}

func summarize(sample []float64, rule QuartileRule) FiveNumberSummary {
	values := make([]float64, 0, len(sample))
	for _, v := range sample {
		if finite(v) {
			values = append(values, v)
		}
	}
	if len(values) == 0 {
		return FiveNumberSummary{}
	}
	slices.Sort(values)
	n := len(values)
	mid := median(values)
	loEnd, hiStart := n/2, (n+1)/2
	if rule == QuartileInclusive && n%2 != 0 {
		loEnd, hiStart = n/2+1, n/2
	}
	q1, q3 := median(values[:loEnd]), median(values[hiStart:])
	if n == 1 {
		q1, q3 = values[0], values[0]
	}
	lowFence, highFence := q1-1.5*(q3-q1), q3+1.5*(q3-q1)
	minWhisker, maxWhisker := mid, mid
	outs := make([]float64, 0)
	for _, v := range values {
		if v < lowFence || v > highFence {
			outs = append(outs, v)
			continue
		}
		minWhisker = math.Min(minWhisker, v)
		maxWhisker = math.Max(maxWhisker, v)
	}
	return FiveNumberSummary{Min: minWhisker, Q1: q1, Median: mid, Q3: q3, Max: maxWhisker, Outliers: outs}
}

func hasFiniteSample(sample []float64) bool {
	for _, v := range sample {
		if finite(v) {
			return true
		}
	}
	return false
}

func median(sorted []float64) float64 {
	if len(sorted) == 0 {
		return 0
	}
	mid := len(sorted) / 2
	if len(sorted)%2 != 0 {
		return sorted[mid]
	}
	return sorted[mid-1]/2 + sorted[mid]/2
}

func validSummary(s FiveNumberSummary) bool {
	return finite(s.Min) && finite(s.Q1) && finite(s.Median) && finite(s.Q3) && finite(s.Max) && s.Min <= s.Q1 && s.Q1 <= s.Median && s.Median <= s.Q3 && s.Q3 <= s.Max
}

func boxPlotTable(e *env, data []FiveNumberSummary, labels []string, fv func(float64) string) tableData {
	t := tableData{corner: e.msg("ch.category"), head: []string{e.msg("ch.box.min"), e.msg("ch.box.q1"), e.msg("ch.box.median"), e.msg("ch.box.q3"), e.msg("ch.box.max"), e.msg("ch.box.outliers")}}
	for i, s := range data {
		row := []string{labels[i], "", "", "", "", "", ""}
		cells := make([]cell, 6)
		if validSummary(s) {
			for j, v := range []float64{s.Min, s.Q1, s.Median, s.Q3, s.Max} {
				row[j+1] = fv(v)
			}
			out := make([]string, 0, len(s.Outliers))
			for _, v := range s.Outliers {
				if finite(v) {
					out = append(out, fv(v))
				}
			}
			row[6] = strings.Join(out, ", ")
		}
		t.rows = append(t.rows, row)
		t.cells = append(t.cells, cells)
	}
	return t
}

func (o BoxPlotOpts) problems() []string {
	p := unnamed(o.Title, o.Common)
	if o.Samples == nil && o.Summaries == nil {
		p = append(p, "Samples and Summaries are nil, so there is no data")
	}
	if o.Samples != nil && o.Summaries != nil {
		p = append(p, "Samples and Summaries are both set; Summaries takes precedence")
	}
	p = append(p, unknownEnum("QuartileRule", int(o.QuartileRule), int(QuartileInclusive))...)
	if o.Summaries != nil {
		for i, s := range o.Summaries(rx.Untracked()) {
			if !validSummary(s) {
				p = append(p, "Summaries["+strconv.Itoa(i)+"] is non-finite or unordered, so it is skipped")
			}
		}
	}
	return p
}
