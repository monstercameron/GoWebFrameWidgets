package pages

import "maps"

func init() { maps.Copy(controlRef, chartRef) }

// The rows every chart shares, written once.
func r(name, typ, def, doc, key string) refRow { return refRow{name, typ, def, doc, key} }

var (
	rTitle    = r("Title", "kit.Text", "none", "The chart's visible and accessible name. Without it the name is 'Untitled chart'.", "title")
	rLegend   = r("Legend", "charts.LegendPos", "LegendAuto", "LegendAuto (shown for two or more series), LegendNone, LegendTop, LegendBottom or, for Line and Area, LegendInline. A legend button hides or shows its series. LegendInline names each line at its end with the FormatY value of its last point, falls back to LegendTop where the labels do not fit or with more than four series, and cannot hide series. Other charts treat it as LegendAuto.", "legend")
	rToggle   = r("DataToggle", "bool", "false", "Offers a 'Show data' switch for the data table. The table is always in the page for assistive technology.", "dataToggle")
	rActive   = r("OnActive", "func(charts.Active)", "nil", "Inspection changed. Active includes stable Key and SeriesKey when supplied; this callback never opens a record set.", "onActive")
	rActivate = r("OnActivate", "func(charts.Active)", "nil", "A deliberate Enter, click, touch or data-table activation. Unlike OnActive, it never fires while arrow keys inspect points.", "onActivate")
	rOnTog    = r("OnToggle", "func(series int, visible bool)", "nil", "A legend button hid or showed a series.", "onToggle")
	rNotes    = r("Annotations", "[]charts.Annotation", "none", "Reference lines (At) and bands (At to To) on the AxisY or AxisX, each with a Label. Shade: ShadeBelow or ShadeAbove makes At a threshold with that side shaded to the end of the axis. Tone colours any of them (ToneGood, ToneWarning, ToneDanger). The description names each one.", "annotations")
)

// xyRows are the rows of Line, Area and Scatter around their own.
func xyRows(own ...refRow) []refRow {
	rows := []refRow{rTitle, r("Series", "rx.Getter[[]charts.Series]", "required", "Named runs of Points. Use rx.Const(v) for fixed data or signal.Get for live data. Marks single out points: each has the Index of its point, a Label for the drawing, tooltip, announcement, description and table, HideLabel, a Tone and an optional Draw for SVG of your own.", "series")}
	rows = append(rows, own...)
	return append(rows,
		r("XScale", "charts.XScale", "XLinear", "XLinear, or XTime when X is seconds since the Unix epoch: the ticks fall on days, months and years.", "xScale"),
		r("XTitle", "kit.Text", "none", "Caption of the horizontal axis.", "xTitle"),
		r("YTitle", "kit.Text", "none", "Caption of the vertical axis.", "yTitle"),
		r("YDomain", "charts.Domain", "follows the data", "Fixed {Min, Max} of the vertical axis. Zero is the data's own range.", "yDomain"),
		rNotes, rLegend, rToggle,
		r("FormatX", "func(float64) string", "locale number or date", "Formats the horizontal axis and, unless FormatXFull is set, the tooltip, announcement and table. Without it, XTime shows the date alone when every point is at midnight UTC.", "formatX"),
		r("FormatXFull", "func(float64) string", "locale number or date", "Formats x in the tooltip, announcement and table. FormatX keeps the axis.", "formatXFull"),
		r("FormatY", "func(float64) string", "locale number", "Formats the vertical axis, tooltips and the table.", "formatY"),
		rActive, rOnTog)
}

