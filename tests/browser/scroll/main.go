//go:build js && wasm

// Command scroll renders the scroll widgets on a long page, with the window as the
// scroller or, with ?scroller=pane, a pane, so the browser suite can check where
// they show, where they go, where focus lands and which section is current.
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

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
	"github.com/monstercameron/GoWebFrameWidgets/widgets"
)

// paneSheet makes the pane the height of the viewport, so that the window cannot
// scroll and only the pane does.
var paneSheet = ds.Lazy{Build: func() css.Sheet {
	return css.Style(css.Decls("position: relative; height: 100vh; overflow: auto"))
}}

// stageSheet puts the index beside the content, and above it on a phone.
var stageSheet = ds.Lazy{Build: func() css.Sheet {
	return css.Style(css.Decls("display: flex; align-items: flex-start; gap: var(--fw-space-md)"),
		css.Media(ds.BelowMD, css.Decls("flex-direction: column")))
}}

// sections are the page's sections in order. The last one is short, so it can only
// become current at the end of the scroll.
var sections = []widgets.SectionLink{
	{ID: "summary", Label: kit.Lit("Summary")},
	{ID: "background", Label: kit.Lit("Background and method")},
	{ID: "findings", Label: kit.Lit("Findings")},
	{ID: "notes", Label: kit.Lit("Notes and sources")},
}

func main() {
	mux := router.New()
	mux.HandleIndex(func(ctx context.Context, rc *router.Context) h.Node {
		pane := rc.PeekQuery("scroller") == "pane"
		scroller, contentID := "", "content"
		if pane {
			scroller, contentID = "pane", "pane"
		}
		top := widgets.NewBackToTop(ctx, widgets.BackToTopOpts{Common: kit.Common{ID: "top"}, Scroller: scroller})
		nav := widgets.NewSectionNav(ctx, sections, widgets.SectionNavOpts{Common: kit.Common{ID: "index"}, Scroller: scroller})

		// ?short=1 gives every section one row, so the whole page fits the viewport.
		short := rc.PeekQuery("short") == "1"
		body := []h.Item{top.Top(), h.Button(h.T("First item"))}
		for i, s := range sections {
			rows := 60
			if i == len(sections)-1 {
				rows = 2
			}
			if short {
				rows = 1
			}
			part := []h.Item{nav.Mark(s.ID), h.H2(s.Label.Node(ctx))}
			for r := 1; r <= rows; r++ {
				part = append(part, h.P(h.T(s.ID+" row "+strconv.Itoa(r))))
			}
			body = append(body, h.Section(part...))
		}
		attrs := []h.Item{h.ID(contentID)}
		if pane {
			attrs = append(attrs, paneSheet.Sheet())
		}
		content := h.Div(append(attrs, body...)...)
		return h.Main(h.ID("main"), h.TabIndex(-1),
			h.Div(stageSheet.Sheet(), nav.Node(ctx, kit.Lit("On this page")), content),
			top.Button(ctx, kit.Lit("Back to top")))
	})
	b := i18n.NewBundle("en")
	catalog := maps.Clone(kit.Catalog("en"))
	maps.Copy(catalog, widgets.Catalog("en"))
	b.AddCatalog("en", i18n.Catalog{Messages: catalog, Plurals: kit.Plurals("en")})
	if err := app.New(mux, app.WithGlobalCSS(ds.Globals()...), app.WithI18n(i18n.Config{DefaultLocale: "en", Supported: []string{"en"}, Bundle: b})).Mount("#app"); err != nil {
		println(err.Error())
	}
}
