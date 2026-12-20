//go:build !js || !wasm

package widgets

import (
	"context"
	"reflect"
	"strings"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/testkit"

	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

func clickRecordFilterButton(t *testing.T, dom *testkit.TestDOM, label string) {
	t.Helper()
	for _, button := range dom.QueryAll("button") {
		if button.Text() == label {
			button.Click()
			return
		}
	}
	t.Fatalf("button %q was not rendered", label)
}

func TestFilterBarStateURLRoundTrip(t *testing.T) {
	want := FilterBarState{Query: "coffee & rent", Scope: "household west", Choices: []FilterChoice{{Facet: "owner", Value: "maya"}, {Facet: "period", Value: "this month"}}}
	got, ok := ParseFilterBarQuery("?" + want.EncodeQuery())
	if !ok || !reflect.DeepEqual(got, want) {
		t.Fatalf("round trip = %#v, %t, want %#v", got, ok, want)
	}
	if _, ok := ParseFilterBarQuery("facet.%ZZ=value"); ok {
		t.Fatal("malformed URL query decoded, want rejection")
	}
	parsed, ok := ParseFilterBarQuery("q=coffee+shop&scope=home+1&facet.owner=maya&facet.owner=alex&source=lab")
	wantParsed := FilterBarState{Query: "coffee shop", Scope: "home 1", Choices: []FilterChoice{{Facet: "owner", Value: "maya"}, {Facet: "owner", Value: "alex"}}}
	if !ok || !reflect.DeepEqual(parsed, wantParsed) {
		t.Fatalf("normal query semantics = %#v, %t, want %#v", parsed, ok, wantParsed)
	}
}

func TestFilterBarAndRecordRowZeroOptionsRender(t *testing.T) {
	for _, render := range []struct {
		name string
		make func(context.Context) h.Node
	}{
		{name: "FilterBar", make: func(ctx context.Context) h.Node { return FilterBar(ctx, FilterBarOpts{}) }},
		{name: "RecordRow", make: func(ctx context.Context) h.Node { return RecordRow(ctx, RecordRowOpts{}) }},
	} {
		t.Run(render.name, func(t *testing.T) {
			dom := testkit.Mount(t, func(ctx context.Context) h.Node { return render.make(ctx) })
			if len(dom.QueryAll("div")) == 0 {
				t.Fatal("got no rendered div, want the widget zero value to mount")
			}
		})
	}
}

func TestFilterBarResetPreservesScopeAndSavedViewRestoresTypedState(t *testing.T) {
	state := NewFilterBarState(FilterBarState{Query: "late", Scope: "household-7", Choices: []FilterChoice{{Facet: "owner", Value: "maya"}}})
	var restored string
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return FilterBar(ctx, FilterBarOpts{State: state, Label: kit.Lit("Transactions"), Facets: []FilterFacet{{ID: "owner", Label: kit.Lit("Owner"), Options: []FilterOption{{ID: "maya", Label: kit.Lit("Maya")}}}},
			SavedViews:  []FilterSavedView{{ID: "recent", Label: kit.Lit("Recent payments"), State: FilterBarState{Query: "rent", Scope: "household-7", Choices: []FilterChoice{{Facet: "owner", Value: "alex"}}}}},
			OnSavedView: func(id string) { restored = id }})
	})
	clickRecordFilterButton(t, dom, "Clear filters")
	if got := state.Peek(); got.Scope != "household-7" || got.Query != "" || len(got.Choices) != 0 {
		t.Fatalf("reset state = %#v, want filters cleared and scope retained", got)
	}
	clickRecordFilterButton(t, dom, "Recent payments")
	if got := state.Peek(); restored != "recent" || got.Query != "rent" || got.Scope != "household-7" || len(got.Choices) != 1 || got.Choices[0].Value != "alex" {
		t.Fatalf("restored ID %q state %#v, want saved typed snapshot", restored, got)
	}
}

