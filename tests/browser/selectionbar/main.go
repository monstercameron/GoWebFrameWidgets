//go:build js && wasm

// Command selectionbar renders a RecordList with a fixed SelectionBar over a
// BottomBar (the page at "/") and over no bar at all (the page at "/plain"), so the
// browser suite can check the bar's place, its Escape handling and focus, its menu,
// its disabled buttons and its live count, and the title links of the rows.
package main

import (
	"context"
	"fmt"
	"maps"
	"slices"
	"strings"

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
	page := func(withBottomBar bool) func(context.Context, *router.Context) h.Node {
		return func(ctx context.Context, _ *router.Context) h.Node {
			keys := make([]string, 40)
			for i := range keys {
				keys[i] = fmt.Sprintf("r%d", i+1)
			}
			items, selected, selecting := rx.NewEqual(keys, slices.Equal[[]string]), rx.NewEqual([]string(nil), slices.Equal[[]string]), rx.New(false)
			opened, done := rx.New(""), rx.New("")
			main := func(ctx context.Context) h.Node {
				return h.Div(
					kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{ID: "select"}, Label: kit.Lit("Select"), OnClick: func() { selecting.Set(true) }}),
					kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{ID: "drop"}, Label: kit.Lit("Drop r3"), OnClick: func() {
						items.Set(slices.DeleteFunc(slices.Clone(items.Peek()), func(k string) bool { return k == "r3" }))
					}}),
					widgets.Dialog(ctx, widgets.DialogOpts{SurfaceOpts: widgets.SurfaceOpts{Common: kit.Common{ID: "dlg"}, TriggerLabel: kit.Lit("Dialog"), Title: kit.Lit("A dialog")}}),
					h.P(h.ID("opened"), h.Text(opened.Get)),
					h.P(h.ID("done"), h.Text(done.Get)),
					widgets.RecordList(ctx, widgets.RecordListOpts[string]{Label: kit.Lit("Bills"), Items: items.Get, Key: func(k string) string { return k },
						Row: func(_ context.Context, k string) widgets.RecordRowOpts {
							row := widgets.RecordRowOpts{Common: kit.Common{ID: "row-" + k}, Title: kit.Lit("Bill " + k), Description: kit.Lit("A line of text under the title of " + k),
								Metadata: kit.Lit("Checked today"), SelectKey: k, Selected: selected, Selecting: selecting}
							switch k {
							case "r1":
								row.Href = "#/other"
								row.MetadataTone = widgets.ToneWarning
								row.Actions = []widgets.Action{{ID: "edit", Label: kit.Lit("Edit r1")}}
							case "r2":
								row.OnOpen = func() { opened.Set(k) }
							}
							return row
						}}),
					h.P(h.ID("end"), h.T("The end of the page")),
					h.Div(h.ID("modal-root")))
			}
			bar := func(ctx context.Context) h.Node {
				return widgets.SelectionBar(ctx, widgets.SelectionBarOpts{Common: kit.Common{ID: "bar"}, Label: kit.Lit("Bill actions"), Selected: selected, Open: selecting,
					All: items.Get, Fixed: true,
					Commands: []widgets.SelectionAction{
						{Action: widgets.Action{ID: "done", Label: kit.Lit("Mark done"), Variant: kit.Secondary}},
						{Action: widgets.Action{ID: "move", Label: kit.Lit("Move"), Variant: kit.Secondary}, Children: []widgets.MenuEntry{{ID: "move-a", Label: kit.Lit("To account A")}, {ID: "move-b", Label: kit.Lit("To account B")}}},
					},
					OnAction: func(id string, keys []string) { done.Set(id + ":" + strings.Join(keys, ",")) }})
			}
			if !withBottomBar {
				return h.Div(main(ctx), bar(ctx))
			}
			return widgets.AppShell(ctx, widgets.AppShellOpts{Common: kit.Common{ID: "shell"},
				Main: func(ctx context.Context) h.Node { return h.Div(main(ctx), bar(ctx)) },
				BottomBar: func(ctx context.Context) h.Node {
					return widgets.BottomBar(ctx, widgets.BottomBarOpts{Common: kit.Common{ID: "bottom"}, Label: kit.Lit("Main"), Items: []widgets.BottomBarItem{
						{ID: "home", Label: kit.Lit("Home"), Icon: "\u2302", Href: "/"},
						{ID: "other", Label: kit.Lit("Other"), Icon: "\u25a4", Href: "/other"},
					}})
				}})
		}
	}
	mux.HandleIndex(page(true))
	mux.Handle("/other", page(true))
	mux.Handle("/plain", page(false))
	b := i18n.NewBundle("en")
	catalog := maps.Clone(kit.Catalog("en"))
	maps.Copy(catalog, widgets.Catalog("en"))
	b.AddCatalog("en", i18n.Catalog{Messages: catalog, Plurals: kit.Plurals("en")})
	if err := app.New(mux, app.WithGlobalCSS(ds.Globals()...), app.WithI18n(i18n.Config{DefaultLocale: "en", Supported: []string{"en"}, Bundle: b})).Mount("#app"); err != nil {
		println(err.Error())
	}
}
