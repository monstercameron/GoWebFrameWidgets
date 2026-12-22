//go:build !js || !wasm

package widgets

import (
	"context"
	"slices"
	"strconv"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/testkit"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

func showMoreItems(n int) []string {
	out := make([]string, n)
	for i := range out {
		out[i] = "row " + strconv.Itoa(i+1)
	}
	return out
}

func TestShowMoreShowsTheFirstLimitAndNamesTheRest(t *testing.T) {
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return ShowMore(ctx, ShowMoreOpts[string]{Items: rx.Const(showMoreItems(5)), Key: func(s string) string { return s },
			Render: func(_ context.Context, s string) h.Node { return h.P(h.T(s)) }, Limit: 2})
	})
	if got := len(dom.QueryAll("p")); got != 2 {
		t.Fatalf("got %d rows, want the 2 within Limit", got)
	}
	button := dom.QueryAll("button")
	if len(button) != 1 {
		t.Fatalf("got %d buttons, want one disclosure button", len(button))
	}
	if got := button[0].Text(); got != "Show 3 more" {
		t.Errorf("button text = %q, want %q", got, "Show 3 more")
	}
	if got, _ := button[0].Attr("aria-expanded"); got != "false" {
		t.Errorf("aria-expanded = %q, want false while closed", got)
	}
	controls, _ := button[0].Attr("aria-controls")
	if controls == "" || len(dom.QueryAll("#"+controls+" p")) != 2 {
		t.Errorf("aria-controls = %q, want the id of the element that holds the 2 shown rows", controls)
	}
}

func TestShowMoreLeavesTheButtonOutWhenNothingIsHidden(t *testing.T) {
	for _, limit := range []int{0, 3, 4} {
		dom := testkit.Mount(t, func(ctx context.Context) h.Node {
			return ShowMore(ctx, ShowMoreOpts[string]{Items: rx.Const(showMoreItems(3)), Key: func(s string) string { return s },
				Render: func(_ context.Context, s string) h.Node { return h.P(h.T(s)) }, Limit: limit})
		})
		if got := len(dom.QueryAll("button")); got != 0 {
			t.Errorf("Limit %d with 3 items: got %d buttons, want none", limit, got)
		}
		if got := len(dom.QueryAll("p")); got != 3 {
			t.Errorf("Limit %d with 3 items: got %d rows, want all 3", limit, got)
		}
	}
}

type showMoreBill struct{ id, amount string }

// An edit to an item redraws its row and no other, and so does opening the list.
func TestShowMoreRedrawsOnlyTheItemThatChanged(t *testing.T) {
	bills := rx.NewEqual([]showMoreBill{{"a", "10"}, {"b", "20"}, {"c", "30"}}, slices.Equal[[]showMoreBill])
	open := rx.New(false)
	drawn := map[string]int{}
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return ShowMore(ctx, ShowMoreOpts[showMoreBill]{Items: bills.Get, Key: func(b showMoreBill) string { return b.id },
			Render: func(_ context.Context, b showMoreBill) h.Node { drawn[b.id]++; return h.P(h.T(b.amount)) }, Limit: 2, Open: open})
	})
	bills.Set([]showMoreBill{{"a", "10"}, {"b", "25"}, {"c", "30"}})
	open.Set(true)
	dom.Flush()
	rows := dom.QueryAll("p")
	if len(rows) != 3 || rows[1].Text() != "25" {
		t.Fatalf("got %d rows after the edit, want 3 with the second reading 25", len(rows))
	}
	if drawn["a"] != 1 || drawn["b"] != 2 || drawn["c"] != 1 {
		t.Errorf("draws = %v, want the changed row drawn twice and the others once", drawn)
	}
}

func TestShowMoreOpenStartsExpanded(t *testing.T) {
	open := rx.New(true)
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return ShowMore(ctx, ShowMoreOpts[string]{Items: rx.Const(showMoreItems(4)), Key: func(s string) string { return s },
			Render: func(_ context.Context, s string) h.Node { return h.P(h.T(s)) }, Limit: 1, Open: open,
			LessLabel: kit.Lit("Fewer")})
	})
	if got := len(dom.QueryAll("p")); got != 4 {
		t.Fatalf("got %d rows while open, want all 4", got)
	}
	if got := dom.QueryAll("button")[0].Text(); got != "Fewer" {
		t.Errorf("button text = %q while open, want the LessLabel", got)
	}
	if got, _ := dom.QueryAll("button")[0].Attr("aria-expanded"); got != "true" {
		t.Errorf("aria-expanded = %q while open, want true", got)
	}
}

