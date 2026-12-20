package kit

import (
	"context"
	"math"
	"strconv"
	"strings"
	"unicode"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/i18n"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/web/intl"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
)

// F returns a pointer to v, for the optional Min and Max of a NumberField.
func F(v float64) *float64 { return &v }

// FractionDigits returns an opt-in fixed precision for NumberField.
func FractionDigits(n int) *int { return &n }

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
	// Precision opts into fixed fraction digits on commit and step. Nil keeps
	// the existing shortest-round-trip formatting; values outside 0..15 are ignored.
	Precision *int
	// Rounding selects the precision rounding rule. The zero value rounds halves away from zero.
	Rounding NumberRounding
	// Bounds selects how out-of-range commits are handled. The zero value clamps
	// in Value mode and preserves invalid text in RawValue mode.
	Bounds   NumberBounds
	Steppers bool // show translated decrease and increase buttons
	Unit     Text // shown after the input, for example "mm"
	Required bool
	ReadOnly rx.Getter[bool]
	Invalid  rx.Getter[bool]
	Error    Text
	// OnInput reports each user edit, including clearing and stepping.
	OnInput func(string)
	// OnChange reports finite numbers within the bounds on commit or a step.
	OnChange func(float64)
}

// NumberBounds defines how committed values outside Min and Max are handled.
type NumberBounds uint8

// NumberRounding selects how NumberField rounds to Precision.
type NumberRounding uint8

const (
	// NumberRoundHalfAway rounds midpoint values away from zero.
	NumberRoundHalfAway NumberRounding = iota
	// NumberRoundHalfEven rounds midpoint values toward the nearest even digit.
	NumberRoundHalfEven
	// NumberRoundTowardZero truncates digits beyond Precision.
	NumberRoundTowardZero
)

