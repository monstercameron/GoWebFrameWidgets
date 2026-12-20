package charts

// BarLabels selects the values printed on bars.
type BarLabels uint8

const (
	// BarLabelsAuto preserves ShowValues as the legacy switch for segment labels.
	BarLabelsAuto BarLabels = iota
	// BarLabelsSegments prints values on bars or stacked segments when they fit.
	BarLabelsSegments
	// BarLabelsTotal prints positive and negative stack totals at their ends.
	BarLabelsTotal
	// BarLabelsCombined prints fitting segment values and both stack totals.
	BarLabelsCombined
)

// BarGap selects a token-backed spacing preset for bars.
type BarGap uint8

const (
	// BarGapAuto keeps the chart's existing spacing.
	BarGapAuto BarGap = iota
	// BarGapCompact uses tighter spacing.
	BarGapCompact
	// BarGapStandard uses the standard spacing.
	BarGapStandard
	// BarGapWide uses wider spacing.
	BarGapWide
)

// RingWidth selects the inner radius ratio of a donut chart.
type RingWidth uint8

const (
	// RingWidthAuto keeps the existing donut ratio.
	RingWidthAuto RingWidth = iota
	// RingWidthThin draws a thin ring.
	RingWidthThin
	// RingWidthStandard draws the standard ring.
	RingWidthStandard
	// RingWidthThick draws a thick ring.
	RingWidthThick
)

// SliceLabelMode selects which labels Pie draws beside slices.
type SliceLabelMode uint8

const (
	// SliceLabelsAuto preserves ShowPercent as the legacy label switch.
	SliceLabelsAuto SliceLabelMode = iota
	// SliceLabelsName draws slice names.
	SliceLabelsName
	// SliceLabelsValue draws formatted values.
	SliceLabelsValue
	// SliceLabelsPercent draws visible-total percentages.
	SliceLabelsPercent
)

// ShareBasis selects the denominator used by Pie's data table.
type ShareBasis uint8

const (
	// ShareBasisAuto preserves the original-total table behavior.
	ShareBasisAuto ShareBasis = iota
	// ShareBasisOriginal calculates shares from all positive slices.
	ShareBasisOriginal
	// ShareBasisVisible calculates shares from visible positive slices.
	ShareBasisVisible
)

// SparkMarkers selects which Sparkline readings receive a marker.
type SparkMarkers uint8

const (
	// SparkMarkersAuto preserves the legacy marker on the last finite reading.
	SparkMarkersAuto SparkMarkers = iota
	// SparkMarkersLast marks the last finite reading.
	SparkMarkersLast
	// SparkMarkersNone draws no reading markers.
	SparkMarkersNone
	// SparkMarkersExtrema marks the minimum and maximum readings.
	SparkMarkersExtrema
	// SparkMarkersLastExtrema marks the last reading and both extrema.
	SparkMarkersLastExtrema
)
