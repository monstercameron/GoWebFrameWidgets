package widgets

import (
	"context"
	"slices"
	"strconv"
	"strings"

	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/i18n"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/virtual"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// Align is where a column's cells sit.
type Align string

// The alignments, in reading direction.
const (
	AlignStart  Align = ""
	AlignCenter Align = "center"
	AlignEnd    Align = "end"
)

// Column is one column of a Table.
type Column[T any] struct {
	ID       string
	Title    kit.Text
	Value    func(row T) string                      // the cell's text; also what sorting and searching read
	Cell     func(ctx context.Context, row T) h.Node // draws the cell instead of Value
	Sortable bool
	Less     func(a, b T) int // negative when a comes first; by Value when nil
	Numeric  bool             // tabular figures, aligned to the end
	Align    Align
	Facet    bool // DataTable offers a filter of this column's values

	RowHeader  bool // the cells are row headings (th scope="row")
	Look       Look // how a ruled table draws the cells
	NoWrap     bool // the text stays on one line
	Width      ColumnWidth
	MinWidth   ColumnWidth
	MaxWidth   ColumnWidth
	FooterCell func(ctx context.Context, scope TotalsScope) h.Node
}

// ColumnWidth selects a stock, token-backed table column measure.
type ColumnWidth string

const (
	ColumnWidthAuto     ColumnWidth = ""
	ColumnWidthCompact  ColumnWidth = "compact"
	ColumnWidthStandard ColumnWidth = "standard"
	ColumnWidthWide     ColumnWidth = "wide"
)

// TotalsScope determines which rows a column footer summarizes.
type TotalsScope string

const (
	TotalsAll     TotalsScope = "all"
	TotalsMatched TotalsScope = "matched"
	TotalsPage    TotalsScope = "page"
)

// Look is how the cells of a column are drawn in a ruled table.
type Look string

// The looks of a ruled table's cells.
const (
	LookText   Look = ""
	LookFigure Look = "figure" // a large result figure in the display face
	LookSoft   Look = "soft"   // quieter text
	LookIndex  Look = "index"  // a muted row number, left out when the rows are stacked
	LookCode   Look = "code"   // a name in the code face
	LookNumber Look = "number" // a measurement, in the display face with tabular figures
	LookStrong Look = "strong" // a heavier measurement
	LookKey    Look = "key"    // a heavy row heading in a wide first column
)

// SelectMode is whether rows can be chosen.
type SelectMode string

// The selection modes.
const (
	SelectNone     SelectMode = ""
	SelectSingle   SelectMode = "single"
	SelectMultiple SelectMode = "multiple"
)

// TableOpts parameterises Table.
type TableOpts[T any] struct {
	kit.Common
	Title          kit.Text // the table's name, drawn as its caption
	Columns        []Column[T]
	Rows           *rx.Signal[[]T]
	Source         TableRowSource[T]  // optional keyed rows; takes precedence over Rows
	WindowRows     int                // mounted row count; 0 keeps the complete page mounted
	RowHeight      float64            // fixed row height in CSS pixels; 0 uses the touch-target token
	Overscan       int                // extra mounted rows above and below the window
	Key            func(row T) string // unique for each slice row; Source supplies its own encoded keys
	Selection      SelectMode
	Selected       *rx.Signal[[]string] // keys of the chosen rows
	Searchable     bool                 // shows a search field
	Query          *rx.Signal[string]   // the search text, if you keep it yourself
	PageSize       int                  // 0 shows every row
	SortBy         string               // column ID sorted at first
	Descending     bool
	Dense          bool
	Striped        bool
	Sticky         bool // cap the height and keep the headings in view
	StickyHeight   StickyHeight
	Sort           *rx.Signal[TableSortState]
	Widths         *rx.Signal[map[string]ColumnWidth]
	OnWidthsChange func(map[string]ColumnWidth)
	TotalsScope    TotalsScope
	Busy           rx.Getter[bool]
	Stack          bool // on phones each row becomes a record, with the column titles beside the values
	NoHead         bool // the column headings are read by screen readers but not drawn
	Ruled          bool // the inspection-report look: a rule above, no frame, quiet headings and hairlines between rows; stacked rows are plain records without column titles
	Empty          kit.Text
	Loading        rx.Getter[bool]
	OnSort         func(column string, descending bool)
	OnSelect       func(keys []string)
	OnRowClick     func(row T)
	OnPage         func(page int)
}

// StickyHeight selects the token-backed maximum height of a sticky table.
type StickyHeight string

const (
	StickyHeightDefault StickyHeight = ""
	StickyHeightCompact StickyHeight = "compact"
	StickyHeightTall    StickyHeight = "tall"
)

// TableSortState is the controlled sort state of a Table.
type TableSortState struct {
	Column     string
	Descending bool
}

var (
	tableCode = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("font-family: var(--fw-font-code); font-size: var(--fw-text-sm)"))
	}}
	tableWrap = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("position: relative; max-width: 100%; overflow-x: auto; border: var(--fw-line-subtle); border-radius: var(--fw-radius-md)"),
			ds.FocusRing,
			css.AttrSel(`[data-ruled="true"]`, css.Decls("border: none; border-top: var(--fw-line-rule); border-radius: 0")),
			css.AttrSel(`[data-sticky="true"]`, css.Decls("max-height: var(--fw-size-table); overflow-y: auto")),
			css.AttrSel(`[data-sticky-height="compact"]`, css.Decls("max-height: var(--fw-size-table-compact)")),
			css.AttrSel(`[data-sticky-height="tall"]`, css.Decls("max-height: var(--fw-size-table-tall)")),
			css.AttrSel(`[data-windowed="true"]`, css.Decls("height: var(--w-window); max-height: var(--w-window); overflow-y: auto; overflow-anchor: none")))
	}}
	tableWindowSpacer = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("height: var(--w-spacer); padding: 0; border: 0; line-height: 0; font-size: 0"))
	}}
	tableStyle = ds.Lazy{Build: func() css.Sheet {
		return sized("width: 100%; border-collapse: collapse; font-size: var(--c-text); color: var(--fw-fg); --w-cell: var(--fw-space-sm)",
			css.AttrSel(`[data-windowed="true"]`, css.Decls("table-layout: fixed")),
			css.AttrSel(`[data-dense="true"]`, css.Decls("--w-cell: var(--fw-space-2xs)")),
			css.AttrSel(`[data-ruled="true"]`, css.Decls("font-size: var(--fw-text-md); font-variant-numeric: tabular-nums")),
			css.Media(ds.BelowMD, css.AttrSel(`[data-stack="true"]`, css.Decls("display: block"))),
			css.Media(below("--fw-bp-record"), css.AttrSel(`[data-stack="record"]`, css.Decls("display: block"))))
	}}
	tableCaption = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("padding: var(--fw-space-xs) var(--fw-space-sm); text-align: start; font-weight: var(--fw-weight-semibold); color: var(--fw-fg-soft)"))
	}}
	tableHeadRow = ds.Lazy{Build: func() css.Sheet { return css.Style(css.Decls("background: var(--fw-surface-alt)")) }}
	tableTh      = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("position: relative; padding: var(--w-cell) var(--fw-space-sm); text-align: start; font-weight: var(--fw-weight-semibold); white-space: nowrap; background: var(--fw-surface-alt); border-bottom: var(--fw-line-default)"),
			css.AttrSel(`[data-windowed="true"]`, css.Decls("height: var(--w-row-height); max-height: var(--w-row-height); overflow: hidden")),
			css.AttrSel(`[aria-sort="descending"]`, css.Decls("--w-sort-turn: rotate(calc(4 * var(--fw-motion-turn)))")),
			css.AttrSel(`[data-align="center"]`, css.Decls("text-align: center")), css.AttrSel(`[data-align="end"]`, css.Decls("text-align: end")),
			css.AttrSel(`[data-ruled="true"]`, css.Decls("padding: var(--fw-pad-head-ruled); font-size: var(--fw-text-sm); color: var(--fw-muted); background: transparent; border-bottom: var(--fw-line-default)")),
			css.AttrSel(`[data-sticky="true"]`, css.Decls("position: sticky; top: 0; z-index: var(--fw-z-raised)")))
	}}
	tableTd = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("padding: var(--w-cell) var(--fw-space-sm); text-align: start; vertical-align: middle; border-bottom: var(--fw-line-subtle)"),
			css.AttrSel(`[data-windowed="true"]`, css.Decls("height: var(--w-row-height); max-height: var(--w-row-height); overflow: hidden")),
			css.AttrSel(`[data-ruled="true"]`, css.Decls("padding: var(--fw-pad-cell-ruled); vertical-align: top")),
			css.AttrSel(`[data-nowrap="true"]`, css.Decls("white-space: nowrap")),
			css.AttrSel(`[data-rowhead="true"]`, css.Decls("font-weight: var(--fw-weight-medium)")),
			css.AttrSel(`[data-look="figure"]`, css.Decls("font-family: var(--fw-font-display); font-size: var(--fw-text-result); font-weight: var(--fw-weight-semibold); line-height: var(--fw-leading-tight); letter-spacing: var(--fw-tracking-numeric); white-space: nowrap")),
			css.AttrSel(`[data-look="soft"]`, css.Decls("color: var(--fw-fg-soft)")),
			css.AttrSel(`[data-look="index"]`, css.Decls("font-family: var(--fw-font-display); font-size: var(--fw-text-body); letter-spacing: var(--fw-tracking-numeric); color: var(--fw-muted)")),
			css.AttrSel(`[data-look="number"]`, css.Decls("font-family: var(--fw-font-display); letter-spacing: var(--fw-tracking-numeric)")),
			css.AttrSel(`[data-look="strong"]`, css.Decls("font-family: var(--fw-font-display); letter-spacing: var(--fw-tracking-numeric); font-weight: var(--fw-weight-semibold)")),
			css.AttrSel(`[data-look="key"]`, css.Decls("font-weight: var(--fw-weight-semibold)")),
			css.Media(atLeast("--fw-bp-key"), css.AttrSel(`[data-look="key"]`, css.Decls("width: var(--fw-size-col-key)"))),
			css.Media(below("--fw-bp-record"), css.AttrSel(`[data-stack="record"]`, css.Decls("display: block; padding: var(--fw-pad-record-cell); border-bottom: none; width: auto"))),
			css.Media(below("--fw-bp-record"), css.AttrSel(`[data-look="index"]`, css.Decls("display: none"))),
			css.AttrSel(`[data-align="center"]`, css.Decls("text-align: center")), css.AttrSel(`[data-align="end"]`, css.Decls("text-align: end")),
			css.AttrSel(`[data-numeric="true"]`, css.Decls("font-variant-numeric: tabular-nums")),
			css.Media(ds.BelowMD, css.AttrSel(`[data-stack="true"]`, css.Decls("display: flex; justify-content: space-between; gap: var(--fw-space-sm); border-bottom: none; padding-block: var(--fw-space-2xs); text-align: end"))),
			css.Media(ds.BelowMD, css.AttrSel(`[data-stack="true"]`, css.Before(css.Decls("content: attr(data-label); font-weight: var(--fw-weight-semibold); color: var(--fw-muted); text-align: start")))))
	}}
	tableHead = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Media(ds.BelowMD, css.AttrSel(`[data-stack="true"]`, ds.SrOnly)), css.Media(below("--fw-bp-record"), css.AttrSel(`[data-stack="record"]`, ds.SrOnly)))
	}}
	tableGroup = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Media(ds.BelowMD, css.AttrSel(`[data-stack="true"]`, css.Decls("display: block"))), css.Media(below("--fw-bp-record"), css.AttrSel(`[data-stack="record"]`, css.Decls("display: block"))))
	}}
	tableRow = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.AttrSel(`[data-windowed="true"]`, css.Decls("height: var(--w-row-height); max-height: var(--w-row-height); overflow: hidden")),
			motion(css.Transition("var(--fw-transition-fill)")),
			css.Media(ds.BelowMD, css.AttrSel(`[data-stack="true"]`, css.Decls("display: block; padding-block: var(--fw-space-sm); border-bottom: var(--fw-line-subtle)"))),
			css.Media(below("--fw-bp-record"), css.AttrSel(`[data-stack="record"]`, css.Decls("display: block; padding-block: var(--fw-pad-record); border-bottom: var(--fw-line-subtle)"))),
			css.AttrSel(`[data-clickable="true"]`, css.Decls("cursor: pointer")),
			css.AttrSel(`[data-stripe="true"]`, css.Decls("background: var(--fw-surface)")),
			pointerHover("background: var(--fw-subtle-hover)"),
			css.AttrSel(`[aria-selected="true"]`, css.Decls("background: var(--fw-accent-tint)")),
			ds.FocusRing, css.FocusVisible(css.Decls("outline-offset: calc(-1 * var(--fw-focus-width))")))
	}}
	sortButton = ds.Lazy{Build: func() css.Sheet {
		return plainButton("display: inline-flex; align-items: center; gap: var(--fw-space-2xs); padding: 0; font-weight: var(--fw-weight-semibold); border-radius: var(--fw-radius-sm)", pointerHover("color: var(--fw-blue)"))
	}}
	sortMark = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("flex: none; width: var(--fw-text-base); text-align: center; transform: var(--w-sort-turn, none)"),
			motion(css.Transition("var(--fw-transition-transform)")))
	}}
	// A fixed-layout table reserves its column widths from the header.
	// An unsized selection column otherwise collapses when data columns
	// already exceed the available width.
	tableSelectionHead = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("width: calc(var(--fw-touch-target) + 2 * var(--fw-space-sm))"))
	}}
	tableCheck = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("width: var(--c-check); height: var(--c-check); accent-color: var(--fw-fg); cursor: pointer"), ds.FocusRing, ds.TouchChip())
	}}
	tableNone = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("padding: var(--fw-space-lg); text-align: center; color: var(--fw-muted)"))
	}}
)

