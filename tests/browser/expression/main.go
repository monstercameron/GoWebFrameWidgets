//go:build js && wasm

// Command expression renders ExpressionEditors for the browser suite: with the
// defaults and a few grouped variables ("/"), with 350 live variables inserted
// as bare names, capped and only offered while typing ("/bare"), and with all
// 350 on show ("/all"). The query ?locale= and ?mode= set the language and the
// colour mode.
package main

import (
	"cmp"
	"context"
	"maps"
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

func household(n int) []widgets.ExpressionIdentifier {
	out := make([]widgets.ExpressionIdentifier, 0, n)
	for i := range n - 2 {
		s := strconv.Itoa(i + 1)
		out = append(out, widgets.ExpressionIdentifier{ID: "account_" + s, Name: "Account " + s, Group: "Accounts", Description: kit.Lit("Balance today")})
	}
	return append(out, widgets.ExpressionIdentifier{ID: "income", Name: "Income", Group: "Month"}, widgets.ExpressionIdentifier{ID: "expense", Name: "Expense", Group: "Month"})
}

func main() {
	mux := router.New(router.WithHashMode())
	page := func(set func(*widgets.ExpressionEditorOpts)) func(context.Context, *router.Context) h.Node {
		return func(ctx context.Context, rc *router.Context) h.Node {
			mode, locale := cmp.Or(rc.PeekQuery("mode"), "light"), cmp.Or(rc.PeekQuery("locale"), "en")
			i18n.SetLocale(ctx, locale)
			i18n.SyncDocumentLang(ctx)
			opened := rx.New(0)
			o := widgets.ExpressionEditorOpts{Common: kit.Common{ID: "editor"}, Label: kit.Lit("Formula"), Draft: rx.New("")}
			set(&o)
			return h.Main(h.Attr("data-theme", mode), css.Style(css.Decls("min-height: 100vh; background: var(--fw-bg); color: var(--fw-fg)")), ds.Page(), h.H1(h.T("Formula")),
				h.Div(h.OnKeyDown(func(e h.Event) {
					// A dialog around the editor would close on an Escape that gets here.
					if e.Key() == "Escape" {
						opened.Set(opened.Peek() + 1)
					}
				}), widgets.ExpressionEditor(ctx, o)),
				h.P(h.ID("escapes"), h.Text(func(t *rx.Track) string { return strconv.Itoa(opened.Get(t)) })),
				kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{ID: "after"}, Label: kit.Lit("After")}))
		}
	}
	mux.HandleIndex(page(func(o *widgets.ExpressionEditorOpts) {
		o.Identifiers = []widgets.ExpressionIdentifier{{ID: "revenue", Name: "Revenue", Group: "Metrics"}, {ID: "cost", Name: "Cost", Group: "Metrics", Description: kit.Lit("Materials and labour")}, {ID: "tax", Name: "Tax", Group: "Adjustments"}}
	}))
	mux.Handle("/bare", page(func(o *widgets.ExpressionEditorOpts) {
		off := false
		variables := rx.NewEqual(household(350), func(a, b []widgets.ExpressionIdentifier) bool { return false })
		o.IdentifiersFn, o.MaxSuggestions, o.SuggestEmpty = variables.Get, 8, &off
		o.Token = func(item widgets.ExpressionIdentifier) string { return item.ID }
		o.OnInsert = func(item widgets.ExpressionIdentifier) {
			if item.ID == "income" {
				variables.Set(append(household(350), widgets.ExpressionIdentifier{ID: "bonus", Name: "Bonus"}))
			}
		}
	}))
	mux.Handle("/all", page(func(o *widgets.ExpressionEditorOpts) { o.Identifiers = household(350) }))
	b := i18n.NewBundle("en")
	for _, code := range []string{"en", "es", "ar"} {
		catalog, plurals := maps.Clone(kit.Catalog(code)), maps.Clone(kit.Plurals(code))
		maps.Copy(catalog, widgets.Catalog(code))
		maps.Copy(plurals, widgets.Plurals(code))
		b.AddCatalog(code, i18n.Catalog{Messages: catalog, Plurals: plurals})
	}
	if err := app.New(mux, app.WithGlobalCSS(ds.Globals()...), app.WithI18n(i18n.Config{DefaultLocale: "en", Supported: []string{"en", "es", "ar"}, Bundle: b})).Mount("#app"); err != nil {
		println(err.Error())
	}
}
