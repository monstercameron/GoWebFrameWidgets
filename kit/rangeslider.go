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
	Label     Text
	Low, High *rx.Signal[float64]
	Min, Max  float64 // both zero means 0 to 100
	Step      float64 // default 1
	MinGap    float64 // the least distance kept between the two values; default 0
	LowLabel  Text    // accessible name of the lower slider, after Label; default "Minimum"
	HighLabel Text    // accessible name of the upper slider; default "Maximum"
	Format    func(v float64) string
	OnInput   func(low, high float64) // every step while a thumb moves
	OnChange  func(low, high float64) // a thumb was released, or a key moved it
}

// RangeSlider renders two native sliders that share one range, with the
// selected span drawn between them. The two never cross: the lower value stops
// at the upper one less MinGap, and the other way round. Two real sliders keep
// every keyboard, touch and screen reader behaviour of the platform.
func RangeSlider(ctx context.Context, o RangeSliderOpts) h.Node {
	if ds.Dev {
		warn("RangeSlider", o.Common, o.Label, o.problems())
	}
	if o.Max <= o.Min {
		o.Max = o.Min + 100
	}
	if o.Low == nil {
		o.Low = rx.New(o.Min)
	}
	if o.High == nil {
		o.High = rx.New(o.Max)
	}
	id := o.ElementID(ctx, "rs")
	step := o.Step
	if step <= 0 {
		step = 1
	}
	gap := max(o.MinGap, 0)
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
	span := o.Max - o.Min
	percent := func(v float64) string { return formatNum((v-o.Min)/span*100) + "%" }

	setLow := func(v float64) {
		v = min(max(v, o.Min), o.High.Peek()-gap)
		if v != o.Low.Peek() {
			o.Low.Set(v)
			emit2(o.OnInput, v, o.High.Peek())
		}
	}
	setHigh := func(v float64) {
		v = max(min(v, o.Max), o.Low.Peek()+gap)
		if v != o.High.Peek() {
			o.High.Set(v)
			emit2(o.OnInput, o.Low.Peek(), v)
		}
	}
	changed := h.OnChange(func(h.Event) { emit2(o.OnChange, o.Low.Peek(), o.High.Peek()) })

	label := o.Label.Getter(ctx)
	thumb := func(suffix string, name Text, get func(*rx.Track) float64, set func(float64)) h.Node {
		named := name.Getter(ctx)
		items := []h.Item{cRange.Sheet(), h.ID(id + suffix), h.Type("range"), o.SizeAttr(),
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
		return h.Input(items...)
	}
	readout := h.Span(ds.TNum, cText.Sheet(), h.Text(filled(ctx, "kit.range.value", []string{"low", "high"}, func(t *rx.Track) []string {
		return []string{format(o.Low.Get(t)), format(o.High.Get(t))}
	})))
	bar := h.Span(cRangeBar.Sheet(), h.Aria("hidden", "true"),
		h.Span(cRangeFill.Sheet(), css.BindProp("--c-from", func(t *rx.Track) string { return percent(o.Low.Get(t)) }),
			css.BindProp("--c-to", func(t *rx.Track) string { return percent(o.High.Get(t)) })))
	group := []h.Item{cRangeGroup.Sheet(), h.Role("group"), h.Aria("labelledby", id+"-label"), bar,
		thumb("-low", o.LowLabel, o.Low.Get, setLow), thumb("-high", o.HighLabel, o.High.Get, setHigh)}
	return o.Themed(h.Div(cField.Sheet(),
		h.Div(ds.RowBetween, h.Span(cLabel.Sheet(), h.ID(id+"-label"), o.Label.Node(ctx)), readout),
		h.Div(group...), descNode(ctx, id, o.Common)), true)
}

// emit2 calls a two-value callback when it is set.
func emit2(fn func(a, b float64), a, b float64) {
	if fn != nil {
		fn(a, b)
	}
}

var (
	cRangeGroup = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("position: relative; display: flex; flex-direction: column; gap: var(--fw-space-2xs); min-width: 0")
	}}
	cRangeBar = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("position: relative; display: block; height: var(--fw-size-bar-thin); background: var(--fw-surface-alt); border-radius: var(--fw-radius-full); overflow: hidden")
	}}
	cRangeFill = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("position: absolute; inset-block: 0; inset-inline-start: var(--c-from); inset-inline-end: calc(100% - var(--c-to)); background: var(--fw-red)")
	}}
)