const (
	// NumberBoundsDefault preserves the historical Value/RawValue behavior.
	NumberBoundsDefault NumberBounds = iota
	// NumberBoundsClamp clamps a finite value to Min or Max before committing.
	NumberBoundsClamp
	// NumberBoundsValidate rejects out-of-range commits and keeps the draft.
	NumberBoundsValidate
)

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
	locale := i18n.Locale(ctx)
	precision := -1
	if o.Precision != nil && *o.Precision >= 0 && *o.Precision <= 15 {
		precision = *o.Precision
	}
	parse := func(s string) (float64, bool) { return parseLocalizedNumber(s, locale(rx.Untracked())) }
	format := func(v float64) string {
		minDigits, maxDigits := 0, 15
		if precision >= 0 {
			minDigits, maxDigits = precision, precision
		}
		return intl.FormatNumber(locale(rx.Untracked()), v, intl.NumberOptions{MinimumFractionDigits: minDigits, MaximumFractionDigits: maxDigits, DisableGrouping: true})
	}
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
	dirty := rx.New(false)
	if raw == nil {
		raw = rx.New("")
		rx.WatchSync(ctx, func(t *rx.Track) {
			if o.Bounds == NumberBoundsValidate && dirty.Get(t) {
				return
			}
			v := o.Value.Get(t)
			if !finiteNumber(v) {
				raw.Set("")
			} else if p, ok := parse(raw.Peek()); !ok || p != v {
				raw.Set(format(v))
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
			if o.Bounds == NumberBoundsValidate {
				dirty.Set(true)
			} else if v, ok := parse(s); ok {
				o.Value.Set(v)
			}
		}
	}
	commit := func() (float64, bool) {
		v, ok := parse(raw.Peek())
		if !ok || reversed || locked(rx.Untracked()) {
			return 0, false
		}
		if precision >= 0 {
			v = roundNumber(v, precision, o.Rounding)
		}
		inRange := (o.Min == nil || v >= *o.Min) && (o.Max == nil || v <= *o.Max)
		if !inRange && (o.Bounds == NumberBoundsValidate || o.RawValue != nil && o.Bounds == NumberBoundsDefault) {
			return 0, false
		}
		if o.Bounds == NumberBoundsClamp || o.Bounds == NumberBoundsDefault && o.RawValue == nil {
			v = clamp(v)
		}
		if o.RawValue == nil {
			raw.Set(format(v))
			o.Value.Set(v)
			dirty.Set(false)
		} else if o.Bounds == NumberBoundsClamp {
			raw.Set(format(v))
		}
		return v, (o.Min == nil || v >= *o.Min) && (o.Max == nil || v <= *o.Max)
	}

	in := append(inputBase(ctx, id, o.Common, o.Required, o.Invalid, !o.Error.Zero()), h.Type("text"), h.BindValueFn(raw.Get, write), readOnlyItem(o.ReadOnly),
		h.Attr("inputmode", "decimal"))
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
		prev, ok := parse(raw.Peek())
		if !ok {
			prev = 0
		}
		next := addStep(prev, delta)
		if precision >= 0 {
			next = roundNumber(next, precision, o.Rounding)
		}
		next = clamp(next)
		if !finiteNumber(next) || ok && next == prev {
			return
		}
		s := format(next)
		write(s)
		emit(o.OnInput, s)
		emit(o.OnChange, next)
	}
	in = append(in, h.OnKeyDown(func(e h.Event) {
		if e.IsComposing() || e.Key() != "ArrowUp" && e.Key() != "ArrowDown" {
			return
		}
		e.PreventDefault()
		if e.Key() == "ArrowUp" {
			stepBy(step)
		} else {
			stepBy(-step)
		}
	}))

	row := []h.Item{fieldRow.Sheet()}
	if o.Steppers {
		down := func(t *rx.Track) bool {
			v, ok := parseLocalizedNumber(raw.Get(t), locale(t))
			return reversed || locked(t) || ok && o.Min != nil && v <= *o.Min
		}
		row = append(row, Button(ctx, ButtonOpts{Common: Common{ID: id + "-dec", Size: o.Size, Disabled: down, SizeFn: o.SizeFn, Mode: o.Mode},
			Label: Msg("kit.decrease"), Variant: Secondary, IconOnly: true, Icon: "\u2212", OnClick: func() { stepBy(-step) }}))
	}
	row = append(row, h.Div(fieldInput.Sheet(), h.Input(in...)))
	if o.Steppers {
		up := func(t *rx.Track) bool {
			v, ok := parseLocalizedNumber(raw.Get(t), locale(t))
			return reversed || locked(t) || ok && o.Max != nil && v >= *o.Max
		}
		row = append(row, Button(ctx, ButtonOpts{Common: Common{ID: id + "-inc", Size: o.Size, Disabled: up, SizeFn: o.SizeFn, Mode: o.Mode},
			Label: Msg("kit.increase"), Variant: Secondary, IconOnly: true, Icon: "+", OnClick: func() { stepBy(step) }}))
	}
	if !o.Unit.Zero() {
		row = append(row, h.Span(ds.Muted, cText.Sheet(), o.Unit.Node(ctx)))
	}
	return o.Themed(h.Div(append([]h.Item{cField.Sheet(), fieldLabel(ctx, id, o.Label, o.Required), h.Div(row...), descNode(ctx, id, o.Common), errorRegion(ctx, id, o.Invalid, o.Error, o.Common)}, o.MotionItems()...)...), true)
}

func roundNumber(v float64, precision int, mode NumberRounding) float64 {
	scale := math.Pow10(precision)
	scaled := v * scale
	if !finiteNumber(scaled) {
		return v
	}
	switch mode {
	case NumberRoundHalfEven:
		scaled = math.RoundToEven(scaled)
	case NumberRoundTowardZero:
		scaled = math.Trunc(scaled)
	default:
		scaled = math.Round(scaled)
	}
	return scaled / scale
}

func finiteNumber(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }

func parseNumber(s string) (float64, bool) {
	v, err := strconv.ParseFloat(s, 64)
	if err != nil || !finiteNumber(v) || strings.ContainsAny(s, "_xX") {
		return 0, false
	}
	return v, true
}

func parseLocalizedNumber(s, locale string) (float64, bool) {
	var b strings.Builder
	for _, r := range strings.TrimSpace(s) {
		if r >= '٠' && r <= '٩' {
			r = '0' + (r - '٠')
		}
		if r >= '۰' && r <= '۹' {
			r = '0' + (r - '۰')
		}
		if unicode.IsSpace(r) || r == '\u066c' {
			continue
		}
		if r == '\u066b' {
			r = '.'
		}
		if r == ',' && (strings.HasPrefix(locale, "de") || strings.HasPrefix(locale, "es") || strings.HasPrefix(locale, "fr") || strings.HasPrefix(locale, "it") || strings.HasPrefix(locale, "pt") || strings.HasPrefix(locale, "ru") || strings.HasPrefix(locale, "nl")) {
			r = '.'
		}
		b.WriteRune(r)
	}
	return parseNumber(b.String())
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
