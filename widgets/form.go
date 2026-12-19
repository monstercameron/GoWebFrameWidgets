package widgets

import (
	"context"
	"slices"
	"strconv"
	"strings"

	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/i18n"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/validate"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// FieldKind is which control a form field uses.
type FieldKind string

// The field kinds.
const (
	FieldText     FieldKind = ""
	FieldEmail    FieldKind = "email"
	FieldPassword FieldKind = "password"
	FieldTel      FieldKind = "tel"
	FieldURL      FieldKind = "url"
	FieldSearch   FieldKind = "search"
	FieldTextarea FieldKind = "textarea"
	FieldNumber   FieldKind = "number"
	FieldSelect   FieldKind = "select"
	FieldCombobox FieldKind = "combobox" // a select that filters as you type
	FieldRadio    FieldKind = "radio"
	FieldCheckbox FieldKind = "checkbox" // its value is "true" or ""
	FieldSwitch   FieldKind = "switch"   // its value is "true" or ""
	FieldDate     FieldKind = "date"
	FieldTime     FieldKind = "time"
	FieldSlider   FieldKind = "slider"
	FieldColor    FieldKind = "color"
	FieldHeading  FieldKind = "heading" // titles the fields after it
)

var fieldKinds = []FieldKind{FieldText, FieldEmail, FieldPassword, FieldTel, FieldURL, FieldSearch, FieldTextarea, FieldNumber, FieldSelect,
	FieldCombobox, FieldRadio, FieldCheckbox, FieldSwitch, FieldDate, FieldTime, FieldSlider, FieldColor, FieldHeading}

// Field is one question of a Form.
type Field struct {
	Name                 string
	Kind                 FieldKind
	Label                kit.Text
	Help                 kit.Text
	Placeholder          kit.Text
	Required             bool
	Options              []kit.Option // select, combobox and radio
	MinLength, MaxLength int
	Min, Max             *float64 // number and slider
	Step                 float64
	Default              string
	Autocomplete         string
	Span                 int // columns it takes; 0 is one, -1 the whole row
	Disabled             rx.Getter[bool]
	// Hidden takes the field out of the form, and out of validation, while it
	// reports true. values reads any field.
	Hidden func(t *rx.Track, values func(name string) string) bool
	// Validate returns what is wrong with value, or the zero Text. values reads
	// the other fields.
	Validate func(value string, values func(name string) string) kit.Text
}

// FormState holds what a form's fields contain. Keep one to read or set values
// from outside the form.
type FormState struct {
	values   map[string]*rx.Signal[string]
	defaults map[string]string
	errors   map[string]kit.Text
	revision *rx.Signal[int] // bumps when errors change
}

// NewFormState starts with the given values.
func NewFormState(initial map[string]string) *FormState {
	s := &FormState{values: map[string]*rx.Signal[string]{}, defaults: map[string]string{}, errors: map[string]kit.Text{}, revision: rx.New(0)}
	for name, v := range initial {
		s.values[name], s.defaults[name] = rx.New(v), v
	}
	return s
}

// Value is the signal of the field called name.
func (s *FormState) Value(name string) *rx.Signal[string] {
	v := s.values[name]
	if v == nil {
		v = rx.New("")
		s.values[name] = v
	}
	return v
}

// Get reads a field without tracking it.
func (s *FormState) Get(name string) string { return s.Value(name).Peek() }

// Set changes a field.
func (s *FormState) Set(name, value string) { s.Value(name).Set(value) }

// Values is every field by name.
func (s *FormState) Values() map[string]string {
	out := make(map[string]string, len(s.values))
	for name, v := range s.values {
		out[name] = v.Peek()
	}
	return out
}

// SetError marks a field as wrong; the zero Text clears it.
func (s *FormState) SetError(name string, why kit.Text) {
	if why.Zero() {
		if _, had := s.errors[name]; !had {
			return
		}
		delete(s.errors, name)
	} else {
		s.errors[name] = why
	}
	s.revision.Update(func(n int) int { return n + 1 })
}

// Error is what is wrong with a field, or the zero Text.
func (s *FormState) Error(t *rx.Track, name string) kit.Text {
	s.revision.Get(t)
	return s.errors[name]
}

// Reset puts every field back and clears the errors.
func (s *FormState) Reset() {
	for name, v := range s.values {
		v.Set(s.defaults[name])
	}
	clear(s.errors)
	s.revision.Update(func(n int) int { return n + 1 })
}

// FormOpts parameterises Form.
type FormOpts struct {
	kit.Common
	Title        kit.Text
	Text         kit.Text
	Fields       []Field
	State        *FormState // nil keeps the values inside the form
	Columns      int        // 1 to 3; phones always use one
	Live         bool       // check each field as it changes, not only on submit
	ErrorSummary bool       // list what is wrong above the fields
	SubmitLabel  kit.Text   // "Submit" when unset
	ResetLabel   kit.Text   // set it to show a reset button
	CancelLabel  kit.Text   // set it to show a cancel button
	Busy         rx.Getter[bool]
	// OnSubmit gets the values once they pass. Return the errors a server found,
	// by field name, or nil when all is well.
	OnSubmit  func(values map[string]string) map[string]kit.Text
	OnInvalid func(names []string)
	OnReset   func()
	OnCancel  func()
	OnChange  func(name, value string)
}

// check is what is wrong with one value.
func check(f Field, value string, values func(string) string) kit.Text {
	blank := strings.TrimSpace(value) == ""
	if f.Required && blank {
		return kit.Msg("wg.err.required")
	}
	const bad = "bad"
	n := func(v int) i18n.Arg { return i18n.Str("n", strconv.Itoa(v)) }
	if !blank {
		switch {
		case f.Kind == FieldEmail && validate.Email(bad)(value) != "":
			return kit.Msg("wg.err.email")
		case f.Kind == FieldURL && validate.URL(bad)(value) != "":
			return kit.Msg("wg.err.url")
		case f.MinLength > 0 && validate.MinLen(f.MinLength, bad)(value) != "":
			return kit.Msg("wg.err.minlength", n(f.MinLength))
		case f.MaxLength > 0 && validate.MaxLen(f.MaxLength, bad)(value) != "":
			return kit.Msg("wg.err.maxlength", n(f.MaxLength))
		}
		if f.Kind == FieldNumber || f.Kind == FieldSlider {
			v, err := strconv.ParseFloat(value, 64)
			number := func(x float64) i18n.Arg { return i18n.Str("n", strconv.FormatFloat(x, 'f', -1, 64)) }
			switch {
			case err != nil:
				return kit.Msg("wg.err.number")
			case f.Min != nil && v < *f.Min:
				return kit.Msg("wg.err.min", number(*f.Min))
			case f.Max != nil && v > *f.Max:
				return kit.Msg("wg.err.max", number(*f.Max))
			}
		}
	}
	if f.Validate != nil {
		return f.Validate(value, values)
	}
	return kit.Text{}
}

var (
	formStyle = ds.Lazy{Build: func() css.Sheet {
		return sized("display: flex; flex-direction: column; gap: var(--fw-space-md); min-width: 0; font-size: var(--c-text); color: var(--fw-fg)")
	}}
	formGrid = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("display: grid; grid-template-columns: repeat(var(--w-columns, 1), minmax(0, 1fr)); gap: var(--fw-space-md); align-items: start",
			ds.Attr(`[data-columns="2"]`, "--w-columns: 2"), ds.Attr(`[data-columns="3"]`, "--w-columns: 3"),
			css.Media(ds.BelowMD, css.AttrSel(`[data-columns]`, ds.Decl("--w-columns: 1")...)))
	}}
	formCell = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("display: flex; flex-direction: column; gap: var(--fw-space-2xs); min-width: 0",
			ds.Attr(`[data-span="2"]`, "grid-column: span 2"), ds.Attr(`[data-span="all"]`, "grid-column: 1 / -1"),
			css.Media(ds.BelowMD, css.AttrSel(`[data-span]`, ds.Decl("grid-column: 1 / -1")...)))
	}}
	formHeading = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("margin: 0; padding-bottom: var(--fw-space-2xs); font-family: var(--fw-font-display); font-size: var(--fw-text-lg); font-weight: var(--fw-weight-semibold); border-bottom: var(--fw-line-subtle)")
	}}
	formSummary = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("padding: var(--fw-space-sm) var(--fw-space-md); background: var(--fw-rose-tint); border: var(--fw-border-width) solid var(--fw-rose); border-radius: var(--fw-radius-md)", colTight.Sheet())
	}}
	summaryLink = ds.Lazy{Build: func() css.Sheet {
		return plainButton("padding: 0; text-decoration: underline; border-radius: var(--fw-radius-sm)")
	}}
)

