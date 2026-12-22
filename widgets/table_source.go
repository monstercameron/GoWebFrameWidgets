package widgets

import (
	"context"
	"slices"
	"strings"

	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/virtual"
)

// TableRowSource provides stable string identities and reactive row readers to
// Table. Keys returned by KeyAt must be unique and stable for each row.
type TableRowSource[T any] interface {
	// Version returns the structural version and subscribes t to row order changes.
	Version(t *rx.Track) uint64
	// Len returns the current row count and subscribes t to structural changes.
	Len(t *rx.Track) int
	// KeyAt returns a stable string key and a reactive reader for one row.
	KeyAt(t *rx.Track, index int) (string, rx.Read[T], bool)
}

type keyedTableSource[K comparable, T any] struct {
	list   *rx.KeyedList[K, T]
	key    func(T) K
	encode func(K) string
}

type keyedTableRead[K comparable, T any] struct {
	list *rx.KeyedList[K, T]
	key  K
}

func (r *keyedTableRead[K, T]) Get(t *rx.Track) T {
	value, _ := r.list.Get(t, r.key)
	return value
}

func (r *keyedTableRead[K, T]) Peek() T {
	value, _ := r.list.Peek(r.key)
	return value
}

// KeyedTableRows adapts a KeyedList for Table without projecting its values to
// a slice. key must match the key function used to create list. encode must be
// injective for the list's keys and return a non-empty, stable string. It
// returns nil when any argument is nil.
func KeyedTableRows[K comparable, T any](list *rx.KeyedList[K, T], key func(T) K, encode func(K) string) TableRowSource[T] {
	if list == nil || key == nil || encode == nil {
		return nil
	}
	return &keyedTableSource[K, T]{list: list, key: key, encode: encode}
}

func (s *keyedTableSource[K, T]) Len(t *rx.Track) int {
	s.list.OrderVersion(t)
	return s.list.Len(t)
}

func (s *keyedTableSource[K, T]) Version(t *rx.Track) uint64 {
	return s.list.OrderVersion(t)
}

func (s *keyedTableSource[K, T]) KeyAt(t *rx.Track, index int) (string, rx.Read[T], bool) {
	s.list.OrderVersion(t)
	item, ok := s.list.PeekAt(index)
	if !ok {
		return "", nil, false
	}
	k := s.key(item)
	id := s.encode(k)
	if id == "" {
		return "", nil, false
	}
	read := &keyedTableRead[K, T]{list: s.list, key: k}
	return id, read, true
}

func keyedTableRowsSnapshot[T any](t *rx.Track, source TableRowSource[T]) []tableRecord[T] {
	if source == nil {
		return nil
	}
	n := source.Len(t)
	rows := make([]tableRecord[T], 0, n)
	seen := make(map[string]bool, n)
	for i := 0; i < n; i++ {
		key, read, ok := source.KeyAt(t, i)
		if !ok || seen[key] {
			continue
		}
		seen[key] = true
		rows = append(rows, tableRecord[T]{key: key, read: read})
	}
	return rows
}

func tableRecordValue[T any](row tableRecord[T], t *rx.Track) T {
	if row.read != nil {
		return row.read.Get(t)
	}
	return row.value
}

// tableRecords caches structural reads independently of edits. Count, selection,
// facet choices and the visible window share the same row identities.
func tableRecords[T any](ctx context.Context, source TableRowSource[T]) rx.Getter[[]tableRecord[T]] {
	if source == nil {
		return nil
	}
	return rx.NewMemoEqual(ctx, nil, func(t *rx.Track) []tableRecord[T] {
		source.Version(t)
		return keyedTableRowsSnapshot(t, source)
	}).Get
}