// noHead hides a table's headings from the eye and keeps them for the ear.
func noHead(hide bool) h.Item {
	if hide {
		return ds.SrOnly
	}
	return h.Fragment()
}

// compareText orders numbers by value and everything else by its letters,
// ignoring case.
func compareText(a, b string) int {
	x, errX := strconv.ParseFloat(a, 64)
	y, errY := strconv.ParseFloat(b, 64)
	if errX == nil && errY == nil {
		switch {
		case x < y:
			return -1
		case x > y:
			return 1
		}
		return 0
	}
	return strings.Compare(strings.ToLower(a), strings.ToLower(b))
}

// view filters by query and sorts by the column named sortBy.
func view[T any](rows []T, columns []Column[T], query, sortBy string, descending bool) []T {
	query = strings.ToLower(strings.TrimSpace(query))
	if query == "" && sortBy == "" {
		return rows
	}
	var out []T
	if query == "" {
		out = slices.Clone(rows)
	} else {
		out = make([]T, 0, len(rows))
		for _, row := range rows {
			for _, c := range columns {
				if c.Value != nil && strings.Contains(strings.ToLower(c.Value(row)), query) {
					out = append(out, row)
					break
				}
			}
		}
	}
	if sortBy == "" {
		return out
	}
	for _, c := range columns {
		if c.ID != sortBy || c.Less == nil && c.Value == nil {
			continue
		}
		slices.SortStableFunc(out, func(a, b T) int {
			var n int
			if c.Less != nil {
				n = c.Less(a, b)
			} else {
				n = compareText(c.Value(a), c.Value(b))
			}
			if descending {
				return -n
			}
			return n
		})
	}
	return out
}

