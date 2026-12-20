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
		rows = rx.NewEqual([]T(nil), nil)
	}
	selected := sliceSignal(o.Selected)
	query := rx.New("")
	var size *rx.Signal[string]
	var facets []tableFacet[T]
	total := func(t *rx.Track) int { return len(rows.Get(t)) }
	locale := i18n.Locale(ctx)

	bar := []h.Item{dtBar.Sheet()}
	if o.Searchable {
		bar = append(bar, h.Div(dtField.Sheet(), kit.TextField(ctx, kit.TextFieldOpts{Common: kit.Common{ID: id + "-search", Size: o.Size, SizeFn: o.SizeFn, Disabled: o.Disabled},
			Label: kit.Msg("wg.search"), Value: query, Kind: kit.KindSearch, Placeholder: kit.Msg("wg.search"), Clearable: true})))
	}
	for _, c := range o.Columns {
		if !c.Facet || c.Value == nil {
			continue
		}
		current := rx.New("")
		// Rebuild only when the available choices change. The option labels
		// themselves already track the active locale.
		type facetChoices struct{ values []string }
		same := func(a, b *facetChoices) bool { return slices.Equal(a.values, b.values) }
		values := rx.NewMemoEqual(ctx, same, func(t *rx.Track) *facetChoices {
			seen := map[string]bool{}
			var out []string
			for _, row := range rows.Get(t) {
				if v := c.Value(row); v != "" && !seen[v] {
					seen[v] = true
					out = append(out, v)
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
			opts[0] = kit.Option{Value: "", Label: kit.Msg("wg.dt.all")}
			for _, v := range options.values {
				opts = append(opts, kit.Option{Value: v, Label: kit.Lit(v)})
			}
			return kit.Select(ctx, kit.SelectOpts{Common: kit.Common{ID: id + "-f-" + c.ID, Size: o.Size, SizeFn: o.SizeFn, Disabled: o.Disabled},
				Label: c.Title, Value: current, Options: opts, OnChange: func(v string) {
					if o.OnFilter != nil && !o.IsDisabled(rx.Untracked()) {
						o.OnFilter(c.ID, v)
					}
				}})
		})))
	}
	if len(o.PageSizes) > 0 {
		size = rx.New(strconv.Itoa(o.PageSize))
		opts := make([]kit.Option, 0, len(o.PageSizes)+1)
		opts = append(opts, kit.Option{Value: "0", Label: kit.Msg("wg.dt.everyrow")})
		for _, n := range o.PageSizes {
			opts = append(opts, kit.Option{Value: strconv.Itoa(n), Label: kit.Lit(strconv.Itoa(n))})
		}
		bar = append(bar, h.Div(dtField.Sheet(), kit.Select(ctx, kit.SelectOpts{Common: kit.Common{ID: id + "-size", Size: o.Size, SizeFn: o.SizeFn, Disabled: o.Disabled},
			Label: kit.Msg("wg.dt.perpage"), Value: size, Options: opts})))
	}

	body, matching := table(ctx, TableOpts[T]{Common: kit.Common{ID: id + "-table", Size: o.Size, SizeFn: o.SizeFn, Disabled: o.Disabled}, Title: o.Title, Columns: o.Columns,
		Rows: rows, Key: o.Key, Selection: o.Selection, Selected: selected, Query: query, PageSize: o.PageSize, SortBy: o.SortBy, Descending: o.Descending,
		Dense: o.Dense, Striped: o.Striped, Sticky: o.Sticky, Stack: !o.NoStack, Empty: o.Empty, Loading: o.Loading,
		OnSort: o.OnSort, OnSelect: o.OnSelect, OnRowClick: o.OnRowClick, OnPage: o.OnPage}, facets, size)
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
				return chosen(t) == 0 || disabled != nil && disabled(t)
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
