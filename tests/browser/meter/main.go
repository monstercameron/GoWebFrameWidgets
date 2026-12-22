//go:build js && wasm

// Command meter renders a Meter with a target tick in each reading direction, and
// one without, so the browser suite can check where the tick falls. It also renders
// meters with and without ranges, whose value a button moves from 0 to 100.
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
		saved := rx.New(0.0)
		ranged := func(id, dir string, o kit.MeterOpts) h.Node {
			o.Common.ID, o.Label, o.Value = id, kit.Lit("Saved so far"), saved.Get
			return h.Div(h.Attr("dir", dir), h.ID("wrap-"+id), kit.Meter(ctx, o))
		}
		return h.Main(h.ID("main"), h.TabIndex(-1),
			kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{ID: "fill"}, Label: kit.Lit("Fill"), OnClick: func() { saved.Set(100) }}),
			ranged("bare", "ltr", kit.MeterOpts{}),
			ranged("bare-rtl", "rtl", kit.MeterOpts{}),
			ranged("optimum", "ltr", kit.MeterOpts{Optimum: kit.F(100)}),
			ranged("mid", "ltr", kit.MeterOpts{MidLabel: kit.Lit("Of $9,300")}),
			ranged("low", "ltr", kit.MeterOpts{Low: kit.F(20), Optimum: kit.F(100)}),
			ranged("both", "ltr", kit.MeterOpts{Low: kit.F(20), High: kit.F(80)}),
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
