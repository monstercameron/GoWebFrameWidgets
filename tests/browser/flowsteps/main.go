//go:build js && wasm

// Command flowsteps renders FlowSteps so that the browser suite can check its
// outlines, lines, wrapping at 320 px and its layout in right-to-left text.
package main

import (
	"context"
	"maps"

	"github.com/monstercameron/GoWebFrameWerks/app"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/i18n"
	"github.com/monstercameron/GoWebFrameWerks/router"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
	"github.com/monstercameron/GoWebFrameWidgets/widgets"
)

func main() {
	mux := router.New(router.WithHashMode())
	mux.HandleIndex(func(ctx context.Context, _ *router.Context) h.Node {
		return h.Main(h.ID("main"), h.TabIndex(-1),
			widgets.FlowSteps(ctx, widgets.FlowStepsOpts{Common: kit.Common{ID: "flow"}, Label: kit.Lit("Flow of \"Big bills\""), Steps: []widgets.FlowStep{
				{Kind: widgets.FlowStart, Label: kit.Lit("A bill is due, including the bills that arrive by post and by email during the month")},
				{Kind: widgets.FlowCondition, Label: kit.Lit("If it is over one hundred dollars after the discount is applied"), Detail: kit.Lit("Compare with the amount in the account")},
				{Label: kit.Lit("Add a to-do"), Link: kit.Lit("yes")},
				{Kind: widgets.FlowEnd, Label: kit.Lit("Done")},
			}}))
	})
	b := i18n.NewBundle("en")
	catalog := maps.Clone(kit.Catalog("en"))
	maps.Copy(catalog, widgets.Catalog("en"))
	b.AddCatalog("en", i18n.Catalog{Messages: catalog, Plurals: kit.Plurals("en")})
	if err := app.New(mux, app.WithGlobalCSS(ds.Globals()...), app.WithI18n(i18n.Config{DefaultLocale: "en", Supported: []string{"en"}, Bundle: b})).Mount("#app"); err != nil {
		println(err.Error())
	}
}
