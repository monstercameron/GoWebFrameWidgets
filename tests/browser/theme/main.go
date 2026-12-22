//go:build js && wasm

// Command theme renders a page whose design configuration changes at runtime, so
// that the browser suite can check ds.Bind on the page and in a dialog.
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

func main() {
	mux := router.New(router.WithHashMode())
	mux.HandleIndex(func(ctx context.Context, _ *router.Context) h.Node {
		cfg := rx.NewEqual(ds.Config{}, ds.Config.Equal)
		mode, open := rx.New("light"), rx.New(false)
		set := func(id string, c ds.Config) h.Node {
			return kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{ID: id}, Label: kit.Lit(id), OnClick: func() { cfg.Set(c) }})
		}
		// The page mounts after #modal-root is in the document, or the dialog would
		// go to the end of the body (FRAMEWORK_ERRORS.md, FW-049).
		ready := rx.New(false)
		page := func(ctx context.Context) h.Node {
			return h.Main(h.ID("main"), h.TabIndex(-1),
				set("teal", ds.Config{Accent: ds.Accents[1].Colour, Corners: ds.CornersRound, Density: ds.DensityComfortable}),
				set("bad", ds.Config{Accent: ds.Pair{Light: "re;d"}}),
				set("stock", ds.Config{}),
				kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{ID: "dark"}, Label: kit.Lit("dark"), OnClick: func() { mode.Set("dark") }}),
				kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{ID: "open"}, Label: kit.Lit("open"), OnClick: func() { open.Set(true) }}),
				widgets.Dialog(ctx, widgets.DialogOpts{SurfaceOpts: widgets.SurfaceOpts{Common: kit.Common{ID: "dlg"}, Open: open, Title: kit.Lit("Inside"),
					Body: func(ctx context.Context) h.Node {
						return kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{ID: "inner"}, Label: kit.Lit("inner")})
					}}}))
		}
		return h.Div(append(ds.Bind(cfg.Get, mode.Get), h.ID("root"), h.BindAttr("data-theme", mode.Get),
			h.OnMount(func(context.Context, *h.ElRef) { ready.Set(true) }),
			h.If(ready.Get, page), h.Div(h.ID("modal-root")))...)
	})
	b := i18n.NewBundle("en")
	catalog := maps.Clone(kit.Catalog("en"))
	maps.Copy(catalog, widgets.Catalog("en"))
	b.AddCatalog("en", i18n.Catalog{Messages: catalog, Plurals: kit.Plurals("en")})
	if err := app.New(mux, app.WithGlobalCSS(ds.Globals()...), app.WithI18n(i18n.Config{DefaultLocale: "en", Supported: []string{"en"}, Bundle: b})).Mount("#app"); err != nil {
		println(err.Error())
	}
}
