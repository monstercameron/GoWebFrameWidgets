//go:build js && wasm

// Command formactions renders a long Form with extra buttons, a live summary and a
// sticky row of buttons in an AppShell with a BottomBar (the page at "/"), in a
// scrolling pane over that bar ("/pane") and in a Drawer ("/drawer"), two of
// them in Tabs that keep both mounted ("/tabs") and one after the other ("/two",
// where fixture-first and fixture-second remove and add them), and a form
// whose buttons are in the drawer's footer ("/footer"), so the browser suite can
// check where the row sits, what it covers and what submits the form.
// The suite plays the host with window events: fixture-saved ends a save,
// fixture-refused fails it on question 15 and fixture-failed without a field, and
// fixture-dark and fixture-ar change the colours and the language.
package main

import (
	"context"
	"errors"
	"maps"
	"strconv"

	"github.com/monstercameron/GoWebFrameWerks/app"
	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/i18n"
	"github.com/monstercameron/GoWebFrameWerks/router"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/validate"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
	"github.com/monstercameron/GoWebFrameWidgets/widgets"
)

const fieldCount = 16

type values [fieldCount]string

func main() {
	mux := router.New(router.WithHashMode())
	route := func(render func(context.Context) h.Node) func(context.Context, *router.Context) h.Node {
		return func(ctx context.Context, _ *router.Context) h.Node {
			i18n.SyncDocumentLang(ctx)
			theme := rx.New("light")
			none := widgets.PaddingNone
			return h.Div(h.Data("page", "true"), h.BindAttr("data-theme", theme.Get),
				h.OnWindow("fixture-ar", func(h.Event) { i18n.SetLocale(ctx, "ar") }),
				h.OnWindow("fixture-dark", func(h.Event) { theme.Set("dark") }),
				css.Style(css.Decls("font-family: var(--fw-font-body); color: var(--fw-fg); background: var(--fw-bg)")),
				widgets.AppShell(ctx, widgets.AppShellOpts{Common: kit.Common{ID: "shell"}, MainPadding: &none,
					Main: func(ctx context.Context) h.Node { return h.Div(ds.Page(), render(ctx)) },
					BottomBar: func(ctx context.Context) h.Node {
						return widgets.BottomBar(ctx, widgets.BottomBarOpts{Common: kit.Common{ID: "bottom"}, Label: kit.Lit("Main"), Items: []widgets.BottomBarItem{
							{ID: "home", Label: kit.Lit("Home"), Icon: "\u2302", Href: "/"}, {ID: "pane", Label: kit.Lit("Pane"), Icon: "\u25a4", Href: "/pane"},
						}})
					}}),
				h.Div(h.ID("modal-root")))
		}
	}
	sticky := func(ctx context.Context) h.Node { return form(ctx, "rule", false) }
	mux.HandleIndex(route(sticky))
	mux.Handle("/pane", route(func(ctx context.Context) h.Node {
		return h.Div(h.ID("pane"), css.Style(css.Decls("height: var(--fw-size-panel); overflow-y: auto")), sticky(ctx))
	}))
	mux.Handle("/drawer", route(func(ctx context.Context) h.Node {
		return widgets.Drawer(ctx, widgets.DrawerOpts{SurfaceOpts: widgets.SurfaceOpts{Common: kit.Common{ID: "edit"}, Open: rx.New(true), Title: kit.Lit("Edit rule"), Dismissible: true, Body: sticky}})
	}))
	mux.Handle("/tabs", route(func(ctx context.Context) h.Node {
		return widgets.Tabs(ctx, widgets.TabsOpts{Common: kit.Common{ID: "tabs"}, Label: kit.Lit("Rules"), KeepMounted: true, Tabs: []widgets.Tab{
			{ID: "a", Label: kit.Lit("First"), Body: sticky},
			{ID: "b", Label: kit.Lit("Second"), Body: func(ctx context.Context) h.Node { return form(ctx, "other", false) }},
		}})
	}))
	mux.Handle("/two", route(func(ctx context.Context) h.Node {
		first, second := rx.New(true), rx.New(true)
		return h.Div(h.OnWindow("fixture-first", func(h.Event) { first.Set(!first.Peek()) }), h.OnWindow("fixture-second", func(h.Event) { second.Set(!second.Peek()) }),
			h.If(first.Get, sticky), h.If(second.Get, func(ctx context.Context) h.Node { return form(ctx, "other", false) }))
	}))
	mux.Handle("/footer", route(func(ctx context.Context) h.Node {
		return widgets.Drawer(ctx, widgets.DrawerOpts{SurfaceOpts: widgets.SurfaceOpts{Common: kit.Common{ID: "edit"}, Open: rx.New(true), Title: kit.Lit("Edit rule"),
			Body:    func(ctx context.Context) h.Node { return form(ctx, "rule", true) },
			Actions: []widgets.Action{{ID: "save", Label: kit.Lit("Save rule"), Form: "rule"}}}})
	}))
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

// form is a long form called id. outside leaves its buttons to the surface around it.
func form(ctx context.Context, id string, outside bool) h.Node {
	model := validate.NewTypedForm(ctx, values{})
	saves, later := rx.New(0), rx.New(0)
	saved := make(chan error, 1)
	kinds := map[int]widgets.FieldKind{3: widgets.FieldSelect, 6: widgets.FieldCheckbox, 9: widgets.FieldTextarea, 12: widgets.FieldNumber, 13: widgets.FieldSwitch}
	fields := make([]widgets.FormField[values], fieldCount)
	for i := range fields {
		name := "f" + strconv.Itoa(i)
		field := validate.RegisterField(model, name, rx.NewLens(func(v values) string { return v[i] }, func(v *values, s string) { v[i] = s }))
		text := func(s string) string { return s }
		fields[i] = widgets.FormField[values]{Field: widgets.Field{Name: name, Kind: kinds[i], Label: kit.Lit("Question " + strconv.Itoa(i+1)), Placeholder: kit.Lit("Choose one"), Options: []kit.Option{{Value: "a", Label: kit.Lit("A")}}},
			Binding: widgets.BindTypedField(field.StringAdapter(func(s string) (string, error) { return s, nil }, text))}
	}
	count := func(s *rx.Signal[int]) h.Node {
		return h.Text(func(t *rx.Track) string { return strconv.Itoa(s.Get(t)) })
	}
	o := widgets.FormOpts[values]{Common: kit.Common{ID: id}, Model: model, Fields: fields, HideSubmit: outside, StickyActions: !outside,
		BeforeActions: func(context.Context) h.Node {
			if id != "rule" {
				return h.P(h.T("Another form"))
			}
			return h.P(h.ID("summary"), h.T("Saves "), h.Span(h.ID("saves"), count(saves)), h.T(", not now "), h.Span(h.ID("later"), count(later)))
		},
		OnSubmit: func(ctx context.Context, _ values) error {
			saves.Update(func(n int) int { return n + 1 })
			select {
			case <-ctx.Done():
			case err := <-saved:
				return err
			}
			return ctx.Err()
		}}
	if !outside {
		o.CancelLabel = kit.Lit("Cancel")
		o.Actions = []widgets.Action{{ID: "later", Label: kit.Lit("Not now"), Variant: kit.Ghost, OnClick: func() { later.Update(func(n int) int { return n + 1 }) }}}
		if id != "rule" { // wraps on a phone, so its row is higher
			o.Actions = append(o.Actions, widgets.Action{ID: "copy", Label: kit.Lit("Keep a copy of this rule"), Variant: kit.Ghost})
		}
	}
	end := func(event string, err error) h.Item {
		return h.OnWindow(event, func(h.Event) {
			select {
			case saved <- err:
			default:
			}
		})
	}
	return h.Div(end("fixture-saved", nil), end("fixture-refused", refused{}), end("fixture-failed", errors.New("The server is away.")), widgets.Form(ctx, o))
}

// refused is an answer that names a field.
type refused struct{}

func (refused) Error() string                  { return "refused" }
func (refused) FieldErrors() map[string]string { return map[string]string{"f14": "Taken."} }