// Form builds a whole form from a list of fields, checks it, and hands you the
// values.
func Form(ctx context.Context, o FormOpts) h.Node {
	if ds.Dev {
		warn("Form", o.Common, o.problems())
	}
	id := o.ElementID(ctx, "form")
	state := o.State
	if state == nil {
		state = NewFormState(nil)
	}
	for _, f := range o.Fields {
		if f.Kind == FieldHeading || f.Name == "" {
			continue
		}
		v := state.Value(f.Name)
		state.defaults[f.Name] = f.Default
		if v.Peek() == "" && f.Default != "" {
			v.Set(f.Default)
		} else if v.Peek() != "" {
			state.defaults[f.Name] = v.Peek()
		}
	}
	read := func(name string) string { return state.Get(name) }
	hidden := func(f Field, t *rx.Track) bool {
		return f.Hidden != nil && f.Hidden(t, func(name string) string { return state.Value(name).Get(t) })
	}
	fieldID := func(name string) string { return id + "-" + name }
	form := &h.ElRef{}
	summary := rx.New("") // names of the fields wrong at the last submit
	focusField := func(name string) {
		el := form.Find("#" + fieldID(name))
		el.Focus()
		if !el.IsConnected() {
			return
		}
		el.ScrollIntoView(h.ScrollOpts{Block: "nearest"})
	}
	submit := func() {
		if o.IsDisabled(rx.Untracked()) || o.Busy != nil && o.Busy(rx.Untracked()) {
			return
		}
		var wrong []string
		for _, f := range o.Fields {
			if f.Kind == FieldHeading || f.Name == "" {
				continue
			}
			var why kit.Text
			if !hidden(f, rx.Untracked()) {
				why = check(f, read(f.Name), read)
			}
			state.SetError(f.Name, why)
			if !why.Zero() {
				wrong = append(wrong, f.Name)
			}
		}
		if len(wrong) == 0 && o.OnSubmit != nil {
			for name, why := range o.OnSubmit(state.Values()) {
				state.SetError(name, why)
				wrong = append(wrong, name)
			}
			slices.Sort(wrong)
		}
		summary.Set(strings.Join(wrong, "\x00"))
		if len(wrong) > 0 {
			if o.OnInvalid != nil {
				o.OnInvalid(wrong)
			}
			focusField(wrong[0])
		}
	}

	labels := map[string]kit.Text{}
	grid := []h.Item{formGrid.Sheet(), h.Attr("data-columns", strconv.Itoa(min(max(o.Columns, 1), 3)))}
	for _, f := range o.Fields {
		f := f
		labels[f.Name] = f.Label
		if f.Kind == FieldHeading {
			grid = append(grid, h.Div(formCell.Sheet(), h.Attr("data-span", "all"), h.H4(formHeading.Sheet(), f.Label.Node(ctx))))
			continue
		}
		span := "1"
		switch {
		case f.Span < 0:
			span = "all"
		case f.Span > 1 && o.Columns > 1:
			span = "2"
			if f.Span >= o.Columns {
				span = "all"
			}
		}
		cell := func(ctx context.Context) h.Node { return o.field(ctx, f, state, fieldID(f.Name)) }
		if f.Hidden == nil {
			grid = append(grid, h.Div(formCell.Sheet(), h.Attr("data-span", span), cell(ctx)))
			continue
		}
		grid = append(grid, h.If(func(t *rx.Track) bool { return !hidden(f, t) }, func(ctx context.Context) h.Node {
			return h.Div(formCell.Sheet(), h.Attr("data-span", span), cell(ctx))
		}))
	}

	items := box(ctx, o.Common, id, formStyle.Sheet())
	items = append(items, h.Ref(form), h.Attr("novalidate", ""), h.Submit(submit))
	if !o.Title.Zero() {
		items = append(items, h.Aria("labelledby", id+"-title"), h.H3(titleStyle.Sheet(), h.ID(id+"-title"), o.Title.Node(ctx)))
	}
	items = append(items, text(ctx, o.Text, "p", subStyle.Sheet()), hint(ctx, o.Common, id))
	if o.ErrorSummary {
		items = append(items, h.ForSlice(func(t *rx.Track) []string {
			if s := summary.Get(t); s != "" {
				return []string{s}
			}
			return nil
		}, func(s string) string { return s }, func(a, b string) bool { return a == b },
			func(ctx context.Context, row rx.Read[string], _ rx.Read[int]) h.Node {
				names := strings.Split(row.Peek(), "\x00")
				list := []h.Item{formSummary.Sheet(), h.Role("alert"), h.Strong(ds.Strong, kit.Msg("wg.err.summary", i18n.Str("n", strconv.Itoa(len(names)))).Node(ctx))}
				for _, name := range names {
					name := name
					label := labels[name]
					if label.Zero() {
						label = kit.Lit(name)
					}
					list = append(list, h.Div(h.Button(summaryLink.Sheet(), h.Type("button"), h.Attr("data-size", "md"), h.Click(func() { focusField(name) }), label.Node(ctx))))
				}
				return h.Div(list...)
			}))
	}
	items = append(items, h.Div(grid...))

	submitLabel := o.SubmitLabel
	if submitLabel.Zero() {
		submitLabel = kit.Msg("wg.submit")
	}
	buttons := []h.Item{rowEnd.Sheet()}
	if !o.CancelLabel.Zero() {
		buttons = append(buttons, kit.Button(ctx, kit.ButtonOpts{Common: inner(o.Common), Label: o.CancelLabel, Variant: kit.Ghost, OnClick: o.OnCancel}))
	}
	if !o.ResetLabel.Zero() {
		buttons = append(buttons, kit.Button(ctx, kit.ButtonOpts{Common: inner(o.Common), Label: o.ResetLabel, Variant: kit.Secondary, OnClick: func() {
			state.Reset()
			summary.Set("")
			if o.OnReset != nil {
				o.OnReset()
			}
		}}))
	}
	submitOpts := kit.ButtonOpts{Common: inner(o.Common), Label: submitLabel, Type: kit.TypeSubmit, Busy: o.Busy}
	if o.Busy != nil {
		submitOpts.Spinner = kit.SpinnerRing
	}
	buttons = append(buttons, kit.Button(ctx, submitOpts))
	items = append(items, h.Div(buttons...))
	return o.Themed(h.Form(items...), true)
}

