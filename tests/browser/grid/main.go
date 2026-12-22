//go:build js && wasm

// Command grid renders a Grid for each number of columns with every kind of item, so that
// the browser suite can measure the cells on both sides of each breakpoint.
package main

import (
	"context"
	"strconv"

	"github.com/monstercameron/GoWebFrameWerks/app"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/router"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
	"github.com/monstercameron/GoWebFrameWidgets/widgets"
)

// item builds a cell whose ID says what it asks for: its span, then "b" for
// FullBelow and "f" for Full.
func item(grid string, i, span int, below, full bool) widgets.GridItem {
	kind := strconv.Itoa(max(span, 1))
	if below {
		kind += "b"
	}
	if full {
		kind += "f"
	}
	return widgets.GridItem{Span: span, FullBelow: below, Full: full, Body: func(ctx context.Context) h.Node {
		return widgets.Card(ctx, widgets.CardOpts{Common: kit.Common{ID: grid + "-" + strconv.Itoa(i) + "-" + kind}, Title: kit.Lit(kind)})
	}}
}

func main() {
	mux := router.New()
	mux.HandleIndex(func(ctx context.Context, _ *router.Context) h.Node {
		page := []h.Item{h.ID("page"), h.Attr("data-sm", px("--fw-bp-sm")), h.Attr("data-md", px("--fw-bp-md"))}
		for columns := range 5 {
			id := "g" + strconv.Itoa(columns)
			var items []widgets.GridItem
			for i, c := range []struct {
				span        int
				below, full bool
			}{{2, false, false}, {0, true, false}, {1, false, false}, {1, true, false}, {2, true, false}, {3, true, false}, {4, true, false}, {1, false, true}, {0, false, false}, {1, true, true}, {4, false, false}} {
				items = append(items, item(id, i, c.span, c.below, c.full))
			}
			page = append(page, h.Section(h.ID("s"+strconv.Itoa(columns)), h.H2(h.T("Columns "+strconv.Itoa(columns))),
				widgets.Grid(ctx, widgets.GridOpts{Common: kit.Common{ID: id}, Columns: columns, Items: items})))
		}
		return h.Main(page...)
	})
	if err := app.New(mux, app.WithGlobalCSS(ds.Globals()...)).Mount("#app"); err != nil {
		println(err.Error())
	}
}

func px(token string) string { return strconv.FormatFloat(ds.Pixels(token), 'f', -1, 64) }
