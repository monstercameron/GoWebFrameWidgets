//go:build !js || !wasm

package widgets

import (
	"context"
	"strconv"
	"strings"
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

// The lab offers a status facet even when the user has selected no filter.
// Editing a price must not rematerialize the complete bill history.
func BenchmarkKeyedBillEditWithFacet(b *testing.B) {
	type bill struct {
		id, price int
		status    string
	}
	key := func(v bill) int { return v.id }
	initial := make([]bill, 10000)
	for i := range initial {
		initial[i] = bill{i, i, "paid"}
	}
	list := rx.NewKeyedList(initial, key)
	reads := 0
	dom := testkit.Mount(b, func(ctx context.Context) h.Node {
		return DataTable(withWidgetMessages(ctx), DataTableOpts[bill]{Title: kit.Lit("Bills"), Source: KeyedTableRows(list, key, strconv.Itoa), WindowRows: 12, Overscan: 2,
			Columns: []Column[bill]{
				{ID: "price", Title: kit.Lit("Price"), Value: func(v bill) string { return strconv.Itoa(v.price) }},
				{ID: "status", Title: kit.Lit("Status"), Facet: true, Value: func(v bill) string { reads++; return v.status }},
			},
		})
	})
	if got := len(dom.QueryAll("tbody tr[data-windowed='true']")); got != 14 {
		b.Fatalf("got %d rows, want 14", got)
	}
	reads = 0
	b.ReportAllocs()
	for b.Loop() {
		list.UpdateKey(0, func(v *bill) { v.price++ })
	}
	b.ReportMetric(float64(reads)/float64(b.N), "facet-reads/op")
}

func TestDataTableKeyedEditWithFacet(t *testing.T) {
	type bill struct {
		id, price int
		status    string
	}
	key := func(v bill) int { return v.id }
	initial := make([]bill, 10000)
	for i := range initial {
		initial[i] = bill{i, i, "paid"}
	}
	list := rx.NewKeyedList(initial, key)
	reads := 0
	selected := rx.NewEqual([]string{"0"}, nil)
	facet := rx.New("")
	query := rx.New("")
	shown := rx.New(true)
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return h.If(shown.Get, func(ctx context.Context) h.Node {
			return DataTable(withWidgetMessages(ctx), DataTableOpts[bill]{Title: kit.Lit("Bills"), Source: KeyedTableRows(list, key, strconv.Itoa), WindowRows: 12, Overscan: 2,
				Selection: SelectMultiple, Selected: selected, Query: query, FacetValues: map[string]*rx.Signal[string]{"status": facet},
				Columns: []Column[bill]{
					{ID: "price", Title: kit.Lit("Price"), Value: func(v bill) string { return strconv.Itoa(v.price) }, Sortable: true},
					{ID: "status", Title: kit.Lit("Status"), Facet: true, Value: func(v bill) string { reads++; return v.status }},
				},
			})
		})
	})
	checkEdit := func(amount int) {
		t.Helper()
		reads = 0
		list.UpdateKey(0, func(v *bill) { v.price = amount })
		if reads >= len(initial) {
			t.Fatalf("got %d status reads for one price edit, want a partial scan", reads)
		}
		if got := dom.QueryAll("tbody tr[aria-rowindex]")[0].Text(); got != strconv.Itoa(amount)+"paid" {
			t.Fatalf("got first bill %q, want price %d and paid", got, amount)
		}
	}
	checkEdit(12345)
	facet.Set("paid")
	checkEdit(23456)
	reads = 0
	dom.QueryAll("div[data-windowed='true']")[0].DispatchEventData("scroll", testkit.EventData{ScrollTop: 44000})
	if reads >= len(initial) {
		t.Fatalf("got %d status reads on scroll, want only visible rows", reads)
	}
	list.Prepend(bill{-1, 12, "pending"})
	list.UpdateKey(9999, func(v *bill) { v.status = "pending" })
	facet.Set("pending")
	dom.QueryAll("thead button")[0].Click()
	first := func() string { return dom.QueryAll("tbody tr[aria-rowindex]")[0].Text() }
	if got := first(); got != "12pending" {
		t.Fatalf("got first pending bill %q, want 12pending", got)
	}
	list.UpdateKey(9999, func(v *bill) { v.price = 3 })
	if got := first(); got != "3pending" {
		t.Fatalf("got first pending bill after re-sort %q, want 3pending", got)
	}
	query.Set("12")
	if got := first(); got != "12pending" {
		t.Fatalf("got filtered bill %q, want 12pending", got)
	}
	if _, ok := list.RemoveKey(0); !ok || len(selected.Peek()) != 0 {
		t.Fatalf("got selection %v after removal, want empty", selected.Peek())
	}
	query.Set("")
	list.UpdateKey(-1, func(v *bill) { v.status = "paid" })
	list.UpdateKey(9999, func(v *bill) { v.status = "paid" })
	if facet.Peek() != "" || !strings.Contains(dom.Text(), "Showing 10000 of 10000 rows.") {
		t.Fatalf("got facet %q, want cleared filter and all rows", facet.Peek())
	}
	shown.Set(false)
	reads = 0
	list.UpdateKey(10, func(v *bill) { v.status = "pending" })
	if reads != 0 {
		t.Fatalf("got %d status reads after unmount, want none", reads)
	}
}

func TestTableWindowPageOffsetAndKeyboard(t *testing.T) {
	rows := rx.NewEqual([]int{10, 11, 12, 13, 14, 15}, nil)
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return Table(ctx, TableOpts[int]{Title: kit.Lit("Bills"), Rows: rows, Key: strconv.Itoa, PageSize: 3, WindowRows: 1,
			Columns: []Column[int]{{ID: "bill", Title: kit.Lit("Bill"), Value: strconv.Itoa}}})
	})
	wrap := dom.QueryAll("div[data-windowed='true']")[0]
	check := func(index, value string) {
		t.Helper()
		found := dom.QueryAll("tbody tr[aria-rowindex='" + index + "']")
		if len(found) != 1 || found[0].Text() != value {
			t.Fatalf("got %d matching rows at index %s, want bill %s", len(found), index, value)
		}
	}
	wrap.KeyDown("End")
	check("4", "12")
	dom.QueryAll("nav button")[2].Click()
	check("5", "13")
	wrap.KeyDown("End")
	check("7", "15")
	wrap.KeyDown("ArrowUp")
	check("6", "14")
	rows.Set([]int{9, 10, 11, 12, 13, 14, 15})
	check("7", "14")
}
