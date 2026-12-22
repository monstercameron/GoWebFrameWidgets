package kit

import (
	"context"
	"math"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/internal/feedback"
)

// ---- Slider -----------------------------------------------------------------

// SliderOpts parameterises Slider.
type SliderOpts struct {
	Common
	Label         Text
	Value         *rx.Signal[float64]
	Min, Max      float64 // both zero means 0 to 100
	Step          float64
	Format        func(v float64) string // visible and spoken value; defaults to a plain number
	Orientation   SliderOrientation
	Marks         []SliderMark
	SnapToMarks   bool // marks take precedence over Step
	ValuePosition SliderValuePosition
	OnInput       func(float64) // every step while the thumb moves
	OnChange      func(float64) // the thumb was released, or a key moved it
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
	o.Min, o.Max, o.Step = normalizedRange(o.Min, o.Max, o.Step)
	id := o.ElementID(ctx, "sl")
	step := o.Step
	num := formatNum
	// Without a Format the value reads in the active language, digits included.
	shown := numberText(ctx, o.Value.Get)
	if o.Format != nil {
		shown = func(t *rx.Track) string { return o.Format(o.Value.Get(t)) }
	}
	marks := scaleMarks(o.Marks, o.Min, o.Max)
	stepAttr := num(step)
	set := o.Value.Set
	if o.SnapToMarks && len(marks) > 0 {
		stepAttr = "any"
		set = func(v float64) { o.Value.Set(nearestMark(v, marks)) }
	}
	rangeSheet := cRange.Sheet()
	if o.Orientation == SliderVertical {
		rangeSheet = cRangeVertical.Sheet()
	}
	in := []h.Item{rangeSheet, h.ID(id), h.Type("range"), o.SizeAttr(),
		h.Attr("min", num(o.Min)), h.Attr("max", num(o.Max)), h.Attr("step", stepAttr),
		h.BindAttr("aria-valuetext", shown),
		h.BindFloatValueFn(o.Value.Get, set)}
	if o.Orientation == SliderVertical {
		in = append(in, h.Attr("orient", "vertical"))
	} else {
		in = append(in, cRangeTouch.Sheet())
	}
	if !o.AriaLabel.Zero() {
		in = append(in, o.AriaLabel.Attr(ctx, "aria-label"))
	}
	in = append(in, describedBy(id, o.Common, false))
	in = append(in, o.disabledItems()...)
	// Keep the thumb tracking the pointer. Only the committed readout moves.
	committed := rx.New(o.Value.Peek())
	in = append(in, valueEvents(floatFunc(o.OnInput), floatFunc(func(v float64) {
		committed.Set(o.Value.Peek())
		if o.OnChange != nil {
			o.OnChange(v)
		}
	}))...)
	in = append(in, o.Attrs...)
	readout := h.Span(ds.TNum, feedback.Change(o.Common, committed.Get, "scale"), cText.Sheet(), h.Text(shown))
	var head h.Node = h.Div(ds.RowBetween, h.Label(cLabel.Sheet(), h.HtmlFor(id), o.Label.Node(ctx)), readout)
	if o.ValuePosition == SliderValueHidden {
		head = h.Label(cLabel.Sheet(), h.HtmlFor(id), o.Label.Node(ctx))
	}
	if o.ValuePosition == SliderValueBelow {
		head = h.Div(ds.RowBetween, h.Label(cLabel.Sheet(), h.HtmlFor(id), o.Label.Node(ctx)))
	}
	scale := []h.Item{cScaleTrack.Sheet(), h.Input(in...)}
	scale = append(scale, scaleItems(ctx, marks, o.Min, o.Max, o.Orientation)...)
	children := []h.Item{cField.Sheet(), head, h.Div(scale...)}
	if o.ValuePosition == SliderValueBelow {
		children = append(children, readout)
	}
	children = append(children, descNode(ctx, id, o.Common))
	children = append(children, o.MotionItems()...)
	return o.Themed(h.Div(children...), true)
}

func nearestMark(value float64, marks []SliderMark) float64 {
	best := marks[0].Value
	for _, mark := range marks[1:] {
		if d := math.Abs(mark.Value - value); d < math.Abs(best-value) {
			best = mark.Value
		}
	}
	return best
}
