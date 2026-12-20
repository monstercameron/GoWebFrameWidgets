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

	RowHeader bool // the cells are row headings (th scope="row")
	Look      Look // how a ruled table draws the cells
	NoWrap    bool // the text stays on one line
}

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
	Title      kit.Text // the table's name, drawn as its caption
	Columns    []Column[T]
	Rows       *rx.Signal[[]T]
	Key        func(row T) string // unique for each row
	Selection  SelectMode
	Selected   *rx.Signal[[]string] // keys of the chosen rows
	Searchable bool                 // shows a search field
	Query      *rx.Signal[string]   // the search text, if you keep it yourself
	PageSize   int                  // 0 shows every row
	SortBy     string               // column ID sorted at first
	Descending bool
	Dense      bool
	Striped    bool
	Sticky     bool // cap the height and keep the headings in view
	Stack      bool // on phones each row becomes a record, with the column titles beside the values
	NoHead     bool // the column headings are read by screen readers but not drawn
	Ruled      bool // the inspection-report look: a rule above, no frame, quiet headings and hairlines between rows; stacked rows are plain records without column titles
	Empty      kit.Text
	Loading    rx.Getter[bool]
	OnSort     func(column string, descending bool)
	OnSelect   func(keys []string)
	OnRowClick func(row T)
	OnPage     func(page int)
}

