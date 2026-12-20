package kit

import (
	"context"
	"strconv"
	"strings"
	"time"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
)

func (o DurationFieldOpts) problems() []string {
	p := append(o.Common.Problems(), unnamed("Label", o.Label, o.AriaLabel)...)
	if o.Min != nil && o.Max != nil && *o.Min > *o.Max {
		p = append(p, "Min is greater than Max, so no value is valid")
	}
	if o.Step < 0 {
		p = append(p, "Step is negative")
	}
	if o.Value == nil {
		p = append(p, nilSignal("Value", "rx.New(time.Duration(0))"))
	} else {
		v := o.Value.Peek()
		if o.Min != nil && v < *o.Min {
			p = append(p, "Value is below Min")
		}
		if o.Max != nil && v > *o.Max {
			p = append(p, "Value is above Max")
		}
	}
	for i, preset := range o.Presets {
		if preset.Label.Zero() {
			p = append(p, "Presets["+strconv.Itoa(i)+"] has no Label")
		}
	}
	return append(p, errorUnseen(o.Error, o.Invalid)...)
}

// DurationPreset is a named elapsed-time value offered beside a DurationField.
type DurationPreset struct {
	Value time.Duration
	Label Text
}

// DurationFieldOpts parameterises DurationField.
type DurationFieldOpts struct {
	Common
	Label Text
	// Name is the native form submission name.
	Name     string
	Value    *rx.Signal[time.Duration]
	RawValue *rx.Signal[string]
	Min, Max *time.Duration
	Step     time.Duration
	Presets  []DurationPreset
	Required bool
	ReadOnly rx.Getter[bool]
	Invalid  rx.Getter[bool]
	Error    Text
	OnInput  func(string)
	OnChange func(time.Duration)
}

// DurationField edits elapsed time using Go duration notation, which preserves
// values beyond a day and fractional seconds without timezone conversion.
func DurationField(ctx context.Context, o DurationFieldOpts) h.Node {
	if ds.Dev {
		warn("DurationField", o.Common, o.Label, o.problems())
	}
	if o.Value == nil {
		o.Value = rx.New(time.Duration(0))
	}
	invalidDraft := rx.New(false)
	invalid := func(t *rx.Track) bool { return invalidDraft.Get(t) || orFalse(o.Invalid, t) }
	raw := o.RawValue
	if raw == nil {
		raw = rx.New(o.Value.Peek().String())
		rx.WatchSync(ctx, func(t *rx.Track) {
			v := o.Value.Get(t)
			if parsed, err := time.ParseDuration(raw.Peek()); err != nil || parsed != v {
				raw.Set(v.String())
			}
		})
	}
	id := o.ElementID(ctx, "dur")
	locked := func() bool { return o.IsDisabled(rx.Untracked()) || orFalse(o.ReadOnly, rx.Untracked()) }
	parse := func(s string) (time.Duration, bool) {
		v, err := time.ParseDuration(strings.TrimSpace(s))
		if err != nil || o.Min != nil && v < *o.Min || o.Max != nil && v > *o.Max || o.Step > 0 && v%o.Step != 0 {
			return 0, false
		}
		return v, true
	}
	write := func(s string) {
		if !locked() {
			invalidDraft.Set(false)
			raw.Set(s)
			emit(o.OnInput, s)
		}
	}
	input := append(inputBase(ctx, id, o.Common, o.Required, invalid, true), h.Type("text"), h.Attr("inputmode", "text"), h.BindValueFn(raw.Get, write), readOnlyItem(o.ReadOnly))
	if o.Name != "" {
		input = append(input, h.Name(o.Name))
	}
	input = append(input, h.OnChange(func(e h.Event) {
		v, ok := parse(e.Value())
		if !ok {
			invalidDraft.Set(true)
			return
		}
		if !locked() {
			invalidDraft.Set(false)
			s := v.String()
			raw.Set(s)
			o.Value.Set(v)
			emit(o.OnChange, v)
		}
	}))
	input = append(input, o.Attrs...)
	field := h.Input(input...)
	if o.Step > 0 {
		stepBy := func(delta time.Duration) {
			if locked() {
				return
			}
			v, ok := parse(raw.Peek())
			if !ok {
				v = o.Value.Peek()
			}
			if delta > 0 && v > time.Duration(1<<63-1)-delta || delta < 0 && v < time.Duration(-1<<63)-delta {
				return
			}
			v += delta
			if o.Min != nil && v < *o.Min || o.Max != nil && v > *o.Max {
				return
			}
			invalidDraft.Set(false)
			s := v.String()
			raw.Set(s)
			o.Value.Set(v)
			emit(o.OnInput, s)
			emit(o.OnChange, v)
		}
		field = h.Div(fieldRow.Sheet(), Button(ctx, ButtonOpts{Common: Common{ID: id + "-dec", Size: o.Size, SizeFn: o.SizeFn, Mode: o.Mode, Disabled: func(t *rx.Track) bool {
			v, ok := parse(raw.Get(t))
			return o.IsDisabled(t) || orFalse(o.ReadOnly, t) || ok && o.Min != nil && v <= *o.Min
		}}, Label: Msg("kit.decrease"), Variant: Secondary, IconOnly: true, Icon: "−", OnClick: func() { stepBy(-o.Step) }}),
			h.Div(fieldInput.Sheet(), h.Input(input...)), Button(ctx, ButtonOpts{Common: Common{ID: id + "-inc", Size: o.Size, SizeFn: o.SizeFn, Mode: o.Mode, Disabled: func(t *rx.Track) bool {
				v, ok := parse(raw.Get(t))
				return o.IsDisabled(t) || orFalse(o.ReadOnly, t) || ok && o.Max != nil && v >= *o.Max
			}}, Label: Msg("kit.increase"), Variant: Secondary, IconOnly: true, Icon: "+", OnClick: func() { stepBy(o.Step) }}))
	}
	children := []h.Item{cField.Sheet(), fieldLabel(ctx, id, o.Label, o.Required), field}
	if len(o.Presets) > 0 {
		selectID := id + "-preset"
		rows := []h.Item{cInput.Sheet(), h.ID(selectID), o.Label.Attr(ctx, "aria-label"), h.Option(h.Value(""), h.T(""))}
		for _, p := range o.Presets {
			rows = append(rows, h.Option(h.Value(p.Value.String()), h.Selected(p.Value == o.Value.Peek()), p.Label.Node(ctx)))
		}
		children = append(children, h.Select(append(rows, h.OnChange(func(e h.Event) {
			if v, ok := parse(e.Value()); ok && !locked() {
				invalidDraft.Set(false)
				raw.Set(v.String())
				o.Value.Set(v)
				emit(o.OnChange, v)
			}
		}))...))
	}
	err := o.Error
	if o.Error.Zero() {
		err = Msg("kit.duration.invalid")
	}
	children = append(children, descNode(ctx, id, o.Common), errorRegion(ctx, id, invalid, err, o.Common))
	children = append(children, o.MotionItems()...)
	return o.Themed(h.Div(children...), true)
}
