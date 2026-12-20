package kit

import (
	"context"
	"math"

	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWidgets/ds"
)

// SliderMark labels a point on a slider scale.
type SliderMark struct {
	Value float64
	Label Text
}

// SliderOrientation selects the slider axis.
type SliderOrientation uint8

const (
	// SliderHorizontal lays the scale across the page.
	SliderHorizontal SliderOrientation = iota
	// SliderVertical lays the scale from bottom to top.
	SliderVertical
)

// SliderValuePosition selects where a slider readout appears.
type SliderValuePosition uint8

const (
	// SliderValueEnd places the readout beside its label.
	SliderValueEnd SliderValuePosition = iota
	// SliderValueBelow places the readout below the scale.
	SliderValueBelow
	// SliderValueHidden omits the visible readout.
	SliderValueHidden
)

// RangePolicy decides how a range handle responds to its gap constraint.
type RangePolicy uint8

const (
	// RangeClamp stops a handle at the other handle's allowed boundary.
	RangeClamp RangePolicy = iota
	// RangePush moves the other handle to preserve the requested gap.
	RangePush
)

func normalizedRange(minimum, maximum, step float64) (float64, float64, float64) {
	if maximum <= minimum {
		maximum = minimum + 100
	}
	if step <= 0 || math.IsNaN(step) || math.IsInf(step, 0) {
		step = 1
	}
	return minimum, maximum, step
}

func scalePercent(value, minimum, maximum float64) string {
	return formatNum((value-minimum)/(maximum-minimum)*100) + "%"
}

func scaleMarks(marks []SliderMark, minimum, maximum float64) []SliderMark {
	result := make([]SliderMark, 0, len(marks))
	for _, mark := range marks {
		if mark.Value >= minimum && mark.Value <= maximum && !mark.Label.Zero() {
			result = append(result, mark)
		}
	}
	return result
}

func markNodes(ctx context.Context, marks []SliderMark, minimum, maximum float64, orientation SliderOrientation) []h.Node {
	nodes := make([]h.Node, 0, len(marks))
	for _, mark := range marks {
		sheet := cScaleMark.Sheet()
		if orientation == SliderVertical {
			sheet = cScaleMarkVertical.Sheet()
		}
		nodes = append(nodes, h.Span(sheet, css.BindProp("--c-mark", func(*rx.Track) string { return scalePercent(mark.Value, minimum, maximum) }), h.Text(mark.Label.Getter(ctx))))
	}
	return nodes
}

var (
	cScaleTrack = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("position: relative; min-width: 0; padding-block: var(--fw-space-xl)"))
	}}
	cRangeVertical = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("writing-mode: vertical-lr; direction: rtl; block-size: var(--fw-touch-target); inline-size: var(--fw-size-col-card)"))
	}}
	cScaleMark = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("position: absolute; inset-block-start: 0; inset-inline-start: var(--c-mark); transform: translateX(-50%); color: var(--fw-muted); font-size: var(--fw-text-xs)"))
	}}
	cScaleMarkVertical = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("position: absolute; inset-inline-end: 0; inset-block-end: var(--c-mark); transform: translateY(50%); color: var(--fw-muted); font-size: var(--fw-text-xs)"))
	}}
)
