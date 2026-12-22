package charts

// GapPolicy controls how Line treats missing readings.
type GapPolicy int

// The line gap policies.
const (
	// GapConnect preserves the historical behavior and connects finite readings.
	GapConnect GapPolicy = iota
	// GapBreak splits a line at any finite X whose Y is not finite.
	GapBreak
)

// StrokeWeight selects a token-based line width.
type StrokeWeight int

// The line stroke weights.
const (
	// StrokeRegular uses the existing series stroke width.
	StrokeRegular StrokeWeight = iota
	// StrokeThin uses the chart's border width token.
	StrokeThin
	// StrokeStrong uses the chart's accent border width token.
	StrokeStrong
)

// LineDash selects one of the chart palette's contrast-mode dash patterns.
type LineDash int

// The line dash presets.
const (
	// LineDashPalette uses the series' default palette dash.
	LineDashPalette LineDash = iota
	// LineDashSolid requests the first contrast dash token.
	LineDashSolid
	// LineDashShort requests the second contrast dash token.
	LineDashShort
	// LineDashDotted requests the third contrast dash token.
	LineDashDotted
	// LineDashLong requests the fourth contrast dash token.
	LineDashLong
)

// LineFill fills the area between one line of a Line chart and zero.
type LineFill int

// The line fills.
const (
	// LineFillNone draws the line alone.
	LineFillNone LineFill = iota
	// LineFillStandard uses the opacity of FillStandard.
	LineFillStandard
	// LineFillSubtle uses the opacity of FillSubtle.
	LineFillSubtle
	// LineFillStrong uses the opacity of FillStrong.
	LineFillStrong
)

// LineStyle overrides a source series' palette slot, width and dash pattern,
// and can fill the area under it. Zero values preserve the chart's existing
// series styling.
type LineStyle struct {
	Palette int
	Weight  StrokeWeight
	Dash    LineDash
	// Fill fills down to zero, as Area does, so one filled line and plain ones
	// share a chart. While a filled line is shown, the axis includes zero
	// unless YDomain is set.
	Fill LineFill
	// FillFade lets Fill fade out towards zero.
	FillFade bool
}

// StackAlignment controls how stacked areas associate values across series.
type StackAlignment int

// The stacked area alignment policies.
const (
	// StackStrict requires every drawable series to have identical finite X values.
	StackStrict StackAlignment = iota
	// StackUnion aligns on all finite X values and treats absent values as zero.
	StackUnion
)

// FillStrength selects a token-based area fill opacity.
type FillStrength int

// The area fill strengths.
const (
	// FillStandard uses the existing chart fill opacity.
	FillStandard FillStrength = iota
	// FillSubtle uses a reduced chart fill opacity.
	FillSubtle
	// FillStrong uses an increased chart fill opacity.
	FillStrong
)

// MarkerShape selects a scatter marker shape.
type MarkerShape int

// The scatter marker shapes.
const (
	// MarkerDefault keeps the existing per-series shape cycle.
	MarkerDefault MarkerShape = iota
	// MarkerCircle draws a circular point.
	MarkerCircle
	// MarkerSquare draws a square point.
	MarkerSquare
	// MarkerDiamond draws a diamond point.
	MarkerDiamond
	// MarkerTriangle draws a triangle point.
	MarkerTriangle
)

// MarkerSize selects a chart-token marker size bound.
type MarkerSize int

// The marker size presets.
const (
	// MarkerSizeDefault uses the radius derived from the chart point token.
	MarkerSizeDefault MarkerSize = iota
	// MarkerSizeSmall uses the compact chart point token.
	MarkerSizeSmall
	// MarkerSizeRegular uses the regular chart point token.
	MarkerSizeRegular
	// MarkerSizeLarge uses the active point token for a size bound.
	MarkerSizeLarge
)

// MarkerStyle controls one scatter series' marker shape, palette slot and size range.
// Zero values preserve the existing shape cycle and point size.
type MarkerStyle struct {
	Shape   MarkerShape
	Palette int
	MinSize MarkerSize
	MaxSize MarkerSize
}

// ScatterPoint describes a source point and its optional bubble weight.
type ScatterPoint struct {
	Point
	Series    int
	Index     int
	Weight    float64
	HasWeight bool
}
