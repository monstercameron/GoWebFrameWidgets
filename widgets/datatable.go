package widgets

import (
	"context"
	"slices"
	"strconv"

	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/i18n"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// DataTableOpts parameterises DataTable. It takes the columns and rows of a
// Table and adds the controls around it: a search field, a filter for each
// column marked Facet, the rows per page, a count of what is shown and chosen,
// and buttons for the chosen rows.
type DataTableOpts[T any] struct {
	kit.Common
	Title          kit.Text // the table's name, drawn as its caption
	Columns        []Column[T]
	Rows           *rx.Signal[[]T]
	RowsFn         rx.Getter[[]T]     // reactive row source; takes precedence over Rows when Source is nil
	Source         TableRowSource[T]  // optional keyed rows; takes precedence over Rows
	WindowRows     int                // mounted row count; pagination still limits the current page
	RowHeight      float64            // fixed CSS pixel height; 0 uses the touch-target token
	Overscan       int                // extra mounted rows on each side
	Key            func(row T) string // unique for each slice row; Source supplies its own encoded keys
	Selection      SelectMode
	Selected       *rx.Signal[[]string] // keys of the chosen rows
	Searchable     bool                 // shows a search field
	Query          *rx.Signal[string]
	OnSearch       func(string)
	FacetValues    map[string]*rx.Signal[string]
	ToolbarGap     *Gap
	PageSize       int             // 0 shows every row
	PageSizeSignal *rx.Signal[int] // optional controlled rows-per-page signal
	Page           *rx.Signal[int] // optional controlled 1-based page number
	PageSizes      []int           // adds a choice of rows per page
	NoAllOption    bool            // omits the "Every row" (0) option from PageSizes
	SortBy         string          // column ID sorted at first
	Descending     bool
	Dense          bool
	Striped        bool
	Sticky         bool // cap the height and keep the headings in view
	StickyHeight   StickyHeight
	NoStack        bool // keep the columns on phones instead of stacking each row
	Actions        []Action
	Empty          kit.Text

	// SubRows returns the rows below a row, to any depth. A parent gets a button
	// that shows them, in the column marked RowHeader or else the first. It is
	// read again when Rows or the row's Source entry changes. Key must be set and
	// unique over every level; a second row with a key is left out.
	//
	// Sorting orders the rows of each parent among themselves. A search or filter
	// keeps the rows above a match and shows them open while it lasts. A page
	// holds PageSize top-level rows, and footers add up the top-level rows alone.
	// Rows are chosen one by one: a parent does not stand for the rows below it,
	// and "Select all" takes the rows that are drawn.
	SubRows func(row T) []T
	// ExpandedIDs holds the keys of the open rows; nil keeps them inside, closed
	// at first. Keys without a row are left alone. A row that only a filter holds
	// open is not in it.
	ExpandedIDs *rx.Signal[[]string]

	Loading        rx.Getter[bool]
	Busy           rx.Getter[bool]
	Widths         *rx.Signal[map[string]ColumnWidth]
	OnWidthsChange func(map[string]ColumnWidth)
	Sort           *rx.Signal[TableSortState]
	TotalsScope    TotalsScope
	OnSort         func(column string, descending bool)
	OnSelect       func(keys []string)
	OnRowClick     func(row T)
	OnPage         func(page int)
	OnFilter       func(column, value string)      // a column's filter changed; value is empty for all
	OnAction       func(id string, keys []string)  // a button for the chosen rows ran
	OnToggle       func(key string, expanded bool) // a row was opened or closed, and ExpandedIDs with it
}

var (
	dtBar = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: flex; flex-wrap: wrap; align-items: flex-end; gap: var(--fw-space-sm); min-width: 0"),
			css.AttrSel(`[data-gap="none"]`, css.Decls("gap: 0")), css.AttrSel(`[data-gap="xs"]`, css.Decls("gap: var(--fw-space-xs)")),
			css.AttrSel(`[data-gap="sm"]`, css.Decls("gap: var(--fw-space-sm)")), css.AttrSel(`[data-gap="lg"]`, css.Decls("gap: var(--fw-space-lg)")),
			css.AttrSel(`[data-gap="xl"]`, css.Decls("gap: var(--fw-space-xl)")))
	}}
	dtField  = ds.Lazy{Build: func() css.Sheet { return css.Style(css.Decls("flex: 1 1 var(--fw-size-col-form); min-width: 0")) }}
	dtStatus = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: flex; flex-wrap: wrap; align-items: center; justify-content: space-between; gap: var(--fw-space-xs) var(--fw-space-md); min-width: 0; min-height: var(--fw-control-icon-sm)"))
	}}
)

