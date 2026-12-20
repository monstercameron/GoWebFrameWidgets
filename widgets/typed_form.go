package widgets

import (
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/validate"

	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// TypedBinding connects one validate string adapter to a Form renderer. The
// adapter remains the source of typed values; formState only supports the
// existing summary, hidden-field and lifecycle behavior.
type TypedBinding[T any] struct {
	Value       rx.Read[string]
	Set         func(string)
	Error       func(*rx.Track) string
	MarkTouched func()
}

// BindTypedField wraps a framework adapter without erasing its record type at
// the construction site. Passing an adapter for the wrong field type fails to
// compile where its field is registered.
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

// FormField pairs a control with an adapter for the same record as the form.
// Headings and presentation-only controls may omit Binding.
type FormField[T any] struct {
	Field
	Binding TypedBinding[T]
}

func (f FormField[T]) check(c *formControl, state *formState) kit.Text {
	if f.Binding.MarkTouched != nil {
		f.Binding.MarkTouched()
	}
	if why := c.check(f.Field, state.Get(f.Name), state.Get); !why.Zero() {
		return why
	}
	if f.Binding.Error != nil {
		if msg := f.Binding.Error(rx.Untracked()); msg != "" {
			return typedAdapterError(f.Kind, msg)
		}
	}
	return kit.Text{}
}

func typedAdapterError(kind FieldKind, message string) kit.Text {
	if (kind == FieldNumber || kind == FieldSlider) && (message == "must be a valid number" || message == "must be a whole number") {
		return kit.Msg("wg.err.number")
	}
	return kit.Lit(message)
}