// field draws one question with the kit control for its kind, keeping the
// control and the form's text value the same.
func (o FormOpts) field(ctx context.Context, f Field, state *FormState, id string) h.Node {
	value := state.Value(f.Name)
	disabled := f.Disabled
	if disabled == nil {
		disabled = o.Disabled
	}
	c := kit.Common{ID: id, Size: o.Size, SizeFn: o.SizeFn, Disabled: disabled, Description: f.Help}
	invalid := func(t *rx.Track) bool { return !state.Error(t, f.Name).Zero() }
	why := kit.Fn(func(t *rx.Track) string {
		e := state.Error(t, f.Name)
		if e.Zero() {
			return ""
		}
		return e.Getter(ctx)(t)
	})
	// changed reports the user's edit and, when the form checks live or the field
	// is already marked wrong, checks it again.
	changed := func(v string) {
		value.Set(v)
		if o.Live || !state.Error(rx.Untracked(), f.Name).Zero() {
			state.SetError(f.Name, check(f, v, state.Get))
		}
		if o.OnChange != nil {
			o.OnChange(f.Name, v)
		}
	}
	// below is the error line for controls that have none of their own.
	below := func(control h.Node) h.Node {
		return h.Fragment(control, h.Div(h.Aria("live", "polite"), h.If(invalid, func(ctx context.Context) h.Node {
			return h.P(tagError.Sheet(), h.Text(why.Getter(ctx)))
		})))
	}
	// number and yes mirror the text value for controls that hold other types.
	number := func() *rx.Signal[float64] {
		n := rx.New(0.0)
		rx.WatchSync(ctx, func(t *rx.Track) {
			v, err := strconv.ParseFloat(value.Get(t), 64)
			if err != nil {
				v = 0
				if f.Min != nil {
					v = *f.Min
				}
			}
			n.Set(v)
		})
		return n
	}
	yes := func() *rx.Signal[bool] {
		b := rx.New(false)
		rx.WatchSync(ctx, func(t *rx.Track) { b.Set(value.Get(t) == "true") })
		return b
	}
	truth := func(v bool) {
		if v {
			changed("true")
		} else {
			changed("")
		}
	}
	formatted := func(v float64) string { return strconv.FormatFloat(v, 'f', -1, 64) }

	switch f.Kind {
	case FieldNumber:
		return kit.NumberField(ctx, kit.NumberFieldOpts{Common: c, Label: f.Label, Value: number(), Min: f.Min, Max: f.Max, Step: f.Step, Required: f.Required, Steppers: true,
			Invalid: invalid, Error: why, OnChange: func(v float64) { changed(formatted(v)) }})
	case FieldSlider:
		opts := kit.SliderOpts{Common: c, Label: f.Label, Value: number(), Step: f.Step, OnInput: func(v float64) { changed(formatted(v)) }}
		if f.Min != nil {
			opts.Min = *f.Min
		}
		if f.Max != nil {
			opts.Max = *f.Max
		}
		return below(kit.Slider(ctx, opts))
	case FieldSelect, FieldCombobox:
		return kit.Select(ctx, kit.SelectOpts{Common: c, Label: f.Label, Value: value, Options: f.Options, Placeholder: f.Placeholder, Required: f.Required,
			Searchable: f.Kind == FieldCombobox, Invalid: invalid, Error: why, OnChange: changed})
	case FieldRadio:
		return below(kit.RadioGroup(ctx, kit.RadioGroupOpts{Common: c, Legend: f.Label, Value: value, Options: f.Options, Required: f.Required, OnChange: changed}))
	case FieldCheckbox:
		return kit.Checkbox(ctx, kit.CheckboxOpts{Common: c, Label: f.Label, Checked: yes(), Required: f.Required, Invalid: invalid, Error: why, OnChange: truth})
	case FieldSwitch:
		return below(kit.Switch(ctx, kit.SwitchOpts{Common: c, Label: f.Label, On: yes(), OnChange: truth}))
	case FieldDate, FieldTime:
		kind := kit.DateDay
		if f.Kind == FieldTime {
			kind = kit.DateClock
		}
		return kit.DateField(ctx, kit.DateFieldOpts{Common: c, Label: f.Label, Kind: kind, Value: value, Required: f.Required, Invalid: invalid, Error: why, OnChange: changed})
	case FieldColor:
		return below(kit.ColorField(ctx, kit.ColorFieldOpts{Common: c, Label: f.Label, Value: value, ShowHex: true, OnInput: changed}))
	}
	kind := kit.TextKind(f.Kind)
	if f.Kind == FieldText || f.Kind == FieldTextarea {
		kind = kit.KindText
	}
	return kit.TextField(ctx, kit.TextFieldOpts{Common: c, Label: f.Label, Value: value, Kind: kind, Multiline: f.Kind == FieldTextarea, Placeholder: f.Placeholder,
		Required: f.Required, MaxLength: f.MaxLength, Autocomplete: f.Autocomplete, Revealable: f.Kind == FieldPassword, Invalid: invalid, Error: why, OnInput: changed})
}
