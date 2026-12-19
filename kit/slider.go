package kit

import (
	"context"
	"strconv"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"gowebframewidgets/ds"
)

// ---- Slider -----------------------------------------------------------------

// SliderOpts parameterises Slider.
type SliderOpts struct {
	Common
	Label    Text
	Value    *rx.Signal[float64]
	Min, Max float64
	Step     float64
	Format   func(v float64) string // visible and spoken value; defaults to a plain number
}

// Slider renders a labelled native range input with a live value readout.
func Slider(ctx context.Context, o SliderOpts) h.Node {
	id := o.id("sl", o.Label)
	step := o.Step
	if step == 0 {
		step = 1
	}
	format := o.Format
	if format == nil {
		format = func(v float64) string { return strconv.FormatFloat(v, 'f', -1, 64) }
	}
	num := func(v float64) string { return strconv.FormatFloat(v, 'f', -1, 64) }
	in := []h.Item{cRange, h.ID(id), h.Type("range"), o.sizeItem(),
		h.Attr("min", num(o.Min)), h.Attr("max", num(o.Max)), h.Attr("step", num(step)),
		h.BindAttr("aria-valuetext", func(t *rx.Track) string { return format(o.Value.Get(t)) }),
		h.BindValueFn(func(t *rx.Track) string { return num(o.Value.Get(t)) }, func(s string) {
			if v, err := strconv.ParseFloat(s, 64); err == nil {
				o.Value.Set(v)
			}
		})}
	if !o.AriaLabel.Zero() {
		in = append(in, o.AriaLabel.Attr(ctx, "aria-label"))
	}
	in = append(in, describedBy(id, o.Common, false))
	in = append(in, o.disabledItems()...)
	in = append(in, o.Attrs...)
	return o.themed(h.Div(cField,
		h.Div(ds.RowBetween, h.Label(cLabel, h.Attr("for", id), o.Label.Node(ctx)), h.Span(ds.TNum, h.Text(func(t *rx.Track) string { return format(o.Value.Get(t)) }))),
		h.Input(in...), descNode(ctx, id, o.Common)), true)
}
