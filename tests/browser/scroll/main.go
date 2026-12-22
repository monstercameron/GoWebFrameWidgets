//go:build js && wasm

// Command scroll renders the scroll widgets on a long page, with the window as the
// scroller or, with ?scroller=pane, a pane, so the browser suite can check where
// they show, where they go and where focus lands.
package main

import (
	"context"
	"maps"
	"strconv"

	"github.com/monstercameron/GoWebFrameWerks/app"
	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/i18n"
	"github.com/monstercameron/GoWebFrameWerks/router"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
	"github.com/monstercameron/GoWebFrameWidgets/widgets"
)

// paneSheet makes the pane the height of the viewport, so that the window cannot
// scroll and only the pane does.
var paneSheet = ds.Lazy{Build: func() css.Sheet {
	return css.Style(css.Decls("position: relative; height: 100vh; overflow: auto"))
}}

func main() {
	mux := router.New()
	mux.HandleIndex(func(ctx context.Context, rc *router.Context) h.Node {
		pane := rc.PeekQuery("scroller") == "pane"
		scroller := ""
		if pane {
			scroller = "pane"
		}
		top := widgets.NewBackToTop(ctx, widgets.BackToTopOpts{Common: kit.Common{ID: "top"}, Scroller: scroller})
		items := []h.Item{top.Top(), h.Button(h.T("First item"))}
		for i := 1; i <= 200; i++ {
			items = append(items, h.P(h.T("Row "+strconv.Itoa(i))))
		}
		back := top.Button(ctx, kit.Lit("Back to top"))
		if pane {
			return h.Main(h.ID("main"), h.TabIndex(-1), h.Div(append([]h.Item{h.ID("pane"), paneSheet.Sheet()}, items...)...), back)
		}
		return h.Main(append([]h.Item{h.ID("main"), h.TabIndex(-1)}, append(items, back)...)...)
	})
	b := i18n.NewBundle("en")
	catalog := maps.Clone(kit.Catalog("en"))
	maps.Copy(catalog, widgets.Catalog("en"))
	b.AddCatalog("en", i18n.Catalog{Messages: catalog, Plurals: kit.Plurals("en")})
	if err := app.New(mux, app.WithGlobalCSS(ds.Globals()...), app.WithI18n(i18n.Config{DefaultLocale: "en", Supported: []string{"en"}, Bundle: b})).Mount("#app"); err != nil {
		println(err.Error())
	}
}
