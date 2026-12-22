//go:build js && wasm

// Command sortable renders SortableLists over an order that the page owns, so that
// the browser suite can check the move buttons, the focus when the order arrives
// later, and the scrolling of a container and of the window during a drag.
package main

import (
	"context"
	"maps"
	"slices"
	"strconv"
	"strings"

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

func names(n int) []string {
	out := make([]string, n)
	for i := range out {
		out[i] = "Item " + strconv.Itoa(i+1)
	}
	return out
}

func main() {
	mux := router.New(router.WithHashMode())
	mux.HandleIndex(func(ctx context.Context, _ *router.Context) h.Node {
		short := rx.NewEqual(names(5), slices.Equal)
		boxed := rx.NewEqual(names(24), slices.Equal)
		paged := rx.NewEqual(names(30), slices.Equal)
		later := rx.New(false) // the new order arrives only when #arrive is pressed
		var pending func()
		move := func(order *rx.Signal[[]string]) func(from, to int) {
			return func(from, to int) {
				apply := func() {
					next := slices.Clone(order.Peek())
					item := next[from]
					next = slices.Insert(slices.Delete(next, from, from+1), to, item)
					order.Set(next)
				}
				if later.Peek() {
					pending = apply
					return
				}
				apply()
			}
		}
		list := func(id string, order *rx.Signal[[]string], buttons bool) h.Node {
			return widgets.SortableList(ctx, widgets.SortableListOpts[string]{
				Common: kit.Common{ID: id}, Label: kit.Lit(id), ItemsFn: order.Get, MoveButtons: buttons,
				Key:         func(s string) string { return s },
				Card:        func(_ context.Context, s string) h.Node { return h.Span(h.T(s)) },
				HandleLabel: func(s string) kit.Text { return kit.Lit("Drag " + s) },
				OnMove:      move(order),
			})
		}
		return h.Div(
			h.Button(h.ID("later"), h.Type("button"), h.Click(func() { later.Set(!later.Peek()) }), h.T("Later")),
			h.Button(h.ID("arrive"), h.Type("button"), h.Click(func() {
				if pending != nil {
					pending()
					pending = nil
				}
			}), h.T("Arrive")),
			h.Button(h.ID("rotate"), h.Type("button"), h.Click(func() {
				o := short.Peek()
				short.Set(append(slices.Clone(o[1:]), o[0]))
			}), h.T("Rotate")),
			h.P(h.ID("order"), h.Text(func(t *rx.Track) string { return strings.Join(short.Get(t), ",") })),
			h.P(h.ID("boxed-order"), h.Text(func(t *rx.Track) string { return strings.Join(boxed.Get(t), ",") })),
			h.P(h.ID("paged-order"), h.Text(func(t *rx.Track) string { return strings.Join(paged.Get(t), ",") })),
			list("short", short, true),
			h.Div(h.ID("box"), h.Attr("tabindex", "0"), css.Style(css.Decls("overflow-y: auto; height: var(--fw-size-panel)")), list("boxed", boxed, false)),
			list("paged", paged, true))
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