func TestListLimitHidesTheRowsPastIt(t *testing.T) {
	items := []ListItem{{ID: "a", Label: kit.Lit("A")}, {ID: "b", Label: kit.Lit("B")}, {ID: "c", Label: kit.Lit("C")}, {ID: "d", Label: kit.Lit("D")}}
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return List(ctx, ListOpts{Label: kit.Lit("Gauges"), Items: items, Limit: 2})
	})
	rows := dom.QueryAll("li")
	if len(rows) != 4 {
		t.Fatalf("got %d rows, want all 4 in the DOM with the rest hidden", len(rows))
	}
	for i, row := range rows {
		_, hidden := row.Attr("hidden")
		if want := i >= 2; hidden != want {
			t.Errorf("row %d hidden = %t, want %t", i, hidden, want)
		}
	}
	button := dom.QueryAll("button")
	if len(button) != 1 || button[0].Text() != "Show 2 more" {
		t.Fatalf("got %d buttons, want one reading %q", len(button), "Show 2 more")
	}
	list := dom.QueryAll("ul")[0]
	if controls, _ := button[0].Attr("aria-controls"); controls == "" || !attrIs(list, "id", controls) {
		t.Errorf("aria-controls = %q, want the list's id", controls)
	}
}

func TestIndexListLimitHidesTheEntriesPastIt(t *testing.T) {
	items := []IndexItem{{Title: kit.Lit("One"), Href: "/1"}, {Title: kit.Lit("Two"), Href: "/2"}, {Title: kit.Lit("Three"), Href: "/3"}}
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return IndexList(ctx, IndexListOpts{Label: kit.Lit("Demos"), Items: items, Limit: 1})
	})
	entries := dom.QueryAll("li")
	if len(entries) != 3 {
		t.Fatalf("got %d entries, want 3", len(entries))
	}
	if _, hidden := entries[0].Attr("hidden"); hidden {
		t.Error("the first entry is hidden, want it shown")
	}
	if _, hidden := entries[1].Attr("hidden"); !hidden {
		t.Error("the second entry is shown, want it hidden while closed")
	}
	if got := dom.QueryAll("button")[0].Text(); got != "Show 2 more" {
		t.Errorf("button text = %q, want %q", got, "Show 2 more")
	}
}

func TestShowMoreCatalogueHasEveryLocale(t *testing.T) {
	for _, locale := range []string{"en", "es", "ar"} {
		forms, ok := Plurals(locale)["wg.showmore"]
		if !ok || forms.One == "" || forms.Other == "" {
			t.Errorf("%s: wg.showmore needs One and Other forms, got %+v", locale, forms)
		}
		if msgs := Catalog(locale); msgs["wg.showless"] == "" {
			t.Errorf("%s: wg.showless is missing from the catalogue", locale)
		}
	}
	if forms := Plurals("ar")["wg.showmore"]; forms.Few == "" || forms.Many == "" || forms.Two == "" {
		t.Errorf("ar: wg.showmore needs the Arabic Two, Few and Many forms, got %+v", forms)
	}
}

func TestCapProblems(t *testing.T) {
	tests := []struct {
		name    string
		limit   int
		hasOpen bool
		want    int
	}{
		{"no limit, no open", 0, false, 0},
		{"limit with open", 3, true, 0},
		{"negative limit", -1, false, 1},
		{"open without a limit", 0, true, 1},
	}
	for _, tt := range tests {
		if got := len(capProblems(tt.limit, tt.hasOpen)); got != tt.want {
			t.Errorf("%s: got %d problems, want %d", tt.name, got, tt.want)
		}
	}
}

// attrIs reports whether the element's attribute has the value.
func attrIs(el *testkit.TestEl, name, value string) bool {
	got, ok := el.Attr(name)
	return ok && got == value
}
