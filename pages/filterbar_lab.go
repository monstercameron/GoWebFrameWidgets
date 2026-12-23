package pages

import (
	"context"
	"strconv"
	"strings"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/kit"
	"github.com/monstercameron/GoWebFrameWidgets/widgets"
)

// FilterBarLab is the standalone lab entry; add it to widgetLabs.
func FilterBarLab() *lab {
	params := []*param{
		choose("preset", "Preset", "inline", "inline", "compact", "folded"),
		choose("facets", "Facets", "buttons", "buttons", "single buttons", "select", "single select", "combobox", "single combobox"),
		flagParam("live", "Live", false, true).in("behaviour"),
		flagParam("activeView", "ActiveView", false, true).in("behaviour"),
	}
	return widgetLab("data", "filterbar", "FilterBar", events(params, "OnChange", "OnApply", "OnCancel", "OnSavedView", "OnSaveView", "OnForgetView"),
		func(ctx context.Context, l *lab) h.Node {
			preset := widgets.FilterBarPreset(l.enum("preset", "inline"))
			state := widgets.NewFilterBarState(widgets.FilterBarState{Scope: "household-north", Choices: []widgets.FilterChoice{{Facet: "period", Value: "month"}}})
			single, control := facetKind(l.s("facets"))
			o := widgets.FilterBarOpts{Common: demo(l), Label: kit.Lit("Transaction filters"), ScopeLabel: kit.Lit("Household: North"), State: state, Preset: preset, Live: l.b("live"),
				Facets: []widgets.FilterFacet{
					{ID: "period", Label: kit.Lit("Date range"), Single: single, Options: []widgets.FilterOption{{ID: "month", Label: kit.Lit("This month")}, {ID: "quarter", Label: kit.Lit("This quarter")}}},
					{ID: "owner", Label: kit.Lit("Owner"), Control: control, Options: []widgets.FilterOption{{ID: "maya", Label: kit.Lit("Maya")}, {ID: "alex", Label: kit.Lit("Alex")}}},
				},
				SavedViews: []widgets.FilterSavedView{{ID: "review", Label: kit.Lit("Needs review"), State: widgets.FilterBarState{Scope: "household-north", Query: "review", Choices: []widgets.FilterChoice{{Facet: "owner", Value: "maya"}}}}},
			}
			if l.b("activeView") {
				o.ActiveView = func(*rx.Track) string { return "review" }
			}
			if l.b("onSaveView") {
				o.OnSaveView = func(name string) { l.logf("OnSaveView(" + strconv.Quote(name) + ")") }
			}
			if l.b("onForgetView") {
				o.OnForgetView = func(id string) { l.logf("OnForgetView(" + strconv.Quote(id) + ")") }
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
			switch l.sT(t, "preset") {
			case "compact":
				g.add("Preset", "widgets.FilterBarCompact")
			case "folded":
				g.add("Preset", "widgets.FilterBarFolded")
			}
			if l.bT(t, "live") {
				g.add("Live", "true")
			}
			single, control := "", ""
			isSingle, kind := facetKind(l.sT(t, "facets"))
			if isSingle {
				single = "Single: true, "
			}
			switch kind {
			case widgets.FacetSelect:
				control = "Control: widgets.FacetSelect, "
			case widgets.FacetCombobox:
				control = "Control: widgets.FacetCombobox, "
			}
			g.add("Facets", `[]widgets.FilterFacet{{ID: "period", Label: kit.Lit("Date range"), `+single+`Options: []widgets.FilterOption{{ID: "month", Label: kit.Lit("This month")}, {ID: "quarter", Label: kit.Lit("This quarter")}}}, {ID: "owner", Label: kit.Lit("Owner"), `+control+`Options: []widgets.FilterOption{{ID: "maya", Label: kit.Lit("Maya")}, {ID: "alex", Label: kit.Lit("Alex")}}}}`)
			g.add("SavedViews", `[]widgets.FilterSavedView{{ID: "review", Label: kit.Lit("Needs review"), State: widgets.FilterBarState{Scope: "household-north", Query: "review", Choices: []widgets.FilterChoice{{Facet: "owner", Value: "maya"}}}}}`)
			if l.bT(t, "activeView") {
				g.add("ActiveView", `func(*rx.Track) string { return "review" }`)
			}
			if l.bT(t, "onSaveView") {
				g.add("OnSaveView", `func(name string) { /* store the current State under name */ }`)
			}
			if l.bT(t, "onForgetView") {
				g.add("OnForgetView", `func(id string) { /* delete the saved view */ }`)
			}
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
		{"Facets", "[]widgets.FilterFacet", "none", "Groups with stable IDs, localized labels and Options or reactive OptionsFn (which takes precedence and keeps existing choices); FilterOption.RemoveLabel overrides the chip removal name. FilterFacet.Single allows one value; Control picks FacetButtons, FacetSelect or FacetCombobox; Render replaces the control with a custom FilterFacetControl (such as a range) and ChipLabel formats its chip.", ""},
		{"SavedViews", "[]widgets.FilterSavedView", "none", "Caller-owned typed snapshots; selecting one restores its state.", ""},
		{"Preset", "widgets.FilterBarPreset", "FilterBarInline", "Inline applies immediately; FilterBarCompact uses an accessible drawer with a cancellable draft; FilterBarFolded keeps the search in reach and folds the facets behind a button named with the count, such as Filters, 2 on.", "preset"},
		{"ScopeLabel", "kit.Text", "none", "Visible surrounding account or household scope, kept outside resettable criteria.", ""},
		{"ApplyLabel", "kit.Text", "localized default", "Names the compact draft commit action.", ""},
		{"CancelLabel", "kit.Text", "localized default", "Names the compact draft discard action.", ""},
		{"ResetLabel", "kit.Text", "localized default", "Clears query and facets while preserving scope.", ""},
		{"OnChange", "func(widgets.FilterBarState)", "nil", "An inline criterion changed immediately.", "onChange"},
		{"OnApply", "func(widgets.FilterBarState)", "nil", "One complete compact draft was committed.", "onApply"},
		{"OnCancel", "func()", "nil", "A compact draft was discarded.", "onCancel"},
		{"OnSavedView", "func(string)", "nil", "A saved view ID was selected.", "onSavedView"},
		{"Live", "bool", "false", "FilterBarFolded only: each facet change applies at once and the drawer has no Apply or Cancel.", "live"},
		{"ActiveView", "rx.Getter[string]", "nil", "ID of the saved view in use; its button reads as pressed.", "activeView"},
		{"OnSaveView", "func(string)", "nil", "Offers a named field and Save this view. Receives the trimmed, non-empty name; read State to store the applied criteria.", "onSaveView"},
		{"OnForgetView", "func(string)", "nil", "Adds a button beside each saved view, named after it, that reports its ID.", "onForgetView"},
	}
}

// facetKind reads the lab's choice for the facets: Single, and the control.
func facetKind(choice string) (bool, widgets.FacetControl) {
	single := strings.HasPrefix(choice, "single ")
	switch strings.TrimPrefix(choice, "single ") {
	case "select":
		return single, widgets.FacetSelect
	case "combobox":
		return single, widgets.FacetCombobox
	}
	return single, widgets.FacetButtons
}
