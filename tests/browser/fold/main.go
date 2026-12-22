//go:build js && wasm

// Command fold renders a Form whose optional fields sit under a folded heading, so that the
// browser suite can check that a rejected field opens its fold before it takes focus, whether
// the control, the validation, OnSubmit or a link in the error summary rejected it.
package main

import (
	"context"
	"maps"

	"github.com/monstercameron/GoWebFrameWerks/app"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/i18n"
	"github.com/monstercameron/GoWebFrameWerks/router"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/validate"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
	"github.com/monstercameron/GoWebFrameWidgets/widgets"
)

type values map[string]string

// rejected is what the server says about the note.
type rejected struct{}

func (rejected) Error() string { return "rejected" }
func (rejected) FieldErrors() map[string]string {
	return map[string]string{"note": "Too long for the server"}
}

func main() {
	mux := router.New(router.WithHashMode())
	mux.HandleIndex(func(ctx context.Context, _ *router.Context) h.Node {
		model := validate.NewTypedForm(ctx, values{})
		bind := func(f widgets.Field) widgets.FormField[values] {
			if f.Name == "" {
				return widgets.FormField[values]{Field: f}
			}
			name := f.Name
			field := validate.RegisterField(model, name, rx.NewLens(func(v values) string { return v[name] }, func(v *values, s string) {
				next := maps.Clone(*v)
				next[name] = s
				*v = next
			}))
			return widgets.FormField[values]{Field: f, Binding: widgets.BindTypedField(field.StringAdapter(func(s string) (string, error) { return s, nil }, func(s string) string { return s }))}
		}
		open := rx.New(false)
		return h.Div(h.H1(h.T("Fold")),
			widgets.Form(ctx, widgets.FormOpts[values]{Common: kit.Common{ID: "f"}, Model: model, ErrorSummary: true, Columns: 2, Fields: []widgets.FormField[values]{
				bind(widgets.Field{Name: "title", Label: kit.Lit("Title"), Required: true}),
				bind(widgets.Field{Kind: widgets.FieldHeading, Label: kit.Lit("More"), Fold: true, FoldOpen: open}),
				bind(widgets.Field{Name: "rate", Label: kit.Lit("Rate"), Required: true}),
				bind(widgets.Field{Name: "note", Label: kit.Lit("Note")}),
				bind(widgets.Field{Name: "secret", Label: kit.Lit("Secret"), Hidden: func(*rx.Track, func(string) string) bool { return true }}),
				bind(widgets.Field{Kind: widgets.FieldHeading, Label: kit.Lit("Plain")}),
				bind(widgets.Field{Name: "owner", Label: kit.Lit("Owner")}),
			}, OnSubmit: func(_ context.Context, v values) error {
				if v["note"] == "long" {
					return rejected{}
				}
				return nil
			}}),
			h.P(h.ID("state"), h.Text(func(t *rx.Track) string {
				if open.Get(t) {
					return "open"
				}
				return "closed"
			})))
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
