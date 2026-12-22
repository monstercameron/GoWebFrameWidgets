//go:build js && wasm

// Command relativetime renders RelativeTime moments for the browser suite: one
// four minutes old, one that is a minute old only just, and one a button removes,
// so the suite can check the text on mount, the timer that moves it on, and the
// element going away.
package main

import (
	"context"
	"maps"
	"time"

	"github.com/monstercameron/GoWebFrameWerks/app"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/i18n"
	"github.com/monstercameron/GoWebFrameWerks/router"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// ago is the moment that many units before now.
func ago(count int, unit time.Duration) time.Time {
	return time.Now().Add(-time.Duration(count) * unit)
}

func main() {
	mux := router.New(router.WithHashMode())
	mux.HandleIndex(func(ctx context.Context, _ *router.Context) h.Node {
		shown := rx.New(true)
		return h.Main(h.ID("main"), h.TabIndex(-1),
			kit.RelativeTime(ctx, kit.RelativeTimeOpts{Common: kit.Common{ID: "fresh"}, At: rx.Const(ago(4, time.Minute)),
				Wrap: func(age string) string { return "Updated " + age }}),
			kit.RelativeTime(ctx, kit.RelativeTimeOpts{Common: kit.Common{ID: "just"}, At: rx.Const(ago(59, time.Second))}),
			h.If(shown.Get, func(ctx context.Context) h.Node {
				return kit.RelativeTime(ctx, kit.RelativeTimeOpts{Common: kit.Common{ID: "gone"}, At: rx.Const(ago(1, time.Hour))})
			}),
			h.Button(h.ID("remove"), h.Type("button"), h.Click(func() { shown.Set(false) }), h.T("Remove")))
	})
	b := i18n.NewBundle("en")
	catalog := maps.Clone(kit.Catalog("en"))
	b.AddCatalog("en", i18n.Catalog{Messages: catalog, Plurals: kit.Plurals("en")})
	if err := app.New(mux, app.WithGlobalCSS(ds.Globals()...), app.WithI18n(i18n.Config{DefaultLocale: "en", Supported: []string{"en"}, Bundle: b})).Mount("#app"); err != nil {
		println(err.Error())
	}
}
