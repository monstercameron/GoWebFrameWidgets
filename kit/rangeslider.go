package kit

import (
	"context"

	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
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

// RangeSlider renders two native sliders that share one range, with the
// selected span drawn between them. The two never cross: the lower value stops
// at the upper one less MinGap, and the other way round. Two real sliders keep
// every keyboard, touch and screen reader behaviour of the platform.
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
	step := o.Step
	gap := max(o.MinGap, 0)
	maxGap := o.MaxGap
	if maxGap <= 0 || maxGap > o.Max-o.Min {
		maxGap = o.Max - o.Min
	}
	maxGap = max(maxGap, gap)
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

	setLow := func(v float64) {
		if o.Locked {
			width := o.High.Peek() - o.Low.Peek()
			v = min(max(v, o.Min), o.Max-width)
			if v != o.Low.Peek() {
				delta := v - o.Low.Peek()
				o.Low.Set(v)
				o.High.Set(o.High.Peek() + delta)
				emit2(o.OnInput, v, o.High.Peek())
			}
			return
		}
		v = min(max(v, o.Min), o.Max)
		if o.Policy == RangePush && v > o.High.Peek()-gap {
			o.High.Set(min(v+gap, o.Max))
		}
		v = min(v, o.High.Peek()-gap)
		if o.MaxGap > 0 {
			v = max(v, o.High.Peek()-maxGap)
		}
		if v != o.Low.Peek() {
			o.Low.Set(v)
			emit2(o.OnInput, v, o.High.Peek())
		}
	}
	setHigh := func(v float64) {
		if o.Locked {
			width := o.High.Peek() - o.Low.Peek()
			v = min(max(v, o.Min+width), o.Max)
			if v != o.High.Peek() {
				delta := v - o.High.Peek()
				o.High.Set(v)
				o.Low.Set(o.Low.Peek() + delta)
				emit2(o.OnInput, o.Low.Peek(), v)
			}
			return
		}
		v = min(max(v, o.Min), o.Max)
		if o.Policy == RangePush && v < o.Low.Peek()+gap {
			o.Low.Set(max(v-gap, o.Min))
		}
		v = max(v, o.Low.Peek()+gap)
		if o.MaxGap > 0 {
			v = min(v, o.Low.Peek()+maxGap)
		}
		if v != o.High.Peek() {
			o.High.Set(v)
			emit2(o.OnInput, o.Low.Peek(), v)
		}
	}
	changed := h.OnChange(func(h.Event) { emit2(o.OnChange, o.Low.Peek(), o.High.Peek()) })

	label := o.Label.Getter(ctx)
	thumb := func(suffix string, name Text, get func(*rx.Track) float64, set func(float64)) h.Node {
		named := name.Getter(ctx)
		rangeSheet := cRange.Sheet()
		if o.Orientation == SliderVertical {
			rangeSheet = cRangeVertical.Sheet()
		}
		items := []h.Item{rangeSheet, h.ID(id + suffix), h.Type("range"), o.SizeAttr(),
			h.Attr("min", num(o.Min)), h.Attr("max", num(o.Max)), h.Attr("step", num(step)),
			h.BindAttr("aria-label", func(t *rx.Track) string {
				if o.AriaLabel.Zero() {
					return label(t) + " " + named(t)
				}
				return o.AriaLabel.Getter(ctx)(t) + " " + named(t)
			}),
			h.BindAttr("aria-valuetext", func(t *rx.Track) string { return format(get(t)) }),
			h.BindFloatValueFn(get, set), changed, describedBy(id, o.Common, false)}
		items = append(items, o.disabledItems()...)
		if o.Orientation == SliderVertical {
			items = append(items, h.Attr("orient", "vertical"))
		}
		return h.Input(items...)
	}
	readout := h.Span(ds.TNum, cText.Sheet(), h.Text(filled(ctx, "kit.range.value", []string{"low", "high"}, func(t *rx.Track) []string {
		return []string{format(o.Low.Get(t)), format(o.High.Get(t))}
	})))
	bar := h.Span(cRangeBar.Sheet(), h.Aria("hidden", "true"),
		h.Span(cRangeFill.Sheet(), css.BindProp("--c-from", func(t *rx.Track) string { return percent(o.Low.Get(t)) }),
			css.BindProp("--c-to", func(t *rx.Track) string { return percent(o.High.Get(t)) })))
	marks := scaleMarks(o.Marks, o.Min, o.Max)
	group := []h.Item{cRangeGroup.Sheet(), h.Role("group"), h.Aria("labelledby", id+"-label"), bar,
		thumb("-low", o.LowLabel, o.Low.Get, setLow), thumb("-high", o.HighLabel, o.High.Get, setHigh)}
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
	return o.Themed(h.Div(children...), true)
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
		return css.Style(css.Decls("position: absolute; inset-block: 0; inset-inline-start: var(--c-from); inset-inline-end: calc(100% - var(--c-to)); background: var(--fw-red)"))
	}}
)
