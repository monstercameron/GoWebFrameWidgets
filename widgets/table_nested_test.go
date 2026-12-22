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

type spend struct {
	ID, Name, State string
	Amount          int
	Parts           []spend
}

func spendParts(s spend) []spend { return s.Parts }
func spendKey(s spend) string    { return s.ID }

func spending() []spend {
	return []spend{
		{ID: "food", Name: "Food", State: "OK", Amount: 800, Parts: []spend{
			{ID: "out", Name: "Eating out", State: "High", Amount: 500},
			{ID: "shop", Name: "Groceries", State: "OK", Amount: 300, Parts: []spend{{ID: "farm", Name: "Farm shop", State: "OK", Amount: 100}}},
		}},
		{ID: "rent", Name: "Rent", State: "OK", Amount: 900},
		{ID: "move", Name: "Getting around", State: "OK", Amount: 700, Parts: []spend{
			{ID: "fuel", Name: "Fuel", State: "OK", Amount: 450}, {ID: "fix", Name: "Repairs", State: "High", Amount: 250},
		}},
	}
}

func spendRows(rows []spend) *rx.Signal[[]spend] {
	return rx.NewEqual(rows, func(a, b []spend) bool { return false })
}

func spendColumns() []Column[spend] {
	return []Column[spend]{
		{ID: "name", Title: kit.Lit("Category"), Value: func(s spend) string { return s.Name }, Sortable: true},
		{ID: "amount", Title: kit.Lit("Amount"), Value: func(s spend) string { return strconv.Itoa(s.Amount) }, Sortable: true, Numeric: true},
		{ID: "state", Title: kit.Lit("State"), Value: func(s spend) string { return s.State }, Facet: true},
	}
}

func mountSpend(t *testing.T, set func(*DataTableOpts[spend])) *testkit.TestDOM {
	t.Helper()
	return testkit.Mount(t, func(ctx context.Context) h.Node {
		o := DataTableOpts[spend]{Title: kit.Lit("Spending"), Rows: spendRows(spending()), Columns: spendColumns(), Key: spendKey, SubRows: spendParts, Searchable: true}
		if set != nil {
			set(&o)
		}
		return DataTable(withWidgetMessages(ctx), o)
	})
}

// outline is the name of each row behind one dot for each level.
func outline(dom *testkit.TestDOM) string {
	var out []string
	for _, row := range dom.QueryAll("tbody tr") {
		level, _ := row.Attr("data-level")
		n, _ := strconv.Atoi(level)
		text := row.Text()
		for _, name := range []string{"Food", "Eating out", "Groceries", "Farm shop", "Rent", "Getting around", "Fuel", "Repairs"} {
			if strings.HasPrefix(strings.TrimLeft(text, "\u25be"), name) {
				text = name
				break
			}
		}
		out = append(out, strings.Repeat(".", n)+text)
	}
	return strings.Join(out, "|")
}

func wantOutline(t *testing.T, dom *testkit.TestDOM, when, want string) {
	t.Helper()
	if got := outline(dom); got != want {
		t.Errorf("%s: got rows %q, want %q", when, got, want)
	}
}

func TestNestedRowsOpenAndClose(t *testing.T) {
	expanded := sliceSignal[string](nil)
	var log []string
	dom := mountSpend(t, func(o *DataTableOpts[spend]) {
		o.ExpandedIDs = expanded
		o.OnToggle = func(k string, on bool) { log = append(log, k+":"+strconv.FormatBool(on)) }
	})
	wantOutline(t, dom, "closed", "Food|Rent|Getting around")
	food := dom.ByLabel("Rows in Food (2)")
	if got, _ := food.Attr("aria-expanded"); got != "false" {
		t.Errorf("got aria-expanded %q, want false", got)
	}
	food.Click()
	if got, _ := food.Attr("aria-expanded"); got != "true" {
		t.Errorf("got aria-expanded %q, want true on the same button", got)
	}
	wantOutline(t, dom, "Food open", "Food|.Eating out|.Groceries|Rent|Getting around")
	if got := dom.QueryAll("tbody tr")[1].Text(); !strings.Contains(got, "in Food") {
		t.Errorf("got row %q, want it to name the row above", got)
	}
	if got := len(dom.QueryAll("tbody button")); got != 3 {
		t.Errorf("got %d buttons, want one on each of the 3 rows with rows below", got)
	}
	expanded.Set([]string{"shop", "food", "gone"})
	dom.Flush()
	wantOutline(t, dom, "set from outside", "Food|.Eating out|.Groceries|..Farm shop|Rent|Getting around")
	food.Click()
	wantOutline(t, dom, "Food closed", "Food|Rent|Getting around")
	if got, want := expanded.Peek(), []string{"shop", "gone"}; !slices.Equal(got, want) {
		t.Errorf("got ExpandedIDs %v, want %v", got, want)
	}
	if got, want := strings.Join(log, " "), "food:true food:false"; got != want {
		t.Errorf("got OnToggle calls %q, want %q", got, want)
	}
	if !strings.Contains(dom.Text(), "Showing 8 of 8 rows.") {
		t.Errorf("got %q, want the rows of every level counted", dom.Text())
	}
}

