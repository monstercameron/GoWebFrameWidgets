//go:build js && wasm

// Command showmore renders ShowMore, a capped List and a capped IndexList so that the
// browser suite can check the button, focus when the rows open and close, and the arrow
// keys over the rows that are hidden. Escape closes the rows from inside them.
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

// escapeCloses is a keydown handler that closes the rows of a disclosure.
func escapeCloses(open *rx.Signal[bool]) h.Item {
	return h.OnKeyDown(func(e h.Event) {
		if e.Key() == "Escape" {
			open.Set(false)
		}
	})
}

func main() {
	mux := router.New(router.WithHashMode())
	mux.HandleIndex(func(ctx context.Context, _ *router.Context) h.Node {
		listOpen, moreOpen, indexOpen := rx.New(false), rx.New(false), rx.New(false)
		var gauges []widgets.ListItem
		for i := 1; i <= 5; i++ {
			gauges = append(gauges, widgets.ListItem{ID: "g" + strconv.Itoa(i), Label: kit.Lit("Gauge " + strconv.Itoa(i))})
		}
		var more []string
		for i := 1; i <= 5; i++ {
			more = append(more, "Row "+strconv.Itoa(i))
		}
		var entries []widgets.IndexItem
		for i := 1; i <= 3; i++ {
			entries = append(entries, widgets.IndexItem{Title: kit.Lit("Entry " + strconv.Itoa(i)), Href: "#/e" + strconv.Itoa(i)})
		}
		return h.Main(h.ID("main"), h.TabIndex(-1),
			widgets.List(ctx, widgets.ListOpts{Common: kit.Common{ID: "gauges", AriaLabel: kit.Lit("Gauges"), Attrs: []h.Item{escapeCloses(listOpen)}}, Label: kit.Lit("Gauges"),
				Items: gauges, Selection: widgets.SelectSingle, Limit: 2, Open: listOpen}),
			widgets.ShowMore(ctx, widgets.ShowMoreOpts[string]{Common: kit.Common{ID: "more", Attrs: []h.Item{escapeCloses(moreOpen)}}, Items: rx.Const(more),
				Key: func(s string) string { return s }, Render: func(_ context.Context, s string) h.Node { return h.P(h.TabIndex(0), h.T(s)) },
				Limit: 2, Open: moreOpen}),
			widgets.IndexList(ctx, widgets.IndexListOpts{Common: kit.Common{ID: "index", Attrs: []h.Item{escapeCloses(indexOpen)}}, Label: kit.Lit("Entries"),
				Items: entries, Limit: 1, Open: indexOpen}))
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
