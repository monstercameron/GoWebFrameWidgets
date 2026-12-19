package charts

import (
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// Point is one position in a two-dimensional series.
type Point struct{ X, Y float64 }

// Series is a named run of points: the data of Line, Area and Scatter.
type Series struct {
	Name   kit.Text
	Points []Point
}

// Values is a named run of values, one for each category: the data of Bar and
// Radar.
type Values struct {
	Name   kit.Text
	Values []float64
}

// Const wraps data that never changes as a getter, for the common case of a
// chart over fixed data.
func Const[T any](v T) rx.Getter[T] { return func(*rx.Track) T { return v } }

// Labels turns plain strings into the kit.Text labels the categorical charts
// take. They are literals, so they are not translated.
func Labels(s ...string) []kit.Text {
	out := make([]kit.Text, len(s))
	for i, v := range s {
		out[i] = kit.Lit(v)
	}
	return out
}

// Domain fixes the range of an axis. The zero Domain lets the data decide.
type Domain struct{ Min, Max float64 }

func (d Domain) set() bool { return d.Max > d.Min }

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
)

// Axis names the axis an Annotation is measured on.
type Axis int

// The axes.
const (
	AxisY Axis = iota // a horizontal line or band at a value
	AxisX             // a vertical line or band at an x
)

// Annotation marks a reference on a chart: a line at At, or a band from At to
// To when To is greater than At.
type Annotation struct {
	Axis  Axis
	At    float64
	To    float64
	Label kit.Text
}

// Active describes the point the keyboard or pointer is on. OnActive receives
// it; Index is the position in the series (or the category).
type Active struct {
	Series int
	Index  int
	Label  string
	Value  float64
}

// Tone is the meaning a gauge band carries. It always comes with the band's
// label, so colour is never the only signal.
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
)
