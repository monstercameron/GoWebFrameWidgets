//go:build !js || !wasm

package widgets

import (
	"context"
	"slices"
	"strings"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/testkit"

	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

func foldedFacets() []FilterFacet {
	return []FilterFacet{
		{ID: "period", Label: kit.Lit("Period"), Single: true, Options: []FilterOption{{ID: "month", Label: kit.Lit("This month")}, {ID: "quarter", Label: kit.Lit("This quarter")}}},
		{ID: "owner", Label: kit.Lit("Owner"), Options: []FilterOption{{ID: "maya", Label: kit.Lit("Maya")}, {ID: "alex", Label: kit.Lit("Alex")}}},
	}
}

func hasButton(dom *testkit.TestDOM, name string) bool {
	for _, b := range dom.QueryAll("button") {
		if b.Text() == name {
			return true
		}
	}
	return false
}

// clickNamed presses a button by its accessible name, which an icon-only
// button carries in aria-label.
func clickNamed(t *testing.T, dom *testkit.TestDOM, name string) {
	t.Helper()
	for _, b := range dom.QueryAll("button") {
		if label, _ := b.Attr("aria-label"); label == name || b.Text() == name {
			b.Click()
			return
		}
	}
	t.Fatalf("no button named %q in %s", name, dom.HTML())
}

func TestFilterBarFoldedKeepsSearchOutsideAndCountsInTheButtonName(t *testing.T) {
	state := NewFilterBarState(FilterBarState{Choices: []FilterChoice{{Facet: "owner", Value: "maya"}, {Facet: "owner", Value: "alex"}}})
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return FilterBar(ctx, FilterBarOpts{State: state, Preset: FilterBarFolded, Facets: foldedFacets()})
	})
	if len(dom.QueryAll("[role=searchbox]")) != 1 {
		t.Fatalf("got %d search fields, want the one beside the button", len(dom.QueryAll("[role=searchbox]")))
	}
	if !hasButton(dom, "Filters, 2 on") {
		t.Fatalf("no button named %q in %q", "Filters, 2 on", dom.HTML())
	}
	if hasButton(dom, "Apply filters") {
		t.Fatal("Apply is outside the closed drawer")
	}
	state.Set(FilterBarState{})
	dom.Flush()
	if !hasButton(dom, "Filters") {
		t.Fatal("with nothing on the button is named Filters")
	}
}

func TestFilterBarFoldedSearchAppliesWithoutTouchingTheDraft(t *testing.T) {
	state := NewFilterBarState(FilterBarState{})
	var changes, applies int
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return FilterBar(ctx, FilterBarOpts{State: state, Preset: FilterBarFolded, Facets: foldedFacets(),
			OnChange: func(FilterBarState) { changes++ }, OnApply: func(FilterBarState) { applies++ }})
	})
	dom.QueryAll("[role=searchbox]")[0].Input("rent")
	dom.Flush()
	if got := state.Peek(); got.Query != "rent" || changes != 1 || applies != 0 {
		t.Fatalf("state %+v, %d changes, %d applies, want the query applied by the search alone", got, changes, applies)
	}
	clickRecordFilterButton(t, dom, "Filters")
	clickRecordFilterButton(t, dom, "Maya")
	dom.Flush()
	if got := state.Peek(); len(got.Choices) != 0 {
		t.Fatalf("a draft facet reached state before Apply: %+v", got)
	}
	clickRecordFilterButton(t, dom, "Apply filters")
	dom.Flush()
	got := state.Peek()
	if got.Query != "rent" || !slices.Equal(filterBarValues(got.Choices, "owner"), []string{"maya"}) || applies != 1 {
		t.Fatalf("state %+v, %d applies, want the query kept and the draft facet applied", got, applies)
	}
	// Removing a chip prepares a draft; typing then must not apply or drop it.
	clickRecordFilterButton(t, dom, "Remove filter: Maya")
	dom.Flush()
	if got := filterBarValues(state.Peek().Choices, "owner"); !slices.Equal(got, []string{"maya"}) {
		t.Fatalf("owner = %v, the chip removal applied before Apply", got)
	}
}

