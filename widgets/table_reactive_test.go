//go:build !js || !wasm

package widgets

import (
	"context"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/testkit"

	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

func TestTableUpdatesKeyedRowsInPlace(t *testing.T) {
	type entry struct {
		id, name string
		details  []string
	}
	rows := rx.NewEqual([]entry{{"a", "Alpha", []string{"old"}}, {"b", "Beta", []string{"two"}}}, nil)
	var calls []string
	var mounts int
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return Table(ctx, TableOpts[entry]{
			Title: kit.Lit("Entries"), Rows: rows, Key: func(e entry) string { return e.id },
			Selection: SelectMultiple, Striped: true,
			Columns: []Column[entry]{
				{ID: "name", Title: kit.Lit("Name"), Value: func(e entry) string { return e.name }, Sortable: true},
				{ID: "code", Title: kit.Lit("Code"), Value: func(e entry) string { return e.name }, Look: LookCode},
				{ID: "detail", Title: kit.Lit("Detail"), Cell: func(ctx context.Context, e entry) h.Node {
					mounts++
					return h.Span(h.T(e.details[0]))
				}},
			},
			OnRowClick: func(e entry) { calls = append(calls, e.name+" "+e.details[0]) },
		})
	})
	// Retain the original element handles. A replacement row can have the
	// correct text while still losing focus and leaving these handles stale.
	row := dom.QueryAll("tbody tr")[0]
	check := dom.QueryAll("tbody input")[0]
	rows.Set([]entry{{"a", "Zulu", []string{"new"}}, rows.Peek()[1]})
	if got := row.Text(); got != "ZuluZulunew" {
		t.Fatalf("got row %q, want updated text, code and custom cell", got)
	}
	if got, _ := check.Attr("aria-label"); got != "Select Zulu" {
		t.Fatalf("got row label %q, want Select Zulu", got)
	}
	row.Click()
	rows.Set([]entry{{"a", "Zulu", []string{"hidden"}}, rows.Peek()[1]})
	if got := row.Text(); got != "ZuluZuluhidden" {
		t.Fatalf("got row %q, want updated custom cell with unchanged values", got)
	}
	before := mounts
	check.Click()
	check.KeyDown("Enter")
	dom.QueryAll("thead button")[0].Click()
	if mounts != before {
		t.Errorf("got %d cell mounts after selection and sorting, want %d", mounts, before)
	}
	if got := dom.QueryAll("tbody tr")[1].Text(); got != row.Text() || !check.Checked() {
		t.Fatalf("got row %q, checked %v, want retained checked row after sorting", got, check.Checked())
	}
	row.KeyDown("Enter")
	row.Click()
	if want := []string{"Zulu new", "Zulu hidden", "Zulu hidden"}; !slices.Equal(calls, want) {
		t.Errorf("got row activations %v, want %v", calls, want)
	}
}

