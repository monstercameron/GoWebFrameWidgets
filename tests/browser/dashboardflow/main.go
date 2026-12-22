//go:build js && wasm

// Command dashboardflow renders two DashboardFlow grids over the same tiles, one
// with Fill, so that the browser suite can check the order, the widths, Fill at each
// breakpoint, what a move keeps (the node, what was typed, the keyboard focus) and
// the single column on a phone.
package main

import (
	"context"
	"maps"
	"slices"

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
		const q, half, full = widgets.DashboardQuarter, widgets.DashboardHalf, widgets.DashboardFull
		tiles := rx.NewEqual([]widgets.DashboardFlowTile{{ID: "a", Span: q}, {ID: "b", Span: q}, {ID: "c", Span: half}, {ID: "d", Span: q}, {ID: "e", Span: full}}, slices.Equal[[]widgets.DashboardFlowTile])
		edit := func(change func([]widgets.DashboardFlowTile) []widgets.DashboardFlowTile) {
			tiles.Set(change(slices.Clone(tiles.Peek())))
		}
		toFront := func(id string) {
			edit(func(t []widgets.DashboardFlowTile) []widgets.DashboardFlowTile {
				i := slices.IndexFunc(t, func(x widgets.DashboardFlowTile) bool { return x.ID == id })
				tile := t[i]
				return slices.Insert(slices.Delete(t, i, i+1), 0, tile)
			})
		}
		grid := func(name string, fill bool) h.Node {
			return h.Div(widgets.DashboardFlow(ctx, widgets.DashboardFlowOpts{Common: kit.Common{ID: name}, Label: kit.Lit(name), Fill: fill, Tiles: tiles.Get,
				Tile: func(ctx context.Context, id string) widgets.PanelOpts {
					return widgets.PanelOpts{Common: kit.Common{ID: name + "-" + id}, Title: kit.Lit("Tile " + id), Body: func(ctx context.Context) h.Node {
						return h.Div(kit.TextField(ctx, kit.TextFieldOpts{Common: kit.Common{ID: name + "-in-" + id}, Label: kit.Lit("Note " + id), Value: rx.New("")}),
							kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{ID: name + "-front-" + id}, Label: kit.Lit("To front " + id), OnClick: func() { toFront(id) }}))
					}}
				}}))
		}
		return h.Main(h.ID("main"), h.TabIndex(-1), h.H1(h.T("Dashboard")),
			kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{ID: "hide-b"}, Label: kit.Lit("Hide b"), OnClick: func() {
				edit(func(t []widgets.DashboardFlowTile) []widgets.DashboardFlowTile {
					return slices.DeleteFunc(t, func(x widgets.DashboardFlowTile) bool { return x.ID == "b" })
				})
			}}),
			kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{ID: "add-f"}, Label: kit.Lit("Add f"), OnClick: func() {
				edit(func(t []widgets.DashboardFlowTile) []widgets.DashboardFlowTile {
					return append(slices.DeleteFunc(t, func(x widgets.DashboardFlowTile) bool { return x.ID == "f" }), widgets.DashboardFlowTile{ID: "f", Span: q})
				})
			}}),
			kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{ID: "wider-a"}, Label: kit.Lit("Make a wider"), OnClick: func() {
				edit(func(t []widgets.DashboardFlowTile) []widgets.DashboardFlowTile {
					i := slices.IndexFunc(t, func(x widgets.DashboardFlowTile) bool { return x.ID == "a" })
					t[i].Span = half
					return t
				})
			}}),
			grid("plain", false), grid("filled", true))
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
