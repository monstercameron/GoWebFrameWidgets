//go:build js && wasm

// Command nodeeditor renders a NodeEditor with drawn lines over a graph with a
// skipping edge, an edge that goes back and so makes a cycle, and a node on its own,
// under a toolbar that the page owns. The browser suite checks where the lines run,
// what they follow, the compact form and the history.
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

func node(id, label, detail string, x, y int, inputs ...string) widgets.EditorNode {
	n := widgets.EditorNode{ID: id, Label: kit.Lit(label), X: x, Y: y,
		Outputs: []widgets.NodePort{{ID: "rows", Label: kit.Lit("Rows"), Type: "rows", Direction: widgets.PortOutput}}}
	if detail != "" {
		n.Detail = kit.Lit(detail)
	}
	for _, in := range inputs {
		n.Inputs = append(n.Inputs, widgets.NodePort{ID: in, Label: kit.Lit(in), Type: "rows"})
	}
	return n
}

func edge(id, from, to, port string) widgets.EditorEdge {
	return widgets.EditorEdge{ID: id, FromNode: from, FromPort: "rows", ToNode: to, ToPort: port}
}

func main() {
	mux := router.New(router.WithHashMode())
	mux.HandleIndex(func(ctx context.Context, _ *router.Context) h.Node {
		ref, compact := &widgets.NodeEditorRef{}, rx.New(false)
		button := func(id, label string, disabled rx.Getter[bool], press func()) h.Node {
			return kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{ID: id, Disabled: disabled}, Label: kit.Lit(label), OnClick: press})
		}
		not := func(can rx.Getter[bool]) rx.Getter[bool] { return func(t *rx.Track) bool { return !can(t) } }
		return h.Main(h.ID("main"), h.TabIndex(-1), h.H1(h.T("Card steps")), h.H2(h.T("Steps")),
			button("own-undo", "Step back", not(ref.CanUndo), func() { ref.Undo() }),
			button("own-redo", "Step forward", not(ref.CanRedo), func() { ref.Redo() }),
			button("compact", "Compact", nil, func() { compact.Set(!compact.Peek()) }),
			button("arabic", "Arabic", nil, func() { i18n.SetLocale(ctx, "ar") }),
			widgets.NodeEditor(ctx, widgets.NodeEditorOpts{Common: kit.Common{ID: "editor"}, Label: kit.Lit("Steps"), Ref: ref,
				Lines: widgets.EditorLinesDrawn, Compact: compact.Get,
				Nodes: []widgets.EditorNode{
					node("chart", "Chart", "Bars by month", 3, 0, "Values", "Labels"),
					node("total", "Sum", "", 2, 0, "Rows"),
					node("table", "Transactions", "only spending", 0, 0),
					node("filter", "Filter", "Amount over 100", 1, 0, "Rows", "Again"),
					node("note", "Note", "Not connected", 1, 1, "Rows"),
				},
				Edges: []widgets.EditorEdge{edge("table-filter", "table", "filter", "Rows"), edge("filter-total", "filter", "total", "Rows"),
					edge("total-chart", "total", "chart", "Values"), edge("table-chart", "table", "chart", "Labels"), edge("total-filter", "total", "filter", "Again")}}))
	})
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
