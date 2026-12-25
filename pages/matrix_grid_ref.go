package pages

// MatrixTableRef documents MatrixTableOpts.
func MatrixTableRef() []refRow {
	return []refRow{
		{"Label", "kit.Text", "required", "Accessible grid name.", "label"},
		{"Rows", "*rx.Signal[[]widgets.MatrixRow]", "nil (empty)", "Stable row IDs, optional ParentID, group state and label. Each period cell is a MatrixCell (Text, Detail, Tone, accessible Label, Sort) in Cells, which takes precedence over the plain Values. Total marks a row that adds up the rows above it: sorting leaves it in place and it is drawn like a table footer.", ""},
		{"Periods", "[]widgets.MatrixPeriod", "none", "Stable period IDs, visible labels, optional band names and Current, which marks the period in progress with aria-current and tints its column. Up to 12 periods are drawn, and a development build warns about more; Left/Right, Home and End move focus and select a period on narrow screens.", ""},
		{"Collapsed", "*rx.Signal[[]string]", "nil (expanded)", "IDs of collapsed group rows.", ""},
		{"SortBy", "*rx.Signal[string]", "nil (unsorted)", "ID of the period, or of the summary, that the rows are sorted by; pressing its heading again clears it.", ""},
		{"SortByValue", "bool", "false", "Sorting compares MatrixCell.Sort, an int64 such as an amount in cents, instead of the texts. Cells that hold nothing come last.", "sortByValue"},
		{"Unsorted", "bool", "false", "The headings are plain text instead of buttons and the rows keep their order. On narrow screens the previous and next buttons still choose the period.", "unsorted"},
		{"Summary", "*widgets.MatrixPeriod", "nil (none)", "One more column after the periods, for a sum; its cell is Cells[len(Periods)]. It sorts and takes the keyboard as a period does, and is the last step on narrow screens.", "summary"},
		{"ActivePeriod", "*rx.Signal[string]", "first period", "On narrow screens, selects the single visible period, or the summary by its ID.", ""},
		{"Numeric", "bool", "false", "Tabular figures, aligned to the end, so that amounts can be compared down a column.", "numeric"},
		{"PrintPeriods", "int", "0 (side by side)", "On paper every period and row prints, side by side on the width of the sheet. A number prints them in pieces of so many periods, one below the other, each with the row labels.", "printPeriods"},
		{"FullHeight", "bool", "false", "Removes the inner max-height and vertical scrollbar so all rows and totals stay visible while horizontal scrolling stays enabled.", ""},
		{"Compact", "bool", "false", "Narrows period columns to --fw-size-col-cell-compact so more periods fit side by side.", ""},
		{"ScrollToCurrent", "bool", "false", "Centers the period marked Current horizontally inside the table scroll box on mount without scrolling ancestor containers.", ""},
		{"Align", "widgets.Align", "AlignStart (AlignEnd when Numeric)", "Where the period headings and their cells sit: AlignStart, AlignCenter or AlignEnd. Row labels stay at the start.", "align"},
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
