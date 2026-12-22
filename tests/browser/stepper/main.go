//go:build js && wasm

// Command stepper renders a five-step setup whose steps are done when its checkboxes say
// so: with the list ("/"), compact on narrow containers ("/narrow"), always compact
// ("/always"), and narrow in a column of the page ("/column"), so the browser suite can
// check the marks, the order, the compact form, its focus and its layout. Buttons under it
// switch to Arabic and to the dark and contrast modes.
package main

import (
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

func main() {
	names := map[string][]string{
		"en": {"Household", "Accounts and cards", "Regular bills", "Savings goals", "Notifications"},
		"ar": {"المنزل", "الحسابات والبطاقات", "الفواتير المنتظمة", "أهداف الادخار", "الإشعارات"},
	}
	mux := router.New(router.WithHashMode())
	page := func(compact widgets.StepperCompact, column bool) func(context.Context, *router.Context) h.Node {
		return func(ctx context.Context, _ *router.Context) h.Node {
			i18n.SyncDocumentLang(ctx)
			locale, theme := i18n.Locale(ctx), rx.New("light")
			steps := make([]widgets.Step, len(names["en"]))
			var boxes []h.Item
			for i := range steps {
				name := kit.Fn(func(t *rx.Track) string { return names[locale(t)][i] })
				done, text := rx.New(i < 2), rx.New("")
				steps[i] = widgets.Step{Title: name, Optional: i == 3, Done: done.Get, Body: func(ctx context.Context) h.Node {
					return kit.TextField(ctx, kit.TextFieldOpts{Common: kit.Common{ID: "field-" + strconv.Itoa(i)}, Label: name, Value: text})
				}}
				boxes = append(boxes, kit.Checkbox(ctx, kit.CheckboxOpts{Common: kit.Common{ID: "done-" + strconv.Itoa(i)}, Label: kit.Lit("Done " + strconv.Itoa(i+1)), Checked: done}))
			}
			set := func(id string, run func()) h.Node {
				return kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{ID: id}, Label: kit.Lit(id), OnClick: run})
			}
			boxes = append(boxes, set("arabic", func() { i18n.SetLocale(ctx, "ar") }), set("dark", func() { theme.Set("dark") }), set("contrast", func() { theme.Set("contrast") }))
			var width h.Item
			if column {
				width = css.Style(css.Decls("max-width: var(--fw-size-panel)"))
			}
			return h.Div(h.BindAttr("data-theme", theme.Get), css.Style(css.Decls("background: var(--fw-bg); color: var(--fw-fg); min-height: 100vh")), h.Main(ds.Page(),
				h.H1(h.T("Setup")),
				h.Div(h.ID("frame"), width, widgets.Stepper(ctx, widgets.StepperOpts{Common: kit.Common{ID: "s"}, Label: kit.Lit("Setup steps"), Value: rx.New(1), Compact: compact, Steps: steps})),
				h.Div(boxes...)))
		}
	}
	mux.HandleIndex(page(widgets.StepperCompactNever, false))
	mux.Handle("/narrow", page(widgets.StepperCompactNarrow, false))
	mux.Handle("/always", page(widgets.StepperCompactAlways, false))
	mux.Handle("/column", page(widgets.StepperCompactNarrow, true))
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
