//go:build !js || !wasm

package widgets

import (
	"context"
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/testkit"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

func TestResizeColumnClampsAndReturnsDetachedWidths(t *testing.T) {
	widths := rx.NewEqual(map[string]ColumnWidth{"name": ColumnWidthStandard, "state": ColumnWidthCompact}, func(a, b map[string]ColumnWidth) bool { return maps.Equal(a, b) })
	var notified map[string]ColumnWidth
	ResizeColumn(widths, "name", 1, func(next map[string]ColumnWidth) { notified = next })
	if got := widths.Peek()["name"]; got != ColumnWidthWide {
		t.Fatalf("width after widening = %q, want %q", got, ColumnWidthWide)
	}
	notified["name"] = ColumnWidthCompact
	if got := widths.Peek()["name"]; got != ColumnWidthWide {
		t.Fatalf("controlled width = %q after callback mutation, want %q", got, ColumnWidthWide)
	}
	ResizeColumn(widths, "name", 1, nil)
	if got := widths.Peek()["name"]; got != ColumnWidthWide {
		t.Fatalf("width at upper bound = %q, want %q", got, ColumnWidthWide)
	}
	ResizeColumn(widths, "missing", -1, nil)
	if got := len(widths.Peek()); got != 2 {
		t.Fatalf("width entries after unknown ID = %d, want 2", got)
	}
}

func TestTableControlledWidthsFooterSortAndBusy(t *testing.T) {
	type row struct{ name string }
	widths := rx.NewEqual(map[string]ColumnWidth{"name": ColumnWidthStandard}, func(a, b map[string]ColumnWidth) bool { return maps.Equal(a, b) })
	sort := rx.New(TableSortState{})
	busy := rx.New(false)
	var notified map[string]ColumnWidth
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return Table(ctx, TableOpts[row]{
			Title: kit.Lit("Rows"), Rows: rx.NewEqual([]row{{"Alpha"}}, nil), Key: func(r row) string { return r.name },
			Columns: []Column[row]{{ID: "name", Title: kit.Lit("Name"), Value: func(r row) string { return r.name }, Sortable: true,
				Width: ColumnWidthStandard, FooterCell: func(context.Context, TableFooter[row]) h.Node { return h.T("Matched total") }}},
			Widths: widths, Sort: sort, Busy: busy.Get, TotalsScope: TotalsMatched,
			OnWidthsChange: func(next map[string]ColumnWidth) { notified = next },
		})
	})
	if got, _ := dom.QueryAll("thead th")[0].Attr("data-column-width"); got != string(ColumnWidthStandard) {
		t.Fatalf("header width = %q, want %q", got, ColumnWidthStandard)
	}
	if got, _ := dom.QueryAll("tbody td")[0].Attr("data-column-width"); got != string(ColumnWidthStandard) {
		t.Fatalf("cell width = %q, want %q", got, ColumnWidthStandard)
	}
	if got := dom.Text(); got != "RowsName↕AlphaMatched total" {
		t.Fatalf("table text = %q, want footer aligned after the body", got)
	}
	separator := dom.QueryAll("[role=separator]")[0]
	separator.KeyDown("ArrowRight")
	if got := widths.Peek()["name"]; got != ColumnWidthWide || notified["name"] != ColumnWidthWide {
		t.Fatalf("width and callback = %q, %q, want wide", got, notified["name"])
	}
	if got, _ := separator.Attr("aria-valuenow"); got != "3" {
		t.Fatalf("resize value = %q, want 3", got)
	}
	busy.Set(true)
	if got, _ := dom.QueryAll("table")[0].Attr("aria-busy"); got != "true" {
		t.Fatalf("aria-busy = %q, want true", got)
	}
	button := dom.QueryAll("thead button")[0]
	if _, ok := button.Attr("disabled"); !ok {
		t.Fatal("sort button is enabled while the table is busy")
	}
}

