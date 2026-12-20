package widgets

import (
	"context"
	"slices"
	"strconv"
	"strings"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/virtual"
)

// A source snapshot identifies a Rows notification even if the caller reused
// the slice. Changing the sort, query or page keeps the same snapshot.
type tableSnapshot[T any] struct {
	rows []T
}

type tableRecord[T any] struct {
	key    string
	value  T
	read   rx.Read[T]
	source *tableSnapshot[T]
}

type tableFacet[T any] struct {
	value   func(T) string
	current *rx.Signal[string]
}

// Read each filter once, including when there are no matching rows.
func filterTableRows[T any](t *rx.Track, rows []T, facets []tableFacet[T]) []T {
	type criterion struct {
		value func(T) string
		want  string
	}
	var active []criterion
	for _, f := range facets {
		if v := f.current.Get(t); v != "" {
			active = append(active, criterion{f.value, v})
		}
	}
	if len(active) == 0 {
		return rows
	}
	out := make([]T, 0, len(rows))
next:
	for _, row := range rows {
		for _, f := range active {
			if f.value(row) != f.want {
				continue next
			}
		}
		out = append(out, row)
	}
	return out
}

// tableView shares one filtered and sorted result between the count, the
// paginator and the body. Only the current page needs keyed records.
func tableView[T any](ctx context.Context, o TableOpts[T], facets []tableFacet[T], size *rx.Signal[string], order *virtual.TableSort) (rx.Getter[[]tableRecord[T]], rx.Getter[int], h.Node) {
	source := rx.NewMemo(ctx, func(t *rx.Track) *tableSnapshot[T] {
		return &tableSnapshot[T]{rows: o.Rows.Get(t)}
	})
	keyed := rx.NewMemoEqual(ctx, nil, func(t *rx.Track) []tableRecord[T] {
		return keyedTableRowsSnapshot(t, o.Source)
	})
	matching := rx.NewMemoEqual(ctx, nil, func(t *rx.Track) []T {
		rows := filterTableRows(t, source.Get(t).rows, facets)
		st := order.State(t)
		return view(rows, o.Columns, o.Query.Get(t), st.Column, st.Dir == virtual.SortDesc)
	})
	count := rx.NewMemo(ctx, func(t *rx.Track) int {
		if o.Source == nil {
			return len(matching.Get(t))
		}
		rows := keyed.Get(t)
		state := order.State(t)
		if o.Query.Get(t) == "" && state.Column == "" && len(facets) == 0 {
			return len(rows)
		}
		values := make(map[string]T, len(rows))
		for _, row := range rows {
			values[row.key] = row.read.Get(t)
		}
		return len(filterKeyedTableRows(t, rows, values, facets, o.Columns, o.Query.Get(t), state))
	})
	var pager *virtual.Paginator
	var paging *rx.Signal[bool]
	nav := h.Fragment()
	if o.PageSize > 0 || size != nil {
		pager = virtual.NewPaginator(ctx, virtual.PaginatorOptions{PageSize: o.PageSize, TotalItems: count.Get})
		paging = rx.New(o.PageSize > 0)
		if size != nil {
			rx.WatchSync(ctx, func(t *rx.Track) {
				n, err := strconv.Atoi(size.Get(t))
				if err != nil {
					return
				}
				rx.Batch(ctx, func() {
					pager.First()
					pager.SetPageSize(n)
					paging.Set(n > 0)
				})
			})
		}
		page := rx.New(1)
		rx.WatchSync(ctx, func(t *rx.Track) { page.Set(pager.Page(t) + 1) })
		nav = h.If(paging.Get, func(ctx context.Context) h.Node {
			return Pagination(ctx, PaginationOpts{Common: inner(o.Common), Page: page, PagesFn: pager.TotalPages, OnChange: func(n int) {
				if o.IsDisabled(rx.Untracked()) {
					return
				}
				pager.GoTo(n - 1)
				if o.OnPage != nil {
					o.OnPage(n)
				}
			}})
		})
	}
	visible := rx.NewMemoEqual(ctx, nil, func(t *rx.Track) []tableRecord[T] {
		if o.Source != nil {
			all := keyed.Get(t)
			if o.Query.Get(t) != "" || order.State(t).Column != "" || len(facets) > 0 {
				values := make(map[string]T, len(all))
				for _, row := range all {
					values[row.key] = row.read.Get(t)
				}
				filtered := filterKeyedTableRows(t, all, values, facets, o.Columns, o.Query.Get(t), order.State(t))
				all = filtered
			}
			if pager != nil && paging.Get(t) {
				from, to := pager.SliceRange(t)
				all = all[from:to]
			}
			return all
		}
		all := matching.Get(t)
		if pager != nil && paging.Get(t) {
			from, to := pager.SliceRange(t)
			all = all[from:to]
		}
		snapshot := source.Get(t)
		out := make([]tableRecord[T], len(all))
		for i, row := range all {
			out[i] = tableRecord[T]{key: o.Key(row), value: row, source: snapshot}
		}
		return out
	})
	return visible.Get, count.Get, nav
}

