//go:build js && wasm

// Command formfocus renders a long Form under a sticky bar, on the page and in a drawer, whose
// saves wait for the browser suite and then fail, so that it can check where the focus goes and
// whether the message is on screen.
package main

import (
	"context"
	"errors"
	"maps"
	"runtime"
	"strconv"
	"strings"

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

type values map[string]string

// refused is an answer that names the fields the server does not accept.
type refused []string

func (refused) Error() string { return "refused" }

func (r refused) FieldErrors() map[string]string {
	out := make(map[string]string, len(r))
	for _, name := range r {
		out[name] = "The server refused " + name
	}
	return out
}

func main() {
	mux := router.New(router.WithHashMode())
	mux.HandleIndex(func(ctx context.Context, _ *router.Context) h.Node {
		return h.Div(ds.Page(), css.Style(css.Decls("background: var(--fw-bg); color: var(--fw-fg)")),
			h.Div(css.Style(css.Decls("position: sticky; top: 0; z-index: var(--fw-z-sticky); height: var(--fw-size-bar); background: var(--fw-surface); border-bottom: var(--fw-line-default)")), h.ID("bar"), h.H1(h.T("Form focus"))),
			form(ctx, "f"),
			kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{ID: "outside"}, Label: kit.Lit("Elsewhere")}),
			widgets.Drawer(ctx, widgets.DrawerOpts{SurfaceOpts: widgets.SurfaceOpts{Title: kit.Lit("Edit the record"), TriggerLabel: kit.Lit("Open the drawer"),
				Body: func(ctx context.Context) h.Node { return form(ctx, "d") }}}),
			h.Div(h.ID("modal-root")))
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

// form is a form of 16 fields. The suite clicks the hidden buttons from script, which leaves the
// focus alone: one changes the record, the others end the save. A button's ID ends in the fields it
// refuses, or in "none" for an error without fields.
func form(ctx context.Context, id string) h.Node {
	model := validate.NewTypedForm(ctx, values{})
	lens := func(name string) rx.Lens[values, string] {
		return rx.NewLens(func(v values) string { return v[name] }, func(v *values, s string) {
			next := maps.Clone(*v)
			next[name] = s
			*v = next
		})
	}
	bind := func(f widgets.Field) widgets.FormField[values] {
		field := validate.RegisterField(model, f.Name, lens(f.Name))
		return widgets.FormField[values]{Field: f, Binding: widgets.BindTypedField(field.StringAdapter(func(s string) (string, error) { return s, nil }, func(s string) string { return s }))}
	}
	fields := make([]widgets.FormField[values], 0, 18)
	for i := range 14 {
		fields = append(fields, bind(widgets.Field{Name: "n" + strconv.Itoa(i), Label: kit.Lit("Field " + strconv.Itoa(i)), Help: kit.Lit("What to write here")}))
	}
	fields = append(fields,
		bind(widgets.Field{Name: "pick", Kind: widgets.FieldRadio, Label: kit.Lit("Pick"), Options: []kit.Option{{Value: "a", Label: kit.Lit("First")}, {Value: "b", Label: kit.Lit("Second")}}}),
		widgets.FormField[values]{Field: widgets.Field{Kind: widgets.FieldHeading, Label: kit.Lit("More"), Fold: true}},
		bind(widgets.Field{Name: "folded", Label: kit.Lit("Folded")}))
	answers := make(chan error, 1)
	answer := func(name string, err error) h.Node {
		return h.Button(h.ID(id+"-answer-"+name), h.Type("button"), h.Hidden(true), h.Click(func() {
			select {
			case answers <- err:
			default:
			}
		}))
	}
	refuse := func(names string) h.Node { return answer(names, refused(strings.Split(names, "-"))) }
	return h.Div(
		widgets.Form(ctx, widgets.FormOpts[values]{Common: kit.Common{ID: id}, Model: model, Fields: fields, SubmitLabel: kit.Lit("Save"), CancelLabel: kit.Lit("Cancel"),
			OnSubmit: func(ctx context.Context, _ values) error {
				select {
				case <-ctx.Done():
					return ctx.Err()
				case err := <-answers:
					return err
				}
			}}),
		answer("none", errors.New("The server is not available. Try again later.")),
		refuse("n2-n9"), refuse("pick"), refuse("folded"),
		// The save ends while a batch holds back the commit, so the page still shows the form as busy.
		h.Button(h.ID(id+"-answer-in-batch"), h.Type("button"), h.Hidden(true), h.Click(func() {
			app.Go(ctx, func(ctx context.Context) {
				rx.Batch(ctx, func() {
					answers <- refused{"n2"}
					for range 100 { // wasm has one thread: each turn lets the save run on
						runtime.Gosched()
					}
				})
			})
		})),
		h.Button(h.ID(id+"-touch"), h.Type("button"), h.Hidden(true), h.Click(func() {
			fields[1].Binding.Set("changed")
		})))
}
