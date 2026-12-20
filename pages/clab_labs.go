package pages

import (
	"context"
	"github.com/monstercameron/GoWebFrameWerks/css"
	"strconv"
	"strings"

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
	return []*lab{lineLab(), areaLab(), barLab(), pieLab(), sparklabLab(), scatterLab(), gaugeLab(), heatLab(), histLab(), radarLab(), funnelLab()}
}

var wideChart = ds.Lazy{Build: func() css.Sheet { return ds.SX("align-self: stretch; min-width: 0") }}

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

var legends = map[string]charts.LegendPos{"auto": charts.LegendAuto, "none": charts.LegendNone, "top": charts.LegendTop, "bottom": charts.LegendBottom}

var legendCode = map[string]string{"none": "charts.LegendNone", "top": "charts.LegendTop", "bottom": "charts.LegendBottom"}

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
	"none": nil,
	"line": {{Axis: charts.AxisY, At: 50, Label: kit.Lit("Target")}},
	"band": {{Axis: charts.AxisY, At: 30, To: 45, Label: kit.Lit("Normal range")}},
}
var annotationCode = map[string]string{
	"line": `[]charts.Annotation{{Axis: charts.AxisY, At: 50, Label: kit.Lit("Target")}}`,
	"band": `[]charts.Annotation{{Axis: charts.AxisY, At: 30, To: 45, Label: kit.Lit("Normal range")}}`,
}

var formats = map[string]func(float64) string{"default": nil,
	"percent": func(v float64) string { return strconv.FormatFloat(v, 'f', -1, 64) + "%" },
	"ms":      func(v float64) string { return strconv.FormatFloat(v, 'f', -1, 64) + " ms" }}
var formatCode = map[string]string{
	"percent": `func(v float64) string { return strconv.FormatFloat(v, 'f', -1, 64) + "%" }`,
	"ms":      `func(v float64) string { return strconv.FormatFloat(v, 'f', -1, 64) + " ms" }`}

// seriesGetter reads the chosen preset, tracking the choice.
func seriesGetter(l *lab, preset func(name string, asTime bool) []charts.Series) rx.Getter[[]charts.Series] {
	asTime := l.has("xScale") && l.s("xScale") == "time"
	return func(t *rx.Track) []charts.Series { return preset(l.sT(t, "series"), asTime) }
}

func xyParams(first ...*param) []*param {
	p := append(first,
		cText("title", "Title", "Traffic this week"),
		cText("xTitle", "XTitle", "Day"), cText("yTitle", "YTitle", "Requests"),
		cChoice("xScale", "XScale", "linear", "linear", "time"),
		cChoice("yDomain", "YDomain", "auto", "auto", "0 to 100", "-50 to 50"),
		cChoice("annotations", "Annotations", "none", "none", "line", "band"),
		legendParam(),
		cBehaviour("dataToggle", "DataToggle", true),
		cChoice("formatY", "FormatY", "default", "default", "percent", "ms"),
		cChoice("formatX", "FormatX", "default", "default", "percent", "ms"))
	return p
}

