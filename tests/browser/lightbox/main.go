//go:build js && wasm

// Command lightbox renders the article the lightbox browser checks use: pictures
// opened from several places on one page, a one-picture viewer on its own route,
// and a switch to Arabic for the right-to-left checks.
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

// pictures alternate tall and wide, so both ratios are checked. The server
// generates each file at /full/ and /thumb/ and counts the requests.
var pictures = []widgets.LightboxImage{
	{Src: "/full/tall-a.svg", Thumb: "/thumb/tall-a.svg", Alt: kit.Lit("Tall survey"), Caption: kit.Lit("A tall survey picture"), Width: 600, Height: 1200},
	{Src: "/full/wide-a.svg", Thumb: "/thumb/wide-a.svg", Alt: kit.Lit("Wide survey"), Caption: kit.Lit("A wide survey picture"), Width: 1600, Height: 800},
	{Src: "/full/tall-b.svg", Thumb: "/thumb/tall-b.svg", Alt: kit.Lit("Second tall survey"), Caption: kit.Lit("A second tall picture"), Width: 600, Height: 1200},
	{Src: "/full/wide-b.svg", Thumb: "/thumb/wide-b.svg", Alt: kit.Lit("Second wide survey"), Caption: kit.Lit("A second wide picture"), Width: 1600, Height: 800},
}

func main() {
	mux := router.New(router.WithHashMode())
	changed, toggled := rx.New("none"), rx.New("none")
	mux.HandleIndex(func(ctx context.Context, _ *router.Context) h.Node {
		viewer := widgets.NewLightbox(ctx, widgets.LightboxOpts{
			Common: kit.Common{ID: "article"}, Images: pictures,
			OnChange: func(i int) { changed.Set("changed:" + strconv.Itoa(i)) },
			OnToggle: func(open bool) { toggled.Set("toggled:" + strconv.FormatBool(open)) },
		})
		return h.Main(h.ID("main"),
			h.H1(h.T("Field notes")),
			h.Div(h.ID("banner"), viewer.Trigger(0, h.ID("cover-link"), h.Image(pictures[0].Thumb, "Tall survey", h.ImageSize(120, 240)))),
			h.P(h.ID("prose"), h.T("The first wide survey was taken at dawn. "), viewer.Trigger(1, h.ID("prose-link"), h.T("See the wide survey"))),
			h.Div(h.ID("gallery"),
				viewer.Trigger(2, h.ID("gallery-link-2"), h.Image(pictures[2].Thumb, "Second tall survey", h.ImageSize(120, 240))),
				viewer.Trigger(3, h.ID("gallery-link-3"), h.Image(pictures[3].Thumb, "Second wide survey", h.ImageSize(240, 120)))),
			kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{ID: "open-code"}, Label: kit.Lit("Open the second wide survey"), OnClick: func() { viewer.Open(3) }}),
			kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{ID: "to-arabic"}, Label: kit.Lit("Arabic"), OnClick: func() { i18n.SetLocale(ctx, "ar") }}),
			h.P(h.ID("changed"), h.Text(changed.Get)), h.P(h.ID("toggled"), h.Text(toggled.Get)),
			viewer.Node(ctx), h.Div(h.ID("modal-root")))
	})
	mux.Handle("/one", func(ctx context.Context, _ *router.Context) h.Node {
		viewer := widgets.NewLightbox(ctx, widgets.LightboxOpts{Common: kit.Common{ID: "single"}, Images: pictures[:1]})
		return h.Main(h.ID("main"), viewer.Trigger(0, h.ID("single-link"), h.T("The only picture")), viewer.Node(ctx), h.Div(h.ID("modal-root")))
	})
	b := i18n.NewBundle("en")
	for _, locale := range []string{"en", "ar"} {
		catalog := maps.Clone(kit.Catalog(locale))
		maps.Copy(catalog, widgets.Catalog(locale))
		b.AddCatalog(locale, i18n.Catalog{Messages: catalog, Plurals: kit.Plurals(locale)})
	}
	theme := ds.Config{}
	if err := app.New(mux, app.WithGlobalCSS(theme.Globals()...), app.WithI18n(i18n.Config{DefaultLocale: "en", Supported: []string{"en", "ar"}, Bundle: b})).Mount("#app"); err != nil {
		println(err.Error())
	}
}
