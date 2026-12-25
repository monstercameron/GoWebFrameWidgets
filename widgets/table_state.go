package widgets

import (
	"context"
	"slices"
	"strconv"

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
	nest   *tableNesting // set when the table has rows below rows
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

type tableResult[T any] struct {
	visible       rx.Getter[[]tableRecord[T]]
	count, offset rx.Getter[int]
	footer        TableFooter[T]
	nav           h.Node
}

// tablePager turns the pages of a result and draws the control for it.
type tablePager struct {
	pager  *virtual.Paginator
	paging *rx.Signal[bool]
	nav    h.Node
}

func newTablePager[T any](ctx context.Context, o TableOpts[T], size *rx.Signal[string], count rx.Getter[int]) tablePager {
	initSize := o.PageSize
	if o.PageSizeFn != nil {
		initSize = o.PageSizeFn(rx.Untracked())
	}
	if initSize <= 0 && o.PageSizeFn == nil && size == nil {
		return tablePager{nav: h.Fragment()}
	}
	pager := virtual.NewPaginator(ctx, virtual.PaginatorOptions{PageSize: initSize, TotalItems: count})
	paging := rx.New(initSize > 0)
	if o.PageSizeFn != nil {
		rx.WatchSync(ctx, func(t *rx.Track) {
			n := o.PageSizeFn(t)
			rx.Batch(ctx, func() {
				pager.First()
				pager.SetPageSize(n)
				paging.Set(n > 0)
			})
		})
	} else if size != nil {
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
	page := signal(o.Page, 1)
	if o.Page != nil {
		if init := o.Page.Peek(); init > 1 {
			pager.GoTo(init - 1)
		}
		rx.WatchSync(ctx, func(t *rx.Track) {
			p := o.Page.Get(t)
			if p < 1 {
				p = 1
			}
			if pager.Page(rx.Untracked()) != p-1 {
				pager.GoTo(p - 1)
			}
		})
	}
	rx.WatchSync(ctx, func(t *rx.Track) { page.Set(pager.Page(t) + 1) })
	nav := h.If(paging.Get, func(ctx context.Context) h.Node {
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
	return tablePager{pager: pager, paging: paging, nav: nav}
}

// span is the part of total items that the current page shows. The pager counts
// the items itself, and on a server another goroutine can publish data between the
// two counts, so the part stays within total.
func (p tablePager) span(t *rx.Track, total int) (from, to int) {
	if p.pager == nil || !p.paging.Get(t) {
		return 0, total
	}
	from, to = p.pager.SliceRange(t)
	return min(from, total), min(to, total)
}

// tableView shares one filtered and sorted result between the count, the
// paginator and the body. Only the current page needs keyed records.
func tableRowsGetter[T any](o TableOpts[T]) rx.Getter[[]T] {
	if o.RowsFn != nil {
		return o.RowsFn
	}
	return o.Rows.Get
}

func tableView[T any](ctx context.Context, o TableOpts[T], records rx.Getter[[]tableRecord[T]], facets []tableFacet[T], size *rx.Signal[string], order *virtual.TableSort) tableResult[T] {
	rowsGet := tableRowsGetter(o)
	source := rx.NewMemo(ctx, func(t *rx.Track) *tableSnapshot[T] {
		return &tableSnapshot[T]{rows: rowsGet(t)}
	})
	keyed := keyedMatches(ctx, records, o, facets, order)
	matching := rx.NewMemoEqual(ctx, nil, func(t *rx.Track) []T {
		rows := filterTableRows(t, source.Get(t).rows, facets)
		st := order.State(t)
		return view(rows, o.Columns, o.Query.Get(t), st.Column, st.Dir == virtual.SortDesc)
	})
	count := rx.NewMemo(ctx, func(t *rx.Track) int {
		if o.Source == nil {
			return len(matching.Get(t))
		}
		return len(keyed(t))
	})
	page := newTablePager(ctx, o, size, count.Get)
	visible := rx.NewMemoEqual(ctx, nil, func(t *rx.Track) []tableRecord[T] {
		if o.Source != nil {
			all := keyed(t)
			from, to := page.span(t, len(all))
			return all[from:to]
		}
		all := matching.Get(t)
		from, to := page.span(t, len(all))
		all = all[from:to]
		snapshot := source.Get(t)
		out := make([]tableRecord[T], len(all))
		for i, row := range all {
			out[i] = tableRecord[T]{key: o.Key(row), value: row, source: snapshot}
		}
		return out
	})
	offset := func(t *rx.Track) int {
		from, _ := page.span(t, count.Get(t))
		return from
	}
	footer := TableFooter[T]{Scope: o.TotalsScope}
	switch footer.Scope {
	case TotalsPage:
		footer.records = visible.Get
	case TotalsMatched:
		if records != nil {
			footer.records = keyed
		} else {
			footer.values = matching.Get
		}
	default:
		footer.Scope = TotalsAll
		if records != nil {
			footer.records = records
		} else {
			footer.values = rowsGet
		}
	}
	return tableResult[T]{visible: visible.Get, count: count.Get, offset: offset, nav: page.nav, footer: footer}
}

// Reconcile only keys that disappeared from the source. An application can
// supply selection before loading its rows or update both in the same batch.
// Reading the latest selection untracked keeps selection-only edits independent
// of the source scan and never reports maintenance as a user action.
func reconcileTableSelection[T any](ctx context.Context, o TableOpts[T], records rx.Getter[[]tableRecord[T]], nest *tableNest[T]) {
	var previous map[string]bool
	rx.WatchSync(ctx, func(t *rx.Track) {
		current := make(map[string]bool)
		if nest != nil {
			nest.all.Get(t).each(func(r tableRecord[T]) { current[r.key] = true })
		} else if o.Source != nil {
			rows := records(t)
			current = make(map[string]bool, len(rows))
			for _, row := range rows {
				current[row.key] = true
			}
		} else {
			rows := tableRowsGetter(o)(t)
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
