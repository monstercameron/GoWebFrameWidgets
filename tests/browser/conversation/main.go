//go:build js && wasm

// Command conversation renders a Conversation in the page layout inside an AppShell
// with a BottomBar (the page at "/"), without a shell ("/plain"), in a scrolling pane
// ("/pane"), in one that scrolls in a wide window only ("/split") and in the panel layout ("/panel"), so the browser suite can check what
// scrolls, where the composer sits, the keys, the focus and the messages' actions.
// "/short" is the page at "/" with a conversation that does not fill the screen.
// The suite plays the host with window events: fixture-stream makes the last answer
// longer, fixture-done ends it and fixture-ar changes the language to Arabic.
package main

import (
	"context"
	"strconv"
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

func main() {
	thread := func(layout widgets.ConversationLayout, turns int) func(context.Context) h.Node {
		return func(ctx context.Context) h.Node { return conversation(ctx, layout, turns) }
	}
	route := func(render func(context.Context) h.Node) func(context.Context, *router.Context) h.Node {
		return func(ctx context.Context, _ *router.Context) h.Node {
			i18n.SyncDocumentLang(ctx)
			return h.Div(h.Data("page", "true"), h.ID("theme"), h.Attr("data-theme", "light"), h.OnWindow("fixture-ar", func(h.Event) { i18n.SetLocale(ctx, "ar") }), css.Style(css.Decls("font-family: var(--fw-font-body); color: var(--fw-fg); background: var(--fw-bg)")), render(ctx))
		}
	}
	mux := router.New(router.WithHashMode())
	shell := func(turns int) func(context.Context) h.Node {
		return func(ctx context.Context) h.Node {
			none := widgets.PaddingNone
			return widgets.AppShell(ctx, widgets.AppShellOpts{Common: kit.Common{ID: "shell"}, MainPadding: &none,
				Header: func(ctx context.Context) h.Node {
					return widgets.NavBar(ctx, widgets.NavBarOpts{Common: kit.Common{ID: "nav"}, Brand: kit.Lit("Ledger")})
				},
				Main: thread(widgets.ConversationPage, turns),
				BottomBar: func(ctx context.Context) h.Node {
					return widgets.BottomBar(ctx, widgets.BottomBarOpts{Common: kit.Common{ID: "bottom"}, Label: kit.Lit("Main"), Items: []widgets.BottomBarItem{
						{ID: "home", Label: kit.Lit("Home"), Icon: "\u2302", Href: "/"}, {ID: "other", Label: kit.Lit("Other"), Icon: "\u25a4", Href: "/plain"},
					}})
				}})
		}
	}
	mux.HandleIndex(route(shell(8)))
	mux.Handle("/short", route(shell(1)))
	mux.Handle("/plain", route(func(ctx context.Context) h.Node { return h.Main(thread(widgets.ConversationPage, 8)(ctx)) }))
	mux.Handle("/pane", route(func(ctx context.Context) h.Node {
		return h.Main(h.P(h.T("Over the pane")), h.Div(h.ID("pane"), css.Style(css.Decls("height: var(--fw-size-panel); overflow-y: auto")), thread(widgets.ConversationPage, 8)(ctx)))
	}))
	// The pane scrolls in a wide window and the page in a narrow one.
	mux.Handle("/split", route(func(ctx context.Context) h.Node {
		return h.Main(h.Div(h.ID("pane"), css.Style(css.Media("(min-width: 700px)", css.Decls("height: var(--fw-size-panel); overflow-y: auto"))), thread(widgets.ConversationPage, 8)(ctx)))
	}))
	mux.Handle("/panel", route(func(ctx context.Context) h.Node { return h.Main(thread(widgets.ConversationPanel, 8)(ctx)) }))

	b := i18n.NewBundle("en")
	for _, l := range []string{"en", "es", "ar"} {
		catalog := kit.Catalog(l)
		for k, v := range widgets.Catalog(l) {
			catalog[k] = v
		}
		b.AddCatalog(l, i18n.Catalog{Messages: catalog, Plurals: kit.Plurals(l)})
	}
	if err := app.New(mux, app.WithGlobalCSS(ds.Globals()...), app.WithI18n(i18n.Config{DefaultLocale: "en", Supported: []string{"en", "es", "ar"}, Bundle: b})).Mount("#app"); err != nil {
		println(err.Error())
	}
}

func conversation(ctx context.Context, layout widgets.ConversationLayout, turns int) h.Node {
	messages := rx.NewEqual(history(turns), nil)
	busy, draft, state := rx.New(false), rx.New(""), rx.New("")
	last := func(change func(*widgets.ConversationMessage)) {
		next := append([]widgets.ConversationMessage{}, messages.Peek()...)
		change(&next[len(next)-1])
		messages.Set(next)
	}
	// The suite drives the host from outside, so that no control of the fixture
	// takes the focus or the room at the bottom edge.
	stream := h.OnWindow("fixture-stream", func(h.Event) {
		busy.Set(true)
		last(func(m *widgets.ConversationMessage) {
			m.Status = widgets.ConversationStreaming
			m.Content += strings.Repeat(" more of the answer", 40)
		})
	})
	done := h.OnWindow("fixture-done", func(h.Event) {
		last(func(m *widgets.ConversationMessage) { m.Status = widgets.ConversationComplete })
		busy.Set(false)
	})
	return h.Fragment(
		h.H1(ds.SrOnly, h.T("Ledger")),
		h.P(h.ID("state"), ds.SrOnly, stream, done, h.Text(state.Get)),
		widgets.Conversation(ctx, widgets.ConversationOpts{
			Common: kit.Common{ID: "draft"}, Layout: layout, Label: kit.Lit("Ask the ledger"), Messages: messages.Get, Draft: draft, Busy: busy.Get,
			OnSubmit: func(text string, _ []widgets.ConversationAttachment) bool {
				ok := !strings.HasPrefix(text, "no")
				state.Set("submit:" + text + ":" + strconv.FormatBool(ok))
				if ok {
					messages.Set(append(append([]widgets.ConversationMessage{}, messages.Peek()...),
						widgets.ConversationMessage{ID: "sent-" + strconv.Itoa(len(messages.Peek())), Role: widgets.ConversationUser, Content: text}))
				}
				return ok
			},
			OnCancel: func() { state.Set("stopped"); busy.Set(false) },
			OnAction: func(message, action string) { state.Set(message + ":" + action) },
		}),
		h.Div(h.ID("modal-root")))
}

func history(turns int) []widgets.ConversationMessage {
	var out []widgets.ConversationMessage
	for i := range turns {
		n := strconv.Itoa(i)
		out = append(out,
			widgets.ConversationMessage{ID: "q" + n, Role: widgets.ConversationUser, Content: "How much did we spend on food in March?"},
			widgets.ConversationMessage{ID: "a" + n, Role: widgets.ConversationAssistant, Status: widgets.ConversationComplete, Note: kit.Lit("Worked out on this device"),
				Content: "You spent 412 on food in March, 38 more than in February. Most of it was at the market on Saturdays.",
				Actions: []widgets.Action{{ID: "copy", Label: kit.Lit("Copy")}, {ID: "again", Label: kit.Lit("Ask again")}},
				Menu:    []widgets.MenuEntry{{ID: "report", Label: kit.Lit("Report a problem")}, {ID: "delete", Label: kit.Lit("Delete"), Tone: widgets.ToneDanger}}})
	}
	return out
}
