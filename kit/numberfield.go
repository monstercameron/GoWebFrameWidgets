package kit

import (
	"context"
	"math"
	"strconv"
	"strings"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
)

// F returns a pointer to v, for the optional Min and Max of a NumberField.
func F(v float64) *float64 { return &v }

// NumberFieldOpts parameterises NumberField.
type NumberFieldOpts struct {
	Common
	Label Text
	// Value holds the latest finite number. Clearing the input leaves it unchanged.
	Value *rx.Signal[float64]
	// RawValue overrides Value and keeps the browser's input value, including
	// empty and out-of-range values, for validation by the caller. A native
	// number input can report an empty string during an incomplete edit.
	RawValue *rx.Signal[string]
	Min, Max *float64 // nil means unbounded
	Step     float64  // default 1
	Steppers bool     // show translated decrease and increase buttons
	Unit     Text     // shown after the input, for example "mm"
	Required bool
	ReadOnly rx.Getter[bool]
	Invalid  rx.Getter[bool]
	Error    Text
	// OnInput reports each user edit, including clearing and stepping.
	OnInput func(string)
	// OnChange reports finite numbers within the bounds on commit or a step.
	OnChange func(float64)
}

func formatNum(v float64) string { return strconv.FormatFloat(v, 'f', -1, 64) }

// NumberField renders a native number input. Steppers respect Min and Max.
// In Value mode, committing also clamps the number. RawValue mode leaves
// typed text intact so the caller can explain a range error.
func NumberField(ctx context.Context, o NumberFieldOpts) h.Node {
	if ds.Dev {
		warn("NumberField", o.Common, o.Label, o.problems())
	}
	if o.Value == nil && o.RawValue == nil {
		o.Value = rx.New(0.0)
	}
	if o.Min != nil && !finiteNumber(*o.Min) {
		o.Min = nil
	}
	if o.Max != nil && !finiteNumber(*o.Max) {
		o.Max = nil
	}
	reversed := o.Min != nil && o.Max != nil && *o.Min > *o.Max
	id := o.ElementID(ctx, "nf")
	step := o.Step
	if step <= 0 || !finiteNumber(step) {
		step = 1
	}
	clamp := func(v float64) float64 {
		if o.Min != nil && v < *o.Min {
			v = *o.Min
		}
		if o.Max != nil && v > *o.Max {
			v = *o.Max
		}
		return v
	}

	// Keep blank and incomplete edits separate from zero. A change to the
	// numeric signal from outside the field should still replace the edit.
	raw := o.RawValue
	if raw == nil {
		raw = rx.New("")
		rx.WatchSync(ctx, func(t *rx.Track) {
			v := o.Value.Get(t)
			if !finiteNumber(v) {
				raw.Set("")
			} else if p, ok := parseNumber(raw.Peek()); !ok || p != v {
				raw.Set(formatNum(v))
			}
		})
	}
	locked := func(t *rx.Track) bool { return o.IsDisabled(t) || orFalse(o.ReadOnly, t) }
	write := func(s string) {
		if locked(rx.Untracked()) {
			return
		}
		raw.Set(s)
		if o.RawValue == nil {
			if v, ok := parseNumber(s); ok {
				o.Value.Set(v)
			}
		}
	}
	commit := func() (float64, bool) {
		v, ok := parseNumber(raw.Peek())
		if !ok || reversed || locked(rx.Untracked()) {
			return 0, false
		}
		if o.RawValue == nil {
			v = clamp(v)
			write(formatNum(v))
		}
		return v, (o.Min == nil || v >= *o.Min) && (o.Max == nil || v <= *o.Max)
	}

	in := append(inputBase(ctx, id, o.Common, o.Required, o.Invalid, !o.Error.Zero()), h.Type("number"), h.BindValueFn(raw.Get, write), readOnlyItem(o.ReadOnly),
		h.Attr("step", formatNum(step)), h.Attr("inputmode", "decimal"))
	if o.RawValue == nil {
		in = append(in, h.OnBlur(func(h.Event) { commit() }))
	}
	if o.Min != nil {
		in = append(in, h.Attr("min", formatNum(*o.Min)))
	}
	if o.Max != nil {
		in = append(in, h.Attr("max", formatNum(*o.Max)))
	}
	if o.OnInput != nil {
		in = append(in, h.OnInput(func(e h.Event) {
			if !locked(rx.Untracked()) && !e.IsComposing() {
				o.OnInput(e.Value())
			}
		}))
	}
	if o.OnChange != nil || o.RawValue == nil {
		in = append(in, h.OnChange(func(h.Event) {
			if v, ok := commit(); ok {
				emit(o.OnChange, v)
			}
		}))
	}
	in = append(in, o.Attrs...)
	stepBy := func(delta float64) {
		if reversed || locked(rx.Untracked()) {
			return
		}
		prev, ok := parseNumber(raw.Peek())
		next := clamp(addStep(prev, delta))
		if !finiteNumber(next) || ok && next == prev {
			return
		}
		s := formatNum(next)
		write(s)
		emit(o.OnInput, s)
		emit(o.OnChange, next)
	}

	row := []h.Item{fieldRow.Sheet()}
	if o.Steppers {
		down := func(t *rx.Track) bool {
			v, ok := parseNumber(raw.Get(t))
			return reversed || locked(t) || ok && o.Min != nil && v <= *o.Min
		}
		row = append(row, Button(ctx, ButtonOpts{Common: Common{ID: id + "-dec", Size: o.Size, Disabled: down, SizeFn: o.SizeFn, Mode: o.Mode},
			Label: Msg("kit.decrease"), Variant: Secondary, IconOnly: true, Icon: "\u2212", OnClick: func() { stepBy(-step) }}))
	}
	row = append(row, h.Div(fieldInput.Sheet(), h.Input(in...)))
	if o.Steppers {
		up := func(t *rx.Track) bool {
			v, ok := parseNumber(raw.Get(t))
			return reversed || locked(t) || ok && o.Max != nil && v >= *o.Max
		}
		row = append(row, Button(ctx, ButtonOpts{Common: Common{ID: id + "-inc", Size: o.Size, Disabled: up, SizeFn: o.SizeFn, Mode: o.Mode},
			Label: Msg("kit.increase"), Variant: Secondary, IconOnly: true, Icon: "+", OnClick: func() { stepBy(step) }}))
	}
	if !o.Unit.Zero() {
		row = append(row, h.Span(ds.Muted, cText.Sheet(), o.Unit.Node(ctx)))
	}
	return o.Themed(h.Div(cField.Sheet(), fieldLabel(ctx, id, o.Label, o.Required), h.Div(row...), descNode(ctx, id, o.Common), errorRegion(ctx, id, o.Invalid, o.Error)), true)
}

func finiteNumber(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }

func parseNumber(s string) (float64, bool) {
	v, err := strconv.ParseFloat(s, 64)
	if err != nil || !finiteNumber(v) || strings.ContainsAny(s, "_xX") {
		return 0, false
	}
	return v, true
}

// addStep adds decimal steps such as 0.1 without rounding the user's value
// to a fixed number of places. Fall back to float addition if scaling would
// exceed the precision of the mantissa.
func addStep(v, delta float64) float64 {
	places := func(x float64) int {
		s := formatNum(x)
		if i := strings.IndexByte(s, '.'); i >= 0 {
			return len(s) - i - 1
		}
		return 0
	}
	scale := math.Pow10(max(places(v), places(delta)))
	if math.Abs(v*scale) < 1<<52 && math.Abs(delta*scale) < 1<<52 {
		return (math.Round(v*scale) + math.Round(delta*scale)) / scale
	}
	return v + delta
}
