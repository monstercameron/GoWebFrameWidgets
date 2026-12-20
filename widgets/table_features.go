package widgets

import (
	"context"
	"strconv"

	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/i18n"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/virtual"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

var tableColumnWidth = ds.Lazy{Build: func() css.Sheet {
	return css.Style(css.AttrSel(`[data-column-width="compact"]`, css.Decls("width: var(--fw-size-col-name-min)")),
		css.AttrSel(`[data-column-width="standard"]`, css.Decls("width: var(--fw-size-col-cell)")),
		css.AttrSel(`[data-column-width="wide"]`, css.Decls("width: var(--fw-size-col-name)")),
		css.AttrSel(`[data-column-width="auto"]`, css.Decls("width: auto")),
		css.AttrSel(`[data-column-width-min="compact"]`, css.Decls("min-width: var(--fw-size-col-name-min)")),
		css.AttrSel(`[data-column-width-min="standard"]`, css.Decls("min-width: var(--fw-size-col-cell)")),
		css.AttrSel(`[data-column-width-min="wide"]`, css.Decls("min-width: var(--fw-size-col-name)")),
		css.AttrSel(`[data-column-width-max="compact"]`, css.Decls("max-width: var(--fw-size-col-name-min)")),
		css.AttrSel(`[data-column-width-max="standard"]`, css.Decls("max-width: var(--fw-size-col-cell)")),
		css.AttrSel(`[data-column-width-max="wide"]`, css.Decls("max-width: var(--fw-size-col-name)")),
		css.Media(ds.BelowMD, css.AttrSel(`[data-stack="true"]`, css.Decls("width: auto; min-width: 0; max-width: none"))),
		css.Media(below("--fw-bp-record"), css.AttrSel(`[data-stack="record"]`, css.Decls("width: auto; min-width: 0; max-width: none"))),
	)
}}

var tableResizeHandle = ds.Lazy{Build: func() css.Sheet {
	return css.Style(css.Decls("position: absolute; inset-block: 0; inset-inline-end: 0; width: var(--fw-space-md); cursor: col-resize; touch-action: none; border-inline-end: var(--fw-line-default); background: transparent"),
		ds.FocusRing,
		css.FocusVisible(css.Decls("background: var(--fw-accent-tint); outline-offset: calc(-1 * var(--fw-focus-width))")))
}}

func columnWidthRank(width ColumnWidth) int {
	switch width {
	case ColumnWidthCompact:
		return 1
	case ColumnWidthStandard:
		return 2
	case ColumnWidthWide:
		return 3
	default:
		return 0
	}
}

type columnLimits struct {
	low, high int
}

func limitsFor[T any](c Column[T]) columnLimits {
	low, high := max(1, columnWidthRank(c.MinWidth)), columnWidthRank(c.MaxWidth)
	if high < low {
		high = 3
	}
	return columnLimits{low, high}
}

func (l columnLimits) rank(width ColumnWidth) int {
	n := columnWidthRank(width)
	if n == 0 {
		n = 2
	}
	return min(l.high, max(l.low, n))
}

func (l columnLimits) constrain(width ColumnWidth) ColumnWidth {
	if width == ColumnWidthAuto {
		return width
	}
	return widthAt(l.rank(width))
}

func widthAt(rank int) ColumnWidth {
	return [...]ColumnWidth{ColumnWidthAuto, ColumnWidthCompact, ColumnWidthStandard, ColumnWidthWide}[rank]
}

// columnSizingItems returns matching token-based constraints for a header or
// cell. The row renderer applies the same items to both sides of a column.
func columnSizingItems[T any](c Column[T], widths *rx.Signal[map[string]ColumnWidth]) []h.Item {
	limits := limitsFor(c)
	width := func(t *rx.Track) string {
		if widths != nil {
			if current, ok := widths.Get(t)[c.ID]; ok {
				return string(limits.constrain(current))
			}
		}
		return string(limits.constrain(c.Width))
	}
	items := []h.Item{tableColumnWidth.Sheet(), h.BindAttr("data-column-width", width)}
	if c.MinWidth != "" {
		items = append(items, h.Attr("data-column-width-min", string(c.MinWidth)))
	}
	if c.MaxWidth != "" {
		items = append(items, h.Attr("data-column-width-max", string(c.MaxWidth)))
	}
	return items
}

func tableFooter[T any](ctx context.Context, c Column[T], widths *rx.Signal[map[string]ColumnWidth], footer TableFooter[T], stack, ruled string) h.Item {
	items := []h.Item{tableTd.Sheet(), h.Attr("data-stack", stack), h.Attr("data-ruled", ruled)}
	align := c.Align
	if c.Numeric && align == AlignStart {
		align = AlignEnd
	}
	items = append(items, h.Attr("data-align", string(align)))
	if c.Numeric {
		items = append(items, h.Attr("data-numeric", "true"))
	}
	if c.Look != LookText {
		items = append(items, h.Attr("data-look", string(c.Look)))
	}
	if c.NoWrap {
		items = append(items, h.Attr("data-nowrap", "true"))
	}
	if stack == "true" && ruled != "true" {
		items = append(items, c.Title.Attr(ctx, "data-label"))
	}
	items = append(items, columnSizingItems(c, widths)...)
	items = append(items, c.FooterCell(ctx, footer))
	return h.Td(items...)
}

func columnResizeHandle[T any](ctx context.Context, c Column[T], widths *rx.Signal[map[string]ColumnWidth], onChange func(map[string]ColumnWidth), disabled rx.Getter[bool]) h.Item {
	if widths == nil {
		return h.Fragment()
	}
	limits := limitsFor(c)
	last := 0.0
	handle := &h.ElRef{}
	pointer := -1
	stop := func(e h.Event) {
		if e.PointerID() == pointer {
			pointer = -1
		}
	}
	resize := func(direction int) {
		if disabled(rx.Untracked()) {
			return
		}
		if rtl(ctx) {
			direction = -direction
		}
		// A sparse controlled map inherits each declared column width.
		resizeColumn(widths, c.ID, c.Width, limits, direction, onChange)
	}
	reset := func() {
		current := cloneColumnWidths(widths.Peek())
		if c.Width == "" {
			delete(current, c.ID)
		} else {
			current[c.ID] = limits.constrain(c.Width)
		}
		widths.Set(current)
		if onChange != nil {
			onChange(cloneColumnWidths(current))
		}
	}
	name := func(t *rx.Track) string { return c.Title.Getter(ctx)(t) }
	return h.Span(tableResizeHandle.Sheet(), h.Ref(handle), h.Role("separator"), h.TabIndex(0), h.Aria("orientation", "vertical"),
		h.Attr("aria-valuemin", strconv.Itoa(limits.low)), h.Attr("aria-valuemax", strconv.Itoa(limits.high)),
		h.BindAttr("aria-valuenow", func(t *rx.Track) string {
			choice := ColumnWidthStandard
			if current, ok := widths.Get(t)[c.ID]; ok {
				choice = current
			} else if c.Width != "" {
				choice = c.Width
			}
			return strconv.Itoa(limits.rank(choice))
		}),
		h.BindAttr("aria-label", func(t *rx.Track) string {
			return kit.Msg("wg.table.resize", i18n.Str("column", name(t))).Getter(ctx)(t)
		}),
		h.BindAttr("aria-disabled", flag(disabled)),
		h.OnKeyDown(func(e h.Event) {
			if disabled(rx.Untracked()) {
				return
			}
			switch e.Key() {
			case "ArrowRight":
				resize(1)
			case "ArrowLeft":
				resize(-1)
			case "Home":
				reset()
			default:
				return
			}
			e.PreventDefault()
			e.StopPropagation()
		}),
		h.OnPointerDown(func(e h.Event) {
			if pointer >= 0 || !e.IsPrimaryButton() || disabled(rx.Untracked()) {
				return
			}
			pointer, last = e.PointerID(), e.ClientX()
			handle.SetPointerCapture(pointer)
			e.PreventDefault()
		}),
		h.OnPointerMove(func(e h.Event) {
			if pointer < 0 || e.PointerID() != pointer {
				return
			}
			delta := e.ClientX() - last
			if delta >= 24 {
				resize(1)
			} else if delta <= -24 {
				resize(-1)
			} else {
				return
			}
			last = e.ClientX()
		}),
		h.OnPointerUp(stop), h.OnPointerCancel(stop), h.OnLostPointerCapture(stop))
}

// ResizeColumn changes one controlled column width by one stock measure.
// Direction is -1 to narrow or 1 to widen. Unknown IDs are ignored.
func ResizeColumn(widths *rx.Signal[map[string]ColumnWidth], id string, direction int, onChange func(map[string]ColumnWidth)) {
	if widths == nil || id == "" || direction == 0 {
		return
	}
	if _, ok := widths.Peek()[id]; !ok {
		return
	}
	resizeColumn(widths, id, "", columnLimits{1, 3}, direction, onChange)
}

func resizeColumn(widths *rx.Signal[map[string]ColumnWidth], id string, initial ColumnWidth, limits columnLimits, direction int, onChange func(map[string]ColumnWidth)) {
	current := widths.Peek()
	if value, ok := current[id]; ok {
		initial = value
	}
	rank := limits.rank(initial)
	nextRank := min(limits.high, max(limits.low, rank+min(1, max(-1, direction))))
	if rank == nextRank {
		return
	}
	next := cloneColumnWidths(current)
	next[id] = widthAt(nextRank)
	widths.Set(next)
	if onChange != nil {
		onChange(cloneColumnWidths(next))
	}
}

// ResetColumnWidths restores each column's declared width and notifies the
// owner with a detached map suitable for persistence.
func ResetColumnWidths[T any](widths *rx.Signal[map[string]ColumnWidth], columns []Column[T], onChange func(map[string]ColumnWidth)) {
	if widths == nil {
		return
	}
	next := make(map[string]ColumnWidth, len(columns))
	for _, column := range columns {
		if column.Width != "" {
			next[column.ID] = limitsFor(column).constrain(column.Width)
		}
	}
	widths.Set(next)
	if onChange != nil {
		onChange(cloneColumnWidths(next))
	}
}

func cloneColumnWidths(widths map[string]ColumnWidth) map[string]ColumnWidth {
	copy := make(map[string]ColumnWidth, len(widths))
	for id, width := range widths {
		copy[id] = width
	}
	return copy
}

func valueOrGap(gap *Gap) Gap {
	if gap == nil {
		return GapMD
	}
	return *gap
}

// newTableSort initializes sortable state from its controlled signal when set.
func newTableSort[T any](ctx context.Context, o TableOpts[T]) *virtual.TableSort {
	state := TableSortState{Column: o.SortBy, Descending: o.Descending}
	if o.Sort != nil {
		state = o.Sort.Peek()
	}
	dir := sortDirection(state)
	order := virtual.NewTableSort(state.Column, dir)
	if o.Sort != nil {
		rx.WatchSync(ctx, func(t *rx.Track) {
			current := o.Sort.Get(t)
			order.Set(current.Column, sortDirection(current))
		})
	}
	return order
}

// setTableSort updates the controller and its optional controlled signal.
func setTableSort[T any](o TableOpts[T], order *virtual.TableSort, column string, descending bool) {
	dir := virtual.SortAsc
	if descending {
		dir = virtual.SortDesc
	}
	order.Set(column, dir)
	if o.Sort != nil {
		o.Sort.Set(TableSortState{Column: column, Descending: descending})
	}
}

// SortDirection converts a public table sort state to the framework direction.
func sortDirection(state TableSortState) virtual.SortDirection {
	if state.Descending {
		return virtual.SortDesc
	}
	return virtual.SortAsc
}
