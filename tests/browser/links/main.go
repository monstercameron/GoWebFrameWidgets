//go:build js && wasm

// Command links renders kit.Link in sentences and on its own, in both reading
// directions. The browser suite measures which of them a finger can hit and that
// the ones in a sentence still wrap with the text.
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

// words is the text of one scene.
type words struct{ before, inside, after, short, alone, long string }

var (
	english = words{
		before: "Your data stays in this browser until you ",
		inside: "download a copy of everything you have entered",
		after:  " and keep it somewhere safe, such as another device.",
		short:  "Go", alone: "Back up your data",
		long: "Read how a backup is made, what it holds and how to restore it on another device",
	}
	arabic = words{
		before: "تبقى بياناتك في هذا المتصفح حتى ",
		inside: "تنزيل نسخة من كل ما أدخلته في التطبيق",
		after:  " وحفظها في مكان آمن، مثل جهاز آخر.",
		short:  "ابدأ", alone: "انسخ بياناتك احتياطيا",
		long: "اقرأ كيف تنشأ النسخة الاحتياطية وما الذي تحتويه وكيف تستعيدها على جهاز آخر",
	}
)

// scene draws every link once, with ids that start with name.
func scene(ctx context.Context, name, dir, mode string, w words) h.Node {
	link := func(id, label string, o kit.LinkOpts) h.Node {
		o.ID, o.Label = name+"-"+id, kit.Lit(label)
		if o.Href == "" && o.HrefFn == nil {
			o.Href = "/followed"
		}
		return kit.Link(ctx, o)
	}
	sentence := func(id string, o kit.LinkOpts) h.Node {
		return h.Div(
			h.P(ds.Prose, h.ID(name+"-"+id+"-p"), h.T(w.before), link(id, w.inside, o), h.T(w.after)),
			// The same words without a link: what the paragraph should measure.
			h.P(ds.Prose, h.ID(name+"-"+id+"-twin"), h.T(w.before+w.inside+w.after)))
	}
	alone := func(id, label string, o kit.LinkOpts) h.Node {
		o.Standalone = true
		return h.Div(link(id, label, o))
	}
	return h.Div(h.ID(name), h.Attr("dir", dir), h.Attr("data-theme", mode), ds.Panel, ds.ColStack,
		sentence("inherit", kit.LinkOpts{Inherit: true}),
		h.Div(link("plain", w.alone, kit.LinkOpts{})),
		alone("alone", w.alone, kit.LinkOpts{}),
		alone("alone-inherit", w.alone, kit.LinkOpts{Inherit: true}),
		alone("alone-sm", w.alone, kit.LinkOpts{Common: kit.Common{Size: kit.SizeSm}}),
		alone("alone-off", w.alone, kit.LinkOpts{Common: kit.Common{Disabled: rx.Const(true)}}),
		alone("alone-fn", w.alone, kit.LinkOpts{HrefFn: rx.Const("/followed")}),
		alone("alone-new", w.alone, kit.LinkOpts{External: true, Href: "https://example.com/"}),
		alone("alone-long", w.long, kit.LinkOpts{External: true, Href: "https://example.com/"}),
		alone("alone-short", w.short, kit.LinkOpts{}),
		h.Div(ds.RowWrap, h.ID(name+"-row"),
			kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{ID: name + "-button"}, Label: kit.Lit(w.short)}),
			link("beside", w.alone, kit.LinkOpts{Standalone: true})),
		widgets.Descriptions(ctx, widgets.DescriptionsOpts{Common: kit.Common{ID: name + "-facts"}, Items: []widgets.Description{
			{Term: kit.Lit(w.short), Content: func(context.Context) h.Node {
				return link("fact", w.alone, kit.LinkOpts{Standalone: true})
			}}}}),
		widgets.Banner(ctx, widgets.BannerOpts{Common: kit.Common{ID: name + "-banner"}, Text: kit.Lit(w.short), LinkLabel: kit.Lit(w.alone), LinkHref: "/followed"}),
		widgets.Footer(ctx, widgets.FooterOpts{Common: kit.Common{ID: name + "-footer"}, Label: kit.Lit(name), Cells: []widgets.FooterCell{
			{Label: kit.Lit(w.short), Links: []widgets.FooterLink{{Label: kit.Lit(w.short), Href: "/a"}, {Label: kit.Lit(w.alone), Href: "/b"}, {Label: kit.Lit(w.long), Href: "/c"}}},
			{Label: kit.Lit(w.short), LinkDirection: widgets.DirectionColumn, Links: []widgets.FooterLink{{Label: kit.Lit(w.short), Href: "/d"}, {Label: kit.Lit(w.alone), Href: "/e"}}},
		}}))
}

func main() {
	mux := router.New(router.WithHashMode())
	mux.HandleIndex(func(ctx context.Context, _ *router.Context) h.Node {
		return h.Main(h.ID("main"), h.TabIndex(-1),
			scene(ctx, "en", "ltr", "light", english),
			scene(i18n.WithLocale(ctx, "ar"), "ar", "rtl", "dark", arabic))
	})
	mux.Handle("/followed", func(context.Context, *router.Context) h.Node { return h.P(h.ID("followed"), h.T("followed")) })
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
