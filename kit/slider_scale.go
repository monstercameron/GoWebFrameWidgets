package kit

import (
	"context"
	"math"

	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/i18n"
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

// scaleItems returns the box of a scale's marks and, on the vertical axis, the room
// its end marks need. It returns nothing for a scale without marks, which then takes
// no more room than its track.
func scaleItems(ctx context.Context, marks []SliderMark, minimum, maximum float64, orientation SliderOrientation) []h.Item {
	if len(marks) == 0 {
		return nil
	}
	box, sheet := cScaleMarks.Sheet(), cScaleMark.Sheet()
	if orientation == SliderVertical {
		box, sheet = cScaleMarksVertical.Sheet(), cScaleMarkVertical.Sheet()
	}
	nodes := make([]h.Item, 0, len(marks)+1)
	locale := i18n.Locale(ctx)
	// A transform knows no reading direction, so the sign of a mark's shift does.
	nodes = append(nodes, box, css.BindProp("--c-mark-dir", func(t *rx.Track) string {
		if i18n.Dir(locale(t)) == "rtl" {
			return "-1"
		}
		return "1"
	}))
	for _, mark := range marks {
		nodes = append(nodes, h.Span(sheet, css.BindProp("--c-mark", func(*rx.Track) string { return formatNum((mark.Value - minimum) / (maximum - minimum)) }), h.Text(mark.Label.Getter(ctx))))
	}
	items := []h.Item{h.Div(nodes...)}
	if orientation == SliderVertical {
		items = append(items, cScaleRoomVertical.Sheet())
	}
	return items
}

// scaleHalfLine is half a line of mark text: what a mark at either end of a vertical
// scale reaches past the track.
const scaleHalfLine = "calc(var(--fw-text-xs) * var(--fw-leading-normal) / 2)"

var (
	cScaleTrack = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("position: relative; display: flex; flex-direction: column; gap: var(--fw-space-2xs); min-width: 0"))
	}}
	// cRangeTouch gives the track of a Slider its own touch target.
	cRangeTouch    = ds.Lazy{Build: func() css.Sheet { return css.Style(ds.Touch()) }}
	cRangeVertical = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("margin: 0; writing-mode: vertical-lr; direction: rtl; block-size: var(--fw-touch-target); inline-size: var(--fw-size-col-card); " + rangeAccent))
	}}
	// The marks of a horizontal scale share one grid cell above the track, so the
	// scale is as tall as its tallest mark, wrapped ones included. The cell is a size
	// container, so that a mark near an end can stop at the edge of the track.
	cScaleMarks = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("order: -1; container-type: inline-size; display: grid; grid-template-columns: minmax(0, 1fr); align-items: end; justify-items: start; line-height: var(--fw-leading-normal)"))
	}}
	// --c-mark is the place of the mark, from 0 to 1. The mark is centred on it, or as
	// near to that as it can be inside the track.
	cScaleMark = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("position: relative; grid-area: 1 / 1; min-width: min-content; max-width: calc(100% - 100% * var(--c-mark)); inset-inline-start: calc(100% * var(--c-mark)); transform: translateX(calc(var(--c-mark-dir) * clamp(-100cqi * var(--c-mark), -50%, 100cqi - 100cqi * var(--c-mark) - 100%))); color: var(--fw-muted); font-size: var(--fw-text-xs)"))
	}}
	cScaleRoomVertical = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("padding-block: " + scaleHalfLine))
	}}
	// The marks of a vertical scale lie over the track's height; the pointer passes
	// through to the slider under them.
	cScaleMarksVertical = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("position: absolute; inset-block: " + scaleHalfLine + "; inset-inline: 0; line-height: var(--fw-leading-normal); pointer-events: none"))
	}}
	cScaleMarkVertical = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("position: absolute; inset-inline-end: 0; inset-block-end: calc(100% * var(--c-mark)); transform: translateY(50%); color: var(--fw-muted); font-size: var(--fw-text-xs)"))
	}}
)