// Table lists rows in columns, with sorting, searching, selection and paging.
func Table[T any](ctx context.Context, o TableOpts[T]) h.Node {
	if ds.Dev {
		warn("Table", o.Common, o.problems())
	}
	node, _ := table(ctx, o, nil, nil)
	return node
}

func table[T any](ctx context.Context, o TableOpts[T], facets []tableFacet[T], size *rx.Signal[string]) (h.Node, rx.Getter[int]) {
	id := o.ElementID(ctx, "table")
	if o.Busy != nil {
		previous := o.Disabled
		o.Disabled = func(t *rx.Track) bool { return previous != nil && previous(t) || o.Busy(t) }
	}
	if o.Rows == nil {
		o.Rows = rx.NewEqual([]T(nil), nil)
	}
	if o.WindowRows < 0 {
		o.WindowRows = 0
	}
	if o.Overscan < 0 {
		o.Overscan = 0
	}
	if o.WindowRows > 0 {
		// Windowing uses fixed row heights, so it keeps native table layout.
		o.Stack = false
		o.Sticky = true
	}
	o.Query = signal(o.Query, "")
	o.Selected = sliceSignal(o.Selected)
	if o.Key == nil {
		o.Key = func(row T) string {
			var b strings.Builder
			for _, c := range o.Columns {
				if c.Value != nil {
					b.WriteString(c.Value(row) + "\x00")
				}
			}
			return b.String()
		}
	}
	order := newTableSort(ctx, o)
	visible, count, nav := tableView(ctx, o, facets, size, order)
	windowTop := rx.New(0.0)
	windowFocus := rx.New(-1)
	windowAnchor := rx.New("")
	windowAnchorIndex := rx.New(0)
	wrapRef := &h.ElRef{}
	windowRange := rx.NewMemo(ctx, func(t *rx.Track) virtual.Range {
		if o.WindowRows <= 0 {
			return virtual.Range{}
		}
		height := o.RowHeight
		if height <= 0 {
			height = ds.Pixels("--fw-touch-target")
		}
		return virtual.ComputeRange(max(0, windowTop.Get(t)-height), float64(o.WindowRows)*height, height, len(visible(t)), o.Overscan)
	})
	windowStart := rx.NewMemo(ctx, func(t *rx.Track) int {
		all := visible(t)
		if o.WindowRows <= 0 {
			return 0
		}
		height := o.RowHeight
		if height <= 0 {
			height = ds.Pixels("--fw-touch-target")
		}
		first := int(max(0, windowTop.Get(t)-height) / height)
		return min(max(first, 0), max(0, len(all)-o.WindowRows))
	})
	if o.Source != nil && o.WindowRows > 0 {
		var previousVersion uint64
		var previousQuery string
		var previousSort virtual.TableSortState
		previousFacets := make([]string, len(facets))
		initialized := false
		rx.WatchSync(ctx, func(t *rx.Track) {
			version := o.Source.Version(t)
			query := o.Query.Get(t)
			sort := order.State(t)
			changed := initialized && (version != previousVersion || query != previousQuery || sort != previousSort)
			for i, facet := range facets {
				value := facet.current.Get(t)
				if initialized && value != previousFacets[i] {
					changed = true
				}
				previousFacets[i] = value
			}
			all := visible(t)
			previousVersion, previousQuery, previousSort, initialized = version, query, sort, true
			if !changed || len(all) == 0 {
				return
			}
			at := -1
			if key := windowAnchor.Peek(); key != "" {
				for i := range all {
					if all[i].key == key {
						at = i
						break
					}
				}
			}
			if at < 0 {
				at = min(windowAnchorIndex.Peek(), len(all)-1)
			}
			height := o.RowHeight
			if height <= 0 {
				height = ds.Pixels("--fw-touch-target")
			}
			windowTop.Set(float64(max(0, at-o.WindowRows+2)) * height)
			windowAnchorIndex.Set(at)
			rx.AfterCommit(ctx, func() {
				if row := wrapRef.Find(`[aria-rowindex="` + strconv.Itoa(at+2) + `"]`); row != nil {
					row.ScrollIntoView(h.ScrollOpts{Block: "nearest", Inline: "nearest"})
				}
			})
		})
	}
	if o.Selection != SelectNone {
		reconcileTableSelection(ctx, o)
	}
	selected := rx.NewMemoEqual(ctx, nil, func(t *rx.Track) map[string]bool {
		keys := o.Selected.Get(t)
		set := make(map[string]bool, len(keys))
		for _, k := range keys {
			set[k] = true
		}
		return set
	})
	pick := func(keys []string) {
		o.Selected.Set(keys)
		if o.OnSelect != nil {
			o.OnSelect(slices.Clone(keys))
		}
	}
	choose := func(k string, on bool) {
		if o.IsDisabled(rx.Untracked()) || selected.Peek()[k] == on {
			return
		}
		now := o.Selected.Peek()
		switch {
		case o.Selection == SelectSingle && on:
			pick([]string{k})
		case on:
			pick(append(slices.Clone(now), k))
		default:
			pick(slices.DeleteFunc(slices.Clone(now), func(s string) bool { return s == k }))
		}
	}
	columns := len(o.Columns)
	if o.Selection != SelectNone {
		columns++
	}
	sticky := "false"
	if o.Sticky {
		sticky = "true"
	}
	// A stacked table is restyled, which can drop its table semantics in some
	// browsers, so the roles are written out.
	stack := strconv.FormatBool(o.Stack)
	if o.Stack && o.Ruled {
		stack = "record"
	}
	ruled := strconv.FormatBool(o.Ruled)
	as := func(role string) h.Item {
		if o.Stack {
			return h.Role(role)
		}
		return h.Fragment()
	}

	head := []h.Item{tableHeadRow.Sheet(), as("row")}
	switch o.Selection {
	case SelectMultiple:
		every := func(t *rx.Track) bool {
			shown, chosen := visible(t), selected.Get(t)
			for _, row := range shown {
				if !chosen[row.key] {
					return false
				}
			}
			return len(shown) > 0
		}
		box := []h.Item{tableCheck.Sheet(), h.Type("checkbox"), o.SizeAttr(), kit.Msg("wg.selectall").Attr(ctx, "aria-label"),
			h.DisabledIf(func(t *rx.Track) bool { return o.IsDisabled(t) || len(visible(t)) == 0 }),
			h.BindCheckedFn(every, func(on bool) {
				if o.IsDisabled(rx.Untracked()) || every(rx.Untracked()) == on {
					return
				}
				if shown := visible(rx.Untracked()); len(shown) > 0 {
					pick(selectTablePage(o.Selected.Peek(), shown, on))
				}
			})}
		head = append(head, h.Th(tableTh.Sheet(), tableSelectionHead.Sheet(), as("columnheader"), h.Attr("scope", "col"), h.Attr("data-sticky", sticky), h.Input(box...)))
	case SelectSingle:
		head = append(head, h.Th(tableTh.Sheet(), tableSelectionHead.Sheet(), as("columnheader"), h.Attr("scope", "col"), h.Attr("data-sticky", sticky), h.Span(ds.SrOnly, kit.Msg("wg.select").Node(ctx))))
	}
	for _, c := range o.Columns {
		c := c
		align := c.Align
		if c.Numeric && align == AlignStart {
			align = AlignEnd
		}
		th := []h.Item{tableTh.Sheet(), as("columnheader"), h.Attr("scope", "col"), h.Attr("data-align", string(align)), h.Attr("data-sticky", sticky), h.Attr("data-stack", stack), h.Attr("data-ruled", ruled)}
		th = append(th, columnSizingItems(c, o.Widths)...)
		if !c.Sortable {
			th = append(th, c.Title.Node(ctx), columnResizeHandle(ctx, c, o.Widths, o.OnWidthsChange, o.IsDisabled))
			head = append(head, h.Th(th...))
			continue
		}
		th = append(th, h.BindAttr("aria-sort", func(t *rx.Track) string {
			if st := order.State(t); st.Column == c.ID {
				return st.Dir.AriaSort()
			}
			return ""
		}))
		sortButtonNode := h.Button(sortButton.Sheet(), h.Type("button"), o.SizeAttr(), h.DisabledIf(o.Disabled), h.Click(func() {
			if o.IsDisabled(rx.Untracked()) {
				return
			}
			order.Toggle(c.ID)
			if o.Sort != nil {
				st := order.State(rx.Untracked())
				o.Sort.Set(TableSortState{Column: st.Column, Descending: st.Dir == virtual.SortDesc})
			}
			if o.OnSort != nil {
				st := order.State(rx.Untracked())
				o.OnSort(st.Column, st.Dir == virtual.SortDesc)
			}
		}), c.Title.Node(ctx), h.Span(sortMark.Sheet(), h.Aria("hidden", "true"), h.Text(func(t *rx.Track) string {
			if order.State(t).Column != c.ID {
				return "\u2195"
			}
			return "\u2191"
		})))
		th = append(th, sortButtonNode, columnResizeHandle(ctx, c, o.Widths, o.OnWidthsChange, o.IsDisabled))
		head = append(head, h.Th(th...))
	}

	rows := func(t *rx.Track) []tableRecord[T] {
		all := visible(t)
		if o.WindowRows <= 0 {
			return all
		}
		rangeNow := windowRange.Get(t)
		return all[rangeNow.Start:rangeNow.End]
	}
	body := h.ForSlice(rows, func(r tableRecord[T]) string { return r.key }, func(a, b tableRecord[T]) bool {
		// Equal keys in the same snapshot are the same row, even after a sort.
		if a.read != nil || b.read != nil {
			return a.key == b.key
		}
		return a.source == b.source
	}, func(ctx context.Context, item rx.Read[tableRecord[T]], at rx.Read[int]) h.Node {
		k := item.Peek().key
		chosen := func(t *rx.Track) bool { return selected.Get(t)[k] }
		tr := []h.Item{tableRow.Sheet(), as("row"), h.Attr("data-stack", stack)}
		if o.WindowRows > 0 {
			tr = append(tr, h.Attr("data-windowed", "true"), h.TabIndex(-1))
		}
		if o.Striped {
			tr = append(tr, h.BindAttr("data-stripe", flag(func(t *rx.Track) bool {
				index := at.Get(t)
				if o.WindowRows > 0 {
					index += windowRange.Get(t).Start
				}
				return index%2 == 1
			})))
		}
		if o.Selection != SelectNone {
			tr = append(tr, h.BindAttr("aria-selected", flag(chosen)))
		}
		if o.OnRowClick != nil {
			enabled := func(t *rx.Track) bool { return !o.IsDisabled(t) }
			tr = append(tr, h.BindAttr("data-clickable", flag(enabled)), h.BindAttr("aria-disabled", flag(o.IsDisabled)),
				h.BindAttr("tabindex", func(t *rx.Track) string {
					if enabled(t) {
						return "0"
					}
					return "-1"
				}),
				h.Click(func() {
					if enabled(rx.Untracked()) {
						o.OnRowClick(tableRecordValue(item.Peek(), rx.Untracked()))
					}
				}), h.OnKeyDown(func(e h.Event) {
					if e.Key() == "Enter" && enabled(rx.Untracked()) {
						e.PreventDefault()
						o.OnRowClick(tableRecordValue(item.Peek(), rx.Untracked()))
					}
				}))
		}
		if o.Selection != SelectNone {
			kind := "checkbox"
			if o.Selection == SelectSingle {
				kind = "radio"
			}
			label := func(t *rx.Track) string {
				name := k
				if len(o.Columns) > 0 && o.Columns[0].Value != nil {
					name = o.Columns[0].Value(tableRecordValue(item.Get(t), t))
				}
				return kit.Msg("wg.selectrow", i18n.Str("row", name)).Getter(ctx)(t)
			}
			tr = append(tr, h.Td(tableTd.Sheet(), as("cell"), h.Attr("data-stack", stack),
				h.Input(tableCheck.Sheet(), h.Type(kind), o.SizeAttr(), h.DisabledIf(o.Disabled),
					h.BindAttr("aria-label", label), h.BindCheckedFn(chosen, func(on bool) { choose(k, on) }),
					h.OnClick(func(e h.Event) { e.StopPropagation() }),
					h.OnKeyDown(func(e h.Event) {
						if e.Key() == "Enter" {
							e.StopPropagation()
						}
					}))))
		}
		for _, c := range o.Columns {
			align := c.Align
			td := []h.Item{tableTd.Sheet(), as("cell"), h.Attr("data-stack", stack), h.Attr("data-ruled", ruled)}
			if o.WindowRows > 0 {
				td = append(td, h.Attr("data-windowed", "true"))
			}
			td = append(td, columnSizingItems(c, o.Widths)...)
			if o.Stack && !o.Ruled {
				td = append(td, c.Title.Attr(ctx, "data-label"))
			}
			if c.NoWrap {
				td = append(td, h.Attr("data-nowrap", "true"))
			}
			if c.Look != LookText {
				td = append(td, h.Attr("data-look", string(c.Look)))
			}
			if c.RowHeader {
				td = append(td, h.Attr("scope", "row"), h.Attr("data-rowhead", "true"))
			}
			if c.Numeric {
				td = append(td, h.Attr("data-numeric", "true"))
				if align == AlignStart {
					align = AlignEnd
				}
			}
			td = append(td, h.Attr("data-align", string(align)))
			switch {
			case c.Cell != nil:
				// Cell takes a value, so only its subtree needs a fresh owner on a
				// source update. Keep the row, focus target and plain cells mounted.
				if item.Peek().read != nil {
					version := rx.NewMemo(ctx, func(t *rx.Track) *tableSnapshot[T] {
						item.Get(t).read.Get(t)
						return &tableSnapshot[T]{}
					})
					td = append(td, h.Key(version.Get, func(ctx context.Context, _ *tableSnapshot[T]) h.Node {
						return c.Cell(ctx, tableRecordValue(item.Peek(), rx.Untracked()))
					}))
				} else {
					td = append(td, h.Key(func(t *rx.Track) *tableSnapshot[T] {
						return item.Get(t).source
					}, func(ctx context.Context, _ *tableSnapshot[T]) h.Node {
						return c.Cell(ctx, tableRecordValue(item.Peek(), rx.Untracked()))
					}))
				}
			case c.Value != nil:
				value := h.Text(func(t *rx.Track) string { return c.Value(tableRecordValue(item.Get(t), t)) })
				if c.Look == LookCode {
					value = h.Code(tableCode.Sheet(), value)
				}
				td = append(td, value)
			}
			if c.RowHeader {
				tr = append(tr, h.Th(td...))
			} else {
				tr = append(tr, h.Td(td...))
			}
		}
		return h.Tr(append(tr, h.BindAttr("aria-rowindex", func(t *rx.Track) string {
			if o.WindowRows <= 0 {
				return ""
			}
			return strconv.Itoa(windowRange.Get(t).Start + at.Get(t) + 2)
		}))...)
	})
	windowSpacer := func(rows int) h.Node {
		height := o.RowHeight
		if height <= 0 {
			height = ds.Pixels("--fw-touch-target")
		}
		return h.Tr(h.Attr("aria-hidden", "true"), h.Td(tableWindowSpacer.Sheet(), h.Attr("colspan", strconv.Itoa(columns)), css.BindPx("--w-spacer", func(*rx.Track) float64 { return float64(max(0, rows)) * height })))
	}
	empty := o.Empty
	if empty.Zero() {
		empty = kit.Msg("wg.nodata")
	}
	loading := func(t *rx.Track) bool { return o.Loading != nil && o.Loading(t) }
	status := h.If(func(t *rx.Track) bool { return loading(t) || count(t) == 0 }, func(ctx context.Context) h.Node {
		return h.Tr(as("row"), h.Td(tableNone.Sheet(), as("cell"), h.Attr("colspan", strconv.Itoa(columns)), h.Role("status"), h.Text(func(t *rx.Track) string {
			if loading(t) {
				return kit.Msg("wg.loading").Getter(ctx)(t)
			}
			return empty.Getter(ctx)(t)
		})))
	})

	table := []h.Item{tableStyle.Sheet(), o.SizeAttr(), h.Attr("data-ruled", ruled)}
	if o.Dense {
		table = append(table, h.Attr("data-dense", "true"))
	}
	name := o.Title
	if !o.AriaLabel.Zero() {
		name = o.AriaLabel
		table = append(table, name.Attr(ctx, "aria-label"))
	}
	if o.WindowRows > 0 {
		table = append(table, h.BindAttr("aria-rowcount", func(t *rx.Track) string { return strconv.Itoa(count(t) + 1) }))
		table = append(table, h.Attr("data-windowed", "true"))
	}
	var footer []h.Item
	scope := o.TotalsScope
	if scope == "" {
		scope = TotalsAll
	}
	for _, c := range o.Columns {
		cell := []h.Item{tableTd.Sheet(), as("cell"), h.Attr("data-stack", stack), h.Attr("data-ruled", ruled)}
		cell = append(cell, columnSizingItems(c, o.Widths)...)
		if c.FooterCell != nil {
			footer = append(footer, tableFooter(ctx, c, o.Widths, scope, stack, ruled))
		} else {
			footer = append(footer, h.Td(cell...))
		}
	}
	if o.Selection != SelectNone {
		footer = append([]h.Item{h.Td(tableTd.Sheet(), as("cell"), h.Attr("data-stack", stack), h.Attr("data-ruled", ruled))}, footer...)
	}
	table = append(table, h.BindAttr("aria-busy", func(t *rx.Track) string {
		if o.Busy != nil && o.Busy(t) {
			return "true"
		}
		return ""
	}), h.Attr("data-stack", stack), as("table"), text(ctx, o.Title, "caption", tableCaption.Sheet()),
		h.Thead(tableHead.Sheet(), noHead(o.NoHead), h.Attr("data-stack", stack), as("rowgroup"), h.Tr(head...)), h.Tbody(tableGroup.Sheet(), h.Attr("data-stack", stack), as("rowgroup"), status, h.If(func(t *rx.Track) bool {
			return o.WindowRows > 0 && windowRange.Get(t).Start > 0
		}, func(ctx context.Context) h.Node { return windowSpacer(windowRange.Get(rx.Untracked()).Start) }), body, h.If(func(t *rx.Track) bool { return o.WindowRows > 0 && windowRange.Get(t).End < len(visible(t)) }, func(ctx context.Context) h.Node {
			return windowSpacer(len(visible(rx.Untracked())) - windowRange.Get(rx.Untracked()).End)
		})), h.If(func(*rx.Track) bool { return len(footer) > 0 }, func(context.Context) h.Node {
			return h.Tfoot(h.Tr(append([]h.Item{tableHeadRow.Sheet(), as("row")}, footer...)...))
		}))
	wrap := []h.Item{tableWrap.Sheet(), h.Role("region"), h.TabIndex(0), h.Attr("data-sticky", sticky), h.Attr("data-sticky-height", string(o.StickyHeight)), h.Attr("data-ruled", ruled)}
	if o.WindowRows > 0 {
		wrap = append(wrap, h.Ref(wrapRef), h.OnKeyDown(func(e h.Event) {
			if o.IsDisabled(rx.Untracked()) || e.IsComposing() || e.CtrlKey() || e.MetaKey() || e.AltKey() {
				return
			}
			total := len(visible(rx.Untracked()))
			if total == 0 {
				return
			}
			current := min(max(windowFocus.Peek(), -1), total-1)
			next := current
			switch e.Key() {
			case "Home":
				next = 0
			case "End":
				next = total - 1
			case "ArrowDown":
				next = min(total-1, current+1)
			case "ArrowUp":
				next = max(0, current-1)
			case "PageDown":
				next = min(total-1, current+o.WindowRows)
			case "PageUp":
				next = max(0, current-o.WindowRows)
			default:
				return
			}
			e.PreventDefault()
			windowFocus.Set(next)
			if all := visible(rx.Untracked()); next < len(all) {
				windowAnchor.Set(all[next].key)
				windowAnchorIndex.Set(next)
			}
			height := o.RowHeight
			if height <= 0 {
				height = ds.Pixels("--fw-touch-target")
			}
			windowTop.Set(float64(max(0, next-o.WindowRows+2)) * height)
			rx.AfterCommit(ctx, func() {
				if row := wrapRef.Find(`[aria-rowindex="` + strconv.Itoa(next+2) + `"]`); row != nil {
					row.ScrollIntoView(h.ScrollOpts{Block: "nearest", Inline: "nearest"})
					row.Focus()
				}
			})
		}))
	}
	if !name.Zero() {
		wrap = append(wrap, name.Attr(ctx, "aria-label"))
	}
	items := box(ctx, o.Common, id, root.Sheet())
	items = append(items, hint(ctx, o.Common, id))
	if o.Searchable {
		items = append(items, kit.TextField(ctx, kit.TextFieldOpts{Common: kit.Common{ID: id + "-search", Size: o.Size, SizeFn: o.SizeFn, Disabled: o.Disabled, AriaLabel: kit.Msg("wg.search")},
			Value: o.Query, Kind: kit.KindSearch, Placeholder: kit.Msg("wg.search"), Clearable: true}))
	}
	if o.WindowRows > 0 {
		height := o.RowHeight
		if height <= 0 {
			height = ds.Pixels("--fw-touch-target")
		}
		wrap = append(wrap, h.Attr("data-windowed", "true"), css.BindPx("--w-window", func(*rx.Track) float64 { return (float64(o.WindowRows) + 1) * height }), css.BindPx("--w-row-height", func(*rx.Track) float64 { return height }), h.OnScroll(func(e h.Event) {
			windowTop.Set(e.ScrollTop())
			at := windowStart.Peek()
			windowFocus.Set(at)
			if rows := visible(rx.Untracked()); at < len(rows) {
				windowAnchor.Set(rows[at].key)
				windowAnchorIndex.Set(at)
			}
		}, h.Passive()))
	}
	items = append(items, h.Div(append(wrap, h.Table(table...))...))
	items = append(items, nav)
	return o.Themed(h.Div(items...), true), count
}