// tableBlocks bounds the number of row subscriptions per computation. A
// single edit rechecks one block, and an unchanged projection stops there.
// Structural changes dispose the previous blocks and their subscriptions.
func tableBlocks[T, V any](ctx context.Context, records rx.Getter[[]T], equal func(V, V) bool, project func(*rx.Track, []T) V) rx.Getter[[]*rx.Memo[V]] {
	const blockSize = 64
	return rx.NewMemoEqual(ctx, nil, func(t *rx.Track) []*rx.Memo[V] {
		rows := records(t)
		owner := rx.NewChildOwner(t.Owner())
		t.OnCleanup(owner.Dispose)
		scope := rx.WithOwner(ctx, owner)
		blocks := make([]*rx.Memo[V], 0, (len(rows)+blockSize-1)/blockSize)
		for part := range slices.Chunk(rows, blockSize) {
			blocks = append(blocks, rx.NewMemoEqual(scope, equal, func(t *rx.Track) V { return project(t, part) }))
		}
		return blocks
	}).Get
}

type tableCriteria[T any] struct {
	matches func(T) bool
	compare func(T, T) int
}

// tableCompare orders rows by the column named sortBy, and is nil when there is
// no such column.
func tableCompare[T any](columns []Column[T], sortBy string, descending bool) func(a, b T) int {
	at := slices.IndexFunc(columns, func(c Column[T]) bool { return sortBy != "" && c.ID == sortBy })
	if at < 0 {
		return nil
	}
	c := columns[at]
	return func(a, b T) int {
		if descending {
			a, b = b, a
		}
		if c.Less != nil {
			return c.Less(a, b)
		}
		if c.Value != nil {
			return compareText(c.Value(a), c.Value(b))
		}
		return 0
	}
}

// keyedMatches tracks only the columns that affect membership and ordering.
// Cells always read their live row, even when the result order is unchanged.
func keyedMatches[T any](ctx context.Context, records rx.Getter[[]tableRecord[T]], o TableOpts[T], facets []tableFacet[T], order *virtual.TableSort) rx.Getter[[]tableRecord[T]] {
	if records == nil {
		return nil
	}
	criteria := rx.NewMemo(ctx, func(t *rx.Track) *tableCriteria[T] {
		query := strings.ToLower(strings.TrimSpace(o.Query.Get(t)))
		sort := order.State(t)
		var filters []func(T) bool
		for _, f := range facets {
			if want := f.current.Get(t); want != "" {
				filters = append(filters, func(v T) bool { return f.value(v) == want })
			}
		}
		if len(filters) == 0 && query == "" && sort.Column == "" {
			return nil
		}
		result := &tableCriteria[T]{matches: func(v T) bool {
			for _, keep := range filters {
				if !keep(v) {
					return false
				}
			}
			if query == "" {
				return true
			}
			for _, c := range o.Columns {
				if c.Value != nil && strings.Contains(strings.ToLower(c.Value(v)), query) {
					return true
				}
			}
			return false
		}}
		result.compare = tableCompare(o.Columns, sort.Column, sort.Dir == virtual.SortDesc)
		return result
	})
	type projection struct {
		by   *tableCriteria[T]
		rows []tableRecord[T]
	}
	same := func(a, b projection) bool {
		if a.by != b.by || len(a.rows) != len(b.rows) {
			return false
		}
		for i, row := range a.rows {
			other := b.rows[i]
			if row.key != other.key || a.by.compare != nil && a.by.compare(row.value, other.value) != 0 {
				return false
			}
		}
		return true
	}
	blocks := tableBlocks(ctx, records, same, func(t *rx.Track, rows []tableRecord[T]) projection {
		by := criteria.Get(t)
		if by == nil {
			return projection{}
		}
		result := projection{by: by, rows: make([]tableRecord[T], 0, len(rows))}
		for _, row := range rows {
			row.value = row.read.Get(t)
			if by.matches(row.value) {
				result.rows = append(result.rows, row)
			}
		}
		return result
	})
	return rx.NewMemoEqual(ctx, nil, func(t *rx.Track) []tableRecord[T] {
		by := criteria.Get(t)
		if by == nil {
			return records(t)
		}
		parts := blocks(t)
		n := 0
		for _, part := range parts {
			n += len(part.Get(t).rows)
		}
		out := make([]tableRecord[T], 0, n)
		for _, part := range parts {
			out = append(out, part.Peek().rows...)
		}
		if by.compare != nil {
			slices.SortStableFunc(out, func(a, b tableRecord[T]) int { return by.compare(a.value, b.value) })
		}
		return out
	}).Get
}
