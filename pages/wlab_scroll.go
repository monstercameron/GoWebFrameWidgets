package pages

import (
	"context"
	"strconv"
	"strings"

	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
	"github.com/monstercameron/GoWebFrameWidgets/widgets"
)

// backToTopPane is the ID of the pane the BackToTop demo scrolls.
const backToTopPane = "backtotop-pane"

var backToTopPaneSheet = ds.Lazy{Build: func() css.Sheet {
	return css.Style(css.Decls("position: relative; max-height: var(--fw-size-log); overflow-y: auto"))
}}

func backToTopLab() *lab {
	params := []*param{content("label", "Label", "Back to top")}
	return widgetLab("navigation", "backtotop", "BackToTop", params,
		func(ctx context.Context, l *lab) h.Node {
			top := widgets.NewBackToTop(ctx, widgets.BackToTopOpts{Common: demo(l), Scroller: backToTopPane})
			items := []h.Item{h.ID(backToTopPane), backToTopPaneSheet.Sheet(), top.Top()}
			for i := 1; i <= 60; i++ {
				items = append(items, h.P(h.T("Row "+strconv.Itoa(i))))
			}
			return h.Div(h.Div(items...), top.Button(ctx, l.text("label")))
		},
		func(t *rx.Track, l *lab) string {
			g := sourceFor(t, l)
			g.add("Scroller", strconv.Quote(backToTopPane))
			return "top := " + g.render("widgets.NewBackToTop(ctx, widgets.BackToTopOpts") +
				"\n\n// At the start of the scrolling content:\ntop.Top()\n\n// Wherever the button floats:\ntop.Button(ctx, " + quote(l.sT(t, "label")) + ")"
		})
}

// sectionNavPane is the ID of the pane the SectionNav demo scrolls.
const sectionNavPane = "sectionnav-pane"

// sectionNavLinks are the demo's sections in page order. The last one is short,
// so it can only become current once the reader reaches the end of the pane.
var sectionNavLinks = []widgets.SectionLink{
	{ID: "summary", Label: kit.Lit("Summary")},
	{ID: "background", Label: kit.Lit("Background")},
	{ID: "findings", Label: kit.Lit("Findings")},
	{ID: "notes", Label: kit.Lit("Notes")},
}

var sectionNavStage = ds.Lazy{Build: func() css.Sheet {
	return css.Style(css.Decls("display: flex; align-items: flex-start; gap: var(--fw-space-md); min-width: 0"),
		css.Media(ds.BelowMD, css.Decls("flex-direction: column")))
}}

var sectionNavPaneSheet = ds.Lazy{Build: func() css.Sheet {
	return css.Style(css.Decls("position: relative; flex: 1; min-width: 0; max-height: var(--fw-size-log); overflow-y: auto"))
}}

func sectionNavLab() *lab {
	params := []*param{content("label", "Label", "On this page")}
	return widgetLab("navigation", "sectionnav", "SectionNav", params,
		func(ctx context.Context, l *lab) h.Node {
			nav := widgets.NewSectionNav(ctx, sectionNavLinks, widgets.SectionNavOpts{Common: demo(l), Scroller: sectionNavPane})
			items := []h.Item{h.ID(sectionNavPane), sectionNavPaneSheet.Sheet()}
			for i, s := range sectionNavLinks {
				body := []h.Item{h.H2(s.Label.Node(ctx))}
				paragraphs := 12
				if i == len(sectionNavLinks)-1 {
					paragraphs = 1
				}
				for p := 1; p <= paragraphs; p++ {
					body = append(body, h.P(h.T("Paragraph "+strconv.Itoa(p)+" of the section, in the order the page is read.")))
				}
				items = append(items, h.Section(append([]h.Item{nav.Mark(s.ID)}, body...)...))
			}
			return wide(h.Div(sectionNavStage.Sheet(), nav.Node(ctx, l.text("label")), h.Div(items...)))
		},
		func(t *rx.Track, l *lab) string {
			g := sourceFor(t, l)
			g.add("Scroller", strconv.Quote(sectionNavPane))
			var links []string
			for _, s := range sectionNavLinks {
				text, _ := s.Label.Literal()
				links = append(links, "\t{ID: "+strconv.Quote(s.ID)+", Label: "+quote(text)+"},")
			}
			call := "widgets.NewSectionNav(ctx, []widgets.SectionLink{\n" + strings.Join(links, "\n") + "\n}, widgets.SectionNavOpts"
			return "nav := " + g.render(call) + "\n\n// Beside the content:\nnav.Node(ctx, " + quote(l.sT(t, "label")) + ")\n\n// On each section, in page order:\nh.Section(nav.Mark(\"summary\"), h.H2(h.T(\"Summary\")))"
		})
}
