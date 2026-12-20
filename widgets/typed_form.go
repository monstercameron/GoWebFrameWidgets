package widgets

import (
	"context"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/validate"

	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// TypedBinding connects one validate string adapter to a Form renderer. The
// adapter remains the source of typed values; FormState only supports the
// existing summary, hidden-field and lifecycle behavior.
type TypedBinding[T any] struct {
	Value       rx.Read[string]
	Set         func(string)
	Error       func(*rx.Track) string
	MarkTouched func()
}

// BindTypedField wraps a framework adapter without erasing its record type at
// the construction site. Passing an adapter for the wrong field type fails to
// compile where its TypedField is registered.
func BindTypedField[T any, V any](adapter *validate.StringFieldAdapter[T, V]) TypedBinding[T] {
	return TypedBinding[T]{
		Value: adapter, Error: adapter.Error, MarkTouched: adapter.MarkTouched,
		Set: func(raw string) {
			// An untouched adapter can retain a previous parse error after a
			// successful edit. Revalidate on correction without marking clean
			// first edits as touched.
			if adapter.Error(rx.Untracked()) != "" && !adapter.IsTouched(rx.Untracked()) {
				adapter.MarkTouched()
			}
			adapter.Set(raw)
		},
	}
}

// TypedFormField describes one typed value and its presentation. Render uses
// the ordinary Form binding for IDs, focus, disabled state and change events.
type TypedFormField[T any] struct {
	Field   Field
	Binding TypedBinding[T]
	Render  func(context.Context, FieldBinding) h.Node
}

// TypedFormOpts configures a Form backed by validate.TypedForm[T].
// Model is required. Form supplies layout and field lifecycle options.
// Fields and OnSubmit replace their counterparts in Form, including OnSubmitAsync.
type TypedFormOpts[T any] struct {
	Form     FormOpts
	Model    *validate.TypedForm[T]
	Fields   []TypedFormField[T]
	OnSubmit func(context.Context, T) error
}

// TypedForm renders framework typed fields through the reusable Form shell.
// Numeric and other partial inputs stay in their StringFieldAdapter until
// parsing succeeds, so an incomplete edit cannot modify the typed record.
func TypedForm[T any](ctx context.Context, o TypedFormOpts[T]) h.Node {
	if o.Model == nil {
		return h.Fragment()
	}
	fields := make([]Field, 0, len(o.Fields))
	for _, typed := range o.Fields {
		f, binding, render := typed.Field, typed.Binding, typed.Render
		if binding.Value != nil {
			f.Default = binding.Value.Peek()
		}
		f.Render = func(ctx context.Context, base FieldBinding) h.Node {
			if binding.Value != nil {
				base.Value = binding.Value
			}
			previousError := base.Error
			if binding.Error != nil {
				base.Error = func(t *rx.Track) kit.Text {
					if message := binding.Error(t); message != "" {
						return typedAdapterError(f.Kind, message)
					}
					if previousError != nil {
						return previousError(t)
					}
					return kit.Text{}
				}
			}
			set := base.Set
			base.Set = func(raw string) {
				if base.Disabled != nil && base.Disabled(rx.Untracked()) {
					return
				}
				if binding.Set != nil {
					binding.Set(raw)
				}
				if set != nil {
					set(raw)
				}
			}
			if render != nil {
				return render(ctx, base)
			}
			return typedDefaultField(ctx, f, base)
		}
		priorValidate := f.Validate
		f.Validate = func(value string, values func(string) string) kit.Text {
			if binding.MarkTouched != nil {
				binding.MarkTouched()
			}
			if binding.Error != nil {
				if message := binding.Error(rx.Untracked()); message != "" {
					return typedAdapterError(f.Kind, message)
				}
			}
			if priorValidate != nil {
				return priorValidate(value, values)
			}
			return kit.Text{}
		}
		fields = append(fields, f)
	}
	o.Form.Fields = fields
	priorReset := o.Form.OnReset
	o.Form.OnReset = func() {
		o.Model.Reset()
		if priorReset != nil {
			priorReset()
		}
	}
	// The typed callback is the sole submission path. The nested options
	// configure the shared presentation and field lifecycle only.
	o.Form.OnSubmit = nil
	o.Form.OnSubmitAsync = nil
	if o.OnSubmit == nil {
		return renderForm(ctx, o.Form, nil)
	}
	return renderForm(ctx, o.Form, func() formSubmission {
		snapshot := o.Model.Peek()
		raw := make([]string, len(o.Fields))
		for i, field := range o.Fields {
			if value := field.Binding.Value; value != nil {
				raw[i] = value.Peek()
			}
		}
		return formSubmission{
			save: func(ctx context.Context) error { return o.OnSubmit(ctx, snapshot) },
			current: func() bool {
				for i, field := range o.Fields {
					if value := field.Binding.Value; value != nil && value.Peek() != raw[i] {
						return false
					}
				}
				return true
			},
			complete: func(err error) {
				if err != nil {
					o.Model.ApplyRPCError(err)
				}
			},
		}
	})
}

func typedDefaultField(ctx context.Context, f Field, b FieldBinding) h.Node {
	common := kit.Common{ID: b.ID, Disabled: b.Disabled, Description: b.Help, Attrs: []h.Item{h.Ref(b.Ref)}}
	invalid := func(t *rx.Track) bool { return !b.Error(t).Zero() }
	errorText := kit.Fn(func(t *rx.Track) string { return b.Error(t).Getter(ctx)(t) })
	switch f.Kind {
	case FieldNumber:
		raw := rx.New(b.Value.Peek())
		rx.WatchSync(ctx, func(t *rx.Track) { raw.Set(b.Value.Get(t)) })
		return kit.NumberField(ctx, kit.NumberFieldOpts{Common: common, Label: f.Label, RawValue: raw, Min: f.Min, Max: f.Max, Step: f.Step, Required: f.Required, Invalid: invalid, Error: errorText, OnInput: b.Set})
	case FieldCheckbox, FieldSwitch:
		checked := rx.New(b.Value.Peek() == "true")
		rx.WatchSync(ctx, func(t *rx.Track) { checked.Set(b.Value.Get(t) == "true") })
		return kit.Checkbox(ctx, kit.CheckboxOpts{Common: common, Label: f.Label, Checked: checked, Required: f.Required, Invalid: invalid, Error: errorText, OnChange: func(value bool) {
			if value {
				b.Set("true")
				return
			}
			b.Set("")
		}})
	case FieldDate, FieldTime:
		value := rx.New(b.Value.Peek())
		rx.WatchSync(ctx, func(t *rx.Track) { value.Set(b.Value.Get(t)) })
		kind := kit.DateDay
		if f.Kind == FieldTime {
			kind = kit.DateClock
		}
		return kit.DateField(ctx, kit.DateFieldOpts{Common: common, Label: f.Label, Kind: kind, Value: value, Required: f.Required, Invalid: invalid, Error: errorText, OnInput: b.Set, OnChange: b.Set})
	default:
		value := rx.New(b.Value.Peek())
		rx.WatchSync(ctx, func(t *rx.Track) { value.Set(b.Value.Get(t)) })
		kind := kit.TextKind(f.Kind)
		return kit.TextField(ctx, kit.TextFieldOpts{Common: common, Label: f.Label, Value: value, Kind: kind, Multiline: f.Kind == FieldTextarea, Required: f.Required, MaxLength: f.MaxLength, Autocomplete: f.Autocomplete, Invalid: invalid, Error: errorText, OnInput: b.Set})
	}
}

func typedAdapterError(kind FieldKind, message string) kit.Text {
	if (kind == FieldNumber || kind == FieldSlider) && (message == "must be a valid number" || message == "must be a whole number") {
		return kit.Msg("wg.err.number")
	}
	return kit.Lit(message)
}
