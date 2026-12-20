package widgets

import (
	"context"
	"math"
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
	// Disabled excludes the field from validation and submission.
	Disabled rx.Getter[bool]
	// Hidden removes the field from display, validation and submission while
	// it reports true. values reads any field, including hidden fields.
	Hidden func(t *rx.Track, values func(name string) string) bool
	// Validate returns what is wrong with value, or the zero Text. values reads
	// the other fields.
	Validate func(value string, values func(name string) string) kit.Text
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
	// OnSubmit gets the validated values of named, visible, enabled fields.
	// Return errors by field name, or nil when all is well.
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
			case err != nil || math.IsNaN(v) || math.IsInf(v, 0) || strings.ContainsAny(value, "_xX"):
				return kit.Msg("wg.err.number")
			case finiteBound(f.Min) && v < *f.Min:
				return kit.Msg("wg.err.min", number(*f.Min))
			case finiteBound(f.Max) && v > *f.Max:
				return kit.Msg("wg.err.max", number(*f.Max))
			}
		}
	}
	if f.Validate != nil {
		return f.Validate(value, values)
	}
	return kit.Text{}
}

// formControl keeps a direct reference for focus and validity checks. Field
// names such as "items[0].qty" need not be valid CSS identifiers.
type formControl struct {
	ref   h.ElRef
	label kit.Text
}

