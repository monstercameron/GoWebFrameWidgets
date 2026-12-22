//go:build js && wasm

// Command selection renders fields with a selection handle and toolbar buttons,
// for the caret, undo and keyboard checks in tests/browser/selection.mjs.
package main

import (
	"context"
	"maps"
	"strconv"

	"github.com/monstercameron/GoWebFrameWerks/app"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/i18n"
	"github.com/monstercameron/GoWebFrameWerks/router"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

func main() {
	mux := router.New(router.WithHashMode())
	mux.HandleIndex(func(ctx context.Context, _ *router.Context) h.Node {
		return h.Main(h.ID("main"), h.TabIndex(-1), editor(ctx))
	})
	b := i18n.NewBundle("en")
	catalog := maps.Clone(kit.Catalog("en"))
	b.AddCatalog("en", i18n.Catalog{Messages: catalog, Plurals: kit.Plurals("en")})
	theme := ds.Config{Signal: ds.Pair{Light: ds.Value("--fw-fg")}}
	if err := app.New(mux, app.WithGlobalCSS(theme.Globals()...), app.WithI18n(i18n.Config{DefaultLocale: "en", Supported: []string{"en"}, Bundle: b})).Mount("#app"); err != nil {
		println(err.Error())
	}
}

// editor is a multiline field that takes Tab, a single-line field, and the
// buttons that edit them through their selection handles.
func editor(ctx context.Context) h.Node {
	body, title := rx.New(""), rx.New("")
	sel, titleSel := kit.NewTextSelection(), kit.NewTextSelection()
	edits := rx.New(0)
	count := func(string) { edits.Set(edits.Peek() + 1) }
	button := func(id string, run func()) h.Node {
		return kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{ID: id}, Label: kit.Lit(id), OnClick: run})
	}
	return h.Section(
		kit.TextField(ctx, kit.TextFieldOpts{Common: kit.Common{ID: "body"}, Label: kit.Lit("Body"), Value: body, Multiline: true, TabIndents: true, Selection: sel, OnInput: count}),
		button("bold", func() { sel.Wrap("**", "**") }),
		button("link", func() { sel.Wrap("[", "](https://example.com)") }),
		button("stamp", func() { sel.Insert("[x]") }),
		kit.TextField(ctx, kit.TextFieldOpts{Common: kit.Common{ID: "title"}, Label: kit.Lit("Title"), Value: title, Selection: titleSel, OnInput: count}),
		button("title-stamp", func() { titleSel.Insert("🙂") }),
		h.P(h.ID("echo"), h.Text(body.Get)),
		h.P(h.ID("edits"), h.Text(func(t *rx.Track) string { return "edits:" + strconv.Itoa(edits.Get(t)) })),
	)
}
