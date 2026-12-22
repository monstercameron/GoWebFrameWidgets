package pages

import (
	"context"
	"strings"

	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/router"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
	"github.com/monstercameron/GoWebFrameWidgets/widgets"
)

// Types are the widget categories the page's sidebar filters by.
var Types = []string{"all", "overlay", "navigation", "input", "feedback", "data", "layout"}

// wbCount is the line that says how many widgets the category shows. The rest
// of the layout is the controls page's sheets.
var wbCount = ds.Lazy{Build: func() css.Sheet {
	return css.Style(css.Decls("margin: 0; font-size: var(--fw-text-sm); color: var(--fw-muted)"))
}}

// WidgetsPage is the widget workbench. Every widget is on the page at once, each in
// a section of its own with its constructor, a live preview, every option as a
// labelled input named after its Go field, the Go code and the API table. A
// sticky sidebar searches and filters by category and indexes the sections, so a person can
// scan the page and an agent can read it from the text or the accessibility tree.
func WidgetsPage(ctx context.Context, rc *router.Context) h.Node {
	toasts, copy := copier(ctx)
	labs := widgetLabs()
	b := newBrowse(ctx, rc, browseSpec{prefix: "wb", section: "widget", kinds: Types, ctor: widgetCtor, sig: widgetSignature}, labs)

	return h.Main(ctlPage.Sheet(),
		h.Header(headWrap.Sheet(),
			h.P(headKick.Sheet(), kit.Msg("wb.kicker").Node(ctx)),
			h.H1(headTitle.Sheet(), kit.Msg("w.title").Node(ctx)),
			h.P(headLead.Sheet(), kit.Msg("wb.lead").Node(ctx))),
		h.Div(bench.Sheet(),
			h.Aside(side.Sheet(), kit.Msg("wb.side").Attr(ctx, "aria-label"),
				b.searchBlock(ctx),
				b.filterBlock(ctx),
				h.Nav(sideBlock.Sheet(), h.Aria("labelledby", "wb-index-title"),
					h.H2(sideTitle.Sheet(), h.ID("wb-index-title"), kit.Msg("wb.index").Node(ctx)),
					b.index(ctx))),
			b.sections(ctx, copy)),
		toasts)
}

// widgetCtor is the widgets function a lab's code calls, such as widgets.Dialog.
func widgetCtor(l *lab) string {
	// Setup code can mention other widgets before the constructor.
	if l.id == "toaster" || l.id == "modetoggle" || l.id == "lightbox" || l.id == "spotlight" || l.id == "backtotop" || l.id == "sectionnav" {
		return "widgets.New" + l.name
	}
	// The glyph package is a sibling of widgets, so its lab names its own package.
	if l.id == "glyph" {
		return "glyph.Glyph"
	}
	return "widgets." + l.name
}

// widgetSignature is how the constructor is written, with its options type.
func widgetSignature(ctor string, l *lab) string {
	opts, result := ctor+"Opts", "h.Node"
	switch l.id {
	case "glyph":
		opts = "glyph.Opts"
	case "emptystate":
		opts = "widgets.EmptyOpts"
	case "splitpane":
		opts = "widgets.SplitOpts"
	case "command":
		opts = "widgets.CommandOpts"
	case "repeater":
		opts += "[K, T]"
	case "fields", "table", "datatable", "board", "sortablelist", "datagrid", "showmore", "recordlist":
		opts += "[T]"
	case "toaster", "modetoggle", "lightbox", "spotlight", "backtotop", "sectionnav":
		// Their constructors return a handle; its Node method renders it.
		opts = "widgets." + strings.TrimPrefix(ctor, "widgets.New") + "Opts"
		result = "*widgets." + strings.TrimPrefix(ctor, "widgets.New")
	}
	if l.id == "sectionnav" {
		return ctor + "(ctx context.Context, links []widgets.SectionLink, o " + opts + ") " + result
	}
	return ctor + "(ctx context.Context, o " + opts + ") " + result
}

type copyCode func(code string, done func(bool))

// copier puts code on the clipboard and says how that went in a toast.
func copier(ctx context.Context) (h.Node, copyCode) {
	toaster := widgets.NewToaster(ctx, widgets.ToasterOpts{Common: kit.Common{ID: "site-toasts", Size: kit.SizeSm}, Position: widgets.ToastBottom, Max: 1})
	return toaster.Node(ctx), func(code string, done func(bool)) {
		ds.Copy(code, func(ok bool) {
			toast := widgets.Toast{ID: "copied", Title: kit.Msg("w.copied"), Tone: widgets.ToneSuccess}
			if !ok {
				toast.Title, toast.Tone = kit.Msg("w.copyfail"), widgets.ToneDanger
			}
			toaster.Show(toast)
			if done != nil {
				done(ok)
			}
		})
	}
}