func filterKeyedTableRows[T any](t *rx.Track, rows []tableRecord[T], values map[string]T, facets []tableFacet[T], columns []Column[T], query string, state virtual.TableSortState) []tableRecord[T] {
	query = strings.ToLower(strings.TrimSpace(query))
	out := make([]tableRecord[T], 0, len(rows))
	n := -1
	for i := range columns {
		if columns[i].ID == state.Column {
			n = i
			break
		}
	}
	for _, row := range rows {
		value := values[row.key]
		keep := true
		for _, facet := range facets {
			if wanted := facet.current.Get(t); wanted != "" && facet.value(value) != wanted {
				keep = false
				break
			}
		}
		if keep && query != "" {
			keep = false
			for _, column := range columns {
				if column.Value != nil && strings.Contains(strings.ToLower(column.Value(value)), query) {
					keep = true
					break
				}
			}
		}
		if keep {
			row.value = value
			out = append(out, row)
		}
	}
	if n >= 0 && n < len(columns) {
		column := columns[n]
		slices.SortStableFunc(out, func(a, b tableRecord[T]) int {
			var cmp int
			if column.Less != nil {
				cmp = column.Less(a.value, b.value)
			} else if column.Value != nil {
				cmp = compareText(column.Value(a.value), column.Value(b.value))
			}
			if state.Dir == virtual.SortDesc {
				return -cmp
			}
			return cmp
		})
	}
	return out
}

// Reconcile only keys that disappeared from the source. An application can
// supply selection before loading its rows or update both in the same batch.
// Reading the latest selection untracked keeps selection-only edits independent
// of the source scan and never reports maintenance as a user action.
func reconcileTableSelection[T any](ctx context.Context, o TableOpts[T]) {
	var previous map[string]bool
	rx.WatchSync(ctx, func(t *rx.Track) {
		current := make(map[string]bool)
		if o.Source != nil {
			n := o.Source.Len(t)
			current = make(map[string]bool, n)
			for i := 0; i < n; i++ {
				key, _, ok := o.Source.KeyAt(t, i)
				if ok {
					current[key] = true
				}
			}
		} else {
			rows := o.Rows.Get(t)
			current = make(map[string]bool, len(rows))
			for _, row := range rows {
				current[o.Key(row)] = true
			}
		}
		old := previous
		previous = current
		if len(old) == 0 {
			return
		}
		removed := func(k string) bool { return old[k] && !current[k] }
		chosen := o.Selected.Peek()
		if slices.ContainsFunc(chosen, removed) {
			o.Selected.Set(slices.DeleteFunc(slices.Clone(chosen), removed))
		}
	})
}

// selectTablePage keeps off-page keys in their original order and adds the
// chosen page in view order, without repeatedly scanning the selection.
func selectTablePage[T any](selected []string, shown []tableRecord[T], on bool) []string {
	keys := make(map[string]bool, len(shown))
	for _, row := range shown {
		keys[row.key] = true
	}
	n := len(selected)
	if on {
		n += len(shown)
	}
	next := make([]string, 0, n)
	for _, k := range selected {
		if !keys[k] {
			next = append(next, k)
		}
	}
	if on {
		for _, row := range shown {
			next = append(next, row.key)
		}
	}
	return next
}
