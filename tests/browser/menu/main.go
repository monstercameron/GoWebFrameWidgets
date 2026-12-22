//go:build js && wasm

// Command menu renders Menu, ContextMenu, Menubar and SplitButton with the same
// entries, with and without icons and checks, so that the browser suite can check
// that the labels of one panel start at the same place. The page is in English at
// "/" and in Arabic at "/ar"; "/dark" and "/contrast" show the other colour modes.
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

// entries builds the menu of one variant: a plain entry, a submenu and a last
// entry, with a submenu inside the submenu.
func entries(variant string, text func(en, ar string) kit.Text) []widgets.MenuEntry {
	inner := []widgets.MenuEntry{
		{ID: "inbox", Label: text("Inbox", "الوارد")},
		{ID: "archive", Label: text("Archive", "الأرشيف"), Children: []widgets.MenuEntry{
			{ID: "year", Label: text("This year", "هذا العام")},
			{ID: "older", Label: text("Older", "أقدم"), Children: []widgets.MenuEntry{{ID: "all", Label: text("All", "الكل")}}},
		}},
	}
	outer := []widgets.MenuEntry{
		{ID: "title", Heading: true, Label: text("Message", "الرسالة")},
		{ID: "rename", Label: text("Rename", "إعادة التسمية"), Shortcut: "F2"},
		{ID: "move", Label: text("Move to", "نقل إلى"), Children: inner},
		{ID: "rule", Separator: true},
		{ID: "delete", Label: text("Delete", "حذف")},
	}
	switch variant {
	case "icon":
		outer[1].Icon = "\u270e"
	case "parenticon":
		outer[2].Icon = "\u2192"
	case "check":
		outer[1].Checked = rx.Const(true)
	case "innericon":
		inner[0].Icon = "\u2193"
	}
	return outer
}

// page draws every widget with every variant of the entries.
func page(locale, theme string) func(context.Context, *router.Context) h.Node {
	text := func(en, ar string) kit.Text {
		if locale == "ar" {
			return kit.Lit(ar)
		}
		return kit.Lit(en)
	}
	return func(ctx context.Context, _ *router.Context) h.Node {
		i18n.SetLocale(ctx, locale)
		i18n.SyncDocumentLang(ctx)
		var rows []h.Item
		for _, v := range []string{"plain", "icon", "parenticon", "check", "innericon"} {
			items := entries(v, text)
			rows = append(rows, h.Section(css.Style(css.Decls("display: flex; flex-wrap: wrap; gap: var(--fw-space-sm); padding: var(--fw-space-sm)")), h.Aria("label", v),
				widgets.Menu(ctx, widgets.MenuOpts{TriggerID: v + "-menu", Label: text("Menu", "قائمة"), Items: items}),
				widgets.Menubar(ctx, widgets.MenubarOpts{Label: text("Bar", "شريط"), Menus: []widgets.BarMenu{{ID: "file", TriggerID: v + "-menubar", Label: text("File", "ملف"), Items: items}}}),
				widgets.SplitButton(ctx, widgets.SplitButtonOpts{Common: kit.Common{ID: v + "-split"}, Label: text("Save", "حفظ"), MenuLabel: text("More", "المزيد"), Items: items}),
				widgets.ContextMenu(ctx, widgets.ContextMenuOpts{TriggerID: v + "-context", TargetStyle: widgets.ContextTargetOutlined, Label: text("Area", "منطقة"),
					Target: func(context.Context) h.Node { return h.T("\u2026") }, Items: items})))
		}
		return h.Main(append([]h.Item{h.Attr("data-theme", theme), css.Style(css.Decls("min-height: 100vh; background: var(--fw-bg); color: var(--fw-fg); font-family: var(--fw-font-body)")),
			h.H1(h.T("Menus"))}, rows...)...)
	}
}

func main() {
	mux := router.New(router.WithHashMode())
	mux.HandleIndex(page("en", "light"))
	mux.Handle("/ar", page("ar", "light"))
	mux.Handle("/dark", page("en", "dark"))
	mux.Handle("/contrast", page("en", "contrast"))
	b := i18n.NewBundle("en")
	for _, l := range []string{"en", "ar"} {
		catalog := maps.Clone(kit.Catalog(l))
		maps.Copy(catalog, widgets.Catalog(l))
		b.AddCatalog(l, i18n.Catalog{Messages: catalog, Plurals: kit.Plurals(l)})
	}
	if err := app.New(mux, app.WithGlobalCSS(ds.Globals()...), app.WithI18n(i18n.Config{DefaultLocale: "en", Supported: []string{"en", "ar"}, Bundle: b})).Mount("#app"); err != nil {
		println(err.Error())
	}
}
