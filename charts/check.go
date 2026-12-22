package charts

// Development checks for options that compile but cannot work as written. Each
// chart passes its problems to warn under ds.Dev, so production builds carry
// none of this. A problem says what is wrong and what to set, and only reports
// what is certain: data can legitimately be empty while it loads.

import (
	"strconv"

	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// warn reports each problem under the chart's ID, or its kind without one.
func warn(chart string, c kit.Common, problems []string) {
	if c.ID != "" {
		chart += " " + strconv.Quote(c.ID)
	}
	for _, p := range append(c.Problems(), problems...) {
		ds.Warn("charts." + chart + ": " + p + ".")
	}
	ds.CheckIDs()
}

// unknownEnum reports an enum outside its range.
func unknownEnum(field string, v, last int) []string {
	if v < 0 || v > last {
		return []string{field + " " + strconv.Itoa(v) + " is not one of the " + field + " constants"}
	}
	return nil
}

func unnamed(title kit.Text, c kit.Common) []string {
	if title.Zero() && c.AriaLabel.Zero() {
		return []string{"has no accessible name; set Title or AriaLabel"}
	}
	return nil
}

// common is the check of a chart without inline labels, which treats
// LegendInline as LegendAuto.
func common(title kit.Text, c kit.Common, legend LegendPos) []string {
	p := xyCommon(title, c, legend)
	if legend == LegendInline {
		p = append(p, "Legend LegendInline labels the lines of Line and Area; this chart treats it as LegendAuto")
	}
	return p
}

// xyCommon is the check of Line and Area, which have inline labels.
func xyCommon(title kit.Text, c kit.Common, legend LegendPos) []string {
	p := unnamed(title, c)
	return append(p, unknownEnum("Legend", int(legend), int(LegendInline))...)
}

// inlineProblems reports LegendInline with more series than it can label.
func inlineProblems(legend LegendPos, get rx.Getter[[]Series]) []string {
	if legend != LegendInline || get == nil {
		return nil
	}
	if n := len(get(rx.Untracked())); n > inlineMax {
		return []string{"Legend LegendInline labels at most " + strconv.Itoa(inlineMax) + " series; " + strconv.Itoa(n) + " series use LegendTop"}
	}
	return nil
}

func domainProblems(d Domain) []string {
	if (d.Min != 0 || d.Max != 0) && d.Max <= d.Min {
		return []string{"YDomain has Max " + strconv.FormatFloat(d.Max, 'f', -1, 64) + " not above Min " + strconv.FormatFloat(d.Min, 'f', -1, 64) + ", so the data decides the range"}
	}
	return nil
}

// toneProblems reports a tone that does not exist or that no label explains.
func toneProblems(at string, t Tone, label kit.Text) []string {
	switch t {
	case "":
		return nil
	case ToneGood, ToneWarning, ToneDanger:
		if label.Zero() {
			return []string{at + " has a Tone but no Label, so only its colour or shape says what it means; set Label"}
		}
		return nil
	}
	return []string{at + ".Tone " + strconv.Quote(string(t)) + " is not one of the Tone constants"}
}

// markProblems reports marks that have no point or no text. A series without
// points may still be loading.
func markProblems(series int, s Series) []string {
	var p []string
	for i, k := range s.Marks {
		at := "Series[" + strconv.Itoa(series) + "].Marks[" + strconv.Itoa(i) + "]"
		if len(s.Points) > 0 {
			if k.Index < 0 || k.Index >= len(s.Points) {
				p = append(p, at+".Index "+strconv.Itoa(k.Index)+" is not a position in Points, so it is not drawn")
			} else if q := s.Points[k.Index]; !finite(q.X) || !finite(q.Y) {
				p = append(p, at+" is on a point that is not a number, so it is not drawn")
			}
		}
		if k.Tone == "" && k.Label.Zero() {
			p = append(p, at+" has no Label, so a screen reader does not learn of it; set Label, with HideLabel to keep it out of the drawing")
		}
		p = append(p, toneProblems(at, k.Tone, k.Label)...)
	}
	return p
}

func annotationProblems(list []Annotation, axes ...Axis) []string {
	var p []string
	for i, a := range list {
		at := "Annotations[" + strconv.Itoa(i) + "]"
		if !finite(a.At) || !finite(a.To) {
			p = append(p, at+" has a value that is not a number")
		}
		if a.Shade == ShadeNone && a.To != 0 && a.To < a.At {
			p = append(p, at+" has To below At, so it draws a line at At; swap them for a band")
		}
		p = append(p, unknownEnum(at+".Shade", int(a.Shade), int(ShadeAbove))...)
		if a.Shade != ShadeNone && a.To != 0 {
			p = append(p, at+" has both Shade and To; Shade reaches the end of the axis, so To is ignored")
		}
		p = append(p, toneProblems(at, a.Tone, a.Label)...)
		ok := false
		for _, ax := range axes {
			ok = ok || a.Axis == ax
		}
		if !ok {
			p = append(p, at+" is measured on an axis this chart does not have, so it is not drawn")
		}
	}
	return p
}

// slotProblems reports a Slot pin outside 1 to 8 on a series or a node, which
// then takes its automatic slot.
func slotProblems[T any](list []T, field string, slot func(T) int) []string {
	var p []string
	for i, s := range list {
		if v := slot(s); v < 0 || v > 8 {
			p = append(p, field+"["+strconv.Itoa(i)+"].Slot "+strconv.Itoa(v)+" is outside 1 to 8, so its colour is automatic")
		}
	}
	return p
}

func seriesProblems(get rx.Getter[[]Series], stacked bool) []string {
	if get == nil {
		return []string{"Series is nil, so there is no data; pass rx.Const(series) or a getter"}
	}
	data := get(rx.Untracked())
	var p []string
	if len(data) > 8 {
		p = append(p, strconv.Itoa(len(data))+" series: the palette has 8 colours and marker shapes, so they repeat after the eighth")
	}
	p = append(p, slotProblems(data, "Series", func(s Series) int { return s.Slot })...)
	for i, s := range data {
		p = append(p, markProblems(i, s)...)
		for _, q := range s.Points {
			if !finite(q.X) || !finite(q.Y) {
				p = append(p, "Series["+strconv.Itoa(i)+"] has a point that is not a number, which is skipped")
				break
			}
		}
	}
	_ = stacked // X alignment is validated after finite points are read by the chart.
	return p
}

func (o LineOpts) problems() []string {
	p := append(xyCommon(o.Title, o.Common, o.Legend), inlineProblems(o.Legend, o.Series)...)
	p = append(p, seriesProblems(o.Series, false)...)
	p = append(p, unknownEnum("XScale", int(o.XScale), int(XTime))...)
	p = append(p, unknownEnum("Curve", int(o.Curve), int(CurveStep))...)
	p = append(p, unknownEnum("Gaps", int(o.Gaps), int(GapBreak))...)
	for i, style := range o.Styles {
		p = append(p, unknownEnum("Styles["+strconv.Itoa(i)+"].Weight", int(style.Weight), int(StrokeStrong))...)
		p = append(p, unknownEnum("Styles["+strconv.Itoa(i)+"].Dash", int(style.Dash), int(LineDashLong))...)
		p = append(p, unknownEnum("Styles["+strconv.Itoa(i)+"].Fill", int(style.Fill), int(LineFillStrong))...)
		if style.FillFade && style.Fill == LineFillNone {
			p = append(p, "Styles["+strconv.Itoa(i)+"].FillFade has no fill to fade; set Fill")
		}
	}
	p = append(p, domainProblems(o.YDomain)...)
	return append(p, annotationProblems(o.Annotations, AxisX, AxisY)...)
}

func (o AreaOpts) problems() []string {
	p := append(xyCommon(o.Title, o.Common, o.Legend), inlineProblems(o.Legend, o.Series)...)
	p = append(p, seriesProblems(o.Series, o.Stacked)...)
	p = append(p, unknownEnum("XScale", int(o.XScale), int(XTime))...)
	p = append(p, unknownEnum("Curve", int(o.Curve), int(CurveStep))...)
	p = append(p, unknownEnum("StackAlignment", int(o.StackAlignment), int(StackUnion))...)
	p = append(p, unknownEnum("Fill", int(o.Fill), int(FillStrong))...)
	p = append(p, domainProblems(o.YDomain)...)
	return append(p, annotationProblems(o.Annotations, AxisX, AxisY)...)
}

func (o ScatterOpts) problems() []string {
	p := common(o.Title, o.Common, o.Legend)
	p = append(p, seriesProblems(o.Series, false)...)
	p = append(p, unknownEnum("XScale", int(o.XScale), int(XTime))...)
	for i, style := range o.MarkerStyles {
		p = append(p, unknownEnum("MarkerStyles["+strconv.Itoa(i)+"].Shape", int(style.Shape), int(MarkerTriangle))...)
		p = append(p, unknownEnum("MarkerStyles["+strconv.Itoa(i)+"].MinSize", int(style.MinSize), int(MarkerSizeLarge))...)
		p = append(p, unknownEnum("MarkerStyles["+strconv.Itoa(i)+"].MaxSize", int(style.MaxSize), int(MarkerSizeLarge))...)
	}
	p = append(p, domainProblems(o.YDomain)...)
	return append(p, annotationProblems(o.Annotations, AxisX, AxisY)...)
}

// numbers reports values that are not numbers, or negative where a share is
// drawn.
func numbers(field string, v []float64, nonNegative bool) []string {
	var p []string
	for i, x := range v {
		switch {
		case !finite(x):
			p = append(p, field+"["+strconv.Itoa(i)+"] is not a number, which is skipped")
		case nonNegative && x < 0:
			p = append(p, field+"["+strconv.Itoa(i)+"] is negative ("+strconv.FormatFloat(x, 'f', -1, 64)+"), which cannot be drawn as a share and is skipped")
		}
		if len(p) >= 3 {
			break
		}
	}
	return p
}

func (o BarOpts) problems() []string {
	p := common(o.Title, o.Common, o.Legend)
	if o.Series == nil {
		p = append(p, "Series is nil, so there is no data; pass rx.Const(values) or a getter")
	} else {
		data := o.Series(rx.Untracked())
		if len(data) > 8 {
			p = append(p, strconv.Itoa(len(data))+" series: the palette has 8 colours and marker shapes, so they repeat after the eighth")
		}
		p = append(p, slotProblems(data, "Series", func(s Values) int { return s.Slot })...)
		longest := 0
		for i, s := range data {
			longest = max(longest, len(s.Values))
			p = append(p, numbers("Series["+strconv.Itoa(i)+"].Values", s.Values, false)...)
		}
		if o.Labels != nil && len(o.Labels(rx.Untracked())) < longest {
			p = append(p, "Labels has fewer entries than the longest series, so the rest are numbered")
		}
		if o.Stacked && len(data) == 1 {
			p = append(p, "Stacked has nothing to stack with a single series")
		}
	}
	if o.Stacked && o.ShowValues {
		if o.ValueLabels == BarLabelsAuto {
			p = append(p, "ShowValues is ignored on stacked bars; set ValueLabels to totals or combined")
		}
	}
	p = append(p, unknownEnum("ValueLabels", int(o.ValueLabels), int(BarLabelsCombined))...)
	p = append(p, unknownEnum("CategoryGap", int(o.CategoryGap), int(BarGapWide))...)
	p = append(p, unknownEnum("SeriesGap", int(o.SeriesGap), int(BarGapWide))...)
	if !o.Stacked && o.ValueLabels == BarLabelsTotal {
		p = append(p, "ValueLabels BarLabelsTotal needs Stacked; use BarLabelsSegments for grouped bars")
	}
	p = append(p, domainProblems(o.Domain)...)
	return append(p, annotationProblems(o.Annotations, AxisX, AxisY)...)
}

func (o HistogramOpts) problems() []string {
	p := unnamed(o.Title, o.Common)
	if o.Samples == nil {
		p = append(p, "Samples is nil, so there is no data; pass rx.Const(samples) or a getter")
	} else {
		p = append(p, numbers("Samples", o.Samples(rx.Untracked()), false)...)
	}
	if o.Bins < 0 || o.Bins > 200 {
		p = append(p, "Bins "+strconv.Itoa(o.Bins)+" is outside 1 to 200; zero picks a number from the sample size")
	}
	if len(o.Edges) > 0 && !validHistogramEdges(o.Edges) {
		p = append(p, "Edges are not finite and strictly increasing, so automatic binning is used")
	}
	p = append(p, unknownEnum("Measure", int(o.Measure), int(HistogramDensity))...)
	return append(p, domainProblems(o.Domain)...)
}

func (o SankeyOpts) problems() []string {
	if o.Nodes == nil {
		return nil
	}
	return slotProblems(o.Nodes(rx.Untracked()), "Nodes", func(n SankeyNode) int { return n.Slot })
}