func TestFilterBarFoldedCancelKeepsTheSearch(t *testing.T) {
	state := NewFilterBarState(FilterBarState{})
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return FilterBar(ctx, FilterBarOpts{State: state, Preset: FilterBarFolded, Facets: foldedFacets()})
	})
	clickRecordFilterButton(t, dom, "Filters")
	clickRecordFilterButton(t, dom, "Alex")
	dom.Flush()
	clickRecordFilterButton(t, dom, "Discard changes")
	dom.Flush()
	if got := state.Peek(); len(got.Choices) != 0 {
		t.Fatalf("cancel committed %+v", got)
	}
}

func TestFilterBarFoldedLiveAppliesAtOnceWithoutApply(t *testing.T) {
	state := NewFilterBarState(FilterBarState{})
	changes := 0
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return FilterBar(ctx, FilterBarOpts{State: state, Preset: FilterBarFolded, Live: true, Facets: foldedFacets(), OnChange: func(FilterBarState) { changes++ }})
	})
	clickRecordFilterButton(t, dom, "Filters")
	clickRecordFilterButton(t, dom, "Maya")
	dom.Flush()
	if got := state.Peek(); !slices.Equal(filterBarValues(got.Choices, "owner"), []string{"maya"}) || changes != 1 {
		t.Fatalf("state %+v after %d changes, want Maya applied at once", got, changes)
	}
	if hasButton(dom, "Apply filters") || hasButton(dom, "Discard changes") {
		t.Fatal("Live has no Apply or Cancel")
	}
	if !hasButton(dom, "Filters, 1 on") {
		t.Fatal("the button should count the applied facet")
	}
}

func TestFilterBarSingleFacetReplacesAndClears(t *testing.T) {
	state := NewFilterBarState(FilterBarState{Choices: []FilterChoice{{Facet: "period", Value: "month"}}})
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return FilterBar(ctx, FilterBarOpts{State: state, Facets: foldedFacets()})
	})
	clickRecordFilterButton(t, dom, "This quarter")
	if got := filterBarValues(state.Peek().Choices, "period"); !slices.Equal(got, []string{"quarter"}) {
		t.Fatalf("period = %v, want quarter alone", got)
	}
	clickRecordFilterButton(t, dom, "This quarter")
	if got := filterBarValues(state.Peek().Choices, "period"); len(got) != 0 {
		t.Fatalf("period = %v, want none after pressing the chosen value", got)
	}
}

func TestFilterBarFacetControls(t *testing.T) {
	for _, tc := range []struct {
		name    string
		control FacetControl
		single  bool
		want    string
	}{
		{"single select", FacetSelect, true, "select"},
		{"single combobox", FacetCombobox, true, "[role=combobox]"},
		{"multi select", FacetSelect, false, "[role=combobox]"},
		{"multi combobox", FacetCombobox, false, "[role=combobox]"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			state := NewFilterBarState(FilterBarState{Choices: []FilterChoice{{Facet: "owner", Value: "maya"}}})
			dom := testkit.Mount(t, func(ctx context.Context) h.Node {
				return FilterBar(ctx, FilterBarOpts{State: state, Facets: []FilterFacet{{ID: "owner", Label: kit.Lit("Owner"), Single: tc.single, Control: tc.control,
					Options: []FilterOption{{ID: "maya", Label: kit.Lit("Maya")}, {ID: "alex", Label: kit.Lit("Alex")}}}}})
			})
			if len(dom.QueryAll(tc.want)) == 0 {
				t.Fatalf("no %s in %s", tc.want, dom.HTML())
			}
			if hasButton(dom, "Alex") {
				t.Fatal("a control facet must not render option buttons")
			}
		})
	}
}

func TestFilterBarSingleSelectChangesAndClearsState(t *testing.T) {
	state := NewFilterBarState(FilterBarState{Choices: []FilterChoice{{Facet: "owner", Value: "maya"}}})
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return FilterBar(ctx, FilterBarOpts{State: state, Facets: []FilterFacet{{ID: "owner", Label: kit.Lit("Owner"), Single: true, Control: FacetSelect,
			Options: []FilterOption{{ID: "maya", Label: kit.Lit("Maya")}, {ID: "alex", Label: kit.Lit("Alex")}}}}})
	})
	dom.QueryAll("select")[0].Change("alex")
	dom.Flush()
	if got := filterBarValues(state.Peek().Choices, "owner"); !slices.Equal(got, []string{"alex"}) {
		t.Fatalf("owner = %v, want alex", got)
	}
	clickNamed(t, dom, "Clear")
	dom.Flush()
	if got := filterBarValues(state.Peek().Choices, "owner"); len(got) != 0 {
		t.Fatalf("owner = %v, want none after Clear", got)
	}
}