func lineLab() *lab {
	return newLab("line", "Line", chartEvents(xyParams(
		cData("series", "Series", "weekly", seriesPresets),
		cChoice("curve", "Curve", "linear", "linear", "smooth", "step"),
		cFlag("markers", "Markers", false)), "OnActive", "OnToggle"),
		func(ctx context.Context, l *lab) h.Node {
			o := charts.LineOpts{Common: cdemo(l), Title: l.txt("title"), Series: seriesGetter(l, seriesPreset), XTitle: l.txt("xTitle"), YTitle: l.txt("yTitle"),
				XScale: map[string]charts.XScale{"linear": charts.XLinear, "time": charts.XTime}[l.s("xScale")], Curve: curves[l.s("curve")], Markers: l.b("markers"),
				YDomain: yDomains[l.s("yDomain")], Annotations: annotationSets[l.s("annotations")], Legend: legends[l.s("legend")], DataToggle: l.b("dataToggle"),
				FormatY: formats[l.s("formatY")], FormatX: formats[l.s("formatX")]}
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
			g.add("Series", "rx.Const(series) // []charts.Series; any getter works: signal.Get")
			xyCode(g, true)
			g.from("curve", "Curve", curveCode)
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
	g.from("annotations", "Annotations", annotationCode)
	g.from("legend", "Legend", legendCode)
	g.yes("dataToggle", "DataToggle")
	g.from("formatY", "FormatY", formatCode)
	g.from("formatX", "FormatX", formatCode)
}

func xyEvents(g *csrc) {
	g.on("OnActive", "func(a charts.Active) { /* the point under the keyboard or pointer */ }")
	g.on("OnToggle", "func(series int, visible bool) { /* a legend button was pressed */ }")
}

// ---- Area ------------------------------------------------------------------------

func areaLab() *lab {
	return newLab("area", "Area", chartEvents(xyParams(
		cData("series", "Series", "weekly", seriesPresets),
		cChoice("curve", "Curve", "smooth", "linear", "smooth", "step"),
		cFlag("stacked", "Stacked", false),
		cFlag("markers", "Markers", false)), "OnActive", "OnToggle"),
		func(ctx context.Context, l *lab) h.Node {
			o := charts.AreaOpts{Common: cdemo(l), Title: l.txt("title"), Series: seriesGetter(l, seriesPreset), XTitle: l.txt("xTitle"), YTitle: l.txt("yTitle"),
				XScale: map[string]charts.XScale{"linear": charts.XLinear, "time": charts.XTime}[l.s("xScale")], Curve: curves[l.s("curve")], Stacked: l.b("stacked"), Markers: l.b("markers"),
				YDomain: yDomains[l.s("yDomain")], Annotations: annotationSets[l.s("annotations")], Legend: legends[l.s("legend")], DataToggle: l.b("dataToggle"),
				FormatY: formats[l.s("formatY")], FormatX: formats[l.s("formatX")]}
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
			g.add("Series", "rx.Const(series) // []charts.Series")
			xyCode(g, true)
			if l.sT(t, "curve") != "smooth" {
				g.add("Curve", map[string]string{"linear": "charts.CurveLinear", "step": "charts.CurveStep"}[l.sT(t, "curve")])
			} else {
				g.add("Curve", "charts.CurveSmooth")
			}
			g.yes("stacked", "Stacked")
			g.yes("markers", "Markers")
			xyEvents(g)
			return g.call("Area")
		})
}

// ---- Scatter ---------------------------------------------------------------------

func scatterLab() *lab {
	return newLab("scatter", "Scatter", chartEvents(xyParams(
		cData("series", "Series", "clusters", scatterPresets)), "OnActive", "OnToggle"),
		func(ctx context.Context, l *lab) h.Node {
			o := charts.ScatterOpts{Common: cdemo(l), Title: l.txt("title"), XTitle: l.txt("xTitle"), YTitle: l.txt("yTitle"),
				Series: func(t *rx.Track) []charts.Series {
					return scatterPreset(l.sT(t, "series"), l.s("xScale") == "time")
				},
				XScale:  map[string]charts.XScale{"linear": charts.XLinear, "time": charts.XTime}[l.s("xScale")],
				YDomain: yDomains[l.s("yDomain")], Annotations: annotationSets[l.s("annotations")], Legend: legends[l.s("legend")], DataToggle: l.b("dataToggle"),
				FormatY: formats[l.s("formatY")], FormatX: formats[l.s("formatX")]}
			if l.b("onActive") {
				o.OnActive = l.activeLog()
			}
			if l.b("onToggle") {
				o.OnToggle = l.toggleLog()
			}
			return cwide(charts.Scatter(ctx, o))
		}, func(t *rx.Track, l *lab) string {
			g := chartSource(t, l)
			g.str("title", "Title")
			g.add("Series", "rx.Const(series) // []charts.Series")
			xyCode(g, true)
			xyEvents(g)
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
		cText("valueTitle", "ValueTitle", "Revenue"), cText("categoryTitle", "CategoryTitle", "Quarter"),
		cFlag("horizontal", "Horizontal", false), cFlag("stacked", "Stacked", false), cFlag("showValues", "ShowValues", false),
		cChoice("domain", "Domain", "auto", "auto", "0 to 100", "-50 to 50"),
		cChoice("annotations", "Annotations", "none", "none", "line", "band"),
		legendParam(), cBehaviour("dataToggle", "DataToggle", true),
		cChoice("formatValue", "FormatValue", "default", "default", "percent", "ms"),
	}, "OnActive", "OnToggle"), func(ctx context.Context, l *lab) h.Node {
		o := charts.BarOpts{Common: cdemo(l), Title: l.txt("title"), Labels: labelsGetter(l),
			Series:     func(t *rx.Track) []charts.Values { return categoryPreset(l.sT(t, "series")).series },
			Horizontal: l.b("horizontal"), Stacked: l.b("stacked"), ShowValues: l.b("showValues"), ValueTitle: l.txt("valueTitle"), CategoryTitle: l.txt("categoryTitle"),
			Domain: yDomains[l.s("domain")], Annotations: annotationSets[l.s("annotations")], Legend: legends[l.s("legend")], DataToggle: l.b("dataToggle"),
			FormatValue: formats[l.s("formatValue")]}
		if l.b("onActive") {
			o.OnActive = l.activeLog()
		}
		if l.b("onToggle") {
			o.OnToggle = l.toggleLog()
		}
		return cwide(charts.Bar(ctx, o))
	}, func(t *rx.Track, l *lab) string {
		g := chartSource(t, l)
		g.str("title", "Title")
		if l.sT(t, "labels") != "none" {
			g.add("Labels", "rx.Const(kit.Lits(\"Q1\", \"Q2\", \"Q3\", \"Q4\"))")
		}
		g.add("Series", "rx.Const(series) // []charts.Values")
		g.yes("horizontal", "Horizontal")
		g.yes("stacked", "Stacked")
		g.yes("showValues", "ShowValues")
		g.str("valueTitle", "ValueTitle")
		g.str("categoryTitle", "CategoryTitle")
		g.from("domain", "Domain", domainCode)
		g.from("annotations", "Annotations", annotationCode)
		g.from("legend", "Legend", legendCode)
		g.yes("dataToggle", "DataToggle")
		g.from("formatValue", "FormatValue", formatCode)
		xyEvents(g)
		return g.call("Bar")
	})
}

// ---- Pie -------------------------------------------------------------------------

func pieLab() *lab {
	return newLab("pie", "Pie", chartEvents([]*param{
		cData("values", "Values", "traffic", sharePresets),
		cText("title", "Title", "Sessions by source"),
		cFlag("donut", "Donut", true), cText("centerLabel", "CenterLabel", "Sessions"), cFlag("showPercent", "ShowPercent", true),
		legendParam(), cBehaviour("dataToggle", "DataToggle", true),
		cChoice("formatValue", "FormatValue", "default", "default", "percent", "ms"),
	}, "OnActive", "OnToggle"), func(ctx context.Context, l *lab) h.Node {
		o := charts.PieOpts{Common: cdemo(l), Title: l.txt("title"),
			Labels: func(t *rx.Track) []kit.Text { n, _ := sharePreset(l.sT(t, "values")); return kit.Lits(n...) },
			Values: func(t *rx.Track) []float64 { _, v := sharePreset(l.sT(t, "values")); return v },
			Donut:  l.b("donut"), CenterLabel: l.txt("centerLabel"), ShowPercent: l.b("showPercent"), Legend: legends[l.s("legend")], DataToggle: l.b("dataToggle"),
			FormatValue: formats[l.s("formatValue")]}
		if l.b("onActive") {
			o.OnActive = l.activeLog()
		}
		if l.b("onToggle") {
			o.OnToggle = l.toggleLog()
		}
		return cwide(charts.Pie(ctx, o))
	}, func(t *rx.Track, l *lab) string {
		g := chartSource(t, l)
		g.str("title", "Title")
		g.add("Labels", "rx.Const(kit.Lits(\"Search\", \"Direct\", \"Social\"))")
		g.add("Values", "rx.Const([]float64{420, 310, 160})")
		g.yes("donut", "Donut")
		g.str("centerLabel", "CenterLabel")
		g.yes("showPercent", "ShowPercent")
		g.from("legend", "Legend", legendCode)
		g.yes("dataToggle", "DataToggle")
		g.from("formatValue", "FormatValue", formatCode)
		xyEvents(g)
		return g.call("Pie")
	})
}

// ---- Sparkline -------------------------------------------------------------------

func sparklabLab() *lab {
	return newLab("sparkline", "Sparkline", chartEvents([]*param{
		cData("values", "Values", "short", sparkPresets),
		cText("title", "Title", "Daily active users"),
		cFlag("area", "Area", false), cChoice("curve", "Curve", "smooth", "linear", "smooth", "step"),
		cChoice("formatValue", "FormatValue", "default", "default", "percent", "ms"),
	}, "OnActive"), func(ctx context.Context, l *lab) h.Node {
		o := charts.SparklineOpts{Common: cdemo(l), Title: l.txt("title"),
			Values: func(t *rx.Track) []float64 { return sparkPreset(l.sT(t, "values")) },
			Area:   l.b("area"), Curve: curves[l.s("curve")], FormatValue: formats[l.s("formatValue")]}
		if l.b("onActive") {
			o.OnActive = l.activeLog()
		}
		return cwide(charts.Sparkline(ctx, o))
	}, func(t *rx.Track, l *lab) string {
		g := chartSource(t, l)
		g.str("title", "Title")
		g.add("Values", "rx.Const([]float64{4, 7, 6, 9, 12, 10})")
		g.yes("area", "Area")
		g.from("curve", "Curve", curveCode)
		g.from("formatValue", "FormatValue", formatCode)
		g.on("OnActive", "func(a charts.Active) { /* the value under the keyboard or pointer */ }")
		return g.call("Sparkline")
	})
}

// ---- Gauge -----------------------------------------------------------------------

func gaugeLab() *lab {
	return newLab("gauge", "Gauge", chartEvents([]*param{
		cChoice("style", "Style", "dial", "dial", "arc"),
		textParam("value", "Value", "42", false).in("content"),
		cText("title", "Title", "Pressure"),
		cText("engraving", "Engraving", "GoWebFrameWerks"),
		cChoice("revolution", "Revolution", "100", "100", "50", "1000"),
		cChoice("digits", "Digits", "3", "3", "4", "5"),
		cText("unit", "Unit", "kPa"),
		cText("min", "Min", "0"), cText("max", "Max", "100"),
		cChoice("bands", "Bands", "traffic", "none", "traffic"),
		cFlag("still", "Still", false), cBehaviour("dataToggle", "DataToggle", true),
		cChoice("formatValue", "FormatValue", "default", "default", "percent", "ms"),
	}, "OnValue"), func(ctx context.Context, l *lab) h.Node {
		o := charts.GaugeOpts{Common: cdemo(l), Title: l.txt("title"), Style: map[string]charts.GaugeStyle{"dial": charts.GaugeDial, "arc": charts.GaugeArc}[l.s("style")],
			Value: func(t *rx.Track) float64 { return floatOr(l.sT(t, "value")) },
			Still: l.b("still"), DataToggle: l.b("dataToggle"), FormatValue: formats[l.s("formatValue")]}
		if o.Style == charts.GaugeArc {
			o.Unit, o.Min, o.Max = l.txt("unit"), floatOr(l.s("min")), floatOr(l.s("max"))
		} else {
			o.Engraving, o.Revolution, o.Digits = l.txt("engraving"), floatOr(l.s("revolution")), int(floatOr(l.s("digits")))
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
		if arc {
			g.add("Style", "charts.GaugeArc")
			g.str("unit", "Unit")
			g.numeric("min", "Min")
			g.numeric("max", "Max")
			if l.sT(t, "bands") == "traffic" {
				g.add("Bands", `[]charts.Band{{From: 0, To: 60, Tone: charts.ToneGood, Label: kit.Lit("Normal")}, {From: 60, To: 85, Tone: charts.ToneWarning, Label: kit.Lit("High")}, {From: 85, To: 100, Tone: charts.ToneDanger, Label: kit.Lit("Critical")}}`)
			}
		} else {
			g.str("engraving", "Engraving")
			g.number("revolution", "Revolution", "100")
			g.number("digits", "Digits", "3")
		}
		g.yes("still", "Still")
		g.yes("dataToggle", "DataToggle")
		g.from("formatValue", "FormatValue", formatCode)
		return l.watchCode(t) + g.render("charts.Gauge(ctx, charts.GaugeOpts")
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
	}, "OnActive"), func(ctx context.Context, l *lab) h.Node {
		o := charts.HeatmapOpts{Common: cdemo(l), Title: l.txt("title"),
			XLabels:    func(t *rx.Track) []kit.Text { xs, _, _ := gridPreset(l.sT(t, "cells")); return kit.Lits(xs...) },
			YLabels:    func(t *rx.Track) []kit.Text { _, ys, _ := gridPreset(l.sT(t, "cells")); return kit.Lits(ys...) },
			Cells:      func(t *rx.Track) [][]float64 { _, _, c := gridPreset(l.sT(t, "cells")); return c },
			ShowValues: l.b("showValues"), Domain: yDomains[l.s("domain")], DataToggle: l.b("dataToggle"), FormatValue: formats[l.s("formatValue")]}
		if l.b("onActive") {
			o.OnActive = l.activeLog()
		}
		return cwide(charts.Heatmap(ctx, o))
	}, func(t *rx.Track, l *lab) string {
		g := chartSource(t, l)
		g.str("title", "Title")
		g.add("XLabels", `rx.Const(kit.Lits("Mon", "Tue", "Wed"))`)
		g.add("YLabels", `rx.Const(kit.Lits("Morning", "Evening"))`)
		g.add("Cells", "rx.Const([][]float64{{3, 5, 2}, {8, 1, 4}})")
		g.yes("showValues", "ShowValues")
		g.from("domain", "Domain", domainCode)
		g.yes("dataToggle", "DataToggle")
		g.from("formatValue", "FormatValue", formatCode)
		g.on("OnActive", "func(a charts.Active) { /* the cell under the keyboard or pointer */ }")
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
		cChoice("domain", "Domain", "auto", "auto", "0 to 100"),
		cChoice("annotations", "Annotations", "none", "none", "line", "band"),
		cBehaviour("dataToggle", "DataToggle", true),
		cChoice("formatValue", "FormatValue", "default", "default", "ms"),
	}, "OnActive"), func(ctx context.Context, l *lab) h.Node {
		o := charts.HistogramOpts{Common: cdemo(l), Title: l.txt("title"), ValueTitle: l.txt("valueTitle"), Bins: int(floatOr(l.s("bins"))),
			Samples: func(t *rx.Track) []float64 { return samplePreset(l.sT(t, "samples")) },
			Domain:  yDomains[l.s("domain")], Annotations: annotationSets[l.s("annotations")], DataToggle: l.b("dataToggle"), FormatValue: formats[l.s("formatValue")]}
		if l.b("onActive") {
			o.OnActive = l.activeLog()
		}
		return cwide(charts.Histogram(ctx, o))
	}, func(t *rx.Track, l *lab) string {
		g := chartSource(t, l)
		g.str("title", "Title")
		g.add("Samples", "rx.Const(samples) // []float64")
		g.str("valueTitle", "ValueTitle")
		g.number("bins", "Bins", "0")
		g.from("domain", "Domain", domainCode)
		g.from("annotations", "Annotations", annotationCode)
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
		legendParam(), cBehaviour("dataToggle", "DataToggle", true),
		cChoice("formatValue", "FormatValue", "default", "default", "percent", "ms"),
	}, "OnActive", "OnToggle"), func(ctx context.Context, l *lab) h.Node {
		o := charts.RadarOpts{Common: cdemo(l), Title: l.txt("title"), Max: floatOr(l.s("max")),
			Axes:   func(t *rx.Track) []kit.Text { return kit.Lits(categoryPreset(l.sT(t, "series")).labels...) },
			Series: func(t *rx.Track) []charts.Values { return categoryPreset(l.sT(t, "series")).series },
			Legend: legends[l.s("legend")], DataToggle: l.b("dataToggle"), FormatValue: formats[l.s("formatValue")]}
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
		g.add("Axes", `rx.Const(kit.Lits("Speed", "Power", "Range", "Comfort"))`)
		g.add("Series", "rx.Const(series) // []charts.Values")
		g.number("max", "Max", "0")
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
		cBehaviour("dataToggle", "DataToggle", true),
		cChoice("formatValue", "FormatValue", "default", "default", "percent", "ms"),
	}, "OnActive"), func(ctx context.Context, l *lab) h.Node {
		o := charts.FunnelOpts{Common: cdemo(l), Title: l.txt("title"),
			Labels:     func(t *rx.Track) []kit.Text { n, _ := sharePreset(l.sT(t, "values")); return kit.Lits(n...) },
			Values:     func(t *rx.Track) []float64 { _, v := sharePreset(l.sT(t, "values")); return v },
			DataToggle: l.b("dataToggle"), FormatValue: formats[l.s("formatValue")]}
		if l.b("onActive") {
			o.OnActive = l.activeLog()
		}
		return cwide(charts.Funnel(ctx, o))
	}, func(t *rx.Track, l *lab) string {
		g := chartSource(t, l)
		g.str("title", "Title")
		g.add("Labels", `rx.Const(kit.Lits("Visited", "Signed up", "Subscribed"))`)
		g.add("Values", "rx.Const([]float64{12000, 4800, 1100})")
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
