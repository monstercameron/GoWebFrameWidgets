//go:build js && wasm

// Command stacking renders a drawer whose body holds a closed dialog, and a dialog, a
// command palette and a viewer that are mounted before the drawer, so that the browser
// suite can check that the surface opened last is on top whatever was mounted first. The
// route /open mounts the drawer already open, and /both the drawer and its dialog.
package main

import (
	"context"
	"maps"
	"strconv"

	"github.com/monstercameron/GoWebFrameWerks/app"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/i18n"
	"github.com/monstercameron/GoWebFrameWerks/router"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
	"github.com/monstercameron/GoWebFrameWidgets/widgets"
)

func page(drawerOpen, askOpen bool) func(context.Context, *router.Context) h.Node {
	return func(ctx context.Context, _ *router.Context) h.Node {
		i18n.SyncDocumentLang(ctx)
		drawer, ask, early, palette, viewer := rx.New(drawerOpen), rx.New(askOpen), rx.New(false), rx.New(false), rx.New(false)
		name, size, unit, log := rx.New(""), rx.New(""), rx.New(""), rx.New("")
		presses := rx.New(0)
		note := func(s string) { log.Set(log.Peek() + s + " ") }
		pick := func(ctx context.Context, id string, run func()) h.Node {
			return kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{ID: id}, Label: kit.Lit(id), Variant: kit.Outline, OnClick: run})
		}
		pageToasts := widgets.NewToaster(ctx, widgets.ToasterOpts{Common: kit.Common{ID: "page-toasts", AriaLabel: kit.Lit("Page notifications")}, Position: widgets.ToastTopStart})
		box := widgets.NewLightbox(ctx, widgets.LightboxOpts{Open: viewer, Images: []widgets.LightboxImage{{Src: "/dial.svg", Alt: kit.Lit("Dial"), Width: 64, Height: 64}}})
		return h.Main(h.H1(h.T("Stacking")),
			pick(ctx, "edit", func() { drawer.Set(true) }), pick(ctx, "first", func() { early.Set(true) }), pick(ctx, "ar", func() { i18n.SetLocale(ctx, "ar") }),
			h.P(h.ID("log"), h.Text(log.Get)), h.P(h.ID("presses"), h.Text(func(t *rx.Track) string { return strconv.Itoa(presses.Get(t)) })),
			pageToasts.Node(ctx), box.Node(ctx),
			widgets.CommandPalette(ctx, widgets.CommandOpts{Open: palette, Commands: []widgets.Command{{ID: "zero", Label: kit.Lit("Set zero"), OnRun: func() { note("zero") }}}}),
			widgets.Dialog(ctx, widgets.DialogOpts{SurfaceOpts: widgets.SurfaceOpts{Common: kit.Common{ID: "early"}, Open: early, Title: kit.Lit("Mounted first"), Width: widgets.WidthLg, CloseOnOutside: true, Dismissible: true,
				Body: func(ctx context.Context) h.Node {
					return h.Div(pick(ctx, "early-press", func() { presses.Set(presses.Peek() + 1) }), pick(ctx, "early-edit", func() { drawer.Set(true) }))
				}}}),
			widgets.Drawer(ctx, widgets.DrawerOpts{NarrowEdge: widgets.EdgeBottom, Height: widgets.SheetHeightTall, SurfaceOpts: widgets.SurfaceOpts{Common: kit.Common{ID: "form"}, Open: drawer, Title: kit.Lit("Edit gauge"), Width: widgets.WidthLg, Dismissible: true, CloseOnOutside: true,
				Body: func(ctx context.Context) h.Node {
					return h.Div(kit.TextField(ctx, kit.TextFieldOpts{Common: kit.Common{ID: "name"}, Label: kit.Lit("Name"), Value: name}),
						pick(ctx, "remove", func() { ask.Set(true) }), pick(ctx, "drawer-first", func() { early.Set(true) }),
						pick(ctx, "drawer-palette", func() { palette.Set(true) }), pick(ctx, "drawer-viewer", func() { viewer.Set(true) }),
						pick(ctx, "drawer-toast", func() { pageToasts.Show(widgets.Toast{Title: kit.Lit("From the page"), Duration: -1}) }),
						question(ctx, ask, early, size, unit, note, pick))
				}}}))
	}
}

// question is the dialog inside the drawer's body.
func question(ctx context.Context, ask, early *rx.Signal[bool], size, unit *rx.Signal[string], note func(string), pick func(context.Context, string, func()) h.Node) h.Node {
	return widgets.Dialog(ctx, widgets.DialogOpts{Alert: true, SurfaceOpts: widgets.SurfaceOpts{Common: kit.Common{ID: "ask"}, Open: ask, Title: kit.Lit("Remove the gauge?"), Width: widgets.WidthLg,
		Body: func(ctx context.Context) h.Node {
			toasts := widgets.NewToaster(ctx, widgets.ToasterOpts{Common: kit.Common{ID: "ask-toasts", AriaLabel: kit.Lit("Dialog notifications")}})
			return h.Div(
				kit.Select(ctx, kit.SelectOpts{Common: kit.Common{ID: "size"}, Label: kit.Lit("Size"), Value: size, Searchable: true, Options: []kit.Option{{Value: "s", Label: kit.Lit("Small")}, {Value: "l", Label: kit.Lit("Large")}}}),
				widgets.Menu(ctx, widgets.MenuOpts{TriggerID: "unit", Label: kit.Lit("Unit"), Items: []widgets.MenuEntry{
					{ID: "mm", Label: kit.Lit("Millimetres"), OnSelect: func() { unit.Set("mm") }}, {ID: "in", Label: kit.Lit("Inches"), OnSelect: func() { unit.Set("in") }}}}),
				h.P(h.ID("picked"), h.Text(func(t *rx.Track) string { return size.Get(t) + "/" + unit.Get(t) })),
				pick(ctx, "toast", func() {
					toasts.Show(widgets.Toast{Title: kit.Lit("Copied"), Duration: -1, ActionLabel: kit.Lit("Undo copy"), OnAction: func() { note("undo") }})
				}),
				pick(ctx, "ask-first", func() { early.Set(true) }), toasts.Node(ctx))
		},
		Actions: []widgets.Action{{ID: "keep", Label: kit.Lit("Keep")},
			{ID: "swap", Label: kit.Lit("Swap"), OnClick: func() { early.Set(true) }}}}})
}

func main() {
	mux := router.New(router.WithHashMode())
	mux.HandleIndex(page(false, false))
	mux.Handle("/open", page(true, false))
	mux.Handle("/both", page(true, true))
	b := i18n.NewBundle("en")
	for _, locale := range []string{"en", "ar"} {
		catalog, plurals := maps.Clone(kit.Catalog(locale)), maps.Clone(kit.Plurals(locale))
		maps.Copy(catalog, widgets.Catalog(locale))
		maps.Copy(plurals, widgets.Plurals(locale))
		b.AddCatalog(locale, i18n.Catalog{Messages: catalog, Plurals: plurals})
	}
	if err := app.New(mux, app.WithGlobalCSS(ds.Globals()...), app.WithI18n(i18n.Config{DefaultLocale: "en", Supported: []string{"en", "ar"}, Bundle: b})).Mount("#app"); err != nil {
		println(err.Error())
	}
}
