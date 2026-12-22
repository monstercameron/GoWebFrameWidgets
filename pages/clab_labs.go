package pages

import (
	"context"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/charts"
	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// The chart labs reuse the control lab engine. Each lab is one chart: the
// preview, a parameter for every field of its options struct, and the Go code.
// Data is reactive: the data presets are signals read through getters, so
// switching one redraws the chart in place.

// chartLabs is one lab for each chart, in index order.
func chartLabs() []*lab {
	return []*lab{lineLab(), areaLab(), barLab(), pieLab(), sparklabLab(), scatterLab(), gaugeLab(), heatLab(), histLab(), radarLab(), funnelLab(), SankeyLab(), ComboLab(), WaterfallLab(), TreemapLab(), BoxPlotLab(), RangeBandLab(), CandlestickLab(), ShareBarLab()}
}

var wideChart = ds.Lazy{Build: func() css.Sheet { return css.Style(css.Decls("align-self: stretch; min-width: 0")) }}

// cwide gives a chart the whole width of the stage.
func cwide(items ...h.Item) h.Node { return h.Div(append([]h.Item{wideChart.Sheet()}, items...)...) }

// cdemo is the Common of the previewed chart. Its ID differs from the lab's, so
// the chart's inner ids never collide with the ids of the parameter inputs.
func cdemo(l *lab) kit.Common {
	c := l.common()
	c.ID = "demo-" + l.id
	return c
}

// ---- parameter shorthands --------------------------------------------------------

func cText(key, label, def string) *param { return textParam(key, label, def, true).in("content") }

func cData(key, label, def string, values []string) *param {
	return choiceParam(key, label, def, false, values...).in("content")
}

func cChoice(key, label, def string, values ...string) *param {
	return choiceParam(key, label, def, true, values...).in("appearance")
}

func cFlag(key, label string, def bool) *param {
	return flagParam(key, label, def, true).in("appearance")
}

func cBehaviour(key, label string, def bool) *param {
	return flagParam(key, label, def, true).in("behaviour")
}

// chartEvents adds the callbacks and the browser events every chart demonstrates.
func chartEvents(p []*param, callbacks ...string) []*param {
	for _, n := range callbacks {
		p = append(p, callback(lowerFirst(n), n))
	}
	return append(p, browser(onFocus, false), browser(onKey, false), browser(onClick, false), browser(onPointer, false))
}

// legendParam is the choice every multi-series chart has.
func legendParam() *param {
	return cChoice("legend", "Legend", "auto", "auto", "none", "top", "bottom")
}

// inlineLegend lets a lab offer LegendInline, which only Line and Area draw.
func inlineLegend(p []*param) []*param {
	for i, q := range p {
		if q.key == "legend" {
			p[i] = cChoice("legend", "Legend", "auto", "auto", "none", "top", "bottom", "inline")
		}
	}
	return p
}

var legends = map[string]charts.LegendPos{"auto": charts.LegendAuto, "none": charts.LegendNone, "top": charts.LegendTop, "bottom": charts.LegendBottom, "inline": charts.LegendInline}

var legendCode = map[string]string{"none": "charts.LegendNone", "top": "charts.LegendTop", "bottom": "charts.LegendBottom", "inline": "charts.LegendInline"}

// txt is a kit.Text field that is unset while empty.
func (l *lab) txt(key string) kit.Text {
	if s := l.s(key); s != "" {
		return kit.Lit(s)
	}
	return kit.Text{}
}

// activeLog logs the point the chart reports.
func (l *lab) activeLog() func(charts.Active) {
	return func(a charts.Active) {
		l.logf("OnActive(series " + strconv.Itoa(a.Series) + ", index " + strconv.Itoa(a.Index) + ", " + strconv.Quote(a.Label) + ", " + strconv.FormatFloat(a.Value, 'f', -1, 64) + ")")
	}
}

func (l *lab) activateLog() func(charts.Active) {
	return func(a charts.Active) {
		l.logf("OnActivate(key " + strconv.Quote(a.Key) + ", seriesKey " + strconv.Quote(a.SeriesKey) + ", index " + strconv.Itoa(a.Index) + ")")
	}
}

func (l *lab) toggleLog() func(int, bool) {
	return func(series int, visible bool) {
		l.logf("OnToggle(series " + strconv.Itoa(series) + ", visible " + strconv.FormatBool(visible) + ")")
	}
}

// ---- generated code --------------------------------------------------------------

// csrc writes one chart's options literal.
type csrc struct {
	literal
	t *rx.Track
	l *lab
}

func chartSource(t *rx.Track, l *lab) *csrc {
	g := &csrc{t: t, l: l}
	g.add("Common", l.commonCode(t))
	return g
}

func (g *csrc) str(key, field string) {
	if v := g.l.sT(g.t, key); v != "" {
		g.add(field, quote(v))
	}
}

func (g *csrc) yes(key, field string) {
	if g.l.bT(g.t, key) {
		g.add(field, "true")
	}
}

func (g *csrc) from(key, field string, table map[string]string) {
	if v := table[g.l.sT(g.t, key)]; v != "" {
		g.add(field, v)
	}
}

func (g *csrc) on(field, signature string) {
	g.l.addCallback(g.t, &g.literal, lowerFirst(field), field, signature)
}

func (g *csrc) call(fn string) string {
	return g.render("charts." + fn + "(ctx, charts." + fn + "Opts")
}

// ---- Line ------------------------------------------------------------------------

var curves = map[string]charts.Curve{"linear": charts.CurveLinear, "smooth": charts.CurveSmooth, "step": charts.CurveStep}
var curveCode = map[string]string{"smooth": "charts.CurveSmooth", "step": "charts.CurveStep"}

// yDomains are the choices of the YDomain parameter.
var yDomains = map[string]charts.Domain{"auto": {}, "0 to 100": {Min: 0, Max: 100}, "-50 to 50": {Min: -50, Max: 50}}
var domainCode = map[string]string{"0 to 100": "charts.Domain{Min: 0, Max: 100}", "-50 to 50": "charts.Domain{Min: -50, Max: 50}"}

// annotationSets are the choices of the Annotations parameter.
var annotationSets = map[string][]charts.Annotation{
	"none":  nil,
	"line":  {{Axis: charts.AxisY, At: 50, Label: kit.Lit("Target")}},
	"band":  {{Axis: charts.AxisY, At: 30, To: 45, Label: kit.Lit("Normal range")}},
	"event": {{Axis: charts.AxisX, At: timeBase + 3*3600, Label: kit.Lit("Deployment")}},
	"shade": {{Axis: charts.AxisY, At: 50, Shade: charts.ShadeBelow, Tone: charts.ToneWarning, Label: kit.Lit("Amount to keep")}},
}
var annotationCode = map[string]string{
	"line":  `[]charts.Annotation{{Axis: charts.AxisY, At: 50, Label: kit.Lit("Target")}}`,
	"band":  `[]charts.Annotation{{Axis: charts.AxisY, At: 30, To: 45, Label: kit.Lit("Normal range")}}`,
	"event": `[]charts.Annotation{{Axis: charts.AxisX, At: 1735700400, Label: kit.Lit("Deployment")}}`,
	"shade": `[]charts.Annotation{{Axis: charts.AxisY, At: 50, Shade: charts.ShadeBelow, Tone: charts.ToneWarning, Label: kit.Lit("Amount to keep")}}`,
}

func xyAnnotations(l *lab) []charts.Annotation {
	if l.s("annotations") != "event" {
		return annotationSets[l.s("annotations")]
	}
	if l.s("xScale") == "time" {
		return []charts.Annotation{{Axis: charts.AxisX, At: timeBase + 3*3600, Label: kit.Lit("Deployment")}}
	}
	return []charts.Annotation{{Axis: charts.AxisX, At: 2, Label: kit.Lit("Deployment")}}
}

var histogramAnnotationSets = map[string][]charts.Annotation{
	"none":      nil,
	"line":      annotationSets["line"],
	"band":      annotationSets["band"],
	"threshold": {{Axis: charts.AxisX, At: 15, Label: kit.Lit("15 ms target")}},
}
var histogramAnnotationCode = map[string]string{
	"line":      annotationCode["line"],
	"band":      annotationCode["band"],
	"threshold": `[]charts.Annotation{{Axis: charts.AxisX, At: 15, Label: kit.Lit("15 ms target")}}`,
}
var histogramMeasureCode = map[string]string{
	"frequency": "charts.HistogramRelativeFrequency",
	"density":   "charts.HistogramDensity",
}
var histogramEdgesCode = map[string]string{"exact": "[]float64{0, 10, 30}"}
var radarScaleCode = `[]charts.SpokeScale{{Domain: charts.Domain{Min: -10, Max: 10}, FormatValue: func(v float64) string { return strconv.FormatFloat(v, 'f', 0, 64) + " °C" }}, {Domain: charts.Domain{Min: 0, Max: 500}, FormatValue: func(v float64) string { return strconv.FormatFloat(v, 'f', 0, 64) + " ms" }}, {Domain: charts.Domain{Min: 0, Max: 1000}, FormatValue: func(v float64) string { return "$" + strconv.FormatFloat(v, 'f', 0, 64) }}}`
var radarAxisLabelCode = map[string]string{"wrap": "charts.LabelWrap", "truncate": "charts.LabelTruncate"}
var funnelMetricCode = map[string]string{"previous": "charts.FunnelConversionFromPrevious", "dropoff": "charts.FunnelDropOffFromPrevious"}
var funnelPlacementCode = map[string]string{"inside": "charts.FunnelLabelInside", "outside": "charts.FunnelLabelOutside"}
var funnelGapCode = map[string]string{"comfortable": "charts.StageGapComfortable", "spacious": "charts.StageGapSpacious"}

var formats = map[string]func(float64) string{"default": nil,
	"percent": func(v float64) string { return strconv.FormatFloat(v, 'f', -1, 64) + "%" },
	"ms":      func(v float64) string { return strconv.FormatFloat(v, 'f', -1, 64) + " ms" }}
var formatsFull = map[string]func(float64) string{"default": nil,
	"long": func(v float64) string { return time.Unix(int64(v), 0).UTC().Format("Monday 2 January 2006") }}
var formatFullCode = map[string]string{
	"long": `func(v float64) string { return time.Unix(int64(v), 0).UTC().Format("Monday 2 January 2006") }`}
var formatCode = map[string]string{
	"percent": `func(v float64) string { return strconv.FormatFloat(v, 'f', -1, 64) + "%" }`,
	"ms":      `func(v float64) string { return strconv.FormatFloat(v, 'f', -1, 64) + " ms" }`}

// seriesGetter reads the chosen preset, tracking the choice.
func seriesGetter(l *lab, preset func(name string, asTime bool) []charts.Series) rx.Getter[[]charts.Series] {
	return func(t *rx.Track) []charts.Series {
		return preset(l.sT(t, "series"), l.has("xScale") && l.sT(t, "xScale") == "time")
	}
}

func xyParams(first ...*param) []*param {
	p := append(first,
		cText("title", "Title", "Traffic this week"),
		cText("xTitle", "XTitle", "Day"), cText("yTitle", "YTitle", "Requests"),
		cChoice("xScale", "XScale", "linear", "linear", "time"),
		cChoice("yDomain", "YDomain", "auto", "auto", "0 to 100", "-50 to 50"),
		cChoice("annotations", "Annotations", "none", "none", "line", "band", "event", "shade"),

		legendParam(),
		cBehaviour("dataToggle", "DataToggle", true),
		cChoice("formatY", "FormatY", "default", "default", "percent", "ms"),
		cChoice("formatX", "FormatX", "default", "default", "percent", "ms"),
		cChoice("formatXFull", "FormatXFull", "default", "default", "long"))
	return p
}

func lineLab() *lab {
	return newLab("line", "Line", chartEvents(inlineLegend(xyParams(
		cData("series", "Series", "weekly", seriesPresets),
		cChoice("curve", "Curve", "linear", "linear", "smooth", "step"),
		cChoice("gaps", "Gaps", "connect", "connect", "break"),
		cChoice("styles", "Styles", "default", "default", "contrast", "fill"),
		cFlag("markers", "Markers", false))), "OnActive", "OnToggle"),
		func(ctx context.Context, l *lab) h.Node {
			o := charts.LineOpts{Common: cdemo(l), Title: l.txt("title"), Series: seriesGetter(l, seriesPreset), XTitle: l.txt("xTitle"), YTitle: l.txt("yTitle"),
				XScale: map[string]charts.XScale{"linear": charts.XLinear, "time": charts.XTime}[l.s("xScale")], Curve: curves[l.s("curve")], Markers: l.b("markers"),
				Gaps: map[string]charts.GapPolicy{"break": charts.GapBreak}[l.s("gaps")],
				Styles: func() []charts.LineStyle {
					switch l.s("styles") {
					case "fill":
						return []charts.LineStyle{{Fill: charts.LineFillStrong, FillFade: true}, {Weight: charts.StrokeThin}}
					case "contrast":
						return []charts.LineStyle{{Palette: 2, Weight: charts.StrokeStrong, Dash: charts.LineDashShort}, {Palette: 5, Weight: charts.StrokeThin, Dash: charts.LineDashDotted}}
					}
					return nil
				}(),
				YDomain: yDomains[l.s("yDomain")], Annotations: xyAnnotations(l), Legend: legends[l.s("legend")], DataToggle: l.b("dataToggle"),
				FormatY: formats[l.s("formatY")], FormatX: formats[l.s("formatX")], FormatXFull: formatsFull[l.s("formatXFull")]}
			if l.b("onActive") {
				o.OnActive = l.activeLog()
			}
			if l.b("onToggle") {
				o.OnToggle = l.toggleLog()
			}
			return cwide(charts.Line(ctx, o))
		}, func(t *rx.Track, l *lab) string {
			g := chartSource(t, l)
			g.str("title", "Title")
			g.add("Series", xySeriesCode(seriesGetter(l, seriesPreset)(t)))
			xyCode(g, true)
			g.from("curve", "Curve", curveCode)
			if l.sT(t, "gaps") == "break" {
				g.add("Gaps", "charts.GapBreak")
			}
			g.from("styles", "Styles", map[string]string{
				"fill":     "[]charts.LineStyle{{Fill: charts.LineFillStrong, FillFade: true}, {Weight: charts.StrokeThin}}",
				"contrast": "[]charts.LineStyle{{Palette: 2, Weight: charts.StrokeStrong, Dash: charts.LineDashShort}, {Palette: 5, Weight: charts.StrokeThin, Dash: charts.LineDashDotted}}"})
			g.yes("markers", "Markers")
			xyEvents(g)
			return g.call("Line")
		})
}

// xyCode writes the options Line, Area and Scatter share.
func xyCode(g *csrc, scale bool) {
	g.str("xTitle", "XTitle")
	g.str("yTitle", "YTitle")
	if scale && g.l.sT(g.t, "xScale") == "time" {
		g.add("XScale", "charts.XTime // x values are seconds since the Unix epoch")
	}
	g.from("yDomain", "YDomain", domainCode)
	if g.l.sT(g.t, "annotations") == "event" {
		if g.l.sT(g.t, "xScale") == "time" {
			g.add("Annotations", `[]charts.Annotation{{Axis: charts.AxisX, At: 1735700400, Label: kit.Lit("Deployment")}}`)
		} else {
			g.add("Annotations", `[]charts.Annotation{{Axis: charts.AxisX, At: 2, Label: kit.Lit("Deployment")}}`)
		}
	} else {
		g.from("annotations", "Annotations", annotationCode)
	}
	g.from("legend", "Legend", legendCode)
	g.yes("dataToggle", "DataToggle")
	g.from("formatY", "FormatY", formatCode)
	g.from("formatX", "FormatX", formatCode)
	g.from("formatXFull", "FormatXFull", formatFullCode)
}

func xyEvents(g *csrc) {
	g.on("OnActive", "func(a charts.Active) { /* the point under the keyboard or pointer */ }")
	g.on("OnToggle", "func(series int, visible bool) { /* a legend button was pressed */ }")
}

// ---- Area ------------------------------------------------------------------------

func areaLab() *lab {
	return newLab("area", "Area", chartEvents(inlineLegend(xyParams(
		cData("series", "Series", "weekly", seriesPresets),
		cChoice("curve", "Curve", "smooth", "linear", "smooth", "step"),
		cFlag("stacked", "Stacked", false),
		cChoice("stackAlignment", "StackAlignment", "strict", "strict", "union"),
		cFlag("normalize", "Normalize", false),
		cChoice("fill", "Fill", "standard", "subtle", "standard", "strong"),
		cFlag("fillFade", "FillFade", false),
		cFlag("markers", "Markers", false))), "OnActive", "OnToggle"),
		func(ctx context.Context, l *lab) h.Node {
			o := charts.AreaOpts{Common: cdemo(l), Title: l.txt("title"), Series: seriesGetter(l, seriesPreset), XTitle: l.txt("xTitle"), YTitle: l.txt("yTitle"),
				XScale: map[string]charts.XScale{"linear": charts.XLinear, "time": charts.XTime}[l.s("xScale")], Curve: curves[l.s("curve")], Stacked: l.b("stacked"), Markers: l.b("markers"),
				StackAlignment: map[string]charts.StackAlignment{"union": charts.StackUnion}[l.s("stackAlignment")], Normalize: l.b("normalize"), Fill: map[string]charts.FillStrength{"subtle": charts.FillSubtle, "strong": charts.FillStrong}[l.s("fill")], FillFade: l.b("fillFade"),
				YDomain: yDomains[l.s("yDomain")], Annotations: xyAnnotations(l), Legend: legends[l.s("legend")], DataToggle: l.b("dataToggle"),
				FormatY: formats[l.s("formatY")], FormatX: formats[l.s("formatX")], FormatXFull: formatsFull[l.s("formatXFull")]}
			if l.b("onActive") {
				o.OnActive = l.activeLog()
			}
			if l.b("onToggle") {
				o.OnToggle = l.toggleLog()
			}
			return cwide(charts.Area(ctx, o))
		}, func(t *rx.Track, l *lab) string {
			g := chartSource(t, l)
			g.str("title", "Title")
			g.add("Series", xySeriesCode(seriesGetter(l, seriesPreset)(t)))
			xyCode(g, true)
			if l.sT(t, "curve") != "smooth" {
				g.add("Curve", map[string]string{"linear": "charts.CurveLinear", "step": "charts.CurveStep"}[l.sT(t, "curve")])
			} else {
				g.add("Curve", "charts.CurveSmooth")
			}
			g.yes("stacked", "Stacked")
			g.from("stackAlignment", "StackAlignment", map[string]string{"union": "charts.StackUnion"})
			g.yes("normalize", "Normalize")
			g.from("fill", "Fill", map[string]string{"subtle": "charts.FillSubtle", "strong": "charts.FillStrong"})
			g.yes("fillFade", "FillFade")
			g.yes("markers", "Markers")
			xyEvents(g)
			return g.call("Area")
		})
}

// ---- Scatter ---------------------------------------------------------------------

func scatterLab() *lab {
	return newLab("scatter", "Scatter", chartEvents(xyParams(
		cData("series", "Series", "clusters", scatterPresets),
		cFlag("weights", "Weights", false),
		cChoice("markerStyles", "MarkerStyles", "default", "default", "circle"),
		cText("weightTitle", "WeightTitle", "Requests")), "OnActive", "OnToggle", "OnPoint"),
		func(ctx context.Context, l *lab) h.Node {
			o := charts.ScatterOpts{Common: cdemo(l), Title: l.txt("title"), XTitle: l.txt("xTitle"), YTitle: l.txt("yTitle"),
				Series: func(t *rx.Track) []charts.Series {
					return scatterPreset(l.sT(t, "series"), l.s("xScale") == "time")
				},
				XScale:  map[string]charts.XScale{"linear": charts.XLinear, "time": charts.XTime}[l.s("xScale")],
				YDomain: yDomains[l.s("yDomain")], Annotations: xyAnnotations(l), Legend: legends[l.s("legend")], DataToggle: l.b("dataToggle"),
				FormatY: formats[l.s("formatY")], FormatX: formats[l.s("formatX")], FormatXFull: formatsFull[l.s("formatXFull")]}
			if l.b("weights") {
				o.Weights = func(t *rx.Track) [][]float64 {
					return scatterWeights(scatterPreset(l.sT(t, "series"), l.s("xScale") == "time"))
				}
				o.WeightTitle = l.txt("weightTitle")
			}
			if l.s("markerStyles") == "circle" {
				o.MarkerStyles = []charts.MarkerStyle{{Shape: charts.MarkerCircle, MinSize: charts.MarkerSizeSmall, MaxSize: charts.MarkerSizeLarge}}
			}
			if l.b("onActive") {
				o.OnActive = l.activeLog()
			}
			if l.b("onToggle") {
				o.OnToggle = l.toggleLog()
			}
			if l.b("onPoint") {
				o.OnPoint = func(p charts.ScatterPoint) {
					l.logf("OnPoint(series " + strconv.Itoa(p.Series) + ", index " + strconv.Itoa(p.Index) + ", x " + strconv.FormatFloat(p.X, 'f', -1, 64) + ", y " + strconv.FormatFloat(p.Y, 'f', -1, 64) + ")")
				}
			}
			return cwide(charts.Scatter(ctx, o))
		}, func(t *rx.Track, l *lab) string {
			g := chartSource(t, l)
			g.str("title", "Title")
			g.add("Series", xySeriesCode(seriesGetter(l, scatterPreset)(t)))
			if l.bT(t, "weights") {
				g.add("Weights", "rx.Const([][]float64{{1, 2, 3, 4}, {2, 4, 6, 8}})")
				g.str("weightTitle", "WeightTitle")
				g.add("MarkerStyles", "[]charts.MarkerStyle{{Shape: charts.MarkerCircle, MinSize: charts.MarkerSizeSmall, MaxSize: charts.MarkerSizeLarge}}")
			}
			if l.sT(t, "markerStyles") == "circle" && !l.bT(t, "weights") {
				g.add("MarkerStyles", "[]charts.MarkerStyle{{Shape: charts.MarkerCircle, MinSize: charts.MarkerSizeSmall, MaxSize: charts.MarkerSizeLarge}}")
			}
			xyCode(g, true)
			xyEvents(g)
			g.on("OnPoint", "func(p charts.ScatterPoint) { /* p.Point includes raw X and Y */ }")
			return g.call("Scatter")
		})
}

// ---- Bar -------------------------------------------------------------------------

func labelsGetter(l *lab) rx.Getter[[]kit.Text] {
	return func(t *rx.Track) []kit.Text {
		if l.sT(t, "labels") == "none" {
			return nil
		}
		return kit.Lits(categoryPreset(l.sT(t, "series")).labels...)
	}
}

func barLab() *lab {
	return newLab("bar", "Bar", chartEvents([]*param{
		cData("series", "Series", "quarterly", categoryPresets),
		cChoice("labels", "Labels", "preset", "preset", "none"),
		cText("title", "Title", "Revenue by region"),
		cChoice("valueLabels", "ValueLabels", "auto", "auto", "segments", "total", "combined"),
		cChoice("categoryGap", "CategoryGap", "auto", "auto", "compact", "standard", "wide"),
		cChoice("seriesGap", "SeriesGap", "auto", "auto", "compact", "standard", "wide"),
		cText("valueTitle", "ValueTitle", "Revenue"), cText("categoryTitle", "CategoryTitle", "Quarter"),
		cFlag("horizontal", "Horizontal", false), cFlag("stacked", "Stacked", false), cFlag("showValues", "ShowValues", false),
		cChoice("domain", "Domain", "auto", "auto", "0 to 100", "-50 to 50"),
		cChoice("annotations", "Annotations", "none", "none", "line", "band", "shade"),
		cFlag("keys", "Keys", true), cFlag("selectedKeys", "SelectedKeys", true),
		legendParam(), cBehaviour("dataToggle", "DataToggle", true),
		cChoice("formatValue", "FormatValue", "default", "default", "percent", "ms"),
	}, "OnActive", "OnActivate", "OnToggle"), func(ctx context.Context, l *lab) h.Node {
		o := charts.BarOpts{Common: cdemo(l), Title: l.txt("title"), Labels: labelsGetter(l),
			Keys: func(t *rx.Track) []string {
				if !l.b("keys") {
					return nil
				}
				return categoryKeys(categoryPreset(l.sT(t, "series")).labels)
			},
			SelectedKeys: func(t *rx.Track) []string {
				if !l.b("selectedKeys") {
					return nil
				}
				labels := categoryPreset(l.sT(t, "series")).labels
				if len(labels) == 0 {
					return nil
				}
				return []string{categoryKeys(labels)[0]}
			},
			Series:     func(t *rx.Track) []charts.Values { return categoryPreset(l.sT(t, "series")).series },
			Horizontal: l.b("horizontal"), Stacked: l.b("stacked"), ShowValues: l.b("showValues"),
			ValueLabels: map[string]charts.BarLabels{"segments": charts.BarLabelsSegments, "total": charts.BarLabelsTotal, "combined": charts.BarLabelsCombined}[l.s("valueLabels")],
			CategoryGap: map[string]charts.BarGap{"compact": charts.BarGapCompact, "standard": charts.BarGapStandard, "wide": charts.BarGapWide}[l.s("categoryGap")],
			SeriesGap:   map[string]charts.BarGap{"compact": charts.BarGapCompact, "standard": charts.BarGapStandard, "wide": charts.BarGapWide}[l.s("seriesGap")],
			ValueTitle:  l.txt("valueTitle"), CategoryTitle: l.txt("categoryTitle"),
			Domain: yDomains[l.s("domain")], Annotations: annotationSets[l.s("annotations")], Legend: legends[l.s("legend")], DataToggle: l.b("dataToggle"),
			FormatValue: formats[l.s("formatValue")]}
		if l.b("onActive") {
			o.OnActive = l.activeLog()
		}
		if l.b("onActivate") {
			o.OnActivate = l.activateLog()
		}
		if l.b("onToggle") {
			o.OnToggle = l.toggleLog()
		}
		return cwide(charts.Bar(ctx, o))
	}, func(t *rx.Track, l *lab) string {
		g := chartSource(t, l)
		g.str("title", "Title")
		preset := categoryPreset(l.sT(t, "series"))
		if l.sT(t, "labels") != "none" && len(preset.labels) != 0 {
			quoted := make([]string, len(preset.labels))
			for i, label := range preset.labels {
				quoted[i] = strconv.Quote(label)
			}
			g.add("Labels", "rx.Const(kit.Lits("+strings.Join(quoted, ", ")+"))")
		}
		if l.b("keys") && len(preset.labels) > 0 {
			keys := categoryKeys(preset.labels)
			quoted := make([]string, len(keys))
			for i, key := range keys {
				quoted[i] = strconv.Quote(key)
			}
			g.add("Keys", "rx.Const([]string{"+strings.Join(quoted, ", ")+"})")
		}
		if l.b("selectedKeys") {
			selected := ""
			if len(preset.labels) > 0 {
				selected = categoryKeys(preset.labels)[0]
			}
			if selected != "" {
				g.add("SelectedKeys", "rx.Const([]string{"+strconv.Quote(selected)+"})")
			}
		}
		g.add("Series", categorySeriesCode(preset.series))
		g.yes("horizontal", "Horizontal")
		g.yes("stacked", "Stacked")
		g.yes("showValues", "ShowValues")
		g.from("valueLabels", "ValueLabels", map[string]string{"segments": "charts.BarLabelsSegments", "total": "charts.BarLabelsTotal", "combined": "charts.BarLabelsCombined"})
		g.from("categoryGap", "CategoryGap", map[string]string{"compact": "charts.BarGapCompact", "standard": "charts.BarGapStandard", "wide": "charts.BarGapWide"})
		g.from("seriesGap", "SeriesGap", map[string]string{"compact": "charts.BarGapCompact", "standard": "charts.BarGapStandard", "wide": "charts.BarGapWide"})
		g.str("valueTitle", "ValueTitle")
		g.str("categoryTitle", "CategoryTitle")
		g.from("domain", "Domain", domainCode)
		g.from("annotations", "Annotations", annotationCode)
		g.from("legend", "Legend", legendCode)
		g.yes("dataToggle", "DataToggle")
		g.from("formatValue", "FormatValue", formatCode)
		xyEvents(g)
		g.on("OnActivate", "func(a charts.Active) { /* open the record set for a.Key */ }")
		return g.call("Bar")
	})
}

// ---- Pie -------------------------------------------------------------------------

func pieLab() *lab {
	return newLab("pie", "Pie", chartEvents([]*param{
		cData("values", "Values", "traffic", sharePresets),
		cText("title", "Title", "Sessions by source"),
		cFlag("donut", "Donut", true), cText("centerLabel", "CenterLabel", "Sessions"), cFlag("showPercent", "ShowPercent", true),
		cChoice("ringWidth", "RingWidth", "auto", "auto", "thin", "standard", "thick"),
		cChoice("sliceLabels", "SliceLabels", "auto", "auto", "name", "value", "percent"),
		cChoice("minLabelShare", "MinLabelShare", "auto", "auto", "0.01", "0.04", "0.1"),
		cChoice("tableShares", "TableShares", "original", "original", "visible"),
		cFlag("keys", "Keys", true), cFlag("selectedKeys", "SelectedKeys", true),
		legendParam(), cBehaviour("dataToggle", "DataToggle", true),
		cChoice("formatValue", "FormatValue", "default", "default", "percent", "ms"),
	}, "OnActive", "OnActivate", "OnToggle"), func(ctx context.Context, l *lab) h.Node {
		o := charts.PieOpts{Common: cdemo(l), Title: l.txt("title"),
			Labels: func(t *rx.Track) []kit.Text { n, _ := sharePreset(l.sT(t, "values")); return kit.Lits(n...) },
			Values: func(t *rx.Track) []float64 { _, v := sharePreset(l.sT(t, "values")); return v },
			Keys: func(t *rx.Track) []string {
				if !l.b("keys") {
					return nil
				}
				n, _ := sharePreset(l.sT(t, "values"))
				return categoryKeys(n)
			},
			SelectedKeys: func(t *rx.Track) []string {
				if !l.b("selectedKeys") {
					return nil
				}
				labels, _ := sharePreset(l.sT(t, "values"))
				if len(labels) == 0 {
					return nil
				}
				return []string{categoryKeys(labels)[0]}
			},
			Donut: l.b("donut"), CenterLabel: l.txt("centerLabel"), ShowPercent: l.b("showPercent"),
			RingWidth:     map[string]charts.RingWidth{"thin": charts.RingWidthThin, "standard": charts.RingWidthStandard, "thick": charts.RingWidthThick}[l.s("ringWidth")],
			SliceLabels:   map[string]charts.SliceLabelMode{"name": charts.SliceLabelsName, "value": charts.SliceLabelsValue, "percent": charts.SliceLabelsPercent}[l.s("sliceLabels")],
			MinLabelShare: map[string]float64{"0.01": 0.01, "0.04": 0.04, "0.1": 0.1}[l.s("minLabelShare")],
			TableShares:   map[string]charts.ShareBasis{"visible": charts.ShareBasisVisible, "original": charts.ShareBasisOriginal}[l.s("tableShares")],
			Legend:        legends[l.s("legend")], DataToggle: l.b("dataToggle"),
			FormatValue: formats[l.s("formatValue")]}
		if l.b("onActive") {
			o.OnActive = l.activeLog()
		}
		if l.b("onActivate") {
			o.OnActivate = l.activateLog()
		}
		if l.b("onToggle") {
			o.OnToggle = l.toggleLog()
		}
		return cwide(charts.Pie(ctx, o))
	}, func(t *rx.Track, l *lab) string {
		g := chartSource(t, l)
		g.str("title", "Title")
		labels, values := sharePreset(l.sT(t, "values"))
		quoted := make([]string, len(labels))
		valueCode := make([]string, len(values))
		for i, label := range labels {
			quoted[i] = strconv.Quote(label)
		}
		for i, value := range values {
			valueCode[i] = strconv.FormatFloat(value, 'f', -1, 64)
		}
		if len(labels) > 0 {
			g.add("Labels", "rx.Const(kit.Lits("+strings.Join(quoted, ", ")+"))")
		}
		g.add("Values", "rx.Const([]float64{"+strings.Join(valueCode, ", ")+"})")
		if l.b("keys") && len(labels) > 0 {
			keys := categoryKeys(labels)
			quotedKeys := make([]string, len(keys))
			for i, key := range keys {
				quotedKeys[i] = strconv.Quote(key)
			}
			g.add("Keys", "rx.Const([]string{"+strings.Join(quotedKeys, ", ")+"})")
		}
		if l.b("selectedKeys") {
			if len(labels) > 0 {
				g.add("SelectedKeys", "rx.Const([]string{"+strconv.Quote(categoryKeys(labels)[0])+"})")
			}
		}
		g.yes("donut", "Donut")
		g.str("centerLabel", "CenterLabel")
		g.yes("showPercent", "ShowPercent")
		g.from("ringWidth", "RingWidth", map[string]string{"thin": "charts.RingWidthThin", "standard": "charts.RingWidthStandard", "thick": "charts.RingWidthThick"})
		g.from("sliceLabels", "SliceLabels", map[string]string{"name": "charts.SliceLabelsName", "value": "charts.SliceLabelsValue", "percent": "charts.SliceLabelsPercent"})
		g.from("minLabelShare", "MinLabelShare", map[string]string{"0.01": "0.01", "0.04": "0.04", "0.1": "0.1"})
		g.from("tableShares", "TableShares", map[string]string{"visible": "charts.ShareBasisVisible", "original": "charts.ShareBasisOriginal"})
		g.from("legend", "Legend", legendCode)
		g.yes("dataToggle", "DataToggle")
		g.from("formatValue", "FormatValue", formatCode)
		xyEvents(g)
		g.on("OnActivate", "func(a charts.Active) { /* open the record set for a.Key */ }")
		return g.call("Pie")
	})
}

// ---- Sparkline -------------------------------------------------------------------

func sparklabLab() *lab {
	return newLab("sparkline", "Sparkline", chartEvents([]*param{
		cData("values", "Values", "short", sparkPresets),
		cText("title", "Title", "Daily active users"),
		cFlag("area", "Area", false), cChoice("curve", "Curve", "smooth", "linear", "smooth", "step"),
		cChoice("domain", "Domain", "auto", "auto", "0 to 100", "-20 to 80"),
		cChoice("markers", "Markers", "last", "last", "none", "extrema", "last plus extrema"),
		cChoice("formatValue", "FormatValue", "default", "default", "percent", "ms"),
	}, "OnActive"), func(ctx context.Context, l *lab) h.Node {
		o := charts.SparklineOpts{Common: cdemo(l), Title: l.txt("title"),
			Values: func(t *rx.Track) []float64 { return sparkPreset(l.sT(t, "values")) },
			Area:   l.b("area"), Curve: curves[l.s("curve")],
			Domain:      map[string]charts.Domain{"0 to 100": {Min: 0, Max: 100}, "-20 to 80": {Min: -20, Max: 80}}[l.s("domain")],
			Markers:     map[string]charts.SparkMarkers{"none": charts.SparkMarkersNone, "extrema": charts.SparkMarkersExtrema, "last plus extrema": charts.SparkMarkersLastExtrema}[l.s("markers")],
			FormatValue: formats[l.s("formatValue")]}
		if l.b("onActive") {
			o.OnActive = l.activeLog()
		}
		return cwide(charts.Sparkline(ctx, o))
	}, func(t *rx.Track, l *lab) string {
		g := chartSource(t, l)
		g.str("title", "Title")
		values := sparkPreset(l.sT(t, "values"))
		valueCode := make([]string, len(values))
		for i, value := range values {
			valueCode[i] = strconv.FormatFloat(value, 'f', -1, 64)
		}
		g.add("Values", "rx.Const([]float64{"+strings.Join(valueCode, ", ")+"})")
		g.yes("area", "Area")
		g.from("curve", "Curve", curveCode)
		g.from("domain", "Domain", map[string]string{"0 to 100": "charts.Domain{Min: 0, Max: 100}", "-20 to 80": "charts.Domain{Min: -20, Max: 80}"})
		g.from("markers", "Markers", map[string]string{"none": "charts.SparkMarkersNone", "extrema": "charts.SparkMarkersExtrema", "last plus extrema": "charts.SparkMarkersLastExtrema"})
		g.from("formatValue", "FormatValue", formatCode)
		g.on("OnActive", "func(a charts.Active) { /* the value under the keyboard or pointer */ }")
		return g.call("Sparkline")
	})
}

// ---- Gauge -----------------------------------------------------------------------

func gaugeLab() *lab {
	return newLab("gauge", "Gauge", chartEvents([]*param{
		cChoice("style", "Style", "dial", "dial", "arc", "ring"),
		textParam("value", "Value", "42", false).in("content"),
		cText("title", "Title", "Pressure"),
		cText("engraving", "Engraving", "GoWebFrameWerks"),
		cChoice("revolution", "Revolution", "100", "100", "50", "1000"),
		cChoice("digits", "Digits", "3", "3", "4", "5"),
		cChoice("dialScale", "DialScale", "instrument", "instrument", "calibrated"),
		cChoice("dialReadout", "DialReadout", "counter", "counter", "formatted"),
		cText("ringDiameter", "RingDiameter", "200"), cText("ringThickness", "RingThickness", "16"),
		cFlag("unavailable", "Unavailable", false), cText("sublabel", "Sublabel", "Score"),
		cText("unit", "Unit", "kPa"),
		cText("min", "Min", "0"), cText("max", "Max", "100"),
		cChoice("bands", "Bands", "traffic", "none", "traffic"),
		cFlag("still", "Still", false), cBehaviour("dataToggle", "DataToggle", true),
		cChoice("formatValue", "FormatValue", "default", "default", "percent", "ms"),
	}, "OnValue"), func(ctx context.Context, l *lab) h.Node {
		o := charts.GaugeOpts{Common: cdemo(l), Title: l.txt("title"), Style: map[string]charts.GaugeStyle{"dial": charts.GaugeDial, "arc": charts.GaugeArc, "ring": charts.GaugeRing}[l.s("style")],
			DialScale:   map[string]charts.DialScale{"instrument": charts.DialScaleInstrument, "calibrated": charts.DialScaleCalibrated}[l.s("dialScale")],
			DialReadout: map[string]charts.DialReadout{"counter": charts.DialReadoutCounter, "formatted": charts.DialReadoutFormatted}[l.s("dialReadout")],
			Value:       func(t *rx.Track) float64 { return floatOr(l.sT(t, "value")) },
			Still:       l.b("still"), DataToggle: l.b("dataToggle"), FormatValue: formats[l.s("formatValue")], Unavailable: l.b("unavailable"), Sublabel: l.txt("sublabel")}
		if o.Style == charts.GaugeArc {
			o.Unit, o.Min, o.Max = l.txt("unit"), floatOr(l.s("min")), floatOr(l.s("max"))
		} else {
			o.Engraving, o.Revolution, o.Digits = l.txt("engraving"), floatOr(l.s("revolution")), int(floatOr(l.s("digits")))
		}
		if o.Style == charts.GaugeRing {
			o.Min, o.Max, o.Unit = floatOr(l.s("min")), floatOr(l.s("max")), l.txt("unit")
			o.RingDiameter, o.RingThickness = charts.GaugeDimension(floatOr(l.s("ringDiameter"))), charts.GaugeDimension(floatOr(l.s("ringThickness")))
		}
		if o.Style == charts.GaugeDial && o.DialReadout == charts.DialReadoutFormatted {
			o.Unit = l.txt("unit")
		}
		if o.Style == charts.GaugeArc && l.s("bands") == "traffic" {
			o.Bands = []charts.Band{{From: 0, To: 60, Tone: charts.ToneGood, Label: kit.Lit("Normal")}, {From: 60, To: 85, Tone: charts.ToneWarning, Label: kit.Lit("High")},
				{From: 85, To: 100, Tone: charts.ToneDanger, Label: kit.Lit("Critical")}}
		}
		l.watchValue(ctx, func(t *rx.Track) float64 { return floatOr(l.sT(t, "value")) })
		return cwide(charts.Gauge(ctx, o))
	}, func(t *rx.Track, l *lab) string {
		g := chartSource(t, l)
		g.str("title", "Title")
		g.add("Value", "value.Get // rx.Getter[float64]")
		arc := l.sT(t, "style") == "arc"
		ring := l.sT(t, "style") == "ring"
		if arc {
			g.add("Style", "charts.GaugeArc")
			g.str("unit", "Unit")
			g.numeric("min", "Min")
			g.numeric("max", "Max")
			if l.sT(t, "bands") == "traffic" {
				g.add("Bands", `[]charts.Band{{From: 0, To: 60, Tone: charts.ToneGood, Label: kit.Lit("Normal")}, {From: 60, To: 85, Tone: charts.ToneWarning, Label: kit.Lit("High")}, {From: 85, To: 100, Tone: charts.ToneDanger, Label: kit.Lit("Critical")}}`)
			}
		} else if ring {
			g.add("Style", "charts.GaugeRing")
			g.str("unit", "Unit")
			g.numeric("min", "Min")
			g.numeric("max", "Max")
			g.str("sublabel", "Sublabel")
			g.number("ringDiameter", "RingDiameter", "200")
			g.number("ringThickness", "RingThickness", "16")
			g.yes("unavailable", "Unavailable")
		} else {
			g.str("engraving", "Engraving")
			g.number("revolution", "Revolution", "100")
			g.number("digits", "Digits", "3")
			if l.sT(t, "dialScale") == "calibrated" {
				g.add("DialScale", "charts.DialScaleCalibrated")
			}
			if l.sT(t, "dialReadout") == "formatted" {
				g.add("DialReadout", "charts.DialReadoutFormatted")
				g.str("unit", "Unit")
			}
		}
		g.yes("still", "Still")
		g.yes("dataToggle", "DataToggle")
		g.from("formatValue", "FormatValue", formatCode)
		watch := ""
		if l.bT(t, "onValue") {
			watch = "rx.WatchSync(ctx, func(t *rx.Track) {\n\tv := value.Get(t) // runs now and after every change\n\t_ = v\n})\n\n"
		}
		valueInit := ""
		if l.bT(t, "onValue") {
			valueInit = "value := rx.New(42.0)\n\n"
		}
		return valueInit + watch + g.render("charts.Gauge(ctx, charts.GaugeOpts")
	})
}

func (g *csrc) number(key, field, def string) {
	if v := g.l.sT(g.t, key); v != def && v != "" {
		g.add(field, v)
	}
}

// floatOr parses a number, reading 0 for anything else.
func floatOr(s string) float64 {
	f, err := strconv.ParseFloat(strings.TrimSpace(s), 64)
	if err != nil {
		return 0
	}
	return f
}

// ---- Heatmap ---------------------------------------------------------------------

func heatLab() *lab {
	return newLab("heatmap", "Heatmap", chartEvents([]*param{
		cData("cells", "Cells", "week", gridPresets),
		cText("title", "Title", "Activity by time of day"),
		cFlag("showValues", "ShowValues", true),
		cChoice("domain", "Domain", "auto", "auto", "0 to 100"),
		cBehaviour("dataToggle", "DataToggle", true),
		cChoice("formatValue", "FormatValue", "default", "default", "percent", "ms"),
		cChoice("scale", "Scale", "sequential", "sequential", "diverging"), cChoice("missingStyle", "MissingStyle", "blank", "blank", "hatch"),
		cText("missingLabel", "MissingLabel", "No measurement"),
		cChoice("lowColor", "LowColor", "blue", "blue", "one", "two", "three"),
		cChoice("neutralColor", "NeutralColor", "one", "blue", "one", "two", "three"),
		cChoice("highColor", "HighColor", "three", "one", "two", "three", "four"),
	}, "OnActive", "OnCell"), func(ctx context.Context, l *lab) h.Node {
		o := charts.HeatmapOpts{Common: cdemo(l), Title: l.txt("title"),
			XLabels:    func(t *rx.Track) []kit.Text { xs, _, _ := gridPreset(l.sT(t, "cells")); return kit.Lits(xs...) },
			YLabels:    func(t *rx.Track) []kit.Text { _, ys, _ := gridPreset(l.sT(t, "cells")); return kit.Lits(ys...) },
			Cells:      func(t *rx.Track) [][]float64 { _, _, c := gridPreset(l.sT(t, "cells")); return c },
			ShowValues: l.b("showValues"), Domain: yDomains[l.s("domain")], DataToggle: l.b("dataToggle"), FormatValue: formats[l.s("formatValue")],
			Scale: map[string]charts.HeatScale{"sequential": charts.HeatSequential, "diverging": charts.HeatDiverging}[l.s("scale")], Center: 0,
			LowColor: heatColors[l.s("lowColor")], NeutralColor: heatColors[l.s("neutralColor")], HighColor: heatColors[l.s("highColor")],
			MissingLabel: l.txt("missingLabel"), MissingStyle: map[string]charts.HeatMissingStyle{"blank": charts.HeatMissingBlank, "hatch": charts.HeatMissingHatch}[l.s("missingStyle")]}
		if l.b("onActive") {
			o.OnActive = l.activeLog()
		}
		if l.b("onCell") {
			o.OnCell = func(c charts.HeatCell) {
				l.logf("OnCell(row " + strconv.Itoa(c.Row) + ", column " + strconv.Itoa(c.Column) + ", valid " + strconv.FormatBool(c.Valid) + ")")
			}
		}
		return cwide(charts.Heatmap(ctx, o))
	}, func(t *rx.Track, l *lab) string {
		g := chartSource(t, l)
		g.str("title", "Title")
		xs, ys, cells := gridPreset(l.sT(t, "cells"))
		g.add("XLabels", gridLabelsCode(xs))
		g.add("YLabels", gridLabelsCode(ys))
		g.add("Cells", gridCellsCode(cells))
		g.yes("showValues", "ShowValues")
		g.from("domain", "Domain", domainCode)
		g.yes("dataToggle", "DataToggle")
		g.from("formatValue", "FormatValue", formatCode)
		if l.sT(t, "scale") == "diverging" {
			g.add("Scale", "charts.HeatDiverging")
			g.add("Center", "0")
		}
		if l.sT(t, "missingStyle") == "hatch" {
			g.add("MissingStyle", "charts.HeatMissingHatch")
		}
		g.str("missingLabel", "MissingLabel")
		for _, colorField := range []string{"LowColor", "NeutralColor", "HighColor"} {
			key := strings.ToLower(colorField[:1]) + colorField[1:]
			if color := l.sT(t, key); color != map[string]string{"lowColor": "blue", "neutralColor": "one", "highColor": "three"}[key] {
				g.add(colorField, heatColorCode[color])
			}
		}
		g.on("OnActive", "func(a charts.Active) { /* the cell under the keyboard or pointer */ }")
		g.on("OnCell", "func(c charts.HeatCell) { /* includes missing cells */ }")
		return g.call("Heatmap")
	})
}

// ---- Histogram -------------------------------------------------------------------

func histLab() *lab {
	return newLab("histogram", "Histogram", chartEvents([]*param{
		cData("samples", "Samples", "normal", samplePresets),
		cText("title", "Title", "Response times"),
		cText("valueTitle", "ValueTitle", "Milliseconds"),
		cChoice("bins", "Bins", "0", "0", "5", "10", "20"),
		cChoice("edges", "Edges", "automatic", "automatic", "exact"),
		cChoice("measure", "Measure", "count", "count", "frequency", "density"),
		cChoice("domain", "Domain", "auto", "auto", "0 to 100"),
		cChoice("annotations", "Annotations", "none", "none", "line", "band", "threshold"),
		cBehaviour("dataToggle", "DataToggle", true),
		cChoice("formatValue", "FormatValue", "default", "default", "ms"),
	}, "OnActive"), func(ctx context.Context, l *lab) h.Node {
		o := charts.HistogramOpts{Common: cdemo(l), Title: l.txt("title"), ValueTitle: l.txt("valueTitle"), Bins: int(floatOr(l.s("bins"))),
			Samples: func(t *rx.Track) []float64 { return samplePreset(l.sT(t, "samples")) },
			Edges:   map[string][]float64{"exact": {0, 10, 30}}[l.s("edges")],
			Measure: map[string]charts.HistogramMeasure{"frequency": charts.HistogramRelativeFrequency, "density": charts.HistogramDensity}[l.s("measure")],
			Domain:  yDomains[l.s("domain")], Annotations: histogramAnnotationSets[l.s("annotations")], DataToggle: l.b("dataToggle"), FormatValue: formats[l.s("formatValue")]}
		if l.s("measure") != "count" {
			o.FormatMeasure = func(v float64) string { return strconv.FormatFloat(v, 'f', 3, 64) }
		}
		if l.b("onActive") {
			o.OnActive = l.activeLog()
		}
		return cwide(charts.Histogram(ctx, o))
	}, func(t *rx.Track, l *lab) string {
		g := chartSource(t, l)
		g.str("title", "Title")
		if l.sT(t, "samples") == "boundaries" {
			g.add("Samples", "rx.Const([]float64{0, 10, 30})")
		} else {
			g.add("Samples", "rx.Const("+floatListCode(samplePreset(l.sT(t, "samples")))+")")
		}
		g.str("valueTitle", "ValueTitle")
		g.number("bins", "Bins", "0")
		g.from("edges", "Edges", histogramEdgesCode)
		g.from("measure", "Measure", histogramMeasureCode)
		g.from("domain", "Domain", domainCode)
		g.from("annotations", "Annotations", histogramAnnotationCode)
		if l.sT(t, "measure") != "count" {
			g.add("FormatMeasure", `func(v float64) string { return strconv.FormatFloat(v, 'f', 3, 64) }`)
		}
		g.yes("dataToggle", "DataToggle")
		g.from("formatValue", "FormatValue", formatCode)
		g.on("OnActive", "func(a charts.Active) { /* the bin under the keyboard or pointer */ }")
		return g.call("Histogram")
	})
}

// ---- Radar -----------------------------------------------------------------------

func radarLab() *lab {
	return newLab("radar", "Radar", chartEvents([]*param{
		cData("series", "Series", "quarterly", categoryPresets),
		cText("title", "Title", "Skills profile"),
		cChoice("max", "Max", "0", "0", "50", "100"),
		cChoice("scales", "Spoke scales", "default", "default", "mixed"),
		cChoice("axisLabels", "AxisLabels", "automatic", "automatic", "wrap", "truncate"),
		legendParam(), cBehaviour("dataToggle", "DataToggle", true),
		cChoice("formatValue", "FormatValue", "default", "default", "percent", "ms"),
	}, "OnActive", "OnToggle"), func(ctx context.Context, l *lab) h.Node {
		o := charts.RadarOpts{Common: cdemo(l), Title: l.txt("title"), Max: floatOr(l.s("max")),
			Axes: func(t *rx.Track) []kit.Text {
				name := l.sT(t, "series")
				if l.sT(t, "scales") == "mixed" {
					name = "mixed"
				}
				return kit.Lits(categoryPreset(name).labels...)
			},
			Series: func(t *rx.Track) []charts.Values {
				name := l.sT(t, "series")
				if l.sT(t, "scales") == "mixed" {
					name = "mixed"
				}
				return categoryPreset(name).series
			},
			Scales: func() []charts.SpokeScale {
				if l.s("scales") == "mixed" {
					return mixedRadarScales()
				}
				return nil
			}(),
			AxisLabels: map[string]charts.LabelLayout{"wrap": charts.LabelWrap, "truncate": charts.LabelTruncate}[l.s("axisLabels")],
			Legend:     legends[l.s("legend")], DataToggle: l.b("dataToggle"), FormatValue: formats[l.s("formatValue")]}
		if l.b("onActive") {
			o.OnActive = l.activeLog()
		}
		if l.b("onToggle") {
			o.OnToggle = l.toggleLog()
		}
		return cwide(charts.Radar(ctx, o))
	}, func(t *rx.Track, l *lab) string {
		g := chartSource(t, l)
		g.str("title", "Title")
		presetName := l.sT(t, "series")
		if l.sT(t, "scales") == "mixed" {
			presetName = "mixed"
		}
		preset := categoryPreset(presetName)
		g.add("Axes", "rx.Const(kit.Lits("+quotedList(preset.labels)+"))")
		g.add("Series", categorySeriesCode(preset.series))
		g.number("max", "Max", "0")
		if l.sT(t, "scales") == "mixed" {
			g.add("Scales", radarScaleCode)
		}
		g.from("axisLabels", "AxisLabels", radarAxisLabelCode)
		g.from("legend", "Legend", legendCode)
		g.yes("dataToggle", "DataToggle")
		g.from("formatValue", "FormatValue", formatCode)
		xyEvents(g)
		return g.call("Radar")
	})
}

// ---- Funnel ----------------------------------------------------------------------

func funnelLab() *lab {
	return newLab("funnel", "Funnel", chartEvents([]*param{
		cData("values", "Values", "funnel", funnelPresets),
		cText("title", "Title", "Signup funnel"),
		cChoice("metric", "Metric", "first", "first", "previous", "dropoff"),
		cChoice("labelPlacement", "LabelPlacement", "automatic", "automatic", "inside", "outside"),
		cChoice("stageGap", "StageGap", "compact", "compact", "comfortable", "spacious"),
		cBehaviour("dataToggle", "DataToggle", true),
		cChoice("formatValue", "FormatValue", "default", "default", "percent", "ms"),
	}, "OnActive"), func(ctx context.Context, l *lab) h.Node {
		o := charts.FunnelOpts{Common: cdemo(l), Title: l.txt("title"),
			Labels:         func(t *rx.Track) []kit.Text { n, _ := sharePreset(l.sT(t, "values")); return kit.Lits(n...) },
			Values:         func(t *rx.Track) []float64 { _, v := sharePreset(l.sT(t, "values")); return v },
			Metric:         map[string]charts.FunnelMetric{"previous": charts.FunnelConversionFromPrevious, "dropoff": charts.FunnelDropOffFromPrevious}[l.s("metric")],
			LabelPlacement: map[string]charts.FunnelLabelPlacement{"inside": charts.FunnelLabelInside, "outside": charts.FunnelLabelOutside}[l.s("labelPlacement")],
			StageGap:       map[string]charts.StageGap{"comfortable": charts.StageGapComfortable, "spacious": charts.StageGapSpacious}[l.s("stageGap")],
			DataToggle:     l.b("dataToggle"), FormatValue: formats[l.s("formatValue")]}
		if l.b("onActive") {
			o.OnActive = l.activeLog()
		}
		return cwide(charts.Funnel(ctx, o))
	}, func(t *rx.Track, l *lab) string {
		g := chartSource(t, l)
		g.str("title", "Title")
		stageLabels, stageValues := sharePreset(l.sT(t, "values"))
		g.add("Labels", "rx.Const(kit.Lits("+quotedList(stageLabels)+"))")
		g.add("Values", "rx.Const("+floatListCode(stageValues)+")")
		g.from("metric", "Metric", funnelMetricCode)
		g.from("labelPlacement", "LabelPlacement", funnelPlacementCode)
		g.from("stageGap", "StageGap", funnelGapCode)
		g.yes("dataToggle", "DataToggle")
		g.from("formatValue", "FormatValue", formatCode)
		g.on("OnActive", "func(a charts.Active) { /* the stage under the keyboard or pointer */ }")
		return g.call("Funnel")
	})
}

// numeric writes a text field that holds a number, and nothing for any other text.
func (g *csrc) numeric(key, field string) {
	if v := strings.TrimSpace(g.l.sT(g.t, key)); v != "" {
		if _, err := strconv.ParseFloat(v, 64); err == nil {
			g.add(field, v)
		}
	}
}

func quotedList(values []string) string {
	parts := make([]string, len(values))
	for i, value := range values {
		parts[i] = strconv.Quote(value)
	}
	return strings.Join(parts, ", ")
}

// xySeriesCode embeds the same sample points the preview uses, including
// time coordinates and missing readings. Consumers need no private lab data.
func xySeriesCode(series []charts.Series) string {
	var b strings.Builder
	b.WriteString("rx.Const([]charts.Series{")
	for _, item := range series {
		b.WriteString("\n\t\t{Name: " + quote(item.Name.Resolve(context.Background())) + ", Points: []charts.Point{")
		for _, p := range item.Points {
			y := strconv.FormatFloat(p.Y, 'f', -1, 64)
			if math.IsNaN(p.Y) {
				y = "math.NaN()"
			}
			b.WriteString("{X: " + strconv.FormatFloat(p.X, 'f', -1, 64) + ", Y: " + y + "}, ")
		}
		b.WriteString("}")
		if len(item.Marks) > 0 {
			b.WriteString(", Marks: []charts.Mark{")
			for _, m := range item.Marks {
				b.WriteString("{Index: " + strconv.Itoa(m.Index) + ", Label: " + quote(m.Label.Resolve(context.Background())))
				if m.HideLabel {
					b.WriteString(", HideLabel: true")
				}
				if m.Tone == charts.ToneWarning {
					b.WriteString(", Tone: charts.ToneWarning")
				}
				b.WriteString("}, ")
			}
			b.WriteString("}")
		}
		b.WriteString("},")
	}
	b.WriteString("\n\t})")
	return b.String()
}

func floatListCode(values []float64) string {
	parts := make([]string, len(values))
	for i, value := range values {
		parts[i] = strconv.FormatFloat(value, 'f', -1, 64)
	}
	return "[]float64{" + strings.Join(parts, ", ") + "}"
}

func categorySeriesCode(series []charts.Values) string {
	parts := make([]string, len(series))
	for i, item := range series {
		parts[i] = "{Name: kit.Lit(" + strconv.Quote(item.Name.Resolve(context.Background())) + "), Values: " + floatListCode(item.Values) + "}"
	}
	return "rx.Const([]charts.Values{" + strings.Join(parts, ", ") + "})"
}

func mixedRadarScales() []charts.SpokeScale {
	return []charts.SpokeScale{
		{Domain: charts.Domain{Min: -10, Max: 10}, FormatValue: func(v float64) string { return strconv.FormatFloat(v, 'f', 0, 64) + " °C" }},
		{Domain: charts.Domain{Min: 0, Max: 500}, FormatValue: func(v float64) string { return strconv.FormatFloat(v, 'f', 0, 64) + " ms" }},
		{Domain: charts.Domain{Min: 0, Max: 1000}, FormatValue: func(v float64) string { return "$" + strconv.FormatFloat(v, 'f', 0, 64) }},
	}
}
