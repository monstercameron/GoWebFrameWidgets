//go:build js && wasm

// Command fields renders Fields where it is meant to be used: in the lines of a Repeater
// inside a Form, and twice on its own as a calculator, so that the browser suite can check
// ids, Enter, errors, folds, disabled fields and the layout.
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

type part struct {
	ID          int
	Payee, Note string
	Kind        string
	Amount      float64
}

type payment struct{ Memo string }

type sum struct{ Price, Quantity float64 }

func text[T any](model *validate.TypedForm[T], name string, get func(T) string, set func(*T, string)) widgets.TypedBinding[T] {
	return widgets.BindTypedField(validate.RegisterField(model, name, rx.NewLens(get, set)).StringAdapter(
		func(s string) (string, error) { return s, nil }, func(s string) string { return s }))
}

func number[T any](model *validate.TypedForm[T], name string, get func(T) float64, set func(*T, float64)) widgets.TypedBinding[T] {
	return widgets.BindTypedField(validate.FloatFieldAdapter(validate.RegisterField(model, name, rx.NewLens(get, set))))
}

// split is a payment in parts: a Form whose parts are the lines of a Repeater.
func split(ctx context.Context, saved *rx.Signal[string], locked rx.Getter[bool]) h.Node {
	parts := rx.NewKeyedList([]part{{ID: 1, Payee: "Rent", Kind: "fixed", Amount: 720}, {ID: 2, Kind: "fixed", Amount: 85}}, func(p part) int { return p.ID })
	tried := rx.New(false)
	last, saves := 2, 0
	line := func(ctx context.Context, row widgets.RepeaterRow[int, part]) h.Node {
		model := validate.NewTypedForm(ctx, row.Value.Peek())
		rx.WatchSync(ctx, func(t *rx.Track) {
			next := model.Value(t)
			parts.UpdateKey(row.Key, func(p *part) { *p = next })
		})
		return widgets.Fields(ctx, widgets.FieldsOpts[part]{Common: kit.Common{Disabled: row.ReadOnly}, Model: model, Columns: 2, Checked: tried.Get, Fields: []widgets.FormField[part]{
			{Field: widgets.Field{Name: "payee", Label: kit.Lit("Payee"), Required: true}, Binding: text(model, "payee", func(p part) string { return p.Payee }, func(p *part, s string) { p.Payee = s })},
			{Field: widgets.Field{Name: "amount", Kind: widgets.FieldNumber, Label: kit.Lit("Amount"), Required: true}, Binding: number(model, "amount", func(p part) float64 { return p.Amount }, func(p *part, n float64) { p.Amount = n })},
			{Field: widgets.Field{Name: "kind", Kind: widgets.FieldRadio, Label: kit.Lit("Kind"), Options: []kit.Option{{Value: "fixed", Label: kit.Lit("Fixed")}, {Value: "other", Label: kit.Lit("Other")}}}, Binding: text(model, "kind", func(p part) string { return p.Kind }, func(p *part, s string) { p.Kind = s })},
			{Field: widgets.Field{Kind: widgets.FieldHeading, Label: kit.Lit("More"), Fold: true}},
			{Field: widgets.Field{Name: "note", Label: kit.Lit("Note"), Required: true, Hidden: func(_ *rx.Track, values func(string) string) bool { return values("kind") != "other" }}, Binding: text(model, "note", func(p part) string { return p.Note }, func(p *part, s string) { p.Note = s })},
		}})
	}
	model := validate.NewTypedForm(ctx, payment{Memo: "December"})
	return widgets.Form(ctx, widgets.FormOpts[payment]{Common: kit.Common{ID: "pay", Disabled: locked}, Title: kit.Lit("Split payment"), Model: model, Fields: []widgets.FormField[payment]{
		{Field: widgets.Field{Name: "memo", Label: kit.Lit("Memo")}, Binding: text(model, "memo", func(p payment) string { return p.Memo }, func(p *payment, s string) { p.Memo = s })},
		{Field: widgets.Field{Name: "parts", Label: kit.Lit("Parts"), Span: -1, Render: func(ctx context.Context, b widgets.FieldBinding) h.Node {
			return widgets.Repeater(ctx, widgets.RepeaterOpts[int, part]{Common: kit.Common{ID: "parts", Disabled: b.Disabled, AriaLabel: kit.Lit("Parts")}, Items: parts, Key: func(p part) int { return p.ID },
				New: func() part { last++; return part{ID: last, Kind: "fixed"} }, Render: line})
		}}},
	}, OnSubmit: func(context.Context, payment) error {
		tried.Set(true)
		saves++
		said := strconv.Itoa(saves)
		for _, p := range parts.All(rx.Untracked()) {
			said += " " + p.Payee + "=" + strconv.FormatFloat(p.Amount, 'f', -1, 64)
			if p.Payee == "" || p.Kind == "other" && p.Note == "" {
				saved.Set(said)
				return errors.New("a part is not complete")
			}
		}
		saved.Set(said)
		return nil
	}})
}

// calculator follows its two fields; there is nothing to submit.
func calculator(ctx context.Context, name string) h.Node {
	model := validate.NewTypedForm(ctx, sum{Price: 2, Quantity: 3})
	return h.Div(h.ID(name), widgets.Fields(ctx, widgets.FieldsOpts[sum]{Common: kit.Common{AriaLabel: kit.Lit(name)}, Model: model, Columns: 2, Checked: rx.Const(true), Fields: []widgets.FormField[sum]{
		{Field: widgets.Field{Name: "price", Kind: widgets.FieldNumber, Label: kit.Lit("Price"), Required: true, Min: kit.F(0)}, Binding: number(model, "price", func(s sum) float64 { return s.Price }, func(s *sum, n float64) { s.Price = n })},
		{Field: widgets.Field{Name: "quantity", Kind: widgets.FieldNumber, Label: kit.Lit("Quantity"), Max: kit.F(9)}, Binding: number(model, "quantity", func(s sum) float64 { return s.Quantity }, func(s *sum, n float64) { s.Quantity = n })},
	}}), h.Output(h.Text(func(t *rx.Track) string {
		v := model.Value(t)
		return strconv.FormatFloat(v.Price*v.Quantity, 'f', -1, 64)
	})))
}

func main() {
	mux := router.New(router.WithHashMode())
	mux.HandleIndex(func(ctx context.Context, _ *router.Context) h.Node {
		saved, mode, locked := rx.New(""), rx.New("light"), rx.New(false)
		i18n.SyncDocumentLang(ctx)
		pick := func(id string, run func()) h.Node {
			return kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{ID: id, Size: kit.SizeSm}, Label: kit.Lit(id), Variant: kit.Outline, OnClick: run})
		}
		return h.Main(h.BindAttr("data-theme", mode.Get), css.Style(css.Decls("background: var(--fw-bg); color: var(--fw-fg); padding: var(--fw-space-md); font-family: var(--fw-font-body)")),
			h.H1(h.T("Fields")), pick("light", func() { mode.Set("light") }), pick("dark", func() { mode.Set("dark") }), pick("contrast", func() { mode.Set("contrast") }),
			pick("ar", func() { i18n.SetLocale(ctx, "ar") }), pick("lock", func() { locked.Set(!locked.Peek()) }),
			h.P(h.ID("saved"), h.Text(saved.Get)), h.H2(h.T("In a form")), split(ctx, saved, locked.Get),
			h.H2(h.T("On its own")), calculator(ctx, "first"), calculator(ctx, "second"), h.Div(h.ID("modal-root")))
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
