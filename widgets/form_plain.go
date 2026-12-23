package widgets

import (
	"context"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// formOpts is FormOpts without the type of the record. Go compiles a generic
// function again for every type it is used with, and a form is a lot of code, so
// Form and Fields only turn their options into these, and all that draws, checks
// and submits is compiled once, however many record types a program has.
type formOpts struct {
	kit.Common
	Title             kit.Text
	Text              kit.Text
	Fields            []formField
	Columns           int
	HeadingLevel      int
	RowGap, ColumnGap Gap
	Live              bool
	ErrorSummary      bool
	SubmitLabel       kit.Text
	SubmitLeading     func(context.Context) h.Node
	ResetLabel        kit.Text
	ResetLeading      func(context.Context) h.Node
	CancelLabel       kit.Text
	CancelLeading     func(context.Context) h.Node
	Actions           []Action
	HideSubmit        bool
	StickyActions     bool
	BeforeActions     func(context.Context) h.Node
	Busy              rx.Getter[bool]
	OnInvalid         func(names []string)
	OnReset           func()
	OnCancel          func()
	OnChange          func(name, value string)

	// What a form does with the model.
	watch  func(*rx.Track)                    // tracks the whole record
	submit func() func(context.Context) error // takes the record as it is now, and gives what saves it; nil without OnSubmit
	refuse func(error)                        // puts the answer of the server into the model
	reset  func()
}

// formField is a FormField without the type of the record.
type formField struct {
	Field
	Binding fieldAdapter
}

// fieldAdapter has the fields of a TypedBinding, which does not use its type
// parameter: it is there so that a field of another record does not compile.
type fieldAdapter struct {
	Value       rx.Read[string]
	Set         func(string)
	Error       func(*rx.Track) string
	MarkTouched func()
}

func plainFields[T any](fields []FormField[T]) []formField {
	out := make([]formField, len(fields))
	for i, f := range fields {
		out[i] = formField{f.Field, fieldAdapter(f.Binding)}
	}
	return out
}

// plain is o for the code that all forms share. Model is set.
func (o FormOpts[T]) plain() formOpts {
	out := formOpts{
		Common: o.Common, Title: o.Title, Text: o.Text, Fields: plainFields(o.Fields), Columns: o.Columns, HeadingLevel: o.HeadingLevel, RowGap: o.RowGap, ColumnGap: o.ColumnGap,
		Live: o.Live, ErrorSummary: o.ErrorSummary, SubmitLabel: o.SubmitLabel, SubmitLeading: o.SubmitLeading, ResetLabel: o.ResetLabel, ResetLeading: o.ResetLeading, CancelLabel: o.CancelLabel, CancelLeading: o.CancelLeading,
		Actions: o.Actions, HideSubmit: o.HideSubmit, StickyActions: o.StickyActions, BeforeActions: o.BeforeActions, Busy: o.Busy,
		OnInvalid: o.OnInvalid, OnReset: o.OnReset, OnCancel: o.OnCancel, OnChange: o.OnChange,
		watch: func(t *rx.Track) { o.Model.Value(t) }, refuse: o.Model.ApplyRPCError, reset: o.Model.Reset,
	}
	if o.OnSubmit != nil {
		out.submit = func() func(context.Context) error {
			record := o.Model.Peek()
			return func(ctx context.Context) error { return o.OnSubmit(ctx, record) }
		}
	}
	return out
}
