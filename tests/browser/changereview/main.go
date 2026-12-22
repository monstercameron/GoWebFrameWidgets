//go:build js && wasm

// Command changereview renders a ChangeReview over a list that the page can change, in
// the locale and colour mode its URL names ("/#/ar/dark"), so the browser suite can check
// its words, its count, its keys, its focus and its layout.
package main

import (
	"context"
	"maps"
	"slices"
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

// words are the fixture's own texts, which an application would keep in its catalogue.
var words = map[string]map[string]string{
	"en": {"category": "Category", "note": "Note", "none": "no category", "food": "Groceries", "travel": "Travel", "fuel": "Fuel", "other": "Other", "home": "Housing",
		"detail": "Matches 14 earlier records", "gone": "This record was deleted, so it cannot be changed.", "long": "A long note about the quarterly reimbursement of the company car, card 204"},
	"ar": {"category": "الفئة", "note": "ملاحظة", "none": "بلا فئة", "food": "بقالة", "travel": "سفر", "fuel": "وقود", "other": "أخرى", "home": "سكن",
		"detail": "يطابق 14 سجلًا سابقًا", "gone": "حُذف هذا السجل، فلا يمكن تغييره.", "long": "ملاحظة طويلة عن السداد الفصلي لتكاليف سيارة الشركة، البطاقة 204"},
}

func proposed(locale string) []widgets.ProposedChange {
	w := func(key string) kit.Text { return kit.Lit(words[locale][key]) }
	return []widgets.ProposedChange{
		{ID: "aldi", Title: kit.Lit("Aldi, 19.12"), Detail: w("detail"), Fields: []widgets.ChangedField{{Name: w("category"), Before: w("none"), After: w("food")}}},
		{ID: "shell", Title: kit.Lit("Shell, 18.12"), Fields: []widgets.ChangedField{{Name: w("category"), Before: w("travel"), After: w("fuel")}, {Name: w("note"), After: w("long")}}},
		{ID: "rent", Title: kit.Lit("Rent, 01.12"), Fields: []widgets.ChangedField{{Name: w("category"), Before: w("other"), After: w("home")}}, Problem: w("gone")},
		{ID: "lidl", Title: kit.Lit("Lidl, 02.12"), Fields: []widgets.ChangedField{{Name: w("category"), Before: w("other"), After: w("food")}}},
	}
}

func main() {
	mux := router.New(router.WithHashMode())
	mux.Handle("/{locale}/{mode}", func(ctx context.Context, r *router.Context) h.Node {
		locale, mode := r.PeekPathValue("locale"), r.PeekPathValue("mode")
		i18n.SetLocale(ctx, locale)
		i18n.SyncDocumentLang(ctx)
		changes := rx.NewEqual(proposed(locale), func(a, b []widgets.ProposedChange) bool { return false })
		excluded, log := rx.NewEqual([]string{"gone"}, slices.Equal[[]string]), rx.New("")
		return h.Div(h.Data("theme", mode), css.Style(css.Decls("min-height: 100vh; background: var(--fw-bg)")), h.Main(h.ID("page"), ds.Page(),
			h.H1(h.T("Review")),
			widgets.ChangeReview(ctx, widgets.ChangeReviewOpts{Common: kit.Common{ID: "review"}, Changes: changes.Get, Excluded: excluded,
				OnApply: func(ids []string) {
					log.Set("apply:" + strings.Join(ids, ","))
					changes.Set(slices.DeleteFunc(slices.Clone(changes.Peek()), func(c widgets.ProposedChange) bool { return slices.Contains(ids, c.ID) }))
				},
				OnReject: func() { log.Set("reject"); changes.Set(nil) }}),
			kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{ID: "again"}, Label: kit.Lit("Propose again"), Variant: kit.Ghost, OnClick: func() { changes.Set(proposed(locale)) }}),
			h.P(h.ID("log"), h.Text(log.Get)), h.P(h.ID("excluded"), h.Text(func(t *rx.Track) string { return strings.Join(excluded.Get(t), ",") }))))
	})
	b := i18n.NewBundle("en")
	for _, locale := range []string{"en", "ar"} {
		catalog, plurals := maps.Clone(kit.Catalog(locale)), kit.Plurals(locale)
		maps.Copy(catalog, widgets.Catalog(locale))
		maps.Copy(plurals, widgets.Plurals(locale))
		b.AddCatalog(locale, i18n.Catalog{Messages: catalog, Plurals: plurals})
	}
	if err := app.New(mux, app.WithGlobalCSS(ds.Globals()...), app.WithI18n(i18n.Config{DefaultLocale: "en", Supported: []string{"en", "ar"}, Bundle: b})).Mount("#app"); err != nil {
		println(err.Error())
	}
}
