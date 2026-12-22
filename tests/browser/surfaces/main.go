//go:build js && wasm

// Command surfaces renders a drawer that holds a form, so that the browser suite can
// check that BeforeClose keeps what was typed, that the first field gets the focus,
// that the drawer moves to its narrow edge while open, and that an AppShell without
// its own side trigger returns the focus to the button that opened the side.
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
		open, confirm, side := rx.New(false), rx.New(false), rx.New(false)
		name, asked := rx.New(""), rx.New("")
		field := &h.ElRef{}
		return h.Div(
			widgets.AppShell(ctx, widgets.AppShellOpts{Common: kit.Common{ID: "shell"}, NarrowSide: widgets.NarrowSideDrawer, HideSideTrigger: true, SideOpen: side, SideLabel: kit.Lit("Sections"),
				Header: func(ctx context.Context) h.Node {
					return kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{ID: "more"}, Label: kit.Lit("More"), OnClick: func() { side.Set(true) }})
				},
				Side: func(ctx context.Context) h.Node {
					return kit.Link(ctx, kit.LinkOpts{Label: kit.Lit("Home"), Href: "#/"})
				},
				Main: func(ctx context.Context) h.Node {
					return h.Div(h.H1(h.T("Surfaces")),
						kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{ID: "edit"}, Label: kit.Lit("Edit"), OnClick: func() { open.Set(true) }}),
						widgets.Dialog(ctx, widgets.DialogOpts{SurfaceOpts: widgets.SurfaceOpts{Common: kit.Common{ID: "plain"}, TriggerLabel: kit.Lit("Plain"), Title: kit.Lit("Plain"), CloseOnOutside: true}}),
						h.P(h.ID("asked"), h.Text(asked.Get)),
						widgets.Panel(ctx, widgets.PanelOpts{Common: kit.Common{ID: "bills"}, Padding: widgets.PaddingNone, Body: func(ctx context.Context) h.Node {
							return widgets.RecordList(ctx, widgets.RecordListOpts[string]{Label: kit.Lit("Bills"), Items: rx.Const([]string{"Rent", "Power", "Water"}),
								Key: func(s string) string { return s },
								Row: func(_ context.Context, s string) widgets.RecordRowOpts {
									return widgets.RecordRowOpts{Title: kit.Lit(s), Variant: widgets.RecordRowDivided}
								}})
						}}))
				}}),
			widgets.Drawer(ctx, widgets.DrawerOpts{NarrowEdge: widgets.EdgeBottom, Height: widgets.SheetHeightTall, SurfaceOpts: widgets.SurfaceOpts{
				Common: kit.Common{ID: "form"}, Open: open, Title: kit.Lit("Edit gauge"), Dismissible: true, CloseOnOutside: true, InitialFocus: field,
				BeforeClose: func(r widgets.CloseReason) bool {
					asked.Set(asked.Peek() + string(r) + " ")
					if name.Peek() == "" {
						return true
					}
					confirm.Set(true)
					return false
				},
				Body: func(ctx context.Context) h.Node {
					return h.Div(kit.TextField(ctx, kit.TextFieldOpts{Common: kit.Common{ID: "name", Attrs: []h.Item{h.Ref(field)}}, Label: kit.Lit("Name"), Value: name}),
						widgets.Menu(ctx, widgets.MenuOpts{TriggerID: "unit", Label: kit.Lit("Unit"), Items: []widgets.MenuEntry{{ID: "mm", Label: kit.Lit("Millimetres")}, {ID: "in", Label: kit.Lit("Inches")}}}))
				}}}),
			widgets.Dialog(ctx, widgets.DialogOpts{Alert: true, SurfaceOpts: widgets.SurfaceOpts{Common: kit.Common{ID: "ask"}, Open: confirm, Title: kit.Lit("Leave without saving?"), KeepOnEscape: true,
				Actions: []widgets.Action{{ID: "stay", Label: kit.Lit("Stay")}, {ID: "leave", Label: kit.Lit("Leave"), OnClick: func() { name.Set(""); open.Set(false) }}}}}))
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
