//go:build js && wasm

// Command accordion renders a help page with a sticky bar and twenty questions in
// two accordions, so the browser suite can check the section named in the address,
// links to a section, Reveal, the arrow keys and a filter that keeps what is open.
// The page at "/" links to it, the way another page of an application would.
package main

import (
	"context"
	"maps"
	"slices"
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

// question is a section of the fixture. The import question is the only one that
// the filter keeps besides the last.
func question(n int, rtl bool) widgets.Section {
	id, title, answer := "q"+strconv.Itoa(n), "Question "+strconv.Itoa(n), strings.Repeat("A few words of an answer that takes some lines to read. ", 12)
	if n == 14 {
		id, title = "import", "How do I import my records?"
	}
	if rtl {
		title, answer = "السؤال "+strconv.Itoa(n), strings.Repeat("بضع كلمات من إجابة تحتاج إلى عدة أسطر لقراءتها. ", 12)
	}
	return widgets.Section{ID: id, Title: kit.Lit(title), Disabled: n == 17, Body: func(context.Context) h.Node { return h.P(h.T(answer)) }}
}

func help(ctx context.Context, rc *router.Context) h.Node {
	rtl := rc.PeekQuery("dir") == "rtl"
	multiple := rc.PeekQuery("multiple") != ""
	motion := kit.Motion{}
	if rc.PeekQuery("motion") == "none" {
		motion.Preset = kit.MotionNone
	}
	ref, filtered, changes := &widgets.AccordionRef{}, rx.New(false), rx.New(0)
	// The two groups keep their open sections in one signal each.
	first, second := kit.NewList("q1"), kit.NewList("q11")
	group := func(open *rx.Signal[[]string], from, to int, only bool) func(context.Context) h.Node {
		var sections []widgets.Section
		for n := from; n <= to; n++ {
			if !only || n == 14 || n == 20 {
				sections = append(sections, question(n, rtl))
			}
		}
		return func(ctx context.Context) h.Node {
			return widgets.Accordion(ctx, widgets.AccordionOpts{Common: kit.Common{Motion: motion}, Sections: sections, Multiple: multiple, ExpandedIDs: open, Ref: ref,
				OnChangeIDs: func([]string) { changes.Set(changes.Peek() + 1) }})
		}
	}
	reveal := func(id string) h.Node {
		return kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{ID: "reveal-" + id}, Label: kit.Lit("Reveal " + id), OnClick: func() { ref.Reveal(id) }})
	}
	theme, dir := rc.PeekQuery("theme"), "ltr"
	if theme == "" {
		theme = "light"
	}
	if rtl {
		dir = "rtl"
	}
	page := h.Div(ds.Page(), css.Style(css.Decls("background: var(--fw-bg); color: var(--fw-fg)")), h.Attr("data-theme", theme), h.Attr("dir", dir),
		widgets.NavBar(ctx, widgets.NavBarOpts{Common: kit.Common{ID: "bar"}, Brand: kit.Lit("Help"), Sticky: true, Links: []widgets.NavLink{{Label: kit.Lit("Home"), Href: "/"}}}),
		h.Main(
			h.H1(h.T("Help")),
			h.Div(reveal("q3"), reveal("import"), reveal("q17"), reveal("q20"), reveal("nope"),
				h.A(h.ID("link"), h.Href("#q8"), h.T("Question 8")),
				kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{ID: "filter"}, Label: kit.Lit("Filter"), OnClick: func() { filtered.Set(!filtered.Peek()) }}),
				// The section is not on the page until the filter is off.
				kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{ID: "unfilter-reveal"}, Label: kit.Lit("Show question 12"), OnClick: func() {
					ref.Reveal("q12")
					filtered.Set(false)
				}})),
			h.P(h.ID("open"), h.Text(func(t *rx.Track) string {
				return strings.Join(slices.Concat(first.Get(t), second.Get(t)), " ")
			})),
			h.P(h.ID("changes"), h.Text(func(t *rx.Track) string { return strconv.Itoa(changes.Get(t)) })),
			h.H2(h.T("Basics")), group(first, 1, 10, false)(ctx),
			h.H2(h.T("Files")),
			h.If(rx.Not(filtered.Get), group(second, 11, 20, false)),
			h.If(filtered.Get, group(second, 11, 20, true))))
	ref.Reveal(rc.PeekQuery("open"))
	return page
}

func main() {
	mux := router.New(router.WithA11yFocus())
	mux.HandleIndex(func(ctx context.Context, _ *router.Context) h.Node {
		return h.Main(h.H1(h.T("Home")), router.Link("/help?open=import", h.ID("go"), h.T("How to import")))
	})
	mux.Handle("/help", help)
	b := i18n.NewBundle("en")
	catalog := maps.Clone(kit.Catalog("en"))
	maps.Copy(catalog, widgets.Catalog("en"))
	b.AddCatalog("en", i18n.Catalog{Messages: catalog, Plurals: kit.Plurals("en")})
	if err := app.New(mux, app.WithGlobalCSS(ds.Globals()...), app.WithI18n(i18n.Config{DefaultLocale: "en", Supported: []string{"en"}, Bundle: b})).Mount("#app"); err != nil {
		println(err.Error())
	}
}
