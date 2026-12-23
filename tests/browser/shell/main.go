//go:build js && wasm

// Command shell renders an AppShell with a sticky NavBar, a NavRail longer than the
// screen whose footer has a fixed ID, and a BottomBar with a drawn icon, so that the
// browser suite can measure the page and count the copies of the side.
package main

import (
	"context"
	"fmt"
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
		items := make([]widgets.NavItem, 40)
		for i := range items {
			items[i] = widgets.NavItem{ID: fmt.Sprint("i", i), Label: kit.Lit(fmt.Sprint("Section ", i)), Icon: "\u25a3"}
		}
		return widgets.AppShell(ctx, widgets.AppShellOpts{Common: kit.Common{ID: "shell"}, NarrowSide: widgets.NarrowSideDrawer, SideLabel: kit.Lit("Sections"),
			Header: func(ctx context.Context) h.Node {
				return widgets.NavBar(ctx, widgets.NavBarOpts{Common: kit.Common{ID: "bar"}, Brand: kit.Lit("Gauges"), Sticky: true})
			},
			Side: func(ctx context.Context) h.Node {
				return widgets.NavRail(ctx, widgets.NavRailOpts{Common: kit.Common{ID: "rail"}, Groups: []widgets.NavGroup{{Items: items}},
					Footer: func(ctx context.Context) h.Node {
						return widgets.NewModeToggle(ctx, widgets.ModeToggleOpts{Common: kit.Common{ID: "side-mode"}}).Node(ctx)
					}})
			},
			Main: func(context.Context) h.Node { return h.H1(h.T("A short page")) },
			BottomBar: func(ctx context.Context) h.Node {
				return widgets.BottomBar(ctx, widgets.BottomBarOpts{Common: kit.Common{ID: "bottom"}, Items: []widgets.BottomBarItem{
					{ID: "bills", Label: kit.Lit("Bills"), Href: "/", Leading: func(ctx context.Context) h.Node {
						return widgets.Icon(ctx, widgets.IconOpts{Common: kit.Common{Size: kit.SizeSm}, Name: widgets.IconClock, Decorative: true})
					}},
				}})
			}})
	})
	mux.Handle("/long", func(ctx context.Context, _ *router.Context) h.Node {
		items := make([]widgets.NavItem, 40)
		for i := range items {
			items[i] = widgets.NavItem{ID: fmt.Sprint("l", i), Label: kit.Lit(fmt.Sprint("Section ", i)), Icon: "\u25a3"}
		}
		paragraphs := make([]h.Item, 60)
		for i := range paragraphs {
			paragraphs[i] = h.P(h.T(fmt.Sprint("Long line ", i, " to make the document tall enough to scroll well past the initial viewport.")))
		}
		return widgets.AppShell(ctx, widgets.AppShellOpts{Common: kit.Common{ID: "shell"},
			Header: func(ctx context.Context) h.Node {
				return widgets.NavBar(ctx, widgets.NavBarOpts{Common: kit.Common{ID: "bar"}, Brand: kit.Lit("Gauges"), Sticky: true})
			},
			Side: func(ctx context.Context) h.Node {
				return widgets.NavRail(ctx, widgets.NavRailOpts{Common: kit.Common{ID: "rail"}, Groups: []widgets.NavGroup{{Items: items}}})
			},
			Main: func(context.Context) h.Node {
				return h.Div(append([]h.Item{h.H1(h.T("A long page"))}, paragraphs...)...)
			}})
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