func (c *formControl) check(f Field, value string, values func(string) string) kit.Text {
	// A native number input reports "" for both a cleared value and an
	// unfinished edit such as "1e". Only the latter invalidates an optional
	// empty control. Check just that case so step mismatch never masks a
	// more specific validation message.
	if f.Kind == FieldNumber && value == "" && !f.Required && c.ref.Closest("input:invalid") != nil {
		return kit.Msg("wg.err.number")
	}
	return check(f, value, values)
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
	state.prepare(o.Fields)
	controls := make(map[string]*formControl, len(o.Fields))
	focusField := func(name string) {
		el := &controls[name].ref
		if !el.IsConnected() {
			return
		}
		el.Focus()
		el.ScrollIntoView(h.ScrollOpts{Block: "nearest"})
	}
	submit := func() {
		if o.IsDisabled(rx.Untracked()) || o.Busy != nil && o.Busy(rx.Untracked()) {
			return
		}
		var wrong []string
		values := make(map[string]string, len(o.Fields))
		for _, f := range o.Fields {
			if !f.named() {
				continue
			}
			if !o.active(rx.Untracked(), f, state) {
				state.SetError(f.Name, kit.Text{})
				continue
			}
			v := state.Get(f.Name)
			values[f.Name] = v
			why := controls[f.Name].check(f, v, state.Get)
			state.SetError(f.Name, why)
			if !why.Zero() {
				wrong = append(wrong, f.Name)
			}
		}
		if len(wrong) == 0 && o.OnSubmit != nil {
			errs := o.OnSubmit(values)
			for _, f := range o.Fields {
				if why := errs[f.Name]; !why.Zero() && o.active(rx.Untracked(), f, state) {
					state.SetError(f.Name, why)
					wrong = append(wrong, f.Name)
				}
			}
		}
		if len(wrong) > 0 {
			first := wrong[0]
			if o.OnInvalid != nil {
				o.OnInvalid(wrong)
			}
			focusField(first)
		}
	}

	grid := []h.Item{formGrid.Sheet(), h.Attr("data-columns", strconv.Itoa(min(max(o.Columns, 1), 3)))}
	for _, f := range o.Fields {
		if f.Kind != FieldHeading {
			controls[f.Name] = &formControl{label: f.Label}
		}
		span := "1"
		switch {
		case f.Kind == FieldHeading || f.Span < 0:
			span = "all"
		case f.Span > 1 && o.Columns > 1:
			span = "2"
			if f.Span >= o.Columns {
				span = "all"
			}
		}
		cell := func(ctx context.Context) h.Node {
			if f.Kind == FieldHeading {
				return h.H4(formHeading.Sheet(), f.Label.Node(ctx))
			}
			return o.field(ctx, f, state, id+"-"+f.Name, controls[f.Name])
		}
		if f.Hidden == nil {
			grid = append(grid, h.Div(formCell.Sheet(), h.Attr("data-span", span), cell(ctx)))
			continue
		}
		grid = append(grid, h.If(func(t *rx.Track) bool { return !state.hidden(t, f) }, func(ctx context.Context) h.Node {
			return h.Div(formCell.Sheet(), h.Attr("data-span", span), cell(ctx))
		}))
	}

	items := box(ctx, o.Common, id, formStyle.Sheet())
	items = append(items, h.Attr("novalidate", ""), h.Submit(submit))
	if !o.Title.Zero() {
		items = append(items, h.Aria("labelledby", id+"-title"), h.H3(titleStyle.Sheet(), h.ID(id+"-title"), o.Title.Node(ctx)))
	}
	items = append(items, text(ctx, o.Text, "p", subStyle.Sheet()), hint(ctx, o.Common, id))
	if o.ErrorSummary {
		errors := rx.NewMemoEqual(ctx, slices.Equal[[]string], func(t *rx.Track) []string {
			var names []string
			for _, f := range o.Fields {
				if !state.Error(t, f.Name).Zero() && o.active(t, f, state) {
					names = append(names, f.Name)
				}
			}
			return names
		})
		items = append(items, h.If(func(t *rx.Track) bool { return len(errors.Get(t)) > 0 }, func(ctx context.Context) h.Node {
			count := h.Text(func(t *rx.Track) string {
				n := strconv.Itoa(len(errors.Get(t)))
				return kit.Msg("wg.err.summary", i18n.Str("n", n)).Getter(ctx)(t)
			})
			links := h.ForSlice(errors.Get, func(s string) string { return s }, func(a, b string) bool { return a == b },
				func(ctx context.Context, row rx.Read[string], _ rx.Read[int]) h.Node {
					name := row.Peek()
					label := controls[name].label
					if label.Zero() {
						label = kit.Lit(name)
					}
					return h.Div(h.Button(summaryLink.Sheet(), h.Type("button"), h.Attr("data-size", "md"), h.Click(func() { focusField(name) }), label.Node(ctx)))
				})
			return h.Div(formSummary.Sheet(), h.Role("alert"), h.Strong(ds.Strong, count), links)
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
func (o FormOpts) field(ctx context.Context, f Field, state *FormState, id string, control *formControl) h.Node {
	value := state.Value(f.Name)
	c := kit.Common{ID: id, Size: o.Size, SizeFn: o.SizeFn, Disabled: o.fieldDisabled(f), Description: f.Help, Attrs: []h.Item{h.Ref(&control.ref)}}
	invalid := func(t *rx.Track) bool { return !c.IsDisabled(t) && !state.Error(t, f.Name).Zero() }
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
		if !o.active(rx.Untracked(), f, state) {
			return
		}
		value.Set(v)
		if o.Live || !state.Error(rx.Untracked(), f.Name).Zero() {
			state.SetError(f.Name, control.check(f, v, state.Get))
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
	// Sliders and toggles mirror the text value with typed signals.
	slider := func() *rx.Signal[float64] {
		n := rx.New(0.0)
		rx.WatchSync(ctx, func(t *rx.Track) {
			v, err := strconv.ParseFloat(value.Get(t), 64)
			if err != nil || math.IsNaN(v) || math.IsInf(v, 0) {
				v = 0
				if finiteBound(f.Min) {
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
		if !f.Placeholder.Zero() {
			c.Attrs = append(c.Attrs, f.Placeholder.Attr(ctx, "placeholder"))
		}
		return kit.NumberField(ctx, kit.NumberFieldOpts{Common: c, Label: f.Label, RawValue: value, Min: f.Min, Max: f.Max, Step: f.Step, Required: f.Required, Steppers: true,
			Invalid: invalid, Error: why, OnInput: changed})
	case FieldSlider:
		opts := kit.SliderOpts{Common: c, Label: f.Label, Value: slider(), Step: f.Step, OnInput: func(v float64) { changed(formatted(v)) }}
		if finiteBound(f.Min) {
			opts.Min = *f.Min
		}
		if finiteBound(f.Max) {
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