func TestDataTableDisabledAndBulkActions(t *testing.T) {
	disabled, child := rx.New(false), rx.New(false)
	selected := sliceSignal[string](nil)
	var calls []string
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return DataTable(ctx, DataTableOpts[string]{
			Common: kit.Common{Disabled: disabled.Get},
			Title:  kit.Lit("Names"), Rows: rx.NewEqual([]string{"b", "a", "c"}, nil),
			Key: func(s string) string { return s }, Selection: SelectMultiple, Selected: selected, PageSize: 2,
			Columns:    []Column[string]{{ID: "name", Title: kit.Lit("Name"), Value: func(s string) string { return s }, Sortable: true}},
			Actions:    []Action{{ID: "apply", Label: kit.Lit("Apply"), Disabled: child.Get, OnClick: func() { calls = append(calls, "action") }}},
			OnSelect:   func([]string) { calls = append(calls, "selection") },
			OnRowClick: func(string) { calls = append(calls, "row") },
			OnSort:     func(string, bool) { calls = append(calls, "sort") },
			OnPage:     func(int) { calls = append(calls, "page") },
			OnAction:   func(id string, keys []string) { calls = append(calls, id+" "+strings.Join(keys, ",")) },
		})
	})
	action := dom.ByRole("button", "Apply")
	action.Click()
	selected.Set([]string{"a"})
	child.Set(true)
	action.Click()
	disabled.Set(true)
	child.Set(false)
	row := dom.QueryAll("tbody tr")[0]
	if got, _ := row.Attr("tabindex"); got != "-1" {
		t.Errorf("got disabled row tabindex %q, want -1", got)
	}
	row.Click()
	row.KeyDown("Enter")
	for _, selector := range []string{"thead button", "thead input", "tbody input", "nav button"} {
		controls := dom.QueryAll(selector)
		if len(controls) == 0 {
			t.Fatalf("got no %s controls, want at least one", selector)
		}
		for _, el := range controls {
			if _, ok := el.Attr("disabled"); !ok {
				t.Errorf("got enabled %s, want disabled", selector)
			}
			el.Click()
		}
	}
	action.Click()
	if got := selected.Peek(); !slices.Equal(got, []string{"a"}) || len(calls) != 0 {
		t.Fatalf("got selection %v, calls %v, want [a] and no calls", got, calls)
	}
	disabled.Set(false)
	action.Click()
	row.KeyDown("Enter")
	dom.QueryAll("thead button")[0].Click()
	dom.ByRole("button", "Next page").Click()
	if want := []string{"action", "apply a", "row", "sort", "page"}; !slices.Equal(calls, want) {
		t.Errorf("got calls %v, want %v", calls, want)
	}
}

func TestDataTableReconcilesOnlyRemovedSourceKeys(t *testing.T) {
	rows := rx.NewEqual([]gauge{{"a", "low"}, {"b", "high"}, {"c", "low"}}, nil)
	selected := sliceSignal[string](nil)
	var owner context.Context
	var events int
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		owner = ctx
		return DataTable(ctx, DataTableOpts[gauge]{
			Title: kit.Lit("Gauges"), Rows: rows, Key: func(g gauge) string { return g.Name },
			Selection: SelectMultiple, Selected: selected, Searchable: true, PageSize: 1, PageSizes: []int{1, 2},
			Columns: []Column[gauge]{
				{ID: "name", Title: kit.Lit("Name"), Value: func(g gauge) string { return g.Name }},
				{ID: "state", Title: kit.Lit("State"), Value: func(g gauge) string { return g.State }, Facet: true},
			},
			OnSelect: func([]string) { events++ }, OnFilter: func(string, string) { events++ },
		})
	})
	all := dom.QueryAll("thead input")[0]
	all.Click()
	dom.ByRole("button", "Next page").Click()
	if all.Checked() {
		t.Fatal("got checked header, want unchecked on next page")
	}
	all.Click()
	dom.ByLabel("State").Change("high")
	dom.ByLabel("Rows per page").Change("0")
	dom.ByLabel("Search").Input("b")
	if got := selected.Peek(); !slices.Equal(got, []string{"a", "b"}) || !all.Checked() {
		t.Fatalf("got selection %v, header %v, want [a b] and checked", got, all.Checked())
	}
	all.Click()
	if got := selected.Peek(); !slices.Equal(got, []string{"a"}) {
		t.Fatalf("got selection %v, want only hidden a", got)
	}
	dom.ByLabel("Search").Input("")
	before := events
	rx.Batch(owner, func() {
		rows.Set([]gauge{{"a", "low"}, {"c", "low"}})
		selected.Set([]string{"c", "b", "pending"})
	})
	if got := selected.Peek(); !slices.Equal(got, []string{"c", "pending"}) {
		t.Errorf("got selection %v, want external edits preserved except removed b", got)
	}
	if got := dom.ByLabel("State").Value(); got != "" || !strings.Contains(dom.Text(), "Showing 2 of 2 rows.") {
		t.Errorf("got filter %q, text %q, want cleared filter and both rows", got, dom.Text())
	}
	checks := dom.QueryAll("tbody input")
	if len(checks) != 2 || checks[0].Checked() || !checks[1].Checked() || all.Checked() {
		t.Fatal("want only c checked after the external update")
	}
	if events != before {
		t.Errorf("got %d events after reconciliation, want %d", events, before)
	}
}

