package pages

// MatrixTableRef documents MatrixTableOpts.
func MatrixTableRef() []refRow {
	return []refRow{
		{"Label", "kit.Text", "required", "Accessible grid name.", "label"},
		{"Rows", "*rx.Signal[[]widgets.MatrixRow]", "nil (empty)", "Stable row IDs, optional ParentID, group state and label. Each period cell is a MatrixCell (Text, Detail, Tone, accessible Label) in Cells, which takes precedence over the plain Values.", ""},
		{"Periods", "[]widgets.MatrixPeriod", "none", "Stable period IDs, visible labels, optional band names and Current, which marks the period in progress with aria-current and tints its column. Up to 12 periods are supported; Left/Right, Home and End move focus and select a period on narrow screens.", ""},
		{"Collapsed", "*rx.Signal[[]string]", "nil (expanded)", "IDs of collapsed group rows.", ""},
		{"SortBy", "*rx.Signal[string]", "nil (unsorted)", "Period ID used to sort visible values.", ""},
		{"ActivePeriod", "*rx.Signal[string]", "first period", "On narrow screens, selects the single visible period.", ""},
		{"OnActivate", "func(rowID, periodID string)", "nil", "Called when a value cell is activated.", "onActivate"},
	}
}

// DataGridRef documents DataGridOpts.
func DataGridRef() []refRow {
	return []refRow{
		{"Label", "kit.Text", "required", "Accessible grid name.", "label"},
		{"Rows", "*rx.Signal[[]T]", "nil (empty)", "Controlled records; a successful edit replaces the matching stable row.", ""},
		{"Key", "func(T) string", "required", "Stable unique row key, independent of sort order.", ""},
		{"Columns", "[]widgets.DataGridColumn[T]", "none", "ID, Label, Value and Set; Validate rejects a draft and Less sorts records.", ""},
		{"SortBy", "*rx.Signal[string]", "nil (unsorted)", "Column ID to sort by.", ""},
		{"OnEdit", "func(rowKey, columnID, value string)", "nil", "Called after a valid edit commits. Alt+arrow keys move between cells.", "onEdit"},
	}
}
