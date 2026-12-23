package widgets

import (
	"context"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/validate"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// FieldsOpts parameterises Fields. Set AriaLabel to name the group.
type FieldsOpts[T any] struct {
	kit.Common
	Model        *validate.TypedForm[T]
	Fields       []FormField[T]
	Columns      int // 1 to 3; phones always use one
	HeadingLevel int // heading level of FieldHeading rows, 4 when unset
	// Checked shows what is wrong while it reports true, and follows each edit.
	// Nil shows nothing; rx.Const(true) checks from the start.
	Checked rx.Getter[bool]
	// OnChange reports the person's edits, not changes made to Model in code.
	OnChange func(name, value string)
}

// Fields draws the fields of a typed record as Form does, without a <form> and
// its buttons: for a line of a Repeater inside a Form, or a calculator whose
// result follows Model. Read the record from Model.
//
// Hidden and disabled fields keep their values and are not checked. A field
// found wrong opens the fold it is in, but Fields never moves the focus. Enter
// does what it does in any field: nothing by itself, and inside a form it
// submits that form. A control's id is the ID of the group, a dash and the
// field's Name; without an ID every Fields gets one of its own.
func Fields[T any](ctx context.Context, o FieldsOpts[T]) h.Node {
	return fields(ctx, o.plain(), o.Checked)
}

// plain is o for the code that every Fields shares. watch is nil without a Model.
func (o FieldsOpts[T]) plain() formOpts {
	out := formOpts{Common: o.Common, Fields: plainFields(o.Fields), Columns: o.Columns, HeadingLevel: o.HeadingLevel, OnChange: o.OnChange}
	if o.Model != nil {
		out.watch = func(t *rx.Track) { o.Model.Value(t) }
	}
	return out
}

func fields(ctx context.Context, o formOpts, checked rx.Getter[bool]) h.Node {
	if ds.Dev {
		warn("Fields", o.Common, o.fieldsProblems())
	}
	if o.watch == nil {
		return h.Fragment()
	}
	id := o.ElementID(ctx, "fields")
	state := &formState{}
	state.init()
	set := o.fieldSet(ctx, state, func() {})
	if checked != nil {
		rx.WatchSync(ctx, func(t *rx.Track) { o.recheck(t, checked(t), state, set) })
	}

	items := box(ctx, o.Common, id, formStyle.Sheet())
	if !o.AriaLabel.Zero() || !o.Description.Zero() {
		items = append(items, h.Role("group"))
	}
	return o.Themed(h.Div(append(items, hint(ctx, o.Common, id), o.grid(ctx, id, state, set))...), true)
}

// recheck marks every wrong field while checked, and clears the marks
// otherwise. It tracks all that a check can read, as one field's Validate may
// look at another field or at the record.
func (o formOpts) recheck(t *rx.Track, checked bool, state *formState, set *fieldSet) {
	if checked {
		o.watch(t)
		for _, f := range o.Fields {
			if f.named() {
				state.Value(f.Name).Get(t)
			}
		}
	}
	for _, f := range o.Fields {
		if !f.named() {
			continue
		}
		var why kit.Text
		if checked && o.active(t, f, state) {
			if f.Binding.Error != nil {
				f.Binding.Error(t)
			}
			why = f.check(set.controls[f.Name], state)
		}
		fresh := state.Error(rx.Untracked(), f.Name).Zero()
		state.SetError(f.Name, why)
		// Only a new error opens the fold, so that it can be closed again.
		if fresh && !why.Zero() {
			set.open(f.Name)
		}
	}
}