func TestTableSelectionFollowsExternalOverride(t *testing.T) {
	rows := rx.NewEqual([]string{"a", "b"}, nil)
	selected := sliceSignal[string](nil)
	var events int
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return Table(ctx, TableOpts[string]{
			Title: kit.Lit("Names"), Rows: rows, Key: func(s string) string { return s },
			Columns:   []Column[string]{{ID: "name", Title: kit.Lit("Name"), Value: func(s string) string { return s }}},
			Selection: SelectMultiple, Selected: selected,
			OnSelect: func(keys []string) {
				events++
				selected.Set([]string{"b"})
			},
		})
	})
	checks := dom.QueryAll("tbody input")
	checks[0].Click()
	if checks[0].Checked() || !checks[1].Checked() || !slices.Equal(selected.Peek(), []string{"b"}) {
		t.Fatalf("got selection %v, want callback override [b] reflected by both checkboxes", selected.Peek())
	}
	rows.Set(nil)
	all := dom.QueryAll("thead input")[0]
	if _, disabled := all.Attr("disabled"); !disabled || all.Checked() || len(selected.Peek()) != 0 || events != 1 {
		t.Errorf("got disabled %v, checked %v, selection %v, events %d, want disabled, unchecked, empty and 1", disabled, all.Checked(), selected.Peek(), events)
	}
}

func TestTableBoundRadioSelection(t *testing.T) {
	selected := sliceSignal[string](nil)
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return Table(ctx, TableOpts[string]{
			Title: kit.Lit("Names"), Rows: rx.NewEqual([]string{"a", "b"}, nil), Key: func(s string) string { return s },
			Columns:   []Column[string]{{ID: "name", Title: kit.Lit("Name"), Value: func(s string) string { return s }}},
			Selection: SelectSingle, Selected: selected,
		})
	})
	radios := dom.QueryAll("tbody input")
	radios[0].Click()
	radios[1].Click()
	if radios[0].Checked() || !radios[1].Checked() || !slices.Equal(selected.Peek(), []string{"b"}) {
		t.Fatal("want only b selected after switching radios")
	}
	selected.Set(nil)
	if radios[1].Checked() {
		t.Fatal("want unchecked radio after external clear")
	}
}

func mountSortedTable(t testing.TB, n int, comparisons, reads *int) *testkit.TestDOM {
	t.Helper()
	rows := make([]string, n)
	for i := range rows {
		rows[i] = strconv.Itoa(n - i)
	}
	return testkit.Mount(t, func(ctx context.Context) h.Node {
		return DataTable(ctx, DataTableOpts[string]{
			Title: kit.Lit("Names"), Rows: rx.NewEqual(rows, nil), Key: func(s string) string { return s },
			Selection: SelectMultiple, PageSize: 20, PageSizes: []int{20, 50}, SortBy: "name", Searchable: true,
			Columns: []Column[string]{{ID: "name", Title: kit.Lit("Name"), Sortable: true,
				Value: func(s string) string { *reads++; return s },
				Less:  func(a, b string) int { *comparisons++; return strings.Compare(a, b) }}},
		})
	})
}

func TestDataTableCachesViewAcrossSelectionAndPages(t *testing.T) {
	var comparisons, reads int
	dom := mountSortedTable(t, 1000, &comparisons, &reads)
	dom.ByLabel("Search").Input("1")
	if comparisons == 0 || reads < 1000 {
		t.Fatalf("got %d comparisons, %d reads, want sorted search", comparisons, reads)
	}
	comparisons, reads = 0, 0
	dom.QueryAll("tbody input")[0].Click()
	dom.QueryAll("thead input")[0].Click()
	if comparisons != 0 || reads != 0 {
		t.Errorf("got %d comparisons, %d reads on selection, want none", comparisons, reads)
	}
	dom.ByRole("button", "Next page").Click()
	dom.ByLabel("Rows per page").Change("50")
	if comparisons != 0 || len(dom.QueryAll("tbody tr")) != 50 {
		t.Errorf("got %d comparisons, %d rows after paging and resizing, want 0 and 50", comparisons, len(dom.QueryAll("tbody tr")))
	}
}
