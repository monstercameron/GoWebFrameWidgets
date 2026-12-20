package pages

// typedFormReference documents the additive typed form API separately from
// FormOpts, whose rows are checked against that options struct.
func typedFormReference() []refRow {
	return []refRow{
		{"TypedForm", "func[T any](context.Context, widgets.TypedFormOpts[T]) h.Node", "additive API", "Renders the existing Form shell with a validate.TypedForm[T] model.", ""},
		{"Model", "*validate.TypedForm[T]", "required", "Single owner of the typed record, field validation, dirty state and reset.", ""},
		{"Fields", "[]widgets.TypedFormField[T]", "required", "Each field pairs presentation and visibility with a BindTypedField adapter created from this same T.", ""},
		{"Binding", "widgets.TypedBinding[T]", "required", "BindTypedField preserves the record type at compile time. Framework string adapters retain incomplete numeric text until parsing succeeds.", ""},
		{"OnSubmit", "func(context.Context, T) error", "nil", "Runs asynchronously with a typed snapshot. Return structural FieldErrors() map[string]string for field errors or another error for the form summary.", ""},
	}
}
