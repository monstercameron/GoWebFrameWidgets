package widgets

import "github.com/monstercameron/GoWebFrameWerks/rx"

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
