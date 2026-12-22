package charts

import (
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// Point is one position in a two-dimensional series.
type Point struct{ X, Y float64 }

// Series is a named run of points: the data of Line, Area and Scatter.
type Series struct {
	// Key is the stable series identity. A keyed series keeps its palette slot
	// as series come, go and reorder; it keeps its visibility too.
	Key  string
	Name kit.Text
	// Slot pins the series to palette colour 1 to 8. Zero is automatic. Use it
	// when two charts must agree on a colour whatever order their data arrives
	// in; a value outside 1 to 8 is reported in development and ignored.
	Slot   int
	Points []Point
	// Marks single out points of the series, by their position in Points.
	Marks []Mark
}

// Values is a named run of values, one for each category: the data of Bar and
// Radar.
type Values struct {
	// Key is the stable series identity. A keyed series keeps its palette slot
	// as series come, go and reorder; empty keeps the position.
	Key  string
	Name kit.Text
	// Slot pins the series to palette colour 1 to 8. Zero is automatic. Use it
	// when two charts must agree on a colour whatever order their data arrives
	// in; a value outside 1 to 8 is reported in development and ignored.
	Slot   int
	Values []float64
}

// Domain fixes the range of an axis. The zero Domain lets the data decide.
type Domain struct{ Min, Max float64 }

func (d Domain) set() bool { return finite(d.Min) && finite(d.Max) && d.Max > d.Min }

// XScale is how the horizontal axis reads its numbers.
type XScale int

// The horizontal scales.
const (
	XLinear XScale = iota // plain numbers
	XTime                 // seconds since the Unix epoch, shown as dates
)

// Curve is how a line joins its points.
type Curve int

// The curves.
const (
	CurveLinear Curve = iota // straight segments
	CurveSmooth              // a monotone spline that never overshoots the data
	CurveStep                // a step that holds each value until the next point
)

// LegendPos is where the legend sits.
type LegendPos int

// The legend positions.
const (
	LegendAuto   LegendPos = iota // below the plot, only with more than one series
	LegendNone                    // no legend
	LegendTop                     // above the plot
	LegendBottom                  // below the plot, even for one series
	// LegendInline labels each line of Line and Area at its end with the
	// series' name and its last value. It falls back to LegendTop where the
	// labels do not fit and with more than four series. The legend buttons
	// are not available while the labels show. Other charts treat it as
	// LegendAuto.
	LegendInline
)

// Axis names the axis an Annotation is measured on.
type Axis int

// The axes.
const (
	AxisY Axis = iota // a horizontal line or band at a value
	AxisX             // a vertical line or band at an x
)

// Annotation marks a reference on a chart: a line at At, or a band from At to
// To when To is greater than At. The chart's description names it, with its
// values.
type Annotation struct {
	Axis  Axis
	At    float64
	To    float64
	Label kit.Text
	// Shade makes At a threshold: a line with one side of it shaded as far as
	// the plot goes, whatever the axis covers. To is not used then.
	Shade Shade
	// Tone colours the line and the band. Give it a Label that says what the
	// tone means.
	Tone Tone
}

// Shade is the side of a threshold that is shaded.
type Shade int

// The shaded sides.
const (
	ShadeNone  Shade = iota // a line at At, or a band to To
	ShadeBelow              // from At to the low end of the axis
	ShadeAbove              // from At to the high end of the axis
)

// span is the values the annotation covers; equal ends are a line.
func (a Annotation) span() (lo, hi float64) {
	if a.Shade == ShadeBelow || a.Shade == ShadeAbove || a.To <= a.At {
		return a.At, a.At
	}
	return a.At, a.To
}

// Active describes the point the keyboard or pointer is on. OnActive receives
// it; Index is the position in the series (or the category).
type Active struct {
	Series int
	Index  int
	// Key is the stable datum key when Bar or Pie received one.
	Key string
	// SeriesKey is the stable Series.Key or Values.Key when supplied.
	SeriesKey string
	Label     string
	Value     float64
}

// Tone is the meaning of a gauge Band, an Annotation or a Mark. It always comes
// with a label, so colour is never the only signal.
type Tone string

// The tones.
const (
	ToneGood    Tone = "good"
	ToneWarning Tone = "warning"
	ToneDanger  Tone = "danger"
)

// Band is a zone of a gauge from From to To, such as "Normal" or "Critical".
type Band struct {
	From, To float64
	Tone     Tone
	Label    kit.Text
}

// GaugeStyle is how a gauge is drawn.
type GaugeStyle int

// The gauge styles.
const (
	// GaugeDial is the instrument dial of the GoWebFrameWerks site: a 0 to 100
	// scale whose needle turns once per Revolution, a revolution counter and a
	// digital readout.
	GaugeDial GaugeStyle = iota
	// GaugeArc is a 270 degree arc from Min to Max with coloured Bands.
	GaugeArc
	// GaugeRing is a complete progress ring with a central reading.
	GaugeRing
)

// GaugeDimension is a GaugeRing measurement in SVG coordinate units.
type GaugeDimension float64

// DialScale controls the labels on GaugeDial.
type DialScale int

const (
	// DialScaleInstrument preserves the site's 0–90 instrument face.
	DialScaleInstrument DialScale = iota
	// DialScaleCalibrated labels ten positions from zero to Revolution.
	DialScaleCalibrated
)

// DialReadout controls the dial's central value display.
type DialReadout int

const (
	// DialReadoutCounter shows the padded nonnegative integer counter.
	DialReadoutCounter DialReadout = iota
	// DialReadoutFormatted shows FormatValue and Unit.
	DialReadoutFormatted
)

// HeatScale controls how Heatmap values map to colors.
type HeatScale int

const (
	// HeatSequential maps values from the low to the high token.
	HeatSequential HeatScale = iota
	// HeatDiverging maps values around Center through the neutral token.
	HeatDiverging
)

// HeatMissingStyle controls how absent Heatmap cells are drawn.
type HeatMissingStyle int

const (
	// HeatMissingBlank leaves an absent cell unfilled.
	HeatMissingBlank HeatMissingStyle = iota
	// HeatMissingHatch uses the framework's chart hatch pattern.
	HeatMissingHatch
)

// HeatColor selects a stock chart palette token for a heat scale stop.
type HeatColor int

const (
	// HeatColorBlue selects the chart's default heat token.
	HeatColorBlue HeatColor = iota
	// HeatColorOne selects the first chart palette token.
	HeatColorOne
	// HeatColorTwo selects the second chart palette token.
	HeatColorTwo
	// HeatColorThree selects the third chart palette token.
	HeatColorThree
	// HeatColorFour selects the fourth chart palette token.
	HeatColorFour
	// HeatColorFive selects the fifth chart palette token.
	HeatColorFive
	// HeatColorSix selects the sixth chart palette token.
	HeatColorSix
	// HeatColorSeven selects the seventh chart palette token.
	HeatColorSeven
	// HeatColorEight selects the eighth chart palette token.
	HeatColorEight
)

// HeatCell describes one present or missing heatmap position. Row and Column
// are zero-based coordinates; Value is meaningful only when Valid is true.
type HeatCell struct {
	Row    int     // zero-based row coordinate
	Column int     // zero-based column coordinate
	Value  float64 // present value; ignored when Valid is false
	Valid  bool    // false for ragged and nonfinite cells
}
