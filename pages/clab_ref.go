package pages

import "maps"

func init() { maps.Copy(controlRef, chartRef) }

// The rows every chart shares, written once.
func r(name, typ, def, doc, key string) refRow { return refRow{name, typ, def, doc, key} }

var (
	rTitle  = r("Title", "kit.Text", "none", "The chart's visible and accessible name. Without it the name is 'Untitled chart'.", "title")
	rLegend = r("Legend", "charts.LegendPos", "LegendAuto", "LegendAuto (shown for two or more series), LegendNone, LegendTop or LegendBottom. A legend button hides or shows its series.", "legend")
	rToggle = r("DataToggle", "bool", "false", "Offers a 'Show data' switch for the data table. The table is always in the page for assistive technology.", "dataToggle")
	rActive = r("OnActive", "func(charts.Active)", "nil", "The point under the pointer or the keyboard changed: its series, index, label and value.", "onActive")
	rOnTog  = r("OnToggle", "func(series int, visible bool)", "nil", "A legend button hid or showed a series.", "onToggle")
	rNotes  = r("Annotations", "[]charts.Annotation", "none", "Reference lines (At) and bands (At to To) on the AxisY or AxisX, each with a Label.", "annotations")
)

// xyRows are the rows of Line, Area and Scatter around their own.
func xyRows(own ...refRow) []refRow {
	rows := []refRow{rTitle, r("Series", "rx.Getter[[]charts.Series]", "required", "Named runs of Points. Use rx.Const(v) for fixed data or signal.Get for live data.", "series")}
	rows = append(rows, own...)
	return append(rows,
		r("XScale", "charts.XScale", "XLinear", "XLinear, or XTime when X is seconds since the Unix epoch: the ticks fall on days, months and years.", "xScale"),
		r("XTitle", "kit.Text", "none", "Caption of the horizontal axis.", "xTitle"),
		r("YTitle", "kit.Text", "none", "Caption of the vertical axis.", "yTitle"),
		r("YDomain", "charts.Domain", "follows the data", "Fixed {Min, Max} of the vertical axis. Zero is the data's own range.", "yDomain"),
		rNotes, rLegend, rToggle,
		r("FormatX", "func(float64) string", "locale number or date", "Formats the horizontal axis and the table.", "formatX"),
		r("FormatY", "func(float64) string", "locale number", "Formats the vertical axis, tooltips and the table.", "formatY"),
		rActive, rOnTog)
}

