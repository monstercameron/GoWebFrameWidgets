// Command combobox renders the type-ahead fields with options that change while
// someone types, inside a form and outside it, for the focus, caret and input
// method checks in tests/browser/combobox.mjs.
package main

import (
	"context"
	"maps"
	"strings"
	"time"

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

var names = []string{"Garden", "Gifts", "Greens", "Green tea", "Groceries", "Insurance", "Rent"}

// newApp is the same page for the browser and for the server render.
func newApp() *app.App {
	mux := router.New()
	mux.HandleIndex(func(ctx context.Context, _ *router.Context) h.Node {
		return h.Main(h.ID("main"), h.TabIndex(-1), ds.ColStack, entry(ctx), h.Div(h.ID("loose"), ds.ColStack, loose(ctx)))
	})
	b := i18n.NewBundle("en")
	for _, code := range []string{"en", "ar"} {
		catalog := maps.Clone(kit.Catalog(code))
		maps.Copy(catalog, widgets.Catalog(code))
		b.AddCatalog(code, i18n.Catalog{Messages: catalog, Plurals: kit.Plurals(code)})
	}
	return app.New(mux, app.WithGlobalCSS(ds.Globals()...), app.WithI18n(i18n.Config{DefaultLocale: "en", Supported: []string{"en", "ar"}, Bundle: b}))
}

// matching is what a server would answer for a query.
func matching(query string) []kit.Option {
	var out []kit.Option
	for _, name := range names {
		if strings.Contains(strings.ToLower(name), strings.ToLower(strings.TrimSpace(query))) {
			out = append(out, kit.Option{Value: "id-" + name, Label: kit.Lit(name)})
		}
	}
	return out
}

// live is an OptionsFn whose rows follow the typed text at once.
func live() (func(*rx.Track) []kit.Option, func(string)) {
	query := rx.New("")
	return func(t *rx.Track) []kit.Option { return matching(query.Get(t)) }, query.Set
}

type bill struct{ category, payee string }

// entry is a form with two suggestion fields: one answers at once, one from a
// Resource, which reports loading first.
func entry(ctx context.Context) h.Node {
	model := validate.NewTypedForm(ctx, bill{})
	saved := rx.New("")
	lens := func(name string, at func(*bill) *string) *validate.TypedField[bill, string] {
		return validate.RegisterField(model, name, rx.NewLens(func(b bill) string { return *at(&b) }, func(b *bill, v string) { *at(b) = v }))
	}
	category := lens("category", func(b *bill) *string { return &b.category })
	payee := lens("payee", func(b *bill) *string { return &b.payee })
	field := func(name string, bound *validate.TypedField[bill, string], o func(context.Context) kit.ComboboxOpts) widgets.FormField[bill] {
		value := rx.New("")
		return widgets.FormField[bill]{
			Field: widgets.Field{Name: name, Label: kit.Lit(name), Render: func(ctx context.Context, b widgets.FieldBinding) h.Node {
				opts := o(ctx)
				opts.Common, opts.Label, opts.Value, opts.AllowCustom = kit.Common{ID: b.ID, Disabled: b.Disabled, Attrs: []h.Item{h.Ref(b.Ref)}}, b.Label, value, true
				opts.OnChange = func(v string) {
					b.Set(v)
					saved.Set(saved.Peek() + name + "=" + v + ";")
				}
				return h.Div(h.Data("field", name), kit.Combobox(ctx, opts), h.P(h.Data("value", name), h.Text(value.Get)))
			}},
			Binding: widgets.BindTypedField(bound.StringAdapter(func(s string) (string, error) { return s, nil }, func(s string) string { return s })),
		}
	}
	return h.Div(widgets.Form(ctx, widgets.FormOpts[bill]{
		Common: kit.Common{ID: "bill"}, Model: model, SubmitLabel: kit.Lit("Save"), OnSubmit: func(context.Context, bill) error { return nil },
		Fields: []widgets.FormField[bill]{
			field("category", category, func(context.Context) kit.ComboboxOpts {
				rows, search := live()
				return kit.ComboboxOpts{OptionsFn: rows, OnInput: search}
			}),
			field("payee", payee, func(ctx context.Context) kit.ComboboxOpts {
				query := rx.New("")
				found := rx.NewResourceSource(ctx, query.Get, func(ctx context.Context, q string) ([]kit.Option, error) {
					select {
					case <-ctx.Done():
						return nil, ctx.Err()
					case <-time.After(ds.Duration("--fw-duration-instant")):
						return matching(q), nil
					}
				})
				return kit.ComboboxOpts{OnInput: query.Set, Filter: true, Loading: found.IsLoading, OptionsFn: func(t *rx.Track) []kit.Option {
					rows, _ := found.Data(t)
					return rows
				}}
			}),
		},
	}), h.P(h.ID("saved"), h.Text(saved.Get)))
}

// loose holds the fields outside a form, and buttons that change their options
// while the focus stays in the field.
func loose(ctx context.Context) h.Node {
	rows, search := live()
	tagRows, tagSearch := live()
	zones := rx.NewEqual([]kit.Option{{Value: "a", Label: kit.Lit("Alpha")}, {Value: "b", Label: kit.Lit("Beta")}, {Value: "g", Label: kit.Lit("Gamma")}}, nil)
	name, tags, zone, custom := rx.New(""), kit.NewList("id-Rent"), rx.New("a"), rx.New("")
	pushed := rx.NewEqual(matching(""), nil)
	push := func(id string, rows ...kit.Option) h.Node {
		return kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{ID: id}, Label: kit.Lit(id), OnClick: func() {
			pushed.Set(rows)
			zones.Set(rows)
		}})
	}
	b := kit.Option{Value: "b", Label: kit.Lit("Beta two")}
	return h.Fragment(
		kit.Combobox(ctx, kit.ComboboxOpts{Common: kit.Common{ID: "name"}, Label: kit.Lit("Name"), Value: name, OptionsFn: rows, OnInput: search}),
		kit.MultiSelect(ctx, kit.MultiSelectOpts{Common: kit.Common{ID: "tags"}, Label: kit.Lit("Tags"), Values: tags, OptionsFn: tagRows, OnInput: tagSearch}),
		kit.Select(ctx, kit.SelectOpts{Common: kit.Common{ID: "zone"}, Label: kit.Lit("Zone"), Value: zone, OptionsFn: zones.Get, Searchable: true}),
		kit.Combobox(ctx, kit.ComboboxOpts{Common: kit.Common{ID: "outside"}, Label: kit.Lit("Outside"), Value: rx.New(""), OptionsFn: pushed.Get}),
		kit.Combobox(ctx, kit.ComboboxOpts{Common: kit.Common{ID: "custom"}, Label: kit.Lit("Custom"), Value: custom, Options: matching(""), AllowCustom: true}),
		h.P(h.ID("custom-value"), h.Text(custom.Get)),
		h.P(h.ID("name-value"), h.Text(name.Get)),
		h.P(h.ID("tags-value"), h.Text(func(t *rx.Track) string { return strings.Join(tags.Get(t), ",") })),
		h.P(h.ID("zone-value"), h.Text(zone.Get)),
		push("push-b", kit.Option{Value: "z", Label: kit.Lit("Zeta")}, b),
		push("push-none"),
		kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{ID: "arabic"}, Label: kit.Lit("Arabic"), OnClick: func() { i18n.SetLocale(ctx, "ar") }}),
	)
}
