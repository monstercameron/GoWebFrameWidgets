//go:build js && wasm

// Command filterbar renders the folded FilterBar twice, with an Apply button and Live,
// so that the browser suite can check that the search applies on its own, that a draft
// in the drawer is neither applied nor lost by it, that the button name counts the
// facets, and that the search and the button fit side by side at 320px.
package main

import (
	"context"
	"maps"

	"github.com/monstercameron/GoWebFrameWerks/app"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/i18n"
	"github.com/monstercameron/GoWebFrameWerks/router"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
	"github.com/monstercameron/GoWebFrameWidgets/widgets"
)

func facets() []widgets.FilterFacet {
	return []widgets.FilterFacet{
		{ID: "period", Label: kit.Lit("Period"), Single: true, Control: widgets.FacetSelect, Options: []widgets.FilterOption{{ID: "month", Label: kit.Lit("This month")}, {ID: "quarter", Label: kit.Lit("This quarter")}}},
		{ID: "owner", Label: kit.Lit("Owner"), Options: []widgets.FilterOption{{ID: "maya", Label: kit.Lit("Maya")}, {ID: "alex", Label: kit.Lit("Alex")}}},
	}
}

func main() {
	mux := router.New(router.WithHashMode())
	mux.HandleIndex(func(ctx context.Context, _ *router.Context) h.Node {
		held := widgets.NewFilterBarState(widgets.FilterBarState{})
		live := widgets.NewFilterBarState(widgets.FilterBarState{})
		shown := func(id string, state *rx.Signal[widgets.FilterBarState]) h.Node {
			return h.P(h.ID(id), h.Text(func(t *rx.Track) string { return state.Get(t).EncodeQuery() }))
		}
		return h.Div(h.H1(h.T("Filter bar")),
			widgets.FilterBar(ctx, widgets.FilterBarOpts{Common: kit.Common{ID: "held"}, Label: kit.Lit("Records"), State: held, Preset: widgets.FilterBarFolded, Facets: facets()}),
			shown("held-state", held),
			widgets.FilterBar(ctx, widgets.FilterBarOpts{Common: kit.Common{ID: "live"}, Label: kit.Lit("Live records"), State: live, Preset: widgets.FilterBarFolded, Live: true, Facets: facets()}),
			shown("live-state", live))
	})
	b := i18n.NewBundle("en")
	catalog := maps.Clone(kit.Catalog("en"))
	maps.Copy(catalog, widgets.Catalog("en"))
	plurals := kit.Plurals("en")
	maps.Copy(plurals, widgets.Plurals("en"))
	b.AddCatalog("en", i18n.Catalog{Messages: catalog, Plurals: plurals})
	if err := app.New(mux, app.WithGlobalCSS(ds.Globals()...), app.WithI18n(i18n.Config{DefaultLocale: "en", Supported: []string{"en"}, Bundle: b})).Mount("#app"); err != nil {
		println(err.Error())
	}
}
