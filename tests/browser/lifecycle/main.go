//go:build js && wasm

// Command lifecycle exercises real browser storage and scrolling in both build modes.
package main

import (
	"context"
	"errors"
	"maps"
	"strconv"
	"strings"

	"github.com/monstercameron/GoWebFrameWerks/app"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/i18n"
	"github.com/monstercameron/GoWebFrameWerks/router"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/validate"
	"github.com/monstercameron/GoWebFrameWerks/web/storage/idb"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
	"github.com/monstercameron/GoWebFrameWidgets/widgets"
)

type record struct{ Qty int }

func main() {
	mux := router.New(router.WithHashMode())
	status := rx.New("idle")
	mux.HandleIndex(func(ctx context.Context, _ *router.Context) h.Node {
		model := validate.NewTypedForm(ctx, record{})
		qty := validate.RegisterField(model, "qty", rx.NewLens(func(v record) int { return v.Qty }, func(v *record, n int) { v.Qty = n }))
		resume := make(chan struct{}, 1)
		calls := rx.New(0)
		form := widgets.Form(ctx, widgets.FormOpts[record]{
			Common: kit.Common{ID: "order"}, Model: model, SubmitLabel: kit.Lit("Save"),
			Fields: []widgets.FormField[record]{{Field: widgets.Field{Name: "qty", Label: kit.Lit("Quantity"), Kind: widgets.FieldNumber, Required: true}, Binding: widgets.BindTypedField(validate.IntFieldAdapter(qty))}},
			OnSubmit: func(ctx context.Context, v record) error {
				calls.Update(func(n int) int { return n + 1 })
				status.Set("pending")
				select {
				case <-ctx.Done():
					status.Set("cancelled")
					return ctx.Err()
				case <-resume:
				}
				if err := persist(ctx, v); err != nil {
					status.Set(err.Error())
					return err
				}
				status.Set("stored " + strconv.Itoa(v.Qty))
				return nil
			},
		})
		return h.Div(form, h.P(h.ID("status"), h.Text(status.Get)), h.P(h.ID("calls"), h.Text(func(t *rx.Track) string { return strconv.Itoa(calls.Get(t)) })),
			h.Button(h.ID("resume"), h.Click(func() {
				select {
				case resume <- struct{}{}:
				default:
				}
			}), h.T("Resume")),
			kit.Link(ctx, kit.LinkOpts{Common: kit.Common{ID: "leave"}, Href: "/away", Label: kit.Lit("Leave")}),
			kit.Link(ctx, kit.LinkOpts{Common: kit.Common{ID: "new-tab"}, Href: "/away", Target: kit.LinkBlank, Label: kit.Lit("Preview")}),
			kit.Link(ctx, kit.LinkOpts{Common: kit.Common{ID: "download"}, Href: "/file.csv", Download: "report.csv", Label: kit.Lit("Download")}),
			thread(ctx), directory(ctx), appointment(ctx))
	})
	mux.Handle("/away", func(context.Context, *router.Context) h.Node { return h.P(h.ID("away"), h.Text(status.Get)) })
	b := i18n.NewBundle("en")
	catalog := maps.Clone(kit.Catalog("en"))
	maps.Copy(catalog, widgets.Catalog("en"))
	b.AddCatalog("en", i18n.Catalog{Messages: catalog, Plurals: kit.Plurals("en")})
	if err := app.New(mux, app.WithGlobalCSS(ds.Globals()...), app.WithI18n(i18n.Config{DefaultLocale: "en", Supported: []string{"en"}, Bundle: b})).Mount("#app"); err != nil {
		println(err.Error())
	}
}

func appointment(ctx context.Context) h.Node {
	v := rx.New("")
	return h.Div(kit.DateField(ctx, kit.DateFieldOpts{Common: kit.Common{ID: "local-time"}, Kind: kit.DateLocal, Label: kit.Lit("Appointment"), Value: v, Step: "0.5", Min: "2024-02-29T09:00:00"}), h.P(h.ID("committed-time"), h.Text(v.Get)))
}

// directory lets Chromium deliver a response after focus changes without
// depending on request timing. Values and spoken labels deliberately differ.
func directory(ctx context.Context) h.Node {
	options := make([]kit.Option, 50)
	for i := range options {
		options[i] = kit.Option{Value: strconv.Itoa(i), Label: kit.Lit("Destination " + strconv.Itoa(i)), Disabled: i == 4}
	}
	rows := rx.NewEqual(options, nil)
	values := kit.NewList("0")
	changes := rx.New(0)
	return h.Div(h.ID("directory"),
		kit.MultiSelect(ctx, kit.MultiSelectOpts{
			Common: kit.Common{ID: "lookup"}, Label: kit.Lit("Destinations"), Values: values, OptionsFn: rows.Get, ChipLimit: 2,
			OnChange: func([]string) { changes.Set(changes.Peek() + 1) },
		}),
		h.Button(h.ID("refresh"), h.Click(func() { rows.Set(options[:3]) }), h.T("Refresh")),
		h.P(h.ID("count"), h.Text(func(t *rx.Track) string { return strconv.Itoa(changes.Get(t)) })))
}

func persist(ctx context.Context, v record) error {
	db, err := idb.Open(ctx, "widget-test", idb.OpenOpts{Migrations: []idb.Migration{{Version: 1, Up: func(u *idb.Upgrader) error { return u.CreateStore(idb.StoreSchema{Name: "orders"}) }}}})
	if err != nil {
		return err
	}
	defer db.Close()
	if err := idb.Put(ctx, db, "orders", "one", strconv.Itoa(v.Qty)); err != nil {
		return err
	}
	value, found, err := idb.Get[string](ctx, db, "orders", "one")
	if err != nil {
		return err
	}
	if !found || value != strconv.Itoa(v.Qty) {
		return errors.New("incorrect stored quantity")
	}
	return nil
}

func thread(ctx context.Context) h.Node {
	rows := make([]widgets.ConversationMessage, 32)
	for i := range rows {
		rows[i] = widgets.ConversationMessage{ID: strconv.Itoa(i), Role: widgets.ConversationAssistant, Status: widgets.ConversationComplete, Content: "Earlier turn"}
	}
	messages := rx.NewEqual(rows, nil)
	return h.Div(h.Button(h.ID("stream"), h.Click(func() {
		next := append([]widgets.ConversationMessage{}, messages.Peek()...)
		last := &next[len(next)-1]
		last.Content += strings.Repeat(" new text", 120)
		last.Status = widgets.ConversationStreaming
		messages.Set(next)
	}), h.T("Stream")), widgets.Conversation(ctx, widgets.ConversationOpts{Messages: messages.Get, LatestLabel: kit.Lit("Latest")}))
}