func TestDataTableControlledSearchAndFacetSignals(t *testing.T) {
	type row struct{ name, state string }
	rows := rx.NewEqual([]row{{"Alpha", "OK"}, {"Beta", "High"}, {"Gamma", "OK"}}, nil)
	query := rx.New("a")
	nameFacet, stateFacet := rx.New("Alpha"), rx.New("OK")
	selected := rx.NewEqual([]string{"beta"}, func(a, b []string) bool { return slices.Equal(a, b) })
	var searchCalls, filterCalls int
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return DataTable(ctx, DataTableOpts[row]{
			Title: kit.Lit("Readings"), Rows: rows, Query: query, Searchable: true,
			Key: func(r row) string { return r.name }, Selection: SelectMultiple, Selected: selected,
			FacetValues: map[string]*rx.Signal[string]{"name": nameFacet, "state": stateFacet},
			Columns: []Column[row]{
				{ID: "name", Title: kit.Lit("Name"), Value: func(r row) string { return r.name }, Facet: true},
				{ID: "state", Title: kit.Lit("State"), Value: func(r row) string { return r.state }, Facet: true},
			},
			OnSearch: func(string) { searchCalls++ }, OnFilter: func(string, string) { filterCalls++ },
		})
	})
	if got := dom.Text(); !strings.Contains(got, "Showing 1 of 3 rows.") {
		t.Fatalf("initial counts = %q, want one row from controlled query and facets", got)
	}
	dom.ByLabel("Search").Input("")
	if query.Peek() != "" || nameFacet.Peek() != "Alpha" || stateFacet.Peek() != "OK" || searchCalls != 1 {
		t.Fatalf("search/facets/callbacks = %q %q %q %d, want empty search, retained facets and one callback", query.Peek(), nameFacet.Peek(), stateFacet.Peek(), searchCalls)
	}
	rows.Set([]row{{"Beta", "High"}, {"Gamma", "OK"}})
	if nameFacet.Peek() != "" || stateFacet.Peek() != "OK" || filterCalls != 0 {
		t.Fatalf("facets/callbacks after source removal = %q %q %d, want name cleared, state retained and no user callback", nameFacet.Peek(), stateFacet.Peek(), filterCalls)
	}
	if !slices.Equal(selected.Peek(), []string{"beta"}) || !strings.Contains(dom.Text(), "Showing 1 of 2 rows.") {
		t.Fatalf("selection/count = %v / %q, want beta retained and one of two rows", selected.Peek(), dom.Text())
	}
}

func TestResetColumnWidthsUsesDeclaredWidths(t *testing.T) {
	widths := rx.NewEqual(map[string]ColumnWidth{"old": ColumnWidthWide}, func(a, b map[string]ColumnWidth) bool { return maps.Equal(a, b) })
	columns := []Column[int]{{ID: "name", Width: ColumnWidthCompact}, {ID: "value"}}
	var notified map[string]ColumnWidth
	ResetColumnWidths(widths, columns, func(next map[string]ColumnWidth) { notified = next })
	want := map[string]ColumnWidth{"name": ColumnWidthCompact}
	if got := widths.Peek(); len(got) != 1 || got["name"] != want["name"] {
		t.Fatalf("reset widths = %v, want %v", got, want)
	}
	if len(notified) != 1 || notified["name"] != want["name"] {
		t.Fatalf("reset notification = %v, want %v", notified, want)
	}
}

func TestTableResizeRespectsColumnBounds(t *testing.T) {
	widths := rx.NewEqual(map[string]ColumnWidth{"a": ColumnWidthWide}, maps.Equal[map[string]ColumnWidth, map[string]ColumnWidth])
	changes := 0
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return Table(withWidgetMessages(ctx), TableOpts[string]{Title: kit.Lit("Names"), Widths: widths, Rows: rx.NewEqual([]string{"Ann"}, nil), Key: func(s string) string { return s },
			Columns: []Column[string]{{ID: "a", Title: kit.Lit("Name"), Width: ColumnWidthCompact, MaxWidth: ColumnWidthStandard, Value: func(s string) string { return s }},
				{ID: "b", Title: kit.Lit("Team"), MinWidth: ColumnWidthStandard, Width: ColumnWidthWide}},
			OnWidthsChange: func(map[string]ColumnWidth) { changes++ }})
	})
	handles := dom.QueryAll("[role=separator]")
	for _, attr := range []string{"aria-valuemax", "aria-valuenow"} {
		if got, _ := handles[0].Attr(attr); got != "2" {
			t.Fatalf("got %s %q, want 2", attr, got)
		}
	}
	if got, _ := dom.QueryAll("tbody td")[0].Attr("data-column-width"); got != "standard" {
		t.Fatalf("got width %q, want standard", got)
	}
	if got, _ := handles[1].Attr("aria-valuemin"); got != "2" {
		t.Fatalf("got minimum %q, want 2", got)
	}
	handles[0].KeyDown("ArrowRight")
	handles[1].KeyDown("ArrowLeft")
	handles[1].KeyDown("ArrowLeft")
	if changes != 1 || widths.Peek()["b"] != ColumnWidthStandard {
		t.Fatalf("got %d changes and %v, want one change to standard", changes, widths.Peek())
	}
	handles[0].KeyDown("Home")
	if widths.Peek()["a"] != ColumnWidthCompact {
		t.Fatalf("got reset width %q, want compact", widths.Peek()["a"])
	}
}