var (
	tableCode = ds.Lazy{Build: func() css.Sheet { return ds.SX("font-family: var(--fw-font-code); font-size: var(--fw-text-sm)") }}
	tableWrap = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("position: relative; max-width: 100%; overflow-x: auto; border: var(--fw-line-subtle); border-radius: var(--fw-radius-md)",
			ds.Attr(`[data-ruled="true"]`, "border: none; border-top: var(--fw-line-rule); border-radius: 0"),
			ds.Attr(`[data-sticky="true"]`, "max-height: var(--fw-size-table); overflow-y: auto"))
	}}
	tableStyle = ds.Lazy{Build: func() css.Sheet {
		return sized("width: 100%; border-collapse: collapse; font-size: var(--c-text); color: var(--fw-fg); --w-cell: var(--fw-space-sm)",
			ds.Attr(`[data-dense="true"]`, "--w-cell: var(--fw-space-2xs)"),
			ds.Attr(`[data-ruled="true"]`, "font-size: var(--fw-text-md); font-variant-numeric: tabular-nums"),
			css.Media(ds.BelowMD, css.AttrSel(`[data-stack="true"]`, ds.Decl("display: block")...)),
			css.Media(below("--fw-bp-record"), css.AttrSel(`[data-stack="record"]`, ds.Decl("display: block")...)))
	}}
	tableCaption = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("padding: var(--fw-space-xs) var(--fw-space-sm); text-align: start; font-weight: var(--fw-weight-semibold); color: var(--fw-fg-soft)")
	}}
	tableHeadRow = ds.Lazy{Build: func() css.Sheet { return ds.SX("background: var(--fw-surface-alt)") }}
	tableTh      = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("position: relative; padding: var(--w-cell) var(--fw-space-sm); text-align: start; font-weight: var(--fw-weight-semibold); white-space: nowrap; background: var(--fw-surface-alt); border-bottom: var(--fw-line-default)",
			ds.Attr(`[data-align="center"]`, "text-align: center"), ds.Attr(`[data-align="end"]`, "text-align: end"),
			ds.Attr(`[data-ruled="true"]`, "padding: var(--fw-pad-head-ruled); font-size: var(--fw-text-sm); color: var(--fw-muted); background: transparent; border-bottom: var(--fw-line-default)"),
			ds.Attr(`[data-sticky="true"]`, "position: sticky; top: 0; z-index: var(--fw-z-raised)"))
	}}
	tableTd = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("padding: var(--w-cell) var(--fw-space-sm); text-align: start; vertical-align: middle; border-bottom: var(--fw-line-subtle)",
			ds.Attr(`[data-ruled="true"]`, "padding: var(--fw-pad-cell-ruled); vertical-align: top"),
			ds.Attr(`[data-nowrap="true"]`, "white-space: nowrap"),
			ds.Attr(`[data-rowhead="true"]`, "font-weight: var(--fw-weight-medium)"),
			ds.Attr(`[data-look="figure"]`, "font-family: var(--fw-font-display); font-size: var(--fw-text-result); font-weight: var(--fw-weight-semibold); line-height: var(--fw-leading-tight); letter-spacing: var(--fw-tracking-numeric); white-space: nowrap"),
			ds.Attr(`[data-look="soft"]`, "color: var(--fw-fg-soft)"),
			ds.Attr(`[data-look="index"]`, "font-family: var(--fw-font-display); font-size: var(--fw-text-body); letter-spacing: var(--fw-tracking-numeric); color: var(--fw-muted)"),
			ds.Attr(`[data-look="number"]`, "font-family: var(--fw-font-display); letter-spacing: var(--fw-tracking-numeric)"),
			ds.Attr(`[data-look="strong"]`, "font-family: var(--fw-font-display); letter-spacing: var(--fw-tracking-numeric); font-weight: var(--fw-weight-semibold)"),
			ds.Attr(`[data-look="key"]`, "font-weight: var(--fw-weight-semibold)"),
			css.Media(atLeast("--fw-bp-key"), css.AttrSel(`[data-look="key"]`, ds.Decl("width: var(--fw-size-col-key)")...)),
			css.Media(below("--fw-bp-record"), css.AttrSel(`[data-stack="record"]`, ds.Decl("display: block; padding: var(--fw-pad-record-cell); border-bottom: none; width: auto")...)),
			css.Media(below("--fw-bp-record"), css.AttrSel(`[data-look="index"]`, ds.Decl("display: none")...)),
			ds.Attr(`[data-align="center"]`, "text-align: center"), ds.Attr(`[data-align="end"]`, "text-align: end"),
			ds.Attr(`[data-numeric="true"]`, "font-variant-numeric: tabular-nums"),
			css.Media(ds.BelowMD, css.AttrSel(`[data-stack="true"]`, ds.Decl("display: flex; justify-content: space-between; gap: var(--fw-space-sm); border-bottom: none; padding-block: var(--fw-space-2xs); text-align: end")...)),
			css.Media(ds.BelowMD, css.AttrSel(`[data-stack="true"]`, css.Before(ds.Decl("content: attr(data-label); font-weight: var(--fw-weight-semibold); color: var(--fw-muted); text-align: start")...))))
	}}
	tableHead = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("", css.Media(ds.BelowMD, css.AttrSel(`[data-stack="true"]`, ds.SrOnly)), css.Media(below("--fw-bp-record"), css.AttrSel(`[data-stack="record"]`, ds.SrOnly)))
	}}
	tableGroup = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("", css.Media(ds.BelowMD, css.AttrSel(`[data-stack="true"]`, ds.Decl("display: block")...)), css.Media(below("--fw-bp-record"), css.AttrSel(`[data-stack="record"]`, ds.Decl("display: block")...)))
	}}
	tableRow = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("transition: var(--fw-transition-fill)",
			css.Media(ds.BelowMD, css.AttrSel(`[data-stack="true"]`, ds.Decl("display: block; padding-block: var(--fw-space-sm); border-bottom: var(--fw-line-subtle)")...)),
			css.Media(below("--fw-bp-record"), css.AttrSel(`[data-stack="record"]`, ds.Decl("display: block; padding-block: var(--fw-pad-record); border-bottom: var(--fw-line-subtle)")...)),
			ds.Attr(`[data-clickable="true"]`, "cursor: pointer"),
			ds.Attr(`[data-stripe="true"]`, "background: var(--fw-surface)"),
			ds.Hover("background: var(--fw-subtle-hover)"),
			ds.Attr(`[aria-selected="true"]`, "background: var(--fw-accent-tint)"),
			ds.FocusRing, css.FocusVisible(ds.Decl("outline-offset: calc(-1 * var(--fw-focus-width))")...))
	}}
	sortButton = ds.Lazy{Build: func() css.Sheet {
		return plainButton("display: inline-flex; align-items: center; gap: var(--fw-space-2xs); padding: 0; font-weight: var(--fw-weight-semibold); border-radius: var(--fw-radius-sm)", ds.Hover("color: var(--fw-blue)"))
	}}
	tableCheck = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("width: var(--c-check); height: var(--c-check); accent-color: var(--fw-fg); cursor: pointer", ds.FocusRing, ds.TouchChip())
	}}
	tableNone = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("padding: var(--fw-space-lg); text-align: center; color: var(--fw-muted)")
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
	out := make([]T, 0, len(rows))
	for _, row := range rows {
		match := query == ""
		for _, c := range columns {
			if !match && c.Value != nil {
				match = strings.Contains(strings.ToLower(c.Value(row)), query)
			}
		}
		if match {
			out = append(out, row)
		}
	}
	for _, c := range columns {
		c := c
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
	id := o.ElementID(ctx, "table")
	rows := o.Rows
	if rows == nil {
		rows = rx.NewEqual([]T(nil), func(a, b []T) bool { return len(a) == 0 && len(b) == 0 })
	}
	query := signal(o.Query, "")
	selected := sliceSignal(o.Selected)
	key := o.Key
	if key == nil {
		key = func(row T) string {
			var b strings.Builder
			for _, c := range o.Columns {
				if c.Value != nil {
					b.WriteString(c.Value(row) + "\x00")
				}
			}
			return b.String()
		}
	}
	dir := virtual.SortAsc
	if o.Descending {
		dir = virtual.SortDesc
	}
	order := virtual.NewTableSort(o.SortBy, dir)
	matching := func(t *rx.Track) []T {
		st := order.State(t)
		return view(rows.Get(t), o.Columns, query.Get(t), st.Column, st.Dir == virtual.SortDesc)
	}
	var pager *virtual.Paginator
	page := rx.New(1)
	if o.PageSize > 0 {
		pager = virtual.NewPaginator(ctx, virtual.PaginatorOptions{PageSize: o.PageSize, TotalItems: func(t *rx.Track) int { return len(matching(t)) }})
		rx.WatchSync(ctx, func(t *rx.Track) { page.Set(pager.Page(t) + 1) })
	}
	visible := func(t *rx.Track) []T {
		all := matching(t)
		if pager == nil {
			return all
		}
		from, to := pager.SliceRange(t)
		return all[min(from, len(all)):min(to, len(all))]
	}
	pick := func(keys []string) {
		selected.Set(keys)
		if o.OnSelect != nil {
			o.OnSelect(keys)
		}
	}
	toggle := func(k string) {
		if o.IsDisabled(rx.Untracked()) {
			return
		}
		now := selected.Peek()
		has := slices.Contains(now, k)
		switch {
		case o.Selection == SelectSingle && has:
			pick(nil)
		case o.Selection == SelectSingle:
			pick([]string{k})
		case has:
			pick(slices.DeleteFunc(slices.Clone(now), func(s string) bool { return s == k }))
		default:
			pick(append(slices.Clone(now), k))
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
				if !slices.Contains(chosen, key(row)) {
					return false
				}
			}
			return len(shown) > 0
		}
		box := []h.Item{tableCheck.Sheet(), h.Type("checkbox"), o.SizeAttr(), kit.Msg("wg.selectall").Attr(ctx, "aria-label"), h.BindAttr("checked", func(t *rx.Track) string {
			if every(t) {
				return "checked"
			}
			return ""
		}), h.On("change", func(h.Event) {
			on := !every(rx.Untracked())
			next := slices.Clone(selected.Peek())
			for _, row := range visible(rx.Untracked()) {
				k := key(row)
				next = slices.DeleteFunc(next, func(s string) bool { return s == k })
				if on {
					next = append(next, k)
				}
			}
			pick(next)
		})}
		head = append(head, h.Th(tableTh.Sheet(), as("columnheader"), h.Attr("scope", "col"), h.Attr("data-sticky", sticky), h.Input(box...)))
	case SelectSingle:
		head = append(head, h.Th(tableTh.Sheet(), as("columnheader"), h.Attr("scope", "col"), h.Attr("data-sticky", sticky), h.Span(ds.SrOnly, kit.Msg("wg.select").Node(ctx))))
	}
	for _, c := range o.Columns {
		c := c
		align := c.Align
		if c.Numeric && align == AlignStart {
			align = AlignEnd
		}
		th := []h.Item{tableTh.Sheet(), as("columnheader"), h.Attr("scope", "col"), h.Attr("data-align", string(align)), h.Attr("data-sticky", sticky), h.Attr("data-ruled", ruled)}
		if !c.Sortable {
			head = append(head, h.Th(append(th, c.Title.Node(ctx))...))
			continue
		}
		th = append(th, h.BindAttr("aria-sort", func(t *rx.Track) string {
			if st := order.State(t); st.Column == c.ID {
				return st.Dir.AriaSort()
			}
			return ""
		}))
		head = append(head, h.Th(append(th, h.Button(sortButton.Sheet(), h.Type("button"), o.SizeAttr(), h.Click(func() {
			order.Toggle(c.ID)
			if o.OnSort != nil {
				st := order.State(rx.Untracked())
				o.OnSort(st.Column, st.Dir == virtual.SortDesc)
			}
		}), c.Title.Node(ctx), h.Span(h.Aria("hidden", "true"), h.Text(func(t *rx.Track) string {
			switch st := order.State(t); {
			case st.Column != c.ID:
				return "\u2195"
			case st.Dir == virtual.SortDesc:
				return "\u2193"
			}
			return "\u2191"
		}))))...))
	}

	body := h.ForSlice(visible, key, func(a, b T) bool {
		for _, c := range o.Columns {
			if c.Value != nil && c.Value(a) != c.Value(b) {
				return false
			}
		}
		return true
	}, func(ctx context.Context, item rx.Read[T], at rx.Read[int]) h.Node {
		row := item.Peek()
		k := key(row)
		chosen := func(t *rx.Track) bool { return slices.Contains(selected.Get(t), k) }
		tr := []h.Item{tableRow.Sheet(), as("row"), h.Attr("data-stack", stack)}
		if o.Striped {
			tr = append(tr, h.BindAttr("data-stripe", flag(func(t *rx.Track) bool { return at.Get(t)%2 == 1 })))
		}
		if o.Selection != SelectNone {
			tr = append(tr, h.BindAttr("aria-selected", flag(chosen)))
		}
		if o.OnRowClick != nil {
			tr = append(tr, h.Attr("data-clickable", "true"), h.TabIndex(0), h.Click(func() { o.OnRowClick(row) }), h.OnKeyDown(func(e h.Event) {
				if e.Key() == "Enter" {
					e.PreventDefault()
					o.OnRowClick(row)
				}
			}))
		}
		if o.Selection != SelectNone {
			kind := "checkbox"
			if o.Selection == SelectSingle {
				kind = "radio"
			}
			name := ""
			if len(o.Columns) > 0 && o.Columns[0].Value != nil {
				name = o.Columns[0].Value(row)
			}
			tr = append(tr, h.Td(tableTd.Sheet(), as("cell"), h.Attr("data-stack", stack), h.Input(tableCheck.Sheet(), h.Type(kind), h.Attr("data-size", "md"), h.BindAttr("aria-label", kit.Msg("wg.selectrow", i18n.Str("row", name)).Getter(ctx)),
				h.BindAttr("checked", func(t *rx.Track) string {
					if chosen(t) {
						return "checked"
					}
					return ""
				}),
				h.On("click", func(e h.Event) { e.StopPropagation() }),
				h.On("change", func(h.Event) { toggle(k) }))))
		}
		for _, c := range o.Columns {
			align := c.Align
			td := []h.Item{tableTd.Sheet(), as("cell"), h.Attr("data-stack", stack), h.Attr("data-ruled", ruled)}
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
				td = append(td, c.Cell(ctx, row))
			case c.Value != nil && c.Look == LookCode:
				// The name is code, so it is marked up as code; the cell keeps its own line.
				td = append(td, h.Code(tableCode.Sheet(), h.T(c.Value(row))))
			case c.Value != nil:
				td = append(td, h.T(c.Value(row)))
			}
			if c.RowHeader {
				tr = append(tr, h.Th(td...))
			} else {
				tr = append(tr, h.Td(td...))
			}
		}
		return h.Tr(tr...)
	})
	empty := o.Empty
	if empty.Zero() {
		empty = kit.Msg("wg.nodata")
	}
	loading := func(t *rx.Track) bool { return o.Loading != nil && o.Loading(t) }
	status := h.If(func(t *rx.Track) bool { return loading(t) || len(matching(t)) == 0 }, func(ctx context.Context) h.Node {
		return h.Tr(as("row"), h.Td(tableNone.Sheet(), as("cell"), h.Attr("colspan", strconv.Itoa(columns)), h.Role("status"), h.Text(func(t *rx.Track) string {
			if loading(t) {
				return kit.Msg("wg.loading").Resolve(ctx)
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
	table = append(table, h.Attr("data-stack", stack), as("table"), text(ctx, o.Title, "caption", tableCaption.Sheet()),
		h.Thead(tableHead.Sheet(), noHead(o.NoHead), h.Attr("data-stack", stack), as("rowgroup"), h.Tr(head...)), h.Tbody(tableGroup.Sheet(), h.Attr("data-stack", stack), as("rowgroup"), status, body))
	wrap := []h.Item{tableWrap.Sheet(), h.Role("region"), h.TabIndex(0), h.Attr("data-sticky", sticky), h.Attr("data-ruled", ruled)}
	if !name.Zero() {
		wrap = append(wrap, name.Attr(ctx, "aria-label"))
	}
	items := []h.Item{root.Sheet(), h.ID(id), o.SizeAttr()}
	items = append(items, o.Attrs...)
	items = append(items, hint(ctx, o.Common, id))
	if o.Searchable {
		items = append(items, kit.TextField(ctx, kit.TextFieldOpts{Common: kit.Common{ID: id + "-search", Size: o.Size, SizeFn: o.SizeFn, Disabled: o.Disabled, AriaLabel: kit.Msg("wg.search")},
			Value: query, Kind: kit.KindSearch, Placeholder: kit.Msg("wg.search"), Clearable: true}))
	}
	items = append(items, h.Div(append(wrap, h.Table(table...))...))
	if pager != nil {
		items = append(items, Pagination(ctx, PaginationOpts{Common: inner(o.Common), Page: page, PagesFn: func(t *rx.Track) int { return pager.TotalPages(t) }, OnChange: func(n int) {
			pager.GoTo(n - 1)
			if o.OnPage != nil {
				o.OnPage(n)
			}
		}}))
	}
	return o.Themed(h.Div(items...), true)
}