func TestNestedRowsSortWithinTheirParent(t *testing.T) {
	sort := rx.New(TableSortState{Column: "amount"})
	dom := mountSpend(t, func(o *DataTableOpts[spend]) {
		o.Sort, o.ExpandedIDs = sort, sliceSignal[string](nil)
		o.ExpandedIDs.Set([]string{"food", "move"})
	})
	wantOutline(t, dom, "ascending", "Getting around|.Repairs|.Fuel|Food|.Groceries|.Eating out|Rent")
	sort.Set(TableSortState{Column: "amount", Descending: true})
	dom.Flush()
	wantOutline(t, dom, "descending", "Rent|Food|.Eating out|.Groceries|Getting around|.Fuel|.Repairs")
}

func TestNestedRowsKeepTheRowsAboveAMatch(t *testing.T) {
	for _, tc := range []struct{ name, query, state, want, count string }{
		{"a deep match opens its path", "farm", "", "Food|.Groceries|..Farm shop", "Showing 3 of 8"},
		{"a parent keeps the rows below it, closed", "getting", "", "Getting around", "Showing 3 of 8"},
		{"a filter holds for each row", "", "High", "Food|.Eating out|Getting around|.Repairs", "Showing 4 of 8"},
		{"a filter inside a searched parent", "getting", "High", "Getting around|.Repairs", "Showing 2 of 8"},
		{"nothing", "zebra", "", "Nothing", "Showing 0 of 8"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			expanded := sliceSignal[string](nil)
			dom := mountSpend(t, func(o *DataTableOpts[spend]) { o.ExpandedIDs, o.Empty = expanded, kit.Lit("Nothing") })
			if tc.query != "" {
				dom.ByLabel("Search").Input(tc.query)
			}
			if tc.state != "" {
				dom.ByLabel("State").Change(tc.state)
			}
			wantOutline(t, dom, tc.name, tc.want)
			if !strings.Contains(dom.Text(), tc.count) {
				t.Errorf("got %q, want %q", dom.Text(), tc.count)
			}
			if got := expanded.Peek(); len(got) != 0 {
				t.Errorf("got ExpandedIDs %v, want a filter to leave them alone", got)
			}
		})
	}
}

func TestNestedRowHeldOpenByAFilterCloses(t *testing.T) {
	expanded, calls := sliceSignal[string](nil), 0
	expanded.Set([]string{"move"})
	dom := mountSpend(t, func(o *DataTableOpts[spend]) {
		o.ExpandedIDs, o.OnToggle = expanded, func(string, bool) { calls++ }
	})
	dom.ByLabel("Search").Input("fuel")
	wantOutline(t, dom, "searching", "Getting around|.Fuel")
	dom.ByLabel("Rows in Getting around (1)").Click()
	wantOutline(t, dom, "closed by hand", "Getting around")
	dom.ByLabel("Rows in Getting around (1)").Click()
	wantOutline(t, dom, "opened again", "Getting around|.Fuel")
	dom.ByLabel("Rows in Getting around (1)").Click()
	dom.ByLabel("Search").Input("fue")
	wantOutline(t, dom, "a new search", "Getting around|.Fuel")
	dom.ByLabel("Search").Input("")
	wantOutline(t, dom, "search cleared", "Food|Rent|Getting around|.Fuel|.Repairs")
	if calls != 0 {
		t.Errorf("got %d OnToggle calls, want 0 while a filter holds the row open", calls)
	}
}

