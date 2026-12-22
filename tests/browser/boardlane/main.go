//go:build js && wasm

// Command boardlane renders a Board with Lane set, so that the browser suite can check
// the one-lane view below the medium breakpoint and the unchanged board above it.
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
		lane := rx.New("high")
		lanes := rx.NewEqual([]widgets.BoardLane[string]{
			{ID: "high", Label: kit.Lit("High"), Items: []string{"a", "b", "c"}},
			{ID: "waiting", Label: kit.Lit("Waiting on a reply from the supplier"), Items: []string{"d"}},
			{ID: "low", Label: kit.Lit("Low")},
		}, nil)
		key := func(s string) string { return s }
		return h.Div(
			widgets.Board(ctx, widgets.BoardOpts[string]{
				Common: kit.Common{ID: "board"}, Label: kit.Lit("Tasks"), LanesFn: lanes.Get, Active: rx.New(""), Lane: lane,
				Key:         key,
				Card:        func(_ context.Context, s string) h.Node { return h.Span(h.T("Card " + s)) },
				HandleLabel: func(s string) kit.Text { return kit.Lit("Move " + s) },
				OnMove: func(m widgets.BoardMove) {
					if next, ok := widgets.ApplyBoardMove(lanes.Peek(), key, m); ok {
						lanes.Set(next)
					}
				},
			}),
			h.P(h.ID("lane"), h.Text(lane.Get)),
			kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{ID: "bad"}, Label: kit.Lit("Unknown lane"), OnClick: func() { lane.Set("nope") }}))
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