func TestFilterBarSavedViewsActiveSaveAndForget(t *testing.T) {
	state := NewFilterBarState(FilterBarState{})
	active := ""
	var saved, forgotten []string
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return FilterBar(ctx, FilterBarOpts{State: state,
			SavedViews:   []FilterSavedView{{ID: "review", Label: kit.Lit("Needs review"), State: FilterBarState{Query: "review"}}},
			ActiveView:   func(*rx.Track) string { return active },
			OnSaveView:   func(name string) { saved = append(saved, name) },
			OnForgetView: func(id string) { forgotten = append(forgotten, id) }})
	})
	pressed := func() string {
		for _, b := range dom.QueryAll("button") {
			if b.Text() == "Needs review" {
				v, _ := b.Attr("aria-pressed")
				return v
			}
		}
		return "missing"
	}
	if pressed() != "false" {
		t.Fatalf("aria-pressed = %q before it is the active view", pressed())
	}
	active = "review"
	clickRecordFilterButton(t, dom, "Needs review")
	dom.Flush()
	clickNamed(t, dom, "Forget view: Needs review")
	if !slices.Equal(forgotten, []string{"review"}) {
		t.Fatalf("forgotten = %v", forgotten)
	}
	clickRecordFilterButton(t, dom, "Save this view")
	dom.Flush()
	if len(saved) != 0 || !strings.Contains(dom.Text(), "Enter a name for the view") {
		t.Fatalf("saved %v, text %q: an empty name must be refused with a message", saved, dom.Text())
	}
	dom.ByLabel("View name").Input("   ")
	clickRecordFilterButton(t, dom, "Save this view")
	if len(saved) != 0 {
		t.Fatalf("saved %v for a blank name", saved)
	}
	dom.ByLabel("View name").Input("  Late bills ")
	clickRecordFilterButton(t, dom, "Save this view")
	dom.Flush()
	if !slices.Equal(saved, []string{"Late bills"}) {
		t.Fatalf("saved = %q, want the trimmed name", saved)
	}
	if v := dom.ByLabel("View name").Value(); v != "" {
		t.Fatalf("name field = %q after saving, want it emptied", v)
	}
}

func TestFilterBarFoldedLabelPluralsInEveryLocale(t *testing.T) {
	for _, locale := range []string{"en", "es", "ar"} {
		forms, ok := Plurals(locale)["wg.filterbar.on"]
		if !ok || forms.One == "" || forms.Other == "" || !strings.Contains(forms.Other, "{count}") {
			t.Errorf("%s: forms = %+v, want one and other with {count}", locale, forms)
		}
	}
	if f := Plurals("ar")["wg.filterbar.on"]; f.Two == "" || f.Few == "" || f.Many == "" {
		t.Errorf("ar forms = %+v, want two, few and many", f)
	}
	for _, key := range []string{"folded", "any", "viewname", "nameerror", "save", "forget"} {
		for _, locale := range []string{"en", "es", "ar"} {
			if FilterBarCatalog(locale)["wg.filterbar."+key] == "" {
				t.Errorf("%s: wg.filterbar.%s missing", locale, key)
			}
		}
	}
}

func TestFilterBarQueryStringKeepsEveryControl(t *testing.T) {
	state := FilterBarState{Query: "rent", Choices: []FilterChoice{{Facet: "period", Value: "month"}, {Facet: "owner", Value: "maya"}, {Facet: "owner", Value: "alex"}}}
	got, ok := ParseFilterBarQuery(state.EncodeQuery())
	if !ok || got.Query != "rent" || !filterBarStateEqual(FilterBarState{Query: got.Query, Choices: sortedChoices(got.Choices)}, FilterBarState{Query: "rent", Choices: sortedChoices(state.Choices)}) {
		t.Fatalf("round trip = %+v, %t", got, ok)
	}
}

func sortedChoices(c []FilterChoice) []FilterChoice {
	c = slices.Clone(c)
	slices.SortFunc(c, func(a, b FilterChoice) int { return strings.Compare(a.Facet+"="+a.Value, b.Facet+"="+b.Value) })
	return c
}
