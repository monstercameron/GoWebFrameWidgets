//go:build js && wasm

// Command multiselect renders MultiSelect across the page, without its batch
// actions, beside a sibling in a row and in a drawer, so that the browser suite
// can check where the actions, the chips and the popup are drawn. The page's hash
// picks the language, "#/ar", and the suite sets the colour mode on the root element.
package main

import (
	"context"
	"maps"

	"github.com/monstercameron/GoWebFrameWerks/app"
	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/i18n"
	"github.com/monstercameron/GoWebFrameWerks/router"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
	"github.com/monstercameron/GoWebFrameWidgets/widgets"
)

func options(locale string) []kit.Option {
	labels := []string{"Bills Checking", "Everyday Checking", "Emergency Savings", "Travel Card", "Supercalifragilisticexpialidociousaccount"}
	if locale == "ar" {
		labels = []string{"حساب الفواتير", "الحساب اليومي", "مدخرات الطوارئ", "بطاقة السفر", "الاستثمارات"}
	}
	out := make([]kit.Option, len(labels))
	for i, label := range labels {
		out[i] = kit.Option{Value: string(rune('a' + i)), Label: kit.Lit(label)}
	}
	return out
}

func page(ctx context.Context, rc *router.Context) h.Node {
	locale := rc.PeekPathValue("locale")
	i18n.SetLocale(ctx, locale)
	i18n.SyncDocumentLang(ctx)
	field := func(ctx context.Context, id string, noBatch bool, chosen ...string) h.Node {
		return kit.MultiSelect(ctx, kit.MultiSelectOpts{Common: kit.Common{ID: id}, Label: kit.Lit("Accounts " + id), Values: kit.NewList(chosen...), Options: options(locale), NoBatch: noBatch})
	}
	return h.Div(h.Data("page", "multiselect"), css.Style(css.Decls("color: var(--fw-fg); font-family: var(--fw-font-body)")), ds.Page(),
		h.Main(h.ID("main"), ds.ColStack, h.H1(h.T("Accounts")),
			widgets.Drawer(ctx, widgets.DrawerOpts{SurfaceOpts: widgets.SurfaceOpts{TriggerLabel: kit.Lit("Open drawer"), Title: kit.Lit("Rule"), Dismissible: true,
				Body: func(ctx context.Context) h.Node { return field(ctx, "drawer", false, "a") }}}),
			h.Div(h.ID("host"), field(ctx, "page", false, "a")),
			field(ctx, "bare", true, "a"),
			h.Div(ds.RowWrap, h.Div(h.ID("fit"), field(ctx, "row", false, "a")))),
		h.Div(h.ID("modal-root")))
}

func main() {
	mux := router.New(router.WithHashMode())
	mux.Handle("/{locale}", page)
	b := i18n.NewBundle("en")
	for _, l := range []string{"en", "es", "ar"} {
		catalog := maps.Clone(kit.Catalog(l))
		maps.Copy(catalog, widgets.Catalog(l))
		b.AddCatalog(l, i18n.Catalog{Messages: catalog, Plurals: kit.Plurals(l)})
	}
	if err := app.New(mux, app.WithGlobalCSS(ds.Globals()...), app.WithI18n(i18n.Config{DefaultLocale: "en", Supported: []string{"en", "es", "ar"}, Bundle: b})).Mount("#app"); err != nil {
		println(err.Error())
	}
}
