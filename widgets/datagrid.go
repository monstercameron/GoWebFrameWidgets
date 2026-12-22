package widgets

import (
	"context"
	"slices"
	"strconv"

	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/internal/feedback"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// DataGridColumn describes one editable field in a DataGrid.
type DataGridColumn[T any] struct {
	ID       string
	Label    kit.Text
	Value    func(T) string
	Set      func(T, string) T
	Validate func(string) string
	Less     func(T, T) int
}

// DataGridOpts configures a keyed, editable grid. Key must be unique and stable.
type DataGridOpts[T any] struct {
	kit.Common
	Label   kit.Text
	Rows    *rx.Signal[[]T]
	Key     func(T) string
	Columns []DataGridColumn[T]
	SortBy  *rx.Signal[string]
	OnEdit  func(rowKey, columnID, value string)
}

var dataGridWrap = ds.Lazy{Build: func() css.Sheet {
	return css.Style(css.Decls("max-width: 100%; min-width: 0; overflow: auto; border: var(--fw-line-default); border-radius: var(--fw-radius-md)"))
}}
var dataGridCell = ds.Lazy{Build: func() css.Sheet {
	return css.Style(css.Decls("min-width: 0; padding: var(--fw-space-2xs); border-bottom: var(--fw-line-subtle); background: var(--fw-surface)"))
}}
var dataGridInput = ds.Lazy{Build: func() css.Sheet {
	return css.Style(css.Decls("width: 100%; min-width: var(--fw-size-col-cell); padding: var(--fw-space-xs); border: var(--fw-line-subtle); border-radius: var(--fw-radius-sm); color: var(--fw-fg); background: var(--fw-bg)"), ds.FocusRing, css.AttrSel(`[aria-invalid="true"]`, css.Decls("border-color: var(--fw-signal); background: var(--fw-surface-alt)")))
}}
var dataGridSort = ds.Lazy{Build: func() css.Sheet {
	return css.Style(css.Decls("display: inline-block; padding-inline-start: var(--fw-space-2xs); color: var(--fw-muted); transform: rotate(var(--w-sort-turn, 0deg))"),
		motion(css.Transition("var(--fw-transition-transform), var(--fw-transition-color)")),
		css.AttrSel(`[data-active="true"]`, css.Decls("color: var(--fw-blue); --w-sort-turn: calc(4 * var(--fw-motion-turn))")))
}}

// DataGrid edits keyed records, preserving drafts and validation through sorting.
func DataGrid[T any](ctx context.Context, o DataGridOpts[T]) h.Node {
	gridID := o.ElementID(ctx, "datagrid")
	if o.Rows == nil {
		o.Rows = rx.NewEqual([]T{}, nil)
	}
	if o.SortBy == nil {
		o.SortBy = rx.New("")
	}
	if o.Key == nil {
		o.Key = func(T) string { return "" }
	}
	drafts := map[string]*rx.Signal[string]{}
	dirtyCells := map[string]*rx.Signal[bool]{}
	errors := map[string]*rx.Signal[string]{}
	refs := map[string]*h.ElRef{}
	cellKey := func(row, col string) string { return row + "\x00" + col }
	rows := func(t *rx.Track) []T {
		return sortedDataGridRows(o.Rows.Get(t), o.Columns, o.SortBy.Get(t))
	}
	gridItems := []h.Item{h.Attr("role", "grid"), o.Label.Attr(ctx, "aria-label"), h.Attr("aria-colcount", strconv.Itoa(len(o.Columns)))}
	head := []h.Item{h.Attr("role", "row")}
	for _, c := range o.Columns {
		c := c
		head = append(head, h.Div(dataGridCell.Sheet(), h.Attr("role", "columnheader"), h.BindAttr("aria-sort", func(t *rx.Track) string {
			if o.SortBy.Get(t) == c.ID {
				return "ascending"
			}
			return "none"
		}), h.Button(h.Type("button"), c.Label.Attr(ctx, "aria-label"), h.Click(func() {
			if o.SortBy.Peek() == c.ID {
				o.SortBy.Set("")
			} else {
				o.SortBy.Set(c.ID)
			}
		}), c.Label.Node(ctx), h.Span(dataGridSort.Sheet(), feedback.Change(o.Common, func(t *rx.Track) bool { return o.SortBy.Get(t) == c.ID }, "fade"), h.Aria("hidden", "true"),
			h.BindAttr("data-active", flag(func(t *rx.Track) bool { return o.SortBy.Get(t) == c.ID })), h.T("↓")))))
	}
	gridItems = append(gridItems, h.Div(h.Attr("role", "rowgroup"), h.Div(head...)), h.Div(h.Attr("role", "rowgroup"), h.ForSlice(rows, func(row T) string { return o.Key(row) }, func(a, b T) bool { return o.Key(a) == o.Key(b) }, func(ctx context.Context, item rx.Read[T], _ rx.Read[int]) h.Node {
		row := item.Peek()
		key := o.Key(row)
		cells := []h.Item{h.Attr("role", "row"), h.Attr("data-row-key", key)}
		for _, col := range o.Columns {
			col := col
			id := cellKey(key, col.ID)
			draft := drafts[id]
			if draft == nil {
				initial := ""
				if col.Value != nil {
					initial = col.Value(row)
				}
				draft = rx.New(initial)
				drafts[id] = draft
			}
			dirty := dirtyCells[id]
			if dirty == nil {
				dirty = rx.New(false)
				dirtyCells[id] = dirty
			}
			errState := errors[id]
			if errState == nil {
				errState = rx.New("")
				errors[id] = errState
			}
			ref := refs[id]
			if ref == nil {
				ref = &h.ElRef{}
				refs[id] = ref
			}
			write := func(value string) {
				draft.Set(value)
				dirty.Set(true)
				message := validateDataGridValue(col.Validate, value)
				errState.Set(message)
			}
			commit := func() {
				if !dirty.Peek() {
					return
				}
				value := draft.Peek()
				all, ok := commitDataGridValue(o.Rows.Peek(), o.Key, key, col.Set, col.Validate, value)
				if !ok {
					return
				}
				o.Rows.Set(all)
				dirty.Set(false)
				if o.OnEdit != nil {
					o.OnEdit(key, col.ID, value)
				}
			}
			input := []h.Item{dataGridInput.Sheet(), h.ID(gridID + "-" + key + "-" + col.ID), h.Ref(ref), h.Type("text"), col.Label.Attr(ctx, "aria-label"), h.Attr("data-column-key", col.ID), h.BindValueFn(func(t *rx.Track) string {
				if dirty.Get(t) {
					return draft.Get(t)
				}
				for _, current := range o.Rows.Get(t) {
					if o.Key(current) == key && col.Value != nil {
						return col.Value(current)
					}
				}
				return ""
			}, write), h.OnBlur(func(h.Event) { commit() }), h.OnKeyDown(func(e h.Event) {
				if e.Key() == "Enter" {
					e.PreventDefault()
					commit()
					return
				}
				if e.Key() == "Escape" {
					e.PreventDefault()
					for _, current := range o.Rows.Peek() {
						if o.Key(current) == key && col.Value != nil {
							draft.Set(col.Value(current))
							dirty.Set(false)
							errState.Set("")
							return
						}
					}
				}
				if !e.AltKey() {
					return
				}
				switch e.Key() {
				case "ArrowDown", "ArrowUp", "ArrowLeft", "ArrowRight":
					e.PreventDefault()
					direction := e.Key()
					if rtl(ctx) {
						switch direction {
						case "ArrowLeft":
							direction = "ArrowRight"
						case "ArrowRight":
							direction = "ArrowLeft"
						}
					}
					focusDataGridCell(refs, rows(rx.Untracked()), o.Key, o.Columns, key, col.ID, direction)
				}
			}), h.BindAttr("aria-invalid", func(t *rx.Track) string {
				if errState.Get(t) != "" {
					return "true"
				}
				return "false"
			})}
			input = append(input, h.BindAttr("aria-errormessage", func(t *rx.Track) string {
				if errState.Get(t) != "" {
					return gridID + "-" + key + "-" + col.ID + "-error"
				}
				return ""
			}), h.BindAttr("aria-describedby", func(t *rx.Track) string {
				if errState.Get(t) != "" {
					return gridID + "-" + key + "-" + col.ID + "-error"
				}
				return ""
			}))
			cells = append(cells, h.Div(dataGridCell.Sheet(), h.Attr("role", "gridcell"), h.Input(input...), h.Div(h.ID(gridID+"-"+key+"-"+col.ID+"-error"), h.Attr("aria-live", "polite"), h.Text(errState.Get))))
		}
		return h.Div(cells...)
	})))
	return o.Themed(h.Div(append(box(ctx, o.Common, gridID, dataGridWrap.Sheet()), append(gridItems, hint(ctx, o.Common, gridID))...)...), true)
}

func focusDataGridCell[T any](refs map[string]*h.ElRef, rows []T, keyFn func(T) string, columns []DataGridColumn[T], rowKey, colID, key string) {
	rowIndex, colIndex := -1, -1
	for i, row := range rows {
		if keyFn(row) == rowKey {
			rowIndex = i
			break
		}
	}
	for i, column := range columns {
		if column.ID == colID {
			colIndex = i
			break
		}
	}
	if rowIndex < 0 || colIndex < 0 {
		return
	}
	switch key {
	case "ArrowDown":
		rowIndex++
	case "ArrowUp":
		rowIndex--
	case "ArrowRight":
		colIndex++
	case "ArrowLeft":
		colIndex--
	}
	if rowIndex < 0 || rowIndex >= len(rows) || colIndex < 0 || colIndex >= len(columns) {
		return
	}
	if ref := refs[keyFn(rows[rowIndex])+"\x00"+columns[colIndex].ID]; ref != nil {
		ref.Focus()
	}
}

func sortedDataGridRows[T any](input []T, columns []DataGridColumn[T], by string) []T {
	out := slices.Clone(input)
	for _, column := range columns {
		if column.ID != by {
			continue
		}
		if column.Less != nil {
			slices.SortStableFunc(out, column.Less)
		} else if column.Value != nil {
			slices.SortStableFunc(out, func(a, b T) int { return compareText(column.Value(a), column.Value(b)) })
		}
		if column.Less != nil || column.Value != nil {
			break
		}
	}
	return out
}

func validateDataGridValue(validate func(string) string, value string) string {
	if validate == nil {
		return ""
	}
	return validate(value)
}

func commitDataGridValue[T any](rows []T, keyFn func(T) string, key string, set func(T, string) T, validate func(string) string, value string) ([]T, bool) {
	if set == nil || validateDataGridValue(validate, value) != "" {
		return rows, false
	}
	out := slices.Clone(rows)
	for i, row := range out {
		if keyFn(row) == key {
			out[i] = set(row, value)
			return out, true
		}
	}
	return rows, false
}