func TestFilterBarCompactCancelAndApply(t *testing.T) {
	state := NewFilterBarState(FilterBarState{Scope: "account-3"})
	var applied FilterBarState
	cancels := 0
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return FilterBar(ctx, FilterBarOpts{State: state, Preset: FilterBarCompact, Facets: []FilterFacet{{ID: "period", Label: kit.Lit("Period"), Options: []FilterOption{{ID: "month", Label: kit.Lit("This month")}}}},
			OnCancel: func() { cancels++ }, OnApply: func(s FilterBarState) { applied = s }})
	})
	clickRecordFilterButton(t, dom, "Open filters")
	clickRecordFilterButton(t, dom, "This month")
	dom.Flush()
	clickRecordFilterButton(t, dom, "Discard changes")
	dom.Flush()
	if got := state.Peek(); len(got.Choices) != 0 || got.Scope != "account-3" {
		t.Fatalf("cancel committed draft: %#v", got)
	}
	clickRecordFilterButton(t, dom, "Open filters")
	clickRecordFilterButton(t, dom, "This month")
	dom.Flush()
	clickRecordFilterButton(t, dom, "Apply filters")
	if got := state.Peek(); got.Scope != "account-3" || len(got.Choices) != 1 || applied.Scope != got.Scope || len(applied.Choices) != 1 {
		t.Fatalf("state %#v and apply %#v, want one committed choice with preserved scope", got, applied)
	}
	dom.Flush()
	if cancels != 1 {
		t.Fatalf("got %d cancellations after discard and apply, want one", cancels)
	}
	clickRecordFilterButton(t, dom, "Remove filter: This month")
	dom.Flush()
	clickRecordFilterButton(t, dom, "Apply filters")
	dom.Flush()
	if got := state.Peek(); len(got.Choices) != 0 || cancels != 1 {
		t.Fatalf("got %+v and %d cancellations after removing chip, want no choices and one cancellation", got, cancels)
	}
}

func TestRecordRowKeepsIndependentActionsAndEditErrors(t *testing.T) {
	open := rx.New(false)
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return RecordRow(ctx, RecordRowOpts{Title: kit.Lit("Sync destination"), Description: kit.Lit("Keep the full validation message visible."), EditLabel: kit.Lit("Edit destination"), Open: open,
			Actions: []Action{{ID: "test", Label: kit.Lit("Test connection")}, {ID: "remove", Label: kit.Lit("Remove")}},
			Edit: func(context.Context) h.Node {
				return h.Div(h.Label(h.Attr("for", "endpoint"), h.T("Endpoint")), h.Input(h.ID("endpoint"), h.Type("text")), h.P(h.Role("alert"), h.T("The destination URL must include a secure scheme.")))
			}})
	})
	if got := len(dom.QueryAll("button button")); got != 0 {
		t.Fatalf("got %d nested buttons, want none", got)
	}
	if got := len(dom.QueryAll("button")); got != 3 {
		t.Fatalf("got %d independent buttons, want two actions and edit", got)
	}
	dom.QueryAll("button")[2].Click()
	dom.Flush()
	if !open.Peek() || !strings.Contains(dom.Text(), "secure scheme") {
		t.Fatalf("edit state %t or text %q missing preserved error", open.Peek(), dom.Text())
	}
}

func TestFilterBarQueryClearEmitsOnceAndProtectsState(t *testing.T) {
	state := NewFilterBarState(FilterBarState{Query: "late", Choices: []FilterChoice{{Facet: "owner", Value: "maya"}}})
	changes := 0
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return FilterBar(ctx, FilterBarOpts{State: state, Label: kit.Lit("Bills"),
			OnChange: func(next FilterBarState) {
				changes++
				if len(next.Choices) > 0 {
					next.Choices[0].Value = "edited by callback"
				}
			},
		})
	})
	dom.QueryAll("[role=searchbox]")[0].KeyDown("Escape")
	got := state.Peek()
	if changes != 1 || got.Query != "" || len(got.Choices) != 1 || got.Choices[0].Value != "maya" {
		t.Fatalf("got %d changes and %+v, want one clear and original owner", changes, got)
	}
}