func TestNestedRowsPageByTopLevelRows(t *testing.T) {
	var totals []string
	dom := mountSpend(t, func(o *DataTableOpts[spend]) {
		o.PageSize, o.TotalsScope, o.ExpandedIDs = 2, TotalsPage, sliceSignal[string](nil)
		o.ExpandedIDs.Set([]string{"food", "move"})
		o.Columns[1].FooterCell = func(ctx context.Context, f TableFooter[spend]) h.Node {
			sum := SumColumn(ctx, f, func(s spend) int { return s.Amount })
			return h.Text(func(t *rx.Track) string { return "sum " + strconv.Itoa(sum(t)) })
		}
	})
	wantOutline(t, dom, "page 1", "Food|.Eating out|.Groceries|Rent")
	totals = append(totals, dom.QueryAll("tfoot")[0].Text())
	dom.ByLabel("Next page").Click()
	wantOutline(t, dom, "page 2", "Getting around|.Fuel|.Repairs")
	totals = append(totals, dom.QueryAll("tfoot")[0].Text())
	if got, want := strings.Join(totals, " "), "sum 1700 sum 700"; got != want {
		t.Errorf("got footers %q, want %q from the top-level rows alone", got, want)
	}
}

func TestNestedRowsAreChosenOneByOne(t *testing.T) {
	selected, expanded := sliceSignal[string](nil), sliceSignal[string](nil)
	rows := spendRows(spending())
	dom := mountSpend(t, func(o *DataTableOpts[spend]) {
		o.Rows, o.Selection, o.Selected, o.ExpandedIDs = rows, SelectMultiple, selected, expanded
	})
	expanded.Set([]string{"food"})
	dom.Flush()
	dom.ByLabel("Select Food").Click()
	if got, want := selected.Peek(), []string{"food"}; !slices.Equal(got, want) {
		t.Errorf("got %v, want %v: a parent does not choose the rows below it", got, want)
	}
	dom.ByLabel("Select all rows").Click()
	if got, want := selected.Peek(), []string{"food", "out", "shop", "rent", "move"}; !slices.Equal(got, want) {
		t.Errorf("got %v, want the drawn rows %v", got, want)
	}
	dom.ByLabel("Rows in Food (2)").Click()
	if got := len(selected.Peek()); got != 5 {
		t.Errorf("got %d chosen after closing a parent, want 5", got)
	}
	next := spending()
	next[0].Parts = next[0].Parts[:1]
	rows.Set(next)
	dom.Flush()
	if got, want := selected.Peek(), []string{"food", "out", "rent", "move"}; !slices.Equal(got, want) {
		t.Errorf("got %v, want %v once a nested row is gone", got, want)
	}
}

func TestNestedRowsFollowAKeyedSource(t *testing.T) {
	rows := rx.NewKeyedListEqual(spending(), spendKey, nil)
	expanded := sliceSignal[string](nil)
	expanded.Set([]string{"food", "shop", "move"})
	dom := mountSpend(t, func(o *DataTableOpts[spend]) {
		o.Rows, o.Source, o.ExpandedIDs = nil, KeyedTableRows(rows, spendKey, func(k string) string { return k }), expanded
	})
	wantOutline(t, dom, "at first", "Food|.Eating out|.Groceries|..Farm shop|Rent|Getting around|.Fuel|.Repairs")
	farm := dom.QueryAll("tbody tr")[3]
	rows.UpdateKey("food", func(s *spend) {
		s.Parts = []spend{s.Parts[0], {ID: "shop", Name: "Groceries", Amount: 310, Parts: []spend{{ID: "farm", Name: "Farm shop", Amount: 110}}}}
	})
	if got := farm.Text(); !strings.Contains(got, "110") {
		t.Errorf("got the mounted row %q, want the edited amount 110", got)
	}
	// The same key below another parent.
	rows.UpdateKey("food", func(s *spend) { s.Parts = s.Parts[:1] })
	rows.UpdateKey("move", func(s *spend) {
		s.Parts = append(slices.Clone(s.Parts), spend{ID: "farm", Name: "Farm shop", Amount: 120})
	})
	dom.Flush()
	wantOutline(t, dom, "after a move", "Food|.Eating out|Rent|Getting around|.Fuel|.Repairs|.Farm shop")
	if got := dom.QueryAll("tbody tr")[6].Text(); !strings.Contains(got, "120") || !strings.Contains(got, "in Getting around") {
		t.Errorf("got moved row %q, want amount 120 below Getting around", got)
	}
}

func TestNestedRowsInAWindowCountEveryDrawnRow(t *testing.T) {
	dom := mountSpend(t, func(o *DataTableOpts[spend]) {
		o.WindowRows, o.PageSize, o.ExpandedIDs = 3, 2, sliceSignal[string](nil)
		o.ExpandedIDs.Set([]string{"food", "move"})
	})
	if got, _ := dom.QueryAll("table")[0].Attr("aria-rowcount"); got != "8" {
		t.Errorf("got aria-rowcount %q, want 8 for seven drawn rows and the header", got)
	}
	dom.ByLabel("Next page").Click()
	if got, _ := dom.QueryAll("tbody tr")[0].Attr("aria-rowindex"); got != "6" {
		t.Errorf("got aria-rowindex %q, want 6 after the four rows of page 1", got)
	}
}

