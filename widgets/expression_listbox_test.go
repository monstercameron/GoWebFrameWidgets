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

func expressionNames(dom *testkit.TestDOM) []string {
	var names []string
	for _, el := range dom.QueryAll(`[role="option"]`) {
		names = append(names, strings.TrimSpace(el.Text()))
	}
	return names
}

func expressionActive(dom *testkit.TestDOM) string {
	for _, el := range dom.QueryAll(`[role="option"]`) {
		if v, _ := el.Attr("aria-selected"); v == "true" {
			id, _ := el.Attr("id")
			if active, _ := dom.QueryAll("textarea")[0].Attr("aria-activedescendant"); active != id {
				return "field names " + active + ", highlight is " + id
			}
			return strings.TrimSpace(el.Text())
		}
	}
	return ""
}

func TestExpressionListboxKeys(t *testing.T) {
	off := false
	draft := rx.New("")
	var inserted []string
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return ExpressionEditor(ctx, ExpressionEditorOpts{Label: kit.Lit("Formula"), Draft: draft, SuggestEmpty: &off,
			Token:       func(item ExpressionIdentifier) string { return item.ID },
			OnInsert:    func(item ExpressionIdentifier) { inserted = append(inserted, item.ID) },
			Identifiers: []ExpressionIdentifier{{ID: "income", Name: "Income"}, {ID: "net_income", Name: "Net income"}, {ID: "expense", Name: "Expense"}}})
	})
	field := dom.QueryAll("textarea")[0]
	press := func(key string, want string) {
		t.Helper()
		field.KeyDown(key)
		if got := expressionActive(dom); got != want {
			t.Fatalf("after %s: got highlight %q, want %q", key, got, want)
		}
	}
	typed := func(s string) {
		field.Input(s)
		field.SetSelection(h.TextSelection{Start: len(s), End: len(s)})
	}
	if got := expressionNames(dom); got != nil {
		t.Fatalf("got %v before typing, want no list", got)
	}
	typed("round(inc")
	if got, want := expressionNames(dom), []string{"Income", "Net income"}; !slices.Equal(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	press("Enter", "")
	if got := draft.Peek(); got != "round(inc" {
		t.Fatalf("Enter without a highlight: got %q, want the draft unchanged", got)
	}
	press("ArrowDown", "Income")
	press("ArrowDown", "Net income")
	press("ArrowDown", "Income")
	press("ArrowUp", "Net income")
	press("Enter", "")
	if got := draft.Peek(); got != "round(net_income" {
		t.Fatalf("got %q, want the bare name in place of the word", got)
	}
	if !slices.Equal(inserted, []string{"net_income"}) {
		t.Errorf("got OnInsert %v, want net_income", inserted)
	}
	if got := expressionNames(dom); got != nil {
		t.Errorf("got %v after inserting, want a closed list", got)
	}
	typed("round(net_income - exp")
	press("ArrowDown", "Expense")
	press("Escape", "")
	if got := expressionNames(dom); got != nil {
		t.Errorf("got %v after Escape, want a closed list", got)
	}
	press("ArrowDown", "")
}

func TestExpressionListboxFollowsItsSourceAndCounts(t *testing.T) {
	many := func(n int) []ExpressionIdentifier {
		out := make([]ExpressionIdentifier, n)
		for i := range out {
			out[i] = ExpressionIdentifier{ID: "v" + strconv.Itoa(i), Name: "Variable " + strconv.Itoa(i)}
		}
		return out
	}
	source := rx.NewEqual(many(350), func(a, b []ExpressionIdentifier) bool { return false })
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return ExpressionEditor(ctx, ExpressionEditorOpts{Label: kit.Lit("Formula"), IdentifiersFn: source.Get, MaxSuggestions: 8})
	})
	check := func(rows int, status string) {
		t.Helper()
		if got := len(dom.QueryAll(`[role="option"]`)); got != rows {
			t.Errorf("got %d options, want %d", got, rows)
		}
		if got := dom.QueryAll(`[role="status"]`)[0].Text(); got != status {
			t.Errorf("got status %q, want %q", got, status)
		}
	}
	check(8, "342 more variables not shown. Type to narrow the list.")
	source.Set(many(9))
	check(8, "1 more variable not shown. Type to narrow the list.")
	source.Set(many(3))
	check(3, "")
	dom.QueryAll("textarea")[0].Input("v2")
	check(1, "1 variable matches")
	source.Set(nil)
	check(0, "")
	if got := len(dom.QueryAll(`[role="listbox"]`)); got != 0 {
		t.Errorf("got %d listboxes without options, want none", got)
	}
}

func TestExpressionListboxIsDisabledWithTheField(t *testing.T) {
	draft, disabled := rx.New("x"), rx.New(true)
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return ExpressionEditor(ctx, ExpressionEditorOpts{Common: kit.Common{Disabled: disabled.Get}, Label: kit.Lit("Formula"), Draft: draft, Identifiers: []ExpressionIdentifier{{ID: "tax", Name: "Tax"}}})
	})
	option := dom.QueryAll(`[role="option"]`)[0]
	option.Click()
	if got, _ := option.Attr("aria-disabled"); got != "true" || draft.Peek() != "x" {
		t.Errorf("got aria-disabled %q and draft %q, want true and x", got, draft.Peek())
	}
}
