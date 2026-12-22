package kit

import (
	"context"
	"math"
	"strings"

	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/internal/feedback"
)

// RangeSliderOpts parameterises RangeSlider.
type RangeSliderOpts struct {
	Common
	Label         Text
	Low, High     *rx.Signal[float64]
	Min, Max      float64 // both zero means 0 to 100
	Step          float64 // default 1
	MinGap        float64 // the least distance kept between the two values; default 0
	MaxGap        float64 // the greatest distance kept between the two values; default 0 means unlimited
	Policy        RangePolicy
	Locked        bool // move both handles together while preserving their span
	Orientation   SliderOrientation
	Marks         []SliderMark
	ValuePosition SliderValuePosition
	LowLabel      Text // accessible name of the lower slider, after Label; default "Minimum"
	HighLabel     Text // accessible name of the upper slider; default "Maximum"
	Format        func(v float64) string
	OnInput       func(low, high float64) // every step while a thumb moves
	OnChange      func(low, high float64) // a thumb was released, or a key moved it
}

// RangeSlider renders two native sliders on a shared step grid starting at
// Min. During input, MinGap rounds up and MaxGap rounds down to whole steps.
// The minimum takes precedence if both cannot be met, capped at the available
// span. Locked keeps the nearest allowed span. RangePush moves the opposite
// handle to maintain MinGap, then stops at the end of the scale.
func RangeSlider(ctx context.Context, o RangeSliderOpts) h.Node {
	if ds.Dev {
		warn("RangeSlider", o.Common, o.Label, o.problems())
	}
	o.Min, o.Max, o.Step = normalizedRange(o.Min, o.Max, o.Step)
	if o.Low == nil {
		o.Low = rx.New(o.Min)
	}
	if o.High == nil {
		o.High = rx.New(o.Max)
	}
	id := o.ElementID(ctx, "rs")
	grid := newRangeGrid(o)
	format := o.Format
	if format == nil {
		format = formatNum
	}
	num := formatNum
	if o.LowLabel.Zero() {
		o.LowLabel = Msg("kit.low")
	}
	if o.HighLabel.Zero() {
		o.HighLabel = Msg("kit.high")
	}
	percent := func(v float64) string { return scalePercent(v, o.Min, o.Max) }

	move := func(v float64, lower bool) bool {
		if o.IsDisabled(rx.Untracked()) || !finiteNumber(v) {
			return false
		}
		low, high := o.Low.Peek(), o.High.Peek()
		a, b := grid.move(low, high, v, lower, o.Locked, o.Policy)
		if a == low && b == high {
			return false
		}
		rx.Batch(ctx, func() { o.Low.Set(a); o.High.Set(b) })
		emit2(o.OnInput, a, b)
		return true
	}

	committed := rx.New([2]float64{o.Low.Peek(), o.High.Peek()})
	label := o.Label.Getter(ctx)
	thumb := func(suffix string, name Text, get func(*rx.Track) float64, lower bool) h.Node {
		// A native thumb can move past a constraint without either signal
		// changing. In that case re-read the binding to restore its position.
		restore := rx.New(false)
		dirty := false
		binding := h.BindFloatValueFn(func(t *rx.Track) float64 { restore.Get(t); return get(t) }, func(v float64) {
			if move(v, lower) {
				dirty = true
			}
			if v != get(rx.Untracked()) {
				restore.Set(!restore.Peek())
			}
		})
		changed := h.OnChange(func(h.Event) {
			if dirty && !o.IsDisabled(rx.Untracked()) {
				committed.Set([2]float64{o.Low.Peek(), o.High.Peek()})
				emit2(o.OnChange, o.Low.Peek(), o.High.Peek())
			}
			dirty = false
		})
		named := name.Getter(ctx)
		rangeSheet := cRange.Sheet()
		if o.Orientation == SliderVertical {
			rangeSheet = cRangeVertical.Sheet()
		}
		items := []h.Item{rangeSheet, h.ID(id + suffix), h.Type("range"), o.SizeAttr(),
			h.Attr("min", num(o.Min)), h.Attr("max", num(o.Max)), h.Attr("step", num(o.Step)),
			h.BindAttr("aria-label", func(t *rx.Track) string {
				if o.AriaLabel.Zero() {
					return label(t) + " " + named(t)
				}
				return o.AriaLabel.Getter(ctx)(t) + " " + named(t)
			}),
			h.BindAttr("aria-valuetext", func(t *rx.Track) string { return format(get(t)) }),
			binding, changed, describedBy(id, o.Common, false)}
		items = append(items, o.disabledItems()...)
		if o.Orientation == SliderVertical {
			items = append(items, h.Attr("orient", "vertical"))
		}
		return h.Input(items...)
	}
	readout := h.Span(ds.TNum, feedback.Change(o.Common, committed.Get, "scale"), cText.Sheet(), h.Text(filled(ctx, "kit.range.value", []string{"low", "high"}, func(t *rx.Track) []string {
		return []string{format(o.Low.Get(t)), format(o.High.Get(t))}
	})))
	bar := h.Span(cRangeBar.Sheet(), h.Aria("hidden", "true"),
		h.Span(cRangeFill.Sheet(), css.BindProp("--c-from", func(t *rx.Track) string { return percent(o.Low.Get(t)) }),
			css.BindProp("--c-to", func(t *rx.Track) string { return percent(o.High.Get(t)) })))
	marks := scaleMarks(o.Marks, o.Min, o.Max)
	group := []h.Item{cRangeGroup.Sheet(), h.ID(id), h.Role("group"), o.groupName(ctx, id+"-label", o.Label), bar,
		thumb("-low", o.LowLabel, o.Low.Get, true), thumb("-high", o.HighLabel, o.High.Get, false)}
	group = append(group, o.Attrs...)
	for _, mark := range markNodes(ctx, marks, o.Min, o.Max, o.Orientation) {
		group = append(group, mark)
	}
	labelNode := h.Span(cLabel.Sheet(), h.ID(id+"-label"), o.Label.Node(ctx))
	var header h.Node = h.Div(ds.RowBetween, labelNode, readout)
	children := []h.Item{cField.Sheet(), header, h.Div(group...)}
	if o.ValuePosition == SliderValueBelow {
		children[1] = h.Div(ds.RowBetween, labelNode)
		children = append(children, readout)
	} else if o.ValuePosition == SliderValueHidden {
		children[1] = labelNode
	}
	children = append(children, descNode(ctx, id, o.Common))
	children = append(children, o.MotionItems()...)
	return o.Themed(h.Div(children...), true)
}

