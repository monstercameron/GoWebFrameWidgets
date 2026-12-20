package pages

import (
	"context"
	"strconv"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/kit"
	"github.com/monstercameron/GoWebFrameWidgets/widgets"
)

// FilterBarLab is the standalone lab entry; add it to widgetLabs.
func FilterBarLab() *lab {
	params := []*param{
		choose("preset", "Preset", "inline", "inline", "compact"),
	}
	return widgetLab("data", "filterbar", "FilterBar", events(params, "OnChange", "OnApply", "OnCancel", "OnSavedView"),
		func(ctx context.Context, l *lab) h.Node {
			preset := widgets.FilterBarInline
			if l.s("preset") == "compact" {
				preset = widgets.FilterBarCompact
			}
			state := widgets.NewFilterBarState(widgets.FilterBarState{Scope: "household-north", Choices: []widgets.FilterChoice{{Facet: "period", Value: "month"}}})
			o := widgets.FilterBarOpts{Common: demo(l), Label: kit.Lit("Transaction filters"), ScopeLabel: kit.Lit("Household: North"), State: state, Preset: preset,
				Facets: []widgets.FilterFacet{
					{ID: "period", Label: kit.Lit("Date range"), Options: []widgets.FilterOption{{ID: "month", Label: kit.Lit("This month")}, {ID: "quarter", Label: kit.Lit("This quarter")}}},
					{ID: "owner", Label: kit.Lit("Owner"), Options: []widgets.FilterOption{{ID: "maya", Label: kit.Lit("Maya")}, {ID: "alex", Label: kit.Lit("Alex")}}},
				},
				SavedViews: []widgets.FilterSavedView{{ID: "review", Label: kit.Lit("Needs review"), State: widgets.FilterBarState{Scope: "household-north", Query: "review", Choices: []widgets.FilterChoice{{Facet: "owner", Value: "maya"}}}}},
			}
			if l.b("onChange") {
				o.OnChange = func(s widgets.FilterBarState) { l.logf("OnChange(" + strconv.Itoa(len(s.Choices)) + " choices)") }
			}
			if l.b("onApply") {
				o.OnApply = func(s widgets.FilterBarState) { l.logf("OnApply(" + strconv.Itoa(len(s.Choices)) + " choices)") }
			}
			if l.b("onCancel") {
				o.OnCancel = func() { l.logf("OnCancel()") }
			}
			if l.b("onSavedView") {
				o.OnSavedView = func(id string) { l.logf("OnSavedView(" + strconv.Quote(id) + ")") }
			}
			return wide(widgets.FilterBar(ctx, o))
		},
		func(t *rx.Track, l *lab) string {
			g := sourceFor(t, l)
			g.add("Label", `kit.Lit("Transaction filters")`)
			g.add("ScopeLabel", `kit.Lit("Household: North")`)
			g.add("State", `widgets.NewFilterBarState(widgets.FilterBarState{Scope: "household-north", Choices: []widgets.FilterChoice{{Facet: "period", Value: "month"}}})`)
			if l.s("preset") == "compact" {
				g.add("Preset", "widgets.FilterBarCompact")
			}
			g.add("Facets", `[]widgets.FilterFacet{{ID: "period", Label: kit.Lit("Date range"), Options: []widgets.FilterOption{{ID: "month", Label: kit.Lit("This month")}, {ID: "quarter", Label: kit.Lit("This quarter")}}}, {ID: "owner", Label: kit.Lit("Owner"), Options: []widgets.FilterOption{{ID: "maya", Label: kit.Lit("Maya")}, {ID: "alex", Label: kit.Lit("Alex")}}}}`)
			g.add("SavedViews", `[]widgets.FilterSavedView{{ID: "review", Label: kit.Lit("Needs review"), State: widgets.FilterBarState{Scope: "household-north", Query: "review", Choices: []widgets.FilterChoice{{Facet: "owner", Value: "maya"}}}}}`)
			if l.bT(t, "onChange") {
				g.add("OnChange", `func(s widgets.FilterBarState) { /* update the current result set */ }`)
			}
			if l.bT(t, "onApply") {
				g.add("OnApply", `func(s widgets.FilterBarState) { /* persist the committed criteria */ }`)
			}
			if l.bT(t, "onCancel") {
				g.add("OnCancel", `func() { /* discard the mobile draft */ }`)
			}
			if l.bT(t, "onSavedView") {
				g.add("OnSavedView", `func(id string) { /* record the selected view ID */ }`)
			}
			return g.call("FilterBar", "FilterBarOpts")
		})
}

// FilterBarReference documents every FilterBarOpts field; merge under filterbar.
func FilterBarReference() []refRow {
	return []refRow{
		{"Label", "kit.Text", "localized Filters", "Accessible name for the search landmark.", ""},
		{"State", "*rx.Signal[widgets.FilterBarState]", "nil (kept inside)", "Initialize with widgets.NewFilterBarState; typed query, scope and facet IDs. Reset preserves Scope.", ""},
		{"Facets", "[]widgets.FilterFacet", "none", "Groups with stable IDs, localized labels and option IDs; FilterOption.RemoveLabel overrides the localized chip removal name.", ""},
		{"SavedViews", "[]widgets.FilterSavedView", "none", "Caller-owned typed snapshots; selecting one restores its state.", ""},
		{"Preset", "widgets.FilterBarPreset", "FilterBarInline", "Inline applies immediately; FilterBarCompact uses an accessible drawer with a cancellable draft.", "preset"},
		{"ScopeLabel", "kit.Text", "none", "Visible surrounding account or household scope, kept outside resettable criteria.", ""},
		{"ApplyLabel", "kit.Text", "localized default", "Names the compact draft commit action.", ""},
		{"CancelLabel", "kit.Text", "localized default", "Names the compact draft discard action.", ""},
		{"ResetLabel", "kit.Text", "localized default", "Clears query and facets while preserving scope.", ""},
		{"OnChange", "func(widgets.FilterBarState)", "nil", "An inline criterion changed immediately.", "onChange"},
		{"OnApply", "func(widgets.FilterBarState)", "nil", "One complete compact draft was committed.", "onApply"},
		{"OnCancel", "func()", "nil", "A compact draft was discarded.", "onCancel"},
		{"OnSavedView", "func(string)", "nil", "A saved view ID was selected.", "onSavedView"},
	}
}
