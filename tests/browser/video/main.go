//go:build js && wasm

// Command video renders the Video and Embed widgets so that the browser suite can
// check their players, facades, focus, modifier clicks and aspect boxes.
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
	played := rx.New("none")
	mux.HandleIndex(func(ctx context.Context, _ *router.Context) h.Node {
		captions := []widgets.VideoTrack{{Src: "/video/sample.en.vtt", Lang: "en", Label: kit.Lit("English"), Default: true}}
		video := func(id string, aspect widgets.VideoAspect) h.Node {
			return widgets.Video(ctx, widgets.VideoOpts{Common: kit.Common{ID: id}, Src: "/video/sample.webm", Tracks: captions, Aspect: aspect, Title: kit.Lit("Test pattern"), Muted: id == "clip-1"})
		}
		return h.Main(h.ID("main"), h.TabIndex(-1),
			video("clip-16", widgets.Aspect16x9), video("clip-9", widgets.Aspect9x16), video("clip-1", widgets.Aspect1x1), video("clip-43", widgets.Aspect4x3),
			widgets.Embed(ctx, widgets.EmbedOpts{Common: kit.Common{ID: "tube"}, Provider: widgets.YouTube, ID: "jNQXAC9IVRw", Start: 42,
				Title: kit.Lit("Me at the zoo"), Poster: "/video/sample.jpg", OnPlay: func() { played.Set("played") }}),
			h.P(h.ID("played"), h.Text(played.Get)),
			widgets.Embed(ctx, widgets.EmbedOpts{Common: kit.Common{ID: "vim"}, Provider: widgets.Vimeo, ID: "76979871", Title: kit.Lit("Talk"), Vertical: true}),
			widgets.Embed(ctx, widgets.EmbedOpts{Common: kit.Common{ID: "bad"}, Provider: widgets.YouTube, ID: `x"><img src=x>`, Title: kit.Lit("Hostile")}))
	})
	b := i18n.NewBundle("en")
	catalog := maps.Clone(kit.Catalog("en"))
	maps.Copy(catalog, widgets.Catalog("en"))
	b.AddCatalog("en", i18n.Catalog{Messages: catalog, Plurals: kit.Plurals("en")})
	if err := app.New(mux, app.WithGlobalCSS(ds.Globals()...), app.WithI18n(i18n.Config{DefaultLocale: "en", Supported: []string{"en"}, Bundle: b})).Mount("#app"); err != nil {
		println(err.Error())
	}
}