func TestNestedRowsLeaveOutARepeatedKey(t *testing.T) {
	loop := spend{ID: "a", Name: "Food"}
	loop.Parts = []spend{{ID: "a", Name: "Food"}, {ID: "b", Name: "Rent"}, {ID: "b", Name: "Fuel"}}
	o := DataTableOpts[spend]{Title: kit.Lit("Spending"), Rows: spendRows([]spend{loop}), Columns: spendColumns(), Key: spendKey,
		SubRows: func(s spend) []spend { return loop.Parts }, ExpandedIDs: sliceSignal[string](nil)}
	o.ExpandedIDs.Set([]string{"a", "b"})
	dom := testkit.Mount(t, func(ctx context.Context) h.Node { return DataTable(withWidgetMessages(ctx), o) })
	wantOutline(t, dom, "a row that holds itself", "Food|.Rent")
	if got := strings.Join(o.problems(), "; "); !strings.Contains(got, "to more than one row") {
		t.Errorf("got problems %q, want the repeated key reported", got)
	}
}

func TestNestedRowsProblems(t *testing.T) {
	good := DataTableOpts[spend]{Title: kit.Lit("Spending"), Rows: spendRows(spending()), Columns: spendColumns(), Key: spendKey, SubRows: spendParts}
	for _, tc := range []struct {
		name, want string
		set        func(*DataTableOpts[spend])
	}{
		{"complete", "", func(*DataTableOpts[spend]) {}},
		{"no SubRows", "need SubRows", func(o *DataTableOpts[spend]) { o.SubRows, o.ExpandedIDs = nil, sliceSignal[string](nil) }},
		{"no Value", "needs a column with a Value", func(o *DataTableOpts[spend]) {
			o.Columns = []Column[spend]{{ID: "x", Title: kit.Lit("X"), Cell: func(context.Context, spend) h.Node { return h.T("x") }}}
		}},
		{"a Source without Key", "SubRows needs Key", func(o *DataTableOpts[spend]) {
			o.Key, o.Source = nil, KeyedTableRows(rx.NewKeyedListEqual(spending(), spendKey, nil), spendKey, func(k string) string { return k })
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			o := good
			tc.set(&o)
			got := strings.Join(o.problems(), "; ")
			if tc.want == "" && got != "" || !strings.Contains(got, tc.want) {
				t.Errorf("got problems %q, want %q", got, tc.want)
			}
		})
	}
}

func TestTreeRowLinksDetailAndTrailing(t *testing.T) {
	var picked [][]string
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return Tree(withWidgetMessages(ctx), TreeOpts{Label: kit.Lit("Accounts"), Expanded: []string{"bank"}, Selected: []string{"rent", "cash"}, Multi: true,
			OnSelect: func(ids []string) { picked = append(picked, ids) },
			Nodes: []TreeItem{
				{ID: "bank", Label: kit.Lit("Bank"), Detail: kit.Lit("2 accounts"), Trailing: func(context.Context) h.Node { return h.T("$40") }, Children: []TreeItem{
					{ID: "rent", Label: kit.Lit("Rent"), Href: "/accounts/rent"}, {ID: "old", Label: kit.Lit("Old"), Href: "/accounts/old", Disabled: true}}},
				{ID: "cash", Label: kit.Lit("Cash")}}})
	})
	rows := dom.QueryAll(`[role="treeitem"]`)
	if got, want := rows[0].Text(), "\u25beBank 2 accounts $40"; got != want {
		t.Errorf("got row %q, want %q", got, want)
	}
	links := dom.QueryAll(`a[role="treeitem"]`)
	if len(links) != 1 {
		t.Fatalf("got %d links, want 1: a disabled node is not one", len(links))
	}
	if got, _ := links[0].Attr("href"); got != "/accounts/rent" {
		t.Errorf("got href %q, want /accounts/rent", got)
	}
	if _, ok := links[0].Attr("aria-selected"); ok {
		t.Error("got aria-selected on a link, want none: it is followed, not selected")
	}
	rows[0].Click()
	if len(picked) != 1 || !slices.Equal(picked[0], []string{"bank", "cash"}) {
		t.Errorf("got selection %v, want [[bank cash]] without the link", picked)
	}
}