// rangeGrid works in whole ticks so translating a locked interval doesn't
// accumulate rounding errors. Scale only when integer arithmetic is exact.
type rangeGrid struct {
	min, step, last, scale float64
	gap, limit             float64
}

func newRangeGrid(o RangeSliderOpts) rangeGrid {
	places := func(v float64) int { _, frac, _ := strings.Cut(formatNum(v), "."); return len(frac) }
	scale := math.Pow10(max(places(o.Min), places(o.Step)))
	if !finiteNumber(scale) || max(math.Abs(o.Min), math.Abs(o.Max), o.Step)*scale >= 1<<52 {
		scale = 0
	}
	// Permit a few ULPs of error in decimal quotients such as 0.3/0.1.
	ticks := func(v float64) float64 {
		q := v / o.Step
		if math.Abs(q-math.Round(q)) <= 4*(math.Nextafter(q, math.Inf(1))-q) {
			return math.Round(q)
		}
		return q
	}
	last := math.Floor(ticks(o.Max - o.Min))
	gap, limit := 0.0, last
	if o.MinGap > 0 {
		gap = min(last, math.Ceil(ticks(o.MinGap)))
	}
	if o.MaxGap > 0 {
		limit = max(gap, min(last, math.Floor(ticks(o.MaxGap))))
	}
	return rangeGrid{min: o.Min, step: o.Step, last: last, scale: scale, gap: gap, limit: limit}
}

func (g rangeGrid) value(tick float64) float64 {
	if g.scale == 0 {
		return g.min + tick*g.step
	}
	return (math.Round(g.min*g.scale) + tick*math.Round(g.step*g.scale)) / g.scale
}

func (g rangeGrid) move(low, high, v float64, lower, locked bool, policy RangePolicy) (float64, float64) {
	index := func(x float64) float64 { return min(g.last, max(0, math.Round((x-g.min)/g.step))) }
	a, b, target := index(low), index(high), index(v)
	if locked {
		width := min(g.limit, max(g.gap, b-a))
		if !lower {
			target -= width
		}
		a = min(g.last-width, max(0, target))
		b = a + width
	} else if lower {
		b = max(b, g.gap)
		if policy == RangePush {
			b = min(g.last, max(b, target+g.gap))
		}
		a = min(b-g.gap, max(target, b-g.limit))
	} else {
		a = min(a, g.last-g.gap)
		if policy == RangePush {
			a = max(0, min(a, target-g.gap))
		}
		b = max(a+g.gap, min(target, a+g.limit))
	}
	return g.value(a), g.value(b)
}

// emit2 calls a two-value callback when it is set.
func emit2(fn func(a, b float64), a, b float64) {
	if fn != nil {
		fn(a, b)
	}
}

var (
	cRangeGroup = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("position: relative; display: flex; flex-direction: column; gap: var(--fw-space-2xs); min-width: 0"))
	}}
	cRangeBar = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("position: relative; display: block; height: var(--fw-size-bar-thin); background: var(--fw-surface-alt); border-radius: var(--fw-radius-full); overflow: hidden"))
	}}
	cRangeFill = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("position: absolute; inset-block: 0; inset-inline-start: var(--c-from); inset-inline-end: calc(100% - var(--c-to)); background: var(--fw-signal)"))
	}}
)
