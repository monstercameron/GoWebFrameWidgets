package widgets

import (
	"context"
	"iter"
	"slices"

	"github.com/monstercameron/GoWebFrameWerks/rx"
)

// TableFooter exposes the live rows selected by TableOpts.TotalsScope.
// Scrolling a window never changes the set of rows in a footer.
type TableFooter[T any] struct {
	Scope   TotalsScope
	values  rx.Getter[[]T]
	records rx.Getter[[]tableRecord[T]]
}

// Rows iterates the original source, filtered result or current page.
// Consume the iterator during the current reactive read. An empty footer
// yields no rows. Keyed values are read only as the caller visits them.
func (f TableFooter[T]) Rows(t *rx.Track) iter.Seq[T] {
	if f.values != nil {
		return slices.Values(f.values(t))
	}
	return func(yield func(T) bool) {
		if f.records == nil {
			return
		}
		for _, row := range f.records(t) {
			if !yield(tableRecordValue(row, t)) {
				return
			}
		}
	}
}

// SumColumn returns a reactive sum for a footer. For keyed data it caches
// partial sums so an edit does not revisit every unrelated row. Use integer
// minor units for money and choose a type that can represent the full sum.
func SumColumn[T any, N ~int | ~int32 | ~int64 | ~uint | ~uint32 | ~uint64 | ~float32 | ~float64](ctx context.Context, footer TableFooter[T], value func(T) N) rx.Getter[N] {
	if value == nil {
		return func(*rx.Track) N { return 0 }
	}
	if footer.records == nil {
		return rx.NewMemo(ctx, func(t *rx.Track) N {
			var sum N
			for v := range footer.Rows(t) {
				sum += value(v)
			}
			return sum
		}).Get
	}
	blocks := tableBlocks(ctx, footer.records, func(a, b N) bool { return a == b }, func(t *rx.Track, rows []tableRecord[T]) N {
		var sum N
		for _, row := range rows {
			sum += value(tableRecordValue(row, t))
		}
		return sum
	})
	return rx.NewMemo(ctx, func(t *rx.Track) N {
		var sum N
		for _, block := range blocks(t) {
			sum += block.Get(t)
		}
		return sum
	}).Get
}
