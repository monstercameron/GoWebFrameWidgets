//go:build js && wasm

// Command bottombar renders an AppShell with a BottomBar, a long page that ends in
// a footer, and a Toaster, so the browser suite can check the bar's place on the
// page, the room it leaves at the end of the scroll and the toasts above it.
package main

import (
	"context"
	"fmt"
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
	open := rx.New(false)
	page := func(ctx context.Context, _ *router.Context) h.Node {
		toaster := widgets.NewToaster(ctx, widgets.ToasterOpts{Common: kit.Common{ID: "toaster"}})
		rows := make([]h.Item, 0, 61)
		for i := 1; i <= 60; i++ {
			rows = append(rows, h.P(h.T(fmt.Sprintf("Row %d", i))))
		}
		rows = append(rows, h.P(h.ID("last-row"), h.T("The last row")))
		bar := func(ctx context.Context) h.Node {
			return widgets.BottomBar(ctx, widgets.BottomBarOpts{Common: kit.Common{ID: "bottom"}, Label: kit.Lit("Main"), Items: []widgets.BottomBarItem{
				{ID: "home", Label: kit.Lit("Home"), Icon: "\u2302", Href: "/"},
				{ID: "documents", Label: kit.Lit("Documents"), Icon: "\u25a4", Href: "/other", Badge: kit.Lit("3")},
				{ID: "more", Label: kit.Lit("A label much longer than a bar can hold"), Icon: "\u2630", Open: open.Get, OnClick: func() { open.Set(!open.Peek()) }},
			}})
		}
		return widgets.AppShell(ctx, widgets.AppShellOpts{
			Common: kit.Common{ID: "shell"},
			Main: func(ctx context.Context) h.Node {
				return h.Div(
					kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{ID: "show-toast"}, Label: kit.Lit("Show a toast"), OnClick: func() {
						toaster.Show(widgets.Toast{ID: "saved", Text: kit.Lit("Saved"), Duration: -1})
					}}),
					kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{ID: "to-arabic"}, Label: kit.Lit("Arabic"), OnClick: func() { i18n.SetLocale(ctx, "ar") }}),
					h.Div(rows...),
					toaster.Node(ctx),
					h.Div(h.ID("modal-root")),
				)
			},
			Footer:    func(context.Context) h.Node { return h.P(h.ID("foot"), h.T("The footer")) },
			BottomBar: bar,
		})
	}
	mux.HandleIndex(page)
	mux.Handle("/other", page)
	mux.Handle("/other/deep", page)
	b := i18n.NewBundle("en")
	for _, locale := range []string{"en", "ar"} {
		catalog := maps.Clone(kit.Catalog(locale))
		maps.Copy(catalog, widgets.Catalog(locale))
		b.AddCatalog(locale, i18n.Catalog{Messages: catalog, Plurals: kit.Plurals(locale)})
	}
	if err := app.New(mux, app.WithGlobalCSS(ds.Globals()...), app.WithI18n(i18n.Config{DefaultLocale: "en", Supported: []string{"en", "ar"}, Bundle: b})).Mount("#app"); err != nil {
		println(err.Error())
	}
}
