package widgets

import (
	"context"
	"github.com/monstercameron/GoWebFrameWerks/css"
	"slices"
	"strconv"
	"strings"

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
	Title      kit.Text // the table's name, drawn as its caption
	Columns    []Column[T]
	Rows       *rx.Signal[[]T]
	Key        func(row T) string // unique for each row
	Selection  SelectMode
	Selected   *rx.Signal[[]string] // keys of the chosen rows
	Searchable bool                 // shows a search field
	PageSize   int                  // 0 shows every row
	PageSizes  []int                // adds a choice of rows per page
	SortBy     string               // column ID sorted at first
	Descending bool
	Dense      bool
	Striped    bool
	Sticky     bool // cap the height and keep the headings in view
	NoStack    bool // keep the columns on phones instead of stacking each row
	Actions    []Action
	Empty      kit.Text
	Loading    rx.Getter[bool]
	OnSort     func(column string, descending bool)
	OnSelect   func(keys []string)
	OnRowClick func(row T)
	OnPage     func(page int)
	OnFilter   func(column, value string)     // a column's filter changed; value is empty for all
	OnAction   func(id string, keys []string) // a button for the chosen rows ran
}

var (
	dtBar = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("display: flex; flex-wrap: wrap; align-items: flex-end; gap: var(--fw-space-sm); min-width: 0")
	}}
	dtField  = ds.Lazy{Build: func() css.Sheet { return ds.SX("flex: 1 1 var(--fw-size-col-form); min-width: 0") }}
	dtStatus = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("display: flex; flex-wrap: wrap; align-items: center; justify-content: space-between; gap: var(--fw-space-xs) var(--fw-space-md); min-width: 0; min-height: var(--fw-control-icon-sm)")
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
		rows = rx.NewEqual([]T(nil), func(a, b []T) bool { return len(a) == 0 && len(b) == 0 })
	}
	selected := sliceSignal(o.Selected)
	query := rx.New("")
	size := rx.New(strconv.Itoa(o.PageSize))
	sortBy, descending := o.SortBy, o.Descending
	facets := map[string]*rx.Signal[string]{}
	var facetColumns []Column[T]
	for _, c := range o.Columns {
		if c.Facet && c.Value != nil {
			facets[c.ID] = rx.New("")
			facetColumns = append(facetColumns, c)
		}
	}
	// The Table is given the rows that pass the filters; it does the rest.
	passing := func(t *rx.Track) []T {
		all := rows.Get(t)
		if len(facetColumns) == 0 {
			return all
		}
		out := make([]T, 0, len(all))
	next:
		for _, row := range all {
			for _, c := range facetColumns {
				if v := facets[c.ID].Get(t); v != "" && c.Value(row) != v {
					continue next
				}
			}
			out = append(out, row)
		}
		return out
	}
	filtered := rx.NewEqual(passing(rx.Untracked()), func(a, b []T) bool { return false })
	rx.WatchSync(ctx, func(t *rx.Track) { filtered.Set(passing(t)) })

	total := func(t *rx.Track) int { return len(rows.Get(t)) }
	matching := func(t *rx.Track) int { return len(view(filtered.Get(t), o.Columns, query.Get(t), "", false)) }
	locale := i18n.Locale(ctx)

	bar := []h.Item{dtBar.Sheet()}
	if o.Searchable {
		bar = append(bar, h.Div(dtField.Sheet(), kit.TextField(ctx, kit.TextFieldOpts{Common: kit.Common{ID: id + "-search", Size: o.Size, SizeFn: o.SizeFn, Disabled: o.Disabled},
			Label: kit.Msg("wg.search"), Value: query, Kind: kit.KindSearch, Placeholder: kit.Msg("wg.search"), Clearable: true})))
	}
	for _, c := range facetColumns {
		c := c
		current := facets[c.ID]
		// The choices are the values the column holds now.
		values := func(t *rx.Track) []string {
			seen := map[string]bool{}
			var out []string
			for _, row := range rows.Get(t) {
				if v := c.Value(row); v != "" && !seen[v] {
					seen[v] = true
					out = append(out, v)
				}
			}
			slices.SortFunc(out, compareText)
			return out
		}
		bar = append(bar, h.Div(dtField.Sheet(), h.ForSlice(func(t *rx.Track) []string {
			return []string{strings.Join(values(t), "\x00") + "|" + locale(t)}
		},
			func(s string) string { return s }, func(a, b string) bool { return a == b },
			func(ctx context.Context, _ rx.Read[string], _ rx.Read[int]) h.Node {
				opts := []kit.Option{{Value: "", Label: kit.Msg("wg.dt.all")}}
				for _, v := range values(rx.Untracked()) {
					opts = append(opts, kit.Option{Value: v, Label: kit.Lit(v)})
				}
				return kit.Select(ctx, kit.SelectOpts{Common: kit.Common{ID: id + "-f-" + c.ID, Size: o.Size, SizeFn: o.SizeFn, Disabled: o.Disabled},
					Label: c.Title, Value: current, Options: opts, OnChange: func(v string) {
						if o.OnFilter != nil {
							o.OnFilter(c.ID, v)
						}
					}})
			})))
	}
	if len(o.PageSizes) > 0 {
		opts := make([]kit.Option, 0, len(o.PageSizes)+1)
		opts = append(opts, kit.Option{Value: "0", Label: kit.Msg("wg.dt.everyrow")})
		for _, n := range o.PageSizes {
			opts = append(opts, kit.Option{Value: strconv.Itoa(n), Label: kit.Lit(strconv.Itoa(n))})
		}
		bar = append(bar, h.Div(dtField.Sheet(), kit.Select(ctx, kit.SelectOpts{Common: kit.Common{ID: id + "-size", Size: o.Size, SizeFn: o.SizeFn, Disabled: o.Disabled},
			Label: kit.Msg("wg.dt.perpage"), Value: size, Options: opts})))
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
			a := a
			if a.Disabled == nil {
				a.Disabled = func(t *rx.Track) bool { return chosen(t) == 0 }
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

	table := h.ForSlice(func(t *rx.Track) []string { return []string{size.Get(t)} }, func(s string) string { return s }, func(a, b string) bool { return a == b },
		func(ctx context.Context, n rx.Read[string], _ rx.Read[int]) h.Node {
			per, _ := strconv.Atoi(n.Peek())
			return Table(ctx, TableOpts[T]{Common: kit.Common{ID: id + "-table", Size: o.Size, SizeFn: o.SizeFn, Disabled: o.Disabled}, Title: o.Title, Columns: o.Columns,
				Rows: filtered, Key: o.Key, Selection: o.Selection, Selected: selected, Query: query, PageSize: per, SortBy: sortBy, Descending: descending,
				Dense: o.Dense, Striped: o.Striped, Sticky: o.Sticky, Stack: !o.NoStack, Empty: o.Empty, Loading: o.Loading,
				OnSort: func(column string, desc bool) {
					sortBy, descending = column, desc
					if o.OnSort != nil {
						o.OnSort(column, desc)
					}
				}, OnSelect: o.OnSelect, OnRowClick: o.OnRowClick, OnPage: o.OnPage})
		})
	items := box(ctx, o.Common, id, root.Sheet())
	if len(bar) > 1 {
		items = append(items, h.Div(bar...))
	}
	items = append(items, h.Div(status...), table)
	return o.Themed(h.Div(items...), true)
}