// chartRef documents each chart's own options, keyed by lab id.
var chartRef = map[string][]refRow{
	"line": xyRows(
		r("Curve", "charts.Curve", "CurveLinear", "CurveLinear, CurveSmooth (monotone, never overshoots the data) or CurveStep.", "curve"),
		r("Markers", "bool", "false", "A marker on every point. Contrast mode always draws them.", "markers")),
	"area": xyRows(
		r("Curve", "charts.Curve", "CurveLinear", "CurveLinear, CurveSmooth or CurveStep.", "curve"),
		r("Stacked", "bool", "false", "Adds each series to the ones before it. Series share their x values.", "stacked"),
		r("Markers", "bool", "false", "A marker on every point.", "markers")),
	"scatter": xyRows(),
	"bar": {
		rTitle,
		r("Labels", "rx.Getter[[]kit.Text]", "1, 2, 3...", "One label for each category.", "labels"),
		r("Series", "rx.Getter[[]charts.Values]", "required", "One run of values for each series; grouped by category.", "series"),
		r("Horizontal", "bool", "false", "Bars run sideways and the categories run down.", "horizontal"),
		r("Stacked", "bool", "false", "Stacks the series instead of grouping them.", "stacked"),
		r("ShowValues", "bool", "false", "Prints the value on each bar that has room.", "showValues"),
		r("ValueTitle", "kit.Text", "none", "Caption of the value axis.", "valueTitle"),
		r("CategoryTitle", "kit.Text", "none", "Caption of the category axis.", "categoryTitle"),
		r("Domain", "charts.Domain", "follows the data", "Fixed range of the value axis.", "domain"),
		rNotes, rLegend, rToggle,
		r("FormatValue", "func(float64) string", "locale number", "Formats values on the axis, bars and table.", "formatValue"),
		rActive, rOnTog,
	},
	"pie": {
		rTitle,
		r("Labels", "rx.Getter[[]kit.Text]", "Slice 1, 2...", "One label for each slice.", ""),
		r("Values", "rx.Getter[[]float64]", "required", "One value for each slice. Negative values are skipped.", "values"),
		r("Donut", "bool", "false", "Cuts a hole and prints the total in it.", "donut"),
		r("CenterLabel", "kit.Text", "Total", "The caption under the total of a donut.", "centerLabel"),
		r("ShowPercent", "bool", "false", "Prints each slice's share beside it.", "showPercent"),
		rLegend, rToggle,
		r("FormatValue", "func(float64) string", "locale number", "Formats values in tooltips and the table.", "formatValue"),
		rActive, rOnTog,
	},
	"sparkline": {
		rTitle,
		r("Values", "rx.Getter[[]float64]", "required", "The series. It fills its container's width and shows no axes or tooltip.", "values"),
		r("Area", "bool", "false", "Fills under the line.", "area"),
		r("Curve", "charts.Curve", "CurveLinear", "CurveLinear, CurveSmooth or CurveStep.", "curve"),
		r("FormatValue", "func(float64) string", "locale number", "Formats values in the announcements and the table.", "formatValue"),
		rActive,
	},
	"gauge": {
		rTitle,
		r("Value", "rx.Getter[float64]", "0", "The reading. The needle settles on it like an instrument unless Still is set.", "value"),
		r("Style", "charts.GaugeStyle", "GaugeDial", "GaugeDial is the instrument of the GoWebFrameWerks site; GaugeArc is a flat arc with bands.", "style"),
		r("Revolution", "float64", "100", "Dial: the value one turn of the red needle covers.", "revolution"),
		r("Digits", "int", "3", "Dial: digits of the readout counter.", "digits"),
		r("Engraving", "kit.Text", "none", "Dial: the engraving under the counter.", "engraving"),
		r("Min", "float64", "0", "Arc: the bottom of the scale.", "min"),
		r("Max", "float64", "100", "Arc: the top of the scale. Zero reads as 100.", "max"),
		r("Unit", "kit.Text", "none", "Arc: shown beside the value.", "unit"),
		r("Bands", "[]charts.Band", "none", "Arc: zones with a From, To, Tone (ToneGood, ToneWarning, ToneDanger) and a Label that names the zone.", "bands"),
		r("Still", "bool", "false", "Jump to each reading instead of settling. Reduced motion does this on its own.", "still"),
		rToggle,
		r("FormatValue", "func(float64) string", "locale number", "Formats the reading of the arc and the table.", "formatValue"),
	},
	"heatmap": {
		rTitle,
		r("XLabels", "rx.Getter[[]kit.Text]", "1, 2, 3...", "One label for each column.", "cells"),
		r("YLabels", "rx.Getter[[]kit.Text]", "1, 2, 3...", "One label for each row.", "cells"),
		r("Cells", "rx.Getter[[][]float64]", "required", "Rows of values, top row first.", "cells"),
		r("ShowValues", "bool", "false", "Prints the value in each cell that has room.", "showValues"),
		r("Domain", "charts.Domain", "follows the data", "The range the shade covers.", "domain"),
		rToggle,
		r("FormatValue", "func(float64) string", "locale number", "Formats values in cells, tooltips and the table.", "formatValue"),
		rActive,
	},
	"histogram": {
		rTitle,
		r("Samples", "rx.Getter[[]float64]", "required", "The raw measurements. The chart bins them.", "samples"),
		r("Bins", "int", "0", "Number of bins. Zero picks one from the sample size.", "bins"),
		r("ValueTitle", "kit.Text", "none", "Caption of the horizontal axis. The vertical axis counts samples.", "valueTitle"),
		r("Domain", "charts.Domain", "follows the data", "Fixed range of the count axis.", "domain"),
		rNotes, rToggle,
		r("FormatValue", "func(float64) string", "locale number", "Formats the bin edges.", "formatValue"),
		rActive,
	},
	"radar": {
		rTitle,
		r("Axes", "rx.Getter[[]kit.Text]", "required", "One label for each spoke.", "series"),
		r("Series", "rx.Getter[[]charts.Values]", "required", "One run of values for each series.", "series"),
		r("Max", "float64", "follows the data", "The outer ring. Zero follows the data.", "max"),
		rLegend, rToggle,
		r("FormatValue", "func(float64) string", "locale number", "Formats values in tooltips and the table.", "formatValue"),
		rActive, rOnTog,
	},
	"funnel": {
		rTitle,
		r("Labels", "rx.Getter[[]kit.Text]", "Stage 1, 2...", "One label for each stage, widest first.", "values"),
		r("Values", "rx.Getter[[]float64]", "required", "One value for each stage.", "values"),
		rToggle,
		r("FormatValue", "func(float64) string", "locale number", "Formats values in the stages and the table.", "formatValue"),
		rActive,
	},
}
