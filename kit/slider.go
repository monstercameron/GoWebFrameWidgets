package kit

import (
	"context"
	"strconv"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
)

// ---- Slider -----------------------------------------------------------------

// SliderOpts parameterises Slider.
type SliderOpts struct {
	Common
	Label    Text
	Value    *rx.Signal[float64]
	Min, Max float64 // both zero means 0 to 100
	Step     float64
	Format   func(v float64) string // visible and spoken value; defaults to a plain number
	OnInput  func(float64)          // every step while the thumb moves
	OnChange func(float64)          // the thumb was released, or a key moved it
}

// Slider renders a labelled native range input with a live value readout.
func Slider(ctx context.Context, o SliderOpts) h.Node {
	if ds.Dev {
		warn("Slider", o.Common, o.Label, o.problems())
	}
	if o.Value == nil {
		o.Value = rx.New(o.Min)
	}
	// An unset range is 0 to 100; an empty or reversed one would not move.
	if o.Max <= o.Min {
		o.Max = o.Min + 100
	}
	id := o.ElementID(ctx, "sl")
	step := o.Step
	if step <= 0 {
		step = 1
	}
	format := o.Format
	if format == nil {
		format = func(v float64) string { return strconv.FormatFloat(v, 'f', -1, 64) }
	}
	num := func(v float64) string { return strconv.FormatFloat(v, 'f', -1, 64) }
	in := []h.Item{cRange, h.ID(id), h.Type("range"), o.SizeAttr(),
		h.Attr("min", num(o.Min)), h.Attr("max", num(o.Max)), h.Attr("step", num(step)),
		h.BindAttr("aria-valuetext", func(t *rx.Track) string { return format(o.Value.Get(t)) }),
		h.BindFloatValueFn(o.Value.Get, o.Value.Set)}
	if !o.AriaLabel.Zero() {
		in = append(in, o.AriaLabel.Attr(ctx, "aria-label"))
	}
	in = append(in, describedBy(id, o.Common, false))
	in = append(in, o.disabledItems()...)
	in = append(in, valueEvents(floatFunc(o.OnInput), floatFunc(o.OnChange))...)
	in = append(in, o.Attrs...)
	return o.Themed(h.Div(cField,
		h.Div(ds.RowBetween, h.Label(cLabel, h.HtmlFor(id), o.Label.Node(ctx)), h.Span(ds.TNum, cText, h.Text(func(t *rx.Track) string { return format(o.Value.Get(t)) }))),
		h.Input(in...), descNode(ctx, id, o.Common)), true)
}
