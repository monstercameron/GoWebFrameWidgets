//go:build !js || !wasm

package widgets

import (
	"context"
	"strconv"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/testkit"

	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

func TestTableUsesKeyedRowsAndPrunesRemovedSelection(t *testing.T) {
	type bill struct {
		id    int
		label string
		price int
	}
	key := func(b bill) int { return b.id }
	rows := rx.NewKeyedListEqual([]bill{{1, "A", 100}, {2, "B", 200}}, key, nil)
	selected := sliceSignal[string](nil)
	selected.Set([]string{"2"})
	cellMounts := 0
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return Table(ctx, TableOpts[bill]{
			Title: kit.Lit("Bills"), Source: KeyedTableRows(rows, key, strconv.Itoa),
			Searchable: true, Selection: SelectMultiple, Selected: selected,
			Columns: []Column[bill]{{ID: "label", Title: kit.Lit("Bill"), Value: func(b bill) string { return b.label }, Sortable: true},
				{ID: "price", Title: kit.Lit("Price"), Cell: func(ctx context.Context, b bill) h.Node {
					cellMounts++
					return h.Span(h.T(strconv.Itoa(b.price)))
				}}},
		})
	})
	first := dom.QueryAll("tbody tr")[0]
	if got := first.Text(); got != "A100" {
		t.Fatalf("got initial row %q, want A100", got)
	}
	if !rows.UpdateKey(1, func(b *bill) { b.price = 125 }) {
		t.Fatal("got missing bill 1, want keyed update to succeed")
	}
	if got := first.Text(); got != "A125" {
		t.Fatalf("got updated row %q, want A125", got)
	}
	if got := cellMounts; got != 3 {
		t.Fatalf("got %d custom cell mounts, want the changed keyed cell alone to remount", got)
	}
	rows.Append(bill{3, "C", 300})
	if got := len(dom.QueryAll("tbody tr")); got != 3 {
		t.Fatalf("got %d rows after insert, want 3", got)
	}
	dom.QueryAll("thead button")[0].Click()
	dom.ByLabel("Search").Input("C")
	if got := len(dom.QueryAll("tbody tr")); got != 1 || dom.QueryAll("tbody tr")[0].Text() != "C300" {
		t.Fatalf("got %d filtered rows, want only C after sort and search", got)
	}
	if _, ok := rows.RemoveKey(2); !ok {
		t.Fatal("got missing bill 2, want selected row removal")
	}
	if got := selected.Peek(); len(got) != 0 {
		t.Fatalf("got selection %v, want removed key pruned", got)
	}
}

func TestTableWindowBoundsMountedRowsAndKeepsLogicalIndexes(t *testing.T) {
	rows := make([]int, 100)
	for i := range rows {
		rows[i] = i
	}
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return Table(ctx, TableOpts[int]{
			Title: kit.Lit("Bills"), Rows: rx.NewEqual(rows, nil), Key: strconv.Itoa,
			WindowRows: 5, Overscan: 2,
			Columns: []Column[int]{{ID: "bill", Title: kit.Lit("Bill"), Value: strconv.Itoa}},
		})
	})
	if got := len(dom.QueryAll("tbody tr[data-windowed='true']")); got != 7 {
		t.Fatalf("got %d mounted rows, want 5 visible and 2 overscan", got)
	}
	if got, _ := dom.QueryAll("tbody tr[data-windowed='true']")[0].Attr("aria-rowindex"); got != "2" {
		t.Fatalf("got first logical row index %q, want 2 after the heading", got)
	}
	if got, _ := dom.QueryAll("table")[0].Attr("aria-rowcount"); got != "101" {
		t.Fatalf("got logical row count %q, want header plus 100 rows", got)
	}
}

func TestTableWindowEndKeyMountsAndFocusesLastRow(t *testing.T) {
	rows := make([]int, 100)
	for i := range rows {
		rows[i] = i
	}
	key := func(n int) int { return n }
	items := rx.NewKeyedListEqual(rows, key, nil)
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return Table(ctx, TableOpts[int]{
			Title: kit.Lit("Bills"), Source: KeyedTableRows(items, key, strconv.Itoa),
			WindowRows: 5, Overscan: 1,
			Columns: []Column[int]{{ID: "bill", Title: kit.Lit("Bill"), Value: strconv.Itoa}},
		})
	})
	dom.QueryAll("div[data-windowed='true']")[0].KeyDown("End")
	lastRows := dom.QueryAll("tbody tr[aria-rowindex='101']")
	if len(lastRows) == 0 {
		t.Fatal("got no last logical row, want End to mount row 100")
	}
	if got := lastRows[0].Text(); got != "99" {
		t.Fatalf("got last row %q, want 99", got)
	}
	items.Prepend(-1)
	lastRows = dom.QueryAll("tbody tr[aria-rowindex='102']")
	if len(lastRows) == 0 || lastRows[0].Text() != "99" {
		t.Fatalf("got no anchored bill 99 after insert; want the focused row preserved at logical index 102")
	}
}

func BenchmarkTableWindowedMount(b *testing.B) {
	rows := make([]int, 10000)
	for i := range rows {
		rows[i] = i
	}
	b.ReportAllocs()
	for b.Loop() {
		dom := testkit.Mount(b, func(ctx context.Context) h.Node {
			return Table(ctx, TableOpts[int]{
				Title: kit.Lit("Bills"), Rows: rx.NewEqual(rows, nil), Key: strconv.Itoa,
				WindowRows: 12, Overscan: 3,
				Columns: []Column[int]{{ID: "bill", Title: kit.Lit("Bill"), Value: strconv.Itoa}},
			})
		})
		if got := len(dom.QueryAll("tbody tr[data-windowed='true']")); got != 15 {
			b.Fatalf("got %d mounted rows, want 15", got)
		}
	}
}

func BenchmarkTableKeyedWindowUpdate(b *testing.B) {
	type bill struct {
		id    int
		price int
	}
	key := func(row bill) int { return row.id }
	items := make([]bill, 10000)
	for i := range items {
		items[i] = bill{id: i, price: i}
	}
	list := rx.NewKeyedListEqual(items, key, nil)
	reads := 0
	dom := testkit.Mount(b, func(ctx context.Context) h.Node {
		return Table(ctx, TableOpts[bill]{
			Title: kit.Lit("Bills"), Source: KeyedTableRows(list, key, strconv.Itoa), WindowRows: 12, Overscan: 3,
			Columns: []Column[bill]{{ID: "price", Title: kit.Lit("Price"), Value: func(row bill) string {
				reads++
				return strconv.Itoa(row.price)
			}}},
		})
	})
	if got := len(dom.QueryAll("tbody tr[data-windowed='true']")); got != 15 {
		b.Fatalf("got %d mounted rows, want 15", got)
	}
	reads = 0
	b.ReportAllocs()
	for b.Loop() {
		if !list.UpdateKey(0, func(row *bill) { row.price++ }) {
			b.Fatal("got missing bill 0, want keyed update")
		}
	}
	b.ReportMetric(float64(reads)/float64(b.N), "cell-reads/op")
}