// chartRef documents each chart's own options, keyed by lab id.
var chartRef = map[string][]refRow{
	"combo":       ComboReference(),
	"waterfall":   WaterfallReference(),
	"treemap":     TreemapReference(),
	"boxplot":     BoxPlotReference(),
	"rangeband":   RangeBandReference(),
	"candlestick": CandlestickReference(),
	"sankey":      SankeyReference(),
	"sharebar":    ShareBarReference(),
	"line": xyRows(
		r("Curve", "charts.Curve", "CurveLinear", "CurveLinear, CurveSmooth (monotone, never overshoots the data) or CurveStep.", "curve"),
		r("Gaps", "charts.GapPolicy", "GapConnect", "GapConnect joins finite readings. GapBreak splits at a finite X with a missing Y; finite isolated readings stay available to keyboard navigation.", "gaps"),
		r("Styles", "[]charts.LineStyle", "nil", "Per-source-series palette slot, token stroke weight and contrast dash preset, and Fill (LineFillStandard, LineFillSubtle, LineFillStrong) with FillFade for the area down to zero, so a filled and a plain line share a chart. Empty entries keep the existing series style.", "styles"),
		r("Markers", "bool", "false", "A marker on every point. Contrast mode always draws them.", "markers")),
	"area": xyRows(
		r("Curve", "charts.Curve", "CurveLinear", "CurveLinear, CurveSmooth or CurveStep.", "curve"),
		r("Stacked", "bool", "false", "Adds each series to the ones before it. Series share their x values.", "stacked"),
		r("StackAlignment", "charts.StackAlignment", "StackStrict", "StackStrict requires identical finite X values and falls back to separate areas on mismatch. StackUnion aligns the union and uses zero for absent values; duplicate X values are rejected.", "stackAlignment"),
		r("Normalize", "bool", "false", "For nonnegative data, show each series as a share of the visible total at each X; enabling it also enables stacking. Active.Value remains the source value.", "normalize"),
		r("Fill", "charts.FillStrength", "FillStandard", "FillSubtle, FillStandard or FillStrong changes opacity without changing geometry; contrast hatching remains visible.", "fill"),
		r("FillFade", "bool", "false", "The fill fades out towards zero, or towards the foot of the band when stacked.", "fillFade"),
		r("Markers", "bool", "false", "A marker on every point.", "markers")),
	"scatter": append(xyRows(
		r("Weights", "rx.Getter[[][]float64]", "nil", "Optional positive per-source-point values. Marker area follows weight; invalid or nonpositive values use the default radius.", "weights"),
		r("WeightTitle", "kit.Text", "Weight", "Heading for the weight column in the data table.", "weightTitle"),
		r("MarkerStyles", "[]charts.MarkerStyle", "nil", "Per-series marker shape, palette slot and token-based size bounds. Empty styles keep the existing shape cycle and radius.", "markerStyles")),
		r("OnPoint", "func(charts.ScatterPoint)", "nil", "A deliberate point activation with raw X and Y, source series and index, and optional weight.", "onPoint")),
	"bar": {
		rTitle,
		r("Labels", "rx.Getter[[]kit.Text]", "1, 2, 3...", "One label for each category.", "labels"),
		r("Keys", "rx.Getter[[]string]", "nil", "Stable category keys shared with other views. A key keeps its palette slot and selected state when categories reorder.", "keys"),
		r("SelectedKeys", "rx.Getter[[]string]", "nil", "Stable category keys to mark as selected.", "selectedKeys"),
		r("Series", "rx.Getter[[]charts.Values]", "required", "One run of values for each series; grouped by category. Set Values.Key for stable series identity, and Values.Slot to pin a colour.", "series"),
		r("Horizontal", "bool", "false", "Bars run sideways and the categories run down.", "horizontal"),
		r("Stacked", "bool", "false", "Stacks the series instead of grouping them.", "stacked"),
		r("ShowValues", "bool", "false", "Prints the value on each bar that has room.", "showValues"),
		r("ValueLabels", "charts.BarLabels", "BarLabelsAuto", "BarLabelsAuto follows ShowValues; BarLabelsSegments labels fitting bars, BarLabelsTotal labels positive and negative stack ends, and BarLabelsCombined does both.", "valueLabels"),
		r("CategoryGap", "charts.BarGap", "BarGapAuto", "Category spacing preset: BarGapCompact, BarGapStandard or BarGapWide.", "categoryGap"),
		r("SeriesGap", "charts.BarGap", "BarGapAuto", "Spacing between grouped series; ignored when Stacked is true.", "seriesGap"),
		r("ValueTitle", "kit.Text", "none", "Caption of the value axis.", "valueTitle"),
		r("CategoryTitle", "kit.Text", "none", "Caption of the category axis.", "categoryTitle"),
		r("Domain", "charts.Domain", "follows the data", "Fixed range of the value axis.", "domain"),
		rNotes, rLegend, rToggle,
		r("FormatValue", "func(float64) string", "locale number", "Formats values on the axis, bars and table.", "formatValue"),
		rActive, rActivate, rOnTog,
	},
	"pie": {
		rTitle,
		r("Labels", "rx.Getter[[]kit.Text]", "Slice 1, 2...", "One label for each slice.", ""),
		r("Values", "rx.Getter[[]float64]", "required", "One value for each slice. Negative values are skipped.", "values"),
		r("Keys", "rx.Getter[[]string]", "nil", "Stable slice keys shared with other views. A key keeps its palette slot and selected state when slices reorder.", "keys"),
		r("SelectedKeys", "rx.Getter[[]string]", "nil", "Stable slice keys to mark as selected.", "selectedKeys"),
		r("Donut", "bool", "false", "Cuts a hole and prints the total in it.", "donut"),
		r("CenterLabel", "kit.Text", "Total", "The caption under the total of a donut.", "centerLabel"),
		r("ShowPercent", "bool", "false", "Prints each slice's share beside it.", "showPercent"),
		r("RingWidth", "charts.RingWidth", "RingWidthAuto", "Inner-radius ratio: RingWidthThin, RingWidthStandard or RingWidthThick.", "ringWidth"),
		r("SliceLabels", "charts.SliceLabelMode", "SliceLabelsAuto", "SliceLabelsAuto follows ShowPercent; choose names, formatted values or visible-total percentages.", "sliceLabels"),
		r("MinLabelShare", "float64", "0", "Hide outside labels whose share of visible slices is below this fraction. Zero uses the legacy four-percent threshold for ShowPercent.", "minLabelShare"),
		r("TableShares", "charts.ShareBasis", "ShareBasisAuto", "ShareBasisOriginal uses all positive slices; ShareBasisVisible uses visible positive slices and leaves hidden shares blank.", "tableShares"),
		rLegend, rToggle,
		r("FormatValue", "func(float64) string", "locale number", "Formats values in tooltips and the table.", "formatValue"),
		rActive, rActivate, rOnTog,
	},
	"sparkline": {
		rTitle,
		r("Values", "rx.Getter[[]float64]", "required", "The series. It fills its container's width and shows no axes or tooltip.", "values"),
		r("Area", "bool", "false", "Fills under the line.", "area"),
		r("Curve", "charts.Curve", "CurveLinear", "CurveLinear, CurveSmooth or CurveStep.", "curve"),
		r("Domain", "charts.Domain", "follows the data", "A fixed vertical range shared by related sparklines. Readings outside it are clipped in the drawing, not in the table or callbacks.", "domain"),
		r("Markers", "charts.SparkMarkers", "SparkMarkersLast", "Marks the last finite reading, none, extrema or last plus extrema. Coincident extrema share a marker.", "markers"),
		r("FormatValue", "func(float64) string", "locale number", "Formats values in the announcements and the table.", "formatValue"),
		rActive,
	},
	"gauge": {
		rTitle,
		r("Value", "rx.Getter[float64]", "0", "The reading. The needle settles on it like an instrument unless Still is set.", "value"),
		r("Style", "charts.GaugeStyle", "GaugeDial", "GaugeDial is the instrument of the GoWebFrameWerks site; GaugeArc is a flat arc with bands; GaugeRing is a complete progress ring.", "style"),
		r("DialScale", "charts.DialScale", "DialScaleInstrument", "Instrument labels are 0 to 90; DialScaleCalibrated labels tenths of Revolution.", "dialScale"),
		r("DialReadout", "charts.DialReadout", "DialReadoutCounter", "DialReadoutFormatted uses FormatValue and Unit instead of the padded counter.", "dialReadout"),
		r("Revolution", "float64", "100", "Dial: the value one turn of the red needle covers.", "revolution"),
		r("Digits", "int", "3", "Dial: digits of the readout counter.", "digits"),
		r("Engraving", "kit.Text", "none", "Dial: the engraving under the counter.", "engraving"),
		r("Min", "float64", "0", "Arc or ring: the bottom of the scale.", "min"),
		r("Max", "float64", "100", "Arc or ring: the top of the scale. Zero reads as 100.", "max"),
		r("Unit", "kit.Text", "none", "Shown beside arc and ring readings, or a formatted dial reading.", "unit"),
		r("Bands", "[]charts.Band", "none", "Arc: zones with a From, To, Tone (ToneGood, ToneWarning, ToneDanger) and a Label that names the zone.", "bands"),
		r("Still", "bool", "false", "Jump to each reading instead of settling. Reduced motion does this on its own.", "still"),
		rToggle,
		r("FormatValue", "func(float64) string", "locale number", "Formats arc and ring readings, formatted dial readings and table values.", "formatValue"),
		r("RingDiameter", "charts.GaugeDimension", "200", "GaugeRing diameter; zero uses the default.", "ringDiameter"),
		r("RingThickness", "charts.GaugeDimension", "16", "GaugeRing stroke thickness; zero uses the default.", "ringThickness"),
		r("Sublabel", "kit.Text", "none", "GaugeRing caption below its central reading.", "sublabel"),
		r("Unavailable", "bool", "false", "Omits the numeric meter value and shows an unavailable reading.", "unavailable"),
		r("UnavailableLabel", "kit.Text", "localized unavailable", "Localized replacement for the ring's unavailable reading.", ""),
	},
	"heatmap": {
		rTitle,
		r("XLabels", "rx.Getter[[]kit.Text]", "1, 2, 3...", "One label for each column.", "cells"),
		r("YLabels", "rx.Getter[[]kit.Text]", "1, 2, 3...", "One label for each row.", "cells"),
		r("Cells", "rx.Getter[[][]float64]", "required", "Rows of values, top row first.", "cells"),
		r("ShowValues", "bool", "false", "Prints the value in each cell that has room.", "showValues"),
		r("Domain", "charts.Domain", "follows the data", "The range the shade covers.", "domain"),
		r("Scale", "charts.HeatScale", "HeatSequential", "HeatSequential maps low to high; HeatDiverging maps around Center.", "scale"),
		r("Center", "float64", "0", "Neutral value for HeatDiverging, when it lies inside the domain.", "scale"),
		r("LowColor", "charts.HeatColor", "HeatColorBlue", "Stock token used at the low end of the heat scale.", "lowColor"),
		r("NeutralColor", "charts.HeatColor", "HeatColorBlue", "Stock token used at Center for HeatDiverging.", "neutralColor"),
		r("HighColor", "charts.HeatColor", "HeatColorBlue", "Stock token used at the high end of the heat scale.", "highColor"),
		r("MissingLabel", "kit.Text", "localized No measurement", "Accessible tooltip and table label for a ragged or nonfinite cell.", "cells"),
		r("MissingStyle", "charts.HeatMissingStyle", "HeatMissingBlank", "HeatMissingBlank leaves absent cells blank; HeatMissingHatch adds a token hatch.", "cells"),
		rToggle,
		r("FormatValue", "func(float64) string", "locale number", "Formats values in cells, tooltips and the table.", "formatValue"),
		r("OnCell", "func(charts.HeatCell)", "nil", "Reports every active coordinate, including missing cells; OnActive remains present values only.", "onCell"),
		rActive,
	},
	"histogram": {
		rTitle,
		r("Samples", "rx.Getter[[]float64]", "required", "The raw measurements. The chart bins them.", "samples"),
		r("Bins", "int", "0", "Number of bins. Zero picks one from the sample size.", "bins"),
		r("Edges", "[]float64", "automatic", "Finite, strictly increasing interval boundaries. When valid, these take precedence over Bins; the final interval includes its upper edge.", "edges"),
		r("Measure", "charts.HistogramMeasure", "HistogramCount", "HistogramCount, HistogramRelativeFrequency or HistogramDensity. Density is normalised so the bar areas sum to one.", "measure"),
		r("FormatMeasure", "func(float64) string", "locale number", "Formats counts, relative frequencies or density independently from sample edges.", "measure"),
		r("ValueTitle", "kit.Text", "none", "Caption of the horizontal sample axis.", "valueTitle"),
		r("Domain", "charts.Domain", "follows the data", "Fixed range of the selected measure axis.", "domain"),
		rNotes, rToggle,
		r("FormatValue", "func(float64) string", "locale number", "Formats the bin edges.", "formatValue"),
		rActive,
	},
	"radar": {
		rTitle,
		r("Axes", "rx.Getter[[]kit.Text]", "required", "One label for each spoke.", "series"),
		r("Series", "rx.Getter[[]charts.Values]", "required", "One run of values for each series.", "series"),
		r("Max", "float64", "follows the data", "The outer ring. Zero follows the data.", "max"),
		r("Scales", "[]charts.SpokeScale", "none", "Optional per-spoke Domain and FormatValue entries aligned to Axes. Unspecified or invalid domains use the chart range.", "scales"),
		r("AxisLabels", "charts.LabelLayout", "LabelAutomatic", "LabelAutomatic truncates long labels, LabelWrap wraps at word boundaries and LabelTruncate explicitly truncates.", "axisLabels"),
		rLegend, rToggle,
		r("FormatValue", "func(float64) string", "locale number", "Formats values in tooltips and the table.", "formatValue"),
		rActive, rOnTog,
	},
	"funnel": {
		rTitle,
		r("Labels", "rx.Getter[[]kit.Text]", "Stage 1, 2...", "One label for each stage, widest first.", "values"),
		r("Values", "rx.Getter[[]float64]", "required", "One value for each stage.", "values"),
		r("Metric", "charts.FunnelMetric", "FunnelShareOfFirst", "FunnelShareOfFirst, FunnelConversionFromPrevious or FunnelDropOffFromPrevious. The first stage has no previous-stage metric.", "metric"),
		r("LabelPlacement", "charts.FunnelLabelPlacement", "FunnelLabelAutomatic", "FunnelLabelAutomatic chooses a readable position; FunnelLabelInside or FunnelLabelOutside forces it.", "labelPlacement"),
		r("StageGap", "charts.StageGap", "StageGapCompact", "StageGapCompact, StageGapComfortable or StageGapSpacious use design-system spacing tokens.", "stageGap"),
		rToggle,
		r("FormatValue", "func(float64) string", "locale number", "Formats values in the stages and the table.", "formatValue"),
		rActive,
	},
}
