//go:build js && wasm

// Command spotlight renders a Spotlight over controls that the browser suite
// points at, so the suite can check the ring, the scroll, the note, focus and the
// clearing rules.
package main

import (
	"context"
	"maps"

	"github.com/monstercameron/GoWebFrameWerks/app"
	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/i18n"
	"github.com/monstercameron/GoWebFrameWerks/router"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
	"github.com/monstercameron/GoWebFrameWidgets/widgets"
)

// The spacers push the last control well below the fold, so a press has to scroll.
var (
	spacer = ds.Lazy{Build: func() css.Sheet { return css.Style(css.Decls("min-block-size: 100vh")) }}
	tail   = ds.Lazy{Build: func() css.Sheet { return css.Style(css.Decls("min-block-size: 100vh")) }}
)

func main() {
	mux := router.New(router.WithHashMode())
	// One spotlight for the whole app, so a route change reaches the one that rings.
	var spot *widgets.Spotlight
	setup := func(ctx context.Context) context.Context {
		spot = widgets.NewSpotlight(ctx, widgets.SpotlightOpts{Common: kit.Common{ID: "spot"}})
		return ctx
	}
	mux.Layout(func(ctx context.Context, _ *router.Context, outlet h.Node) h.Node {
		return h.Div(h.ID("shell"),
			h.Nav(h.ID("nav"),
				kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{ID: "go-home"}, Label: kit.Lit("Home"), Variant: kit.Ghost, OnClick: func() { router.From(ctx).Navigate("/") }}),
				kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{ID: "go-other"}, Label: kit.Lit("Other"), Variant: kit.Ghost, OnClick: func() { router.From(ctx).Navigate("/other") }})),
			outlet,
			spot.Note(ctx, kit.Lit("Close")))
	}, func(r *router.Mux) {
		r.HandleIndex(func(ctx context.Context, _ *router.Context) h.Node {
			topShown := rx.New(false)
			exported := rx.New("no")
			return h.Main(h.ID("main"), h.TabIndex(-1),
				h.Div(h.If(topShown.Get, func(ctx context.Context) h.Node {
					return h.Div(h.ID("dup-top"), kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{ID: "dup-top-button", Attrs: []h.Item{spot.Target("dup")}}, Label: kit.Lit("Save (top)")}))
				}),
					kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{ID: "add-top"}, Label: kit.Lit("Add top"), OnClick: func() { topShown.Set(true) }})),
				h.Div(h.ID("controls"),
					kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{ID: "point-export"}, Label: kit.Lit("Point at export"),
						OnClick: func() { spot.Point("export", kit.Lit("Export is here")) }}),
					kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{ID: "point-again"}, Label: kit.Lit("Point at export again"),
						OnClick: func() { spot.Point("export", kit.Lit("Export is here")) }}),
					kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{ID: "point-missing"}, Label: kit.Lit("Point at missing"),
						OnClick: func() { spot.Point("missing", kit.Lit("Nothing to see")) }}),
					kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{ID: "point-dup"}, Label: kit.Lit("Point at dup"),
						OnClick: func() { spot.Point("dup", kit.Lit("Save is here")) }}),
					kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{ID: "clear"}, Label: kit.Lit("Clear"), OnClick: spot.Clear}),
					h.P(h.ID("current"), h.Text(func(t *rx.Track) string { return spot.Current(t) }))),
				h.Div(spacer.Sheet()), h.Div(spacer.Sheet()), h.Div(spacer.Sheet()),
				h.Div(h.ID("export"), kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{ID: "export-button", Attrs: []h.Item{spot.Target("export")}}, Label: kit.Lit("Export"), OnClick: func() { exported.Set("yes") }}), h.P(h.ID("exported"), h.Text(exported.Get))),
				h.Div(h.ID("dup-bottom"), kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{ID: "dup-bottom-button", Attrs: []h.Item{spot.Target("dup")}}, Label: kit.Lit("Save (bottom)")})),
				h.Div(h.ID("tail"), tail.Sheet()))
		})
		r.Handle("/other", func(ctx context.Context, _ *router.Context) h.Node {
			return h.Main(h.ID("main"), h.TabIndex(-1), h.H1(h.T("Other page")))
		})
	})
	b := i18n.NewBundle("en")
	catalog := maps.Clone(kit.Catalog("en"))
	maps.Copy(catalog, widgets.Catalog("en"))
	b.AddCatalog("en", i18n.Catalog{Messages: catalog, Plurals: kit.Plurals("en")})
	if err := app.New(mux, app.WithSetup(setup), app.WithGlobalCSS(ds.Globals()...), app.WithI18n(i18n.Config{DefaultLocale: "en", Supported: []string{"en"}, Bundle: b})).Mount("#app"); err != nil {
		println(err.Error())
	}
}
