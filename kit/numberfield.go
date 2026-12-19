package kit

import (
	"context"
	"github.com/monstercameron/GoWebFrameWerks/css"
	"math"
	"strconv"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
)

// F returns a pointer to v, for the optional Min and Max of a NumberField.
func F(v float64) *float64 { return &v }

// NumberFieldOpts parameterises NumberField.
type NumberFieldOpts struct {
	Common
	Label    Text
	Value    *rx.Signal[float64]
	Min, Max *float64 // nil means unbounded
	Step     float64  // default 1
	Steppers bool     // show translated decrease and increase buttons
	Unit     Text     // shown after the input, for example "mm"
	Required bool
	ReadOnly rx.Getter[bool]
	Invalid  rx.Getter[bool]
	Error    Text
	OnChange func(float64) // committed: Enter, leaving the field, or a stepper; within Min and Max
}

func formatNum(v float64) string { return strconv.FormatFloat(v, 'f', -1, 64) }

// NumberField renders the browser's number input. The value is clamped to
// Min and Max when the field loses focus and by the steppers. Typing is never
// rewritten under the cursor.
func NumberField(ctx context.Context, o NumberFieldOpts) h.Node {
	if ds.Dev {
		warn("NumberField", o.Common, o.Label, o.problems())
	}
	if o.Value == nil {
		o.Value = rx.New(0.0)
	}
	id := o.ElementID(ctx, "nf")
	step := o.Step
	if step <= 0 {
		step = 1
	}
	clamp := func(v float64) float64 {
		if o.Min != nil && v < *o.Min {
			v = *o.Min
		}
		if o.Max != nil && v > *o.Max {
			v = *o.Max
		}
		// Trim floating point noise from repeated steps.
		return math.Round(v*1e9) / 1e9
	}

	// raw is what the input shows; Value is the parsed number. Typing updates
	// raw first so a half-typed "1." survives.
	raw := rx.New(formatNum(o.Value.Peek()))
	rx.WatchSync(ctx, func(t *rx.Track) {
		v := o.Value.Get(t)
		if p, err := strconv.ParseFloat(raw.Peek(), 64); err != nil || p != v {
			raw.Set(formatNum(v))
		}
	})
	rx.WatchSync(ctx, func(t *rx.Track) {
		if p, err := strconv.ParseFloat(raw.Get(t), 64); err == nil && p != o.Value.Peek() {
			o.Value.Set(p)
		}
	})
	commit := func(v float64) {
		v = clamp(v)
		o.Value.Set(v)
		raw.Set(formatNum(v))
	}

	in := append(inputBase(ctx, id, o.Common, o.Required, o.Invalid, !o.Error.Zero()), h.Type("number"), h.BindValue(raw), readOnlyItem(o.ReadOnly),
		h.Attr("step", formatNum(step)), h.Attr("inputmode", "decimal"),
		h.OnBlur(func(h.Event) { commit(o.Value.Peek()) }))
	if o.Min != nil {
		in = append(in, h.Attr("min", formatNum(*o.Min)))
	}
	if o.Max != nil {
		in = append(in, h.Attr("max", formatNum(*o.Max)))
	}
	if o.OnChange != nil {
		in = append(in, h.OnChange(func(e h.Event) {
			if v, err := strconv.ParseFloat(e.Value(), 64); err == nil {
				o.OnChange(clamp(v))
			}
		}))
	}
	in = append(in, o.Attrs...)
	stepBy := func(delta float64) {
		prev := o.Value.Peek()
		commit(prev + delta)
		if next := o.Value.Peek(); next != prev {
			emit(o.OnChange, next)
		}
	}

	row := []h.Item{numRow.Sheet()}
	if o.Steppers {
		down := func(t *rx.Track) bool {
			return orFalse(o.Disabled, t) || orFalse(o.ReadOnly, t) || (o.Min != nil && o.Value.Get(t) <= *o.Min)
		}
		row = append(row, Button(ctx, ButtonOpts{Common: Common{ID: id + "-dec", Size: o.Size, Disabled: down, SizeFn: o.SizeFn, Mode: o.Mode},
			Label: Msg("kit.decrease"), Variant: Secondary, IconOnly: true, Icon: "\u2212", OnClick: func() { stepBy(-step) }}))
	}
	row = append(row, h.Div(numInput.Sheet(), h.Input(in...)))
	if o.Steppers {
		up := func(t *rx.Track) bool {
			return orFalse(o.Disabled, t) || orFalse(o.ReadOnly, t) || (o.Max != nil && o.Value.Get(t) >= *o.Max)
		}
		row = append(row, Button(ctx, ButtonOpts{Common: Common{ID: id + "-inc", Size: o.Size, Disabled: up, SizeFn: o.SizeFn, Mode: o.Mode},
			Label: Msg("kit.increase"), Variant: Secondary, IconOnly: true, Icon: "+", OnClick: func() { stepBy(step) }}))
	}
	if !o.Unit.Zero() {
		row = append(row, h.Span(ds.Muted, cText.Sheet(), o.Unit.Node(ctx)))
	}
	return o.Themed(h.Div(cField.Sheet(), fieldLabel(ctx, id, o.Label, o.Required), h.Div(row...), descNode(ctx, id, o.Common), errorRegion(ctx, id, o.Invalid, o.Error)), true)
}

var (
	numRow   = ds.Lazy{Build: func() css.Sheet { return ds.SX("display: flex; align-items: center; gap: var(--fw-space-xs)") }}
	numInput = ds.Lazy{Build: func() css.Sheet { return ds.SX("flex: 1; min-width: 0") }}
)
