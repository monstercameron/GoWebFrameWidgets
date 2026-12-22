//go:build js && wasm

// Command nested renders a DataTable with SubRows (at "/"), whose rows hold a
// link, a menu and a button, a windowed one (at "/window"), and a Tree with
// links, second lines and amounts (at "/tree"), so the browser suite can check
// keys, focus, the phone layout and the accessibility of nested records.
package main

import (
	"context"
	"maps"
	"slices"
	"strconv"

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

type category struct {
	id, name, note string
	amount         int
	parts          []category
}

func categories() []category {
	return []category{
		{"food", "Food", "Groceries, Eating out", 8140, []category{
			{"groceries", "Groceries", "Weekly shop", 5400, []category{{"market", "Farmers market", "Saturdays", 1200, nil}, {"super", "Supermarket", "", 4200, nil}}},
			{"eating", "Eating out", "", 2740, nil}}},
		{"rent", "Rent", "Due on the first", 9600, nil},
		{"around", "Getting around", "Fuel, Repairs", 2310, []category{{"fuel", "Fuel", "", 1480, nil}, {"repairs", "Repairs", "Two visits", 830, nil}}},
		{"fun", "Fun", "Cinema, Games", 640, []category{{"cinema", "Cinema", "", 400, nil}, {"games", "Games", "", 240, nil}}},
	}
}

func money(n int) string { return "$" + strconv.Itoa(n) }

func table(ctx context.Context, done, opened *rx.Signal[string], window int) h.Node {
	rows := rx.NewEqual(categories(), func(a, b []category) bool { return false })
	expanded := rx.NewEqual([]string{"around"}, slices.Equal[[]string])
	o := widgets.DataTableOpts[category]{Common: kit.Common{ID: "spend"}, Title: kit.Lit("Spending"), Rows: rows,
		Key: func(c category) string { return c.id }, SubRows: func(c category) []category { return c.parts }, ExpandedIDs: expanded,
		Searchable: true, Selection: widgets.SelectMultiple, PageSize: 3, Striped: true, SortBy: "",
		OnToggle: func(k string, on bool) { opened.Set(k + ":" + strconv.FormatBool(on)) },
		Columns: []widgets.Column[category]{
			{ID: "name", Title: kit.Lit("Category"), Sortable: true, Value: func(c category) string { return c.name }, Cell: func(ctx context.Context, c category) h.Node {
				note := h.Fragment()
				if c.note != "" {
					note = h.Div(ds.Muted, h.T(c.note))
				}
				return h.Div(kit.Link(ctx, kit.LinkOpts{Label: kit.Lit(c.name), Href: "/category/" + c.id}), note)
			}},
			{ID: "amount", Title: kit.Lit("Amount"), Numeric: true, Sortable: true, Value: func(c category) string { return money(c.amount) }, Less: func(a, b category) int { return a.amount - b.amount }},
			{ID: "actions", Title: kit.Lit("Actions"), Align: widgets.AlignEnd, Cell: func(ctx context.Context, c category) h.Node {
				return widgets.Menu(ctx, widgets.MenuOpts{Common: kit.Common{ID: "menu-" + c.id, Size: kit.SizeSm}, Label: kit.Lit("Actions for " + c.name), Icon: "\u22ef", IconOnly: true, NoCaret: true, Items: []widgets.MenuEntry{
					{ID: "edit", Label: kit.Lit("Edit"), OnSelect: func() { done.Set("edit:" + c.id) }}}})
			}},
		},
		OnRowClick: func(c category) { opened.Set("row:" + c.id) }}
	if window > 0 {
		o.WindowRows, o.PageSize = window, 0
		o.Columns = []widgets.Column[category]{{ID: "name", Title: kit.Lit("Category"), Value: func(c category) string { return c.name }}, o.Columns[1]}
	}
	return widgets.DataTable(ctx, o)
}

func tree(ctx context.Context, opened *rx.Signal[string]) h.Node {
	amount := func(n int) func(context.Context) h.Node { return func(context.Context) h.Node { return h.T(money(n)) } }
	return widgets.Tree(ctx, widgets.TreeOpts{Common: kit.Common{ID: "accounts"}, Label: kit.Lit("Accounts"), Guides: true, Expanded: []string{"bank"},
		OnSelect: func(ids []string) { opened.Set("select:" + ids[0]) }, Nodes: []widgets.TreeItem{
			{ID: "bank", Label: kit.Lit("Bank"), Detail: kit.Lit("2 accounts"), Trailing: amount(5210), Children: []widgets.TreeItem{
				{ID: "daily", Label: kit.Lit("Daily"), Detail: kit.Lit("Ends in 4401"), Href: "/tree", Trailing: amount(1210)},
				{ID: "saving", Label: kit.Lit("Savings"), Href: "/category/saving", Trailing: amount(4000), Children: []widgets.TreeItem{{ID: "trip", Label: kit.Lit("Trip fund"), Href: "/category/trip", Trailing: amount(900)}}},
			}},
			{ID: "cash", Label: kit.Lit("Cash"), Trailing: amount(60)}}})
}

func main() {
	mux := router.New(router.WithHashMode())
	page := func(body func(ctx context.Context, done, opened *rx.Signal[string]) h.Node) func(context.Context, *router.Context) h.Node {
		return func(ctx context.Context, _ *router.Context) h.Node {
			done, opened, mode := rx.New(""), rx.New(""), rx.New("light")
			i18n.SyncDocumentLang(ctx)
			pick := func(id string, run func()) h.Node {
				return kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{ID: id, Size: kit.SizeSm}, Label: kit.Lit(id), Variant: kit.Outline, OnClick: run})
			}
			return h.Main(h.BindAttr("data-theme", mode.Get), css.Style(css.Decls("background: var(--fw-bg); color: var(--fw-fg); padding: var(--fw-space-md); font-family: var(--fw-font-body)")),
				h.H1(h.T("Nested records")),
				pick("light", func() { mode.Set("light") }), pick("dark", func() { mode.Set("dark") }), pick("contrast", func() { mode.Set("contrast") }),
				pick("ar", func() { i18n.SetLocale(ctx, "ar") }),
				h.P(h.ID("done"), h.Text(done.Get)), h.P(h.ID("opened"), h.Text(opened.Get)),
				body(ctx, done, opened), h.Div(h.ID("modal-root")))
		}
	}
	mux.HandleIndex(page(func(ctx context.Context, done, opened *rx.Signal[string]) h.Node { return table(ctx, done, opened, 0) }))
	mux.Handle("/window", page(func(ctx context.Context, done, opened *rx.Signal[string]) h.Node { return table(ctx, done, opened, 4) }))
	mux.Handle("/tree", page(func(ctx context.Context, _, opened *rx.Signal[string]) h.Node { return tree(ctx, opened) }))
	mux.Handle("/category/{id}", func(_ context.Context, rc *router.Context) h.Node {
		return h.Main(h.H1(h.ID("category"), h.T(rc.PeekPathValue("id"))))
	})
	b := i18n.NewBundle("en")
	for _, locale := range []string{"en", "ar"} {
		catalog, plurals := maps.Clone(kit.Catalog(locale)), maps.Clone(kit.Plurals(locale))
		maps.Copy(catalog, widgets.Catalog(locale))
		maps.Copy(plurals, widgets.Plurals(locale))
		b.AddCatalog(locale, i18n.Catalog{Messages: catalog, Plurals: plurals})
	}
	if err := app.New(mux, app.WithGlobalCSS(ds.Globals()...), app.WithI18n(i18n.Config{DefaultLocale: "en", Supported: []string{"en", "ar"}, Bundle: b})).Mount("#app"); err != nil {
		println(err.Error())
	}
}