// DataTable is a Table with its working parts: search, filters, paging, counts
// and bulk actions. Sort, selection and paging are the Table's own.
func DataTable[T any](ctx context.Context, o DataTableOpts[T]) h.Node {
	if ds.Dev {
		warn("DataTable", o.Common, o.problems())
	}
	id := o.ElementID(ctx, "dt")
	rows := o.Rows
	if rows == nil {
		rows = rx.NewEqual([]T(nil), nil)
	}
	selected := sliceSignal(o.Selected)
	query := signal(o.Query, "")
	var size *rx.Signal[string]
	var facets []tableFacet[T]
	records := tableRecords(ctx, o.Source)
	var nest *tableNest[T]
	if o.SubRows != nil {
		nest = newTableNest(ctx, o, rows, records)
	}
	total := func(t *rx.Track) int {
		if nest != nil {
			return nest.all.Get(t).rows
		}
		if o.Source != nil {
			return o.Source.Len(t)
		}
		return len(rows.Get(t))
	}
	locale := i18n.Locale(ctx)
	busyDisabled := func(t *rx.Track) bool { return o.IsDisabled(t) || o.Busy != nil && o.Busy(t) }

	gap := GapSM
	if o.ToolbarGap != nil {
		gap = *o.ToolbarGap
	}
	bar := []h.Item{dtBar.Sheet(), h.Attr("data-gap", string(gap))}
	if o.Searchable {
		bar = append(bar, h.Div(dtField.Sheet(), kit.TextField(ctx, kit.TextFieldOpts{Common: kit.Common{ID: id + "-search", Size: o.Size, SizeFn: o.SizeFn, Disabled: busyDisabled},
			Label: kit.Msg("wg.search"), Value: query, Kind: kit.KindSearch, Placeholder: kit.Msg("wg.search"), Clearable: true,
			OnInput: func(v string) {
				if o.OnSearch != nil && !busyDisabled(rx.Untracked()) {
					o.OnSearch(v)
				}
			}})))
	}
	allLabel := kit.Fn(kit.Msg("wg.dt.all").Getter(ctx))
	for _, c := range o.Columns {
		if !c.Facet || c.Value == nil {
			continue
		}
		current := o.FacetValues[c.ID]
		if current == nil {
			current = rx.New("")
		}
		// Rebuild only when the available choices change. The option labels
		// themselves already track the active locale.
		type facetChoices struct{ values []string }
		same := func(a, b *facetChoices) bool { return slices.Equal(a.values, b.values) }
		var blocks rx.Getter[[]*rx.Memo[[]string]]
		if records != nil && nest == nil {
			blocks = tableBlocks(ctx, records, slices.Equal[[]string], func(t *rx.Track, rows []tableRecord[T]) []string {
				names := make([]string, len(rows))
				for i, row := range rows {
					names[i] = c.Value(row.read.Get(t))
				}
				return names
			})
		}
		values := rx.NewMemoEqual(ctx, same, func(t *rx.Track) *facetChoices {
			seen := map[string]bool{}
			var out []string
			add := func(v string) {
				if v != "" && !seen[v] {
					seen[v] = true
					out = append(out, v)
				}
			}
			if blocks != nil {
				for _, block := range blocks(t) {
					for _, v := range block.Get(t) {
						add(v)
					}
				}
			} else if nest != nil {
				nest.all.Get(t).each(func(r tableRecord[T]) { add(c.Value(r.value)) })
			} else {
				for _, row := range rows.Get(t) {
					add(c.Value(row))
				}
			}
			slices.SortFunc(out, compareText)
			return &facetChoices{values: out}
		})
		rx.WatchSync(ctx, func(t *rx.Track) {
			available := values.Get(t).values
			if v := current.Peek(); v != "" && !slices.Contains(available, v) {
				current.Set("")
			}
		})
		facets = append(facets, tableFacet[T]{value: c.Value, current: current})
		bar = append(bar, h.Div(dtField.Sheet(), h.Key(values.Get, func(ctx context.Context, options *facetChoices) h.Node {
			opts := make([]kit.Option, 1, len(options.values)+1)
			opts[0] = kit.Option{Value: "", Label: allLabel}
			for _, v := range options.values {
				opts = append(opts, kit.Option{Value: v, Label: kit.Lit(v)})
			}
			return kit.Select(ctx, kit.SelectOpts{Common: kit.Common{ID: id + "-f-" + c.ID, Size: o.Size, SizeFn: o.SizeFn, Disabled: busyDisabled},
				Label: c.Title, Value: current, Options: opts, OnChange: func(v string) {
					if o.OnFilter != nil && !busyDisabled(rx.Untracked()) {
						o.OnFilter(c.ID, v)
					}
				}})
		})))
	}
	if len(o.PageSizes) > 0 {
		initPageSize := o.PageSize
		if o.PageSizeSignal != nil && o.PageSizeSignal.Peek() > 0 {
			initPageSize = o.PageSizeSignal.Peek()
		} else if o.NoAllOption && initPageSize <= 0 {
			initPageSize = o.PageSizes[0]
		}
		size = rx.New(strconv.Itoa(initPageSize))
		if o.PageSizeSignal != nil {
			rx.WatchSync(ctx, func(t *rx.Track) {
				if n, err := strconv.Atoi(size.Get(t)); err == nil && o.PageSizeSignal.Peek() != n {
					o.PageSizeSignal.Set(n)
				}
			})
			rx.WatchSync(ctx, func(t *rx.Track) {
				if s := strconv.Itoa(o.PageSizeSignal.Get(t)); size.Peek() != s {
					size.Set(s)
				}
			})
		}
		opts := make([]kit.Option, 0, len(o.PageSizes)+1)
		if !o.NoAllOption {
			opts = append(opts, kit.Option{Value: "0", Label: kit.Msg("wg.dt.everyrow")})
		}
		for _, n := range o.PageSizes {
			opts = append(opts, kit.Option{Value: strconv.Itoa(n), Label: kit.Lit(strconv.Itoa(n))})
		}
		bar = append(bar, h.Div(dtField.Sheet(), kit.Select(ctx, kit.SelectOpts{Common: kit.Common{ID: id + "-size", Size: o.Size, SizeFn: o.SizeFn, Disabled: busyDisabled},
			Label: kit.Msg("wg.dt.perpage"), Value: size, Options: opts})))
	}

	body, matching := table(ctx, TableOpts[T]{Common: kit.Common{ID: id + "-table", Size: o.Size, SizeFn: o.SizeFn, Disabled: busyDisabled}, Title: o.Title, Columns: o.Columns,
		Rows: rows, RowsFn: o.RowsFn, Source: o.Source, WindowRows: o.WindowRows, RowHeight: o.RowHeight, Overscan: o.Overscan, Key: o.Key, Selection: o.Selection, Selected: selected, Query: query, PageSize: o.PageSize, Page: o.Page, SortBy: o.SortBy, Descending: o.Descending,
		Dense: o.Dense, Striped: o.Striped, Sticky: o.Sticky, Stack: !o.NoStack, Empty: o.Empty, Loading: o.Loading,
		StickyHeight: o.StickyHeight, Busy: o.Busy, Widths: o.Widths, OnWidthsChange: o.OnWidthsChange, Sort: o.Sort, TotalsScope: o.TotalsScope,
		OnSort: o.OnSort, OnSelect: o.OnSelect, OnRowClick: o.OnRowClick, OnPage: o.OnPage}, records, facets, size, nest)
	if nest != nil {
		matching = func(t *rx.Track) int { return nest.seen.Get(t).rows }
	}
	chosen := func(t *rx.Track) int { return len(selected.Get(t)) }
	counts := func(t *rx.Track) string {
		locale(t)
		line := kit.Msg("wg.dt.shown", i18n.Str("shown", strconv.Itoa(matching(t))), i18n.Str("total", strconv.Itoa(total(t)))).Resolve(ctx)
		if n := chosen(t); n > 0 {
			line += " " + kit.Msg("wg.dt.chosen", i18n.Str("n", strconv.Itoa(n))).Resolve(ctx)
		}
		return line
	}
	status := []h.Item{dtStatus.Sheet(), h.P(ds.Muted, h.Role("status"), h.Text(counts))}
	if len(o.Actions) > 0 && o.Selection != SelectNone {
		acts := make([]Action, len(o.Actions))
		for i, a := range o.Actions {
			disabled := a.Disabled
			a.Disabled = func(t *rx.Track) bool {
				return busyDisabled(t) || chosen(t) == 0 || disabled != nil && disabled(t)
			}
			a.Keep = true
			acts[i] = a
		}
		status = append(status, h.Div(append([]h.Item{rowWrap.Sheet()}, actions(ctx, acts, o.Common, nil, func(aid string) {
			if o.OnAction != nil {
				o.OnAction(aid, slices.Clone(selected.Peek()))
			}
		})...)...))
	}

	items := box(ctx, o.Common, id, root.Sheet())
	if len(bar) > 1 {
		items = append(items, h.Div(bar...))
	}
	items = append(items, h.Div(status...), body, hint(ctx, o.Common, id))
	return o.Themed(h.Div(items...), true)
}
