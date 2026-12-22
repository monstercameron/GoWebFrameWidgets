package pages

import (
	"context"
	"strconv"

	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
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
