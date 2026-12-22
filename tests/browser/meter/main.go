//go:build js && wasm

// Command meter renders a Meter with a target tick in each reading direction, and
// one without, so the browser suite can check where the tick falls.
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
)

func main() {
	mux := router.New(router.WithHashMode())
	mux.HandleIndex(func(ctx context.Context, _ *router.Context) h.Node {
		meter := func(id, dir string, target rx.Getter[float64]) h.Node {
			return h.Div(h.Attr("dir", dir), h.ID("wrap-"+id),
				kit.Meter(ctx, kit.MeterOpts{Common: kit.Common{ID: id}, Label: kit.Lit("Groceries"), Value: rx.Const(60.0), Max: 100,
					Target: target, TargetText: kit.Lit("Day 8 of 30")}))
		}
		return h.Main(h.ID("main"), h.TabIndex(-1),
			meter("ltr", "ltr", rx.Const(25.0)),
			meter("rtl", "rtl", rx.Const(25.0)),
			meter("plain", "ltr", nil))
	})
	b := i18n.NewBundle("en")
	catalog := maps.Clone(kit.Catalog("en"))
	b.AddCatalog("en", i18n.Catalog{Messages: catalog, Plurals: kit.Plurals("en")})
	if err := app.New(mux, app.WithGlobalCSS(ds.Globals()...), app.WithI18n(i18n.Config{DefaultLocale: "en", Supported: []string{"en"}, Bundle: b})).Mount("#app"); err != nil {
		println(err.Error())
	}
}
