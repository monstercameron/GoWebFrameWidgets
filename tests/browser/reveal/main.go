//go:build js && wasm

// Command reveal renders the scroll-in motion cases that only a browser can
// prove: what is held back, when it is shown, and the order of a stagger.
package main

import (
	"context"

	"github.com/monstercameron/GoWebFrameWerks/app"
	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/router"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
	"github.com/monstercameron/GoWebFrameWidgets/widgets"
)

// spacer pushes the next section below the fold of the 800px test window.
var spacer = ds.Lazy{Build: func() css.Sheet {
	return css.Style(css.Decls("min-height: var(--fw-page-max)"))
}}

func cell(id string) widgets.GridItem {
	return widgets.GridItem{Body: func(context.Context) h.Node { return h.P(h.ID(id), h.T(id)) }}
}

func main() {
	mux := router.New()
	replay := rx.New(0)
	mux.HandleIndex(func(ctx context.Context, _ *router.Context) h.Node {
		fade := kit.Common{Motion: kit.Motion{Preset: kit.MotionFade, Trigger: kit.MotionInView}}
		rise := kit.Common{Motion: kit.Motion{Preset: kit.MotionRise, Trigger: kit.MotionInView, Stagger: true}}
		again := kit.Common{Motion: kit.Motion{Preset: kit.MotionFade, Replay: replay.Get}}
		return h.Main(h.ID("page"),
			h.Section(append(again.MotionItems(), h.ID("replay"), h.T("Replay"))...),
			h.Button(h.ID("replay-button"), h.On("click", func(h.Event) { replay.Update(func(n int) int { return n + 1 }) }), h.T("Again")),
			h.Section(append(fade.MotionItems(), h.ID("above"), h.T("Above the fold"))...),
			h.Div(spacer.Sheet(), h.ID("spacer")),
			h.Section(append(fade.MotionItems(), h.ID("below"), h.Button(h.ID("below-action"), h.T("Act")))...),
			h.Div(spacer.Sheet(), h.ID("spacer-two")),
			h.Div(append(rise.MotionItems(), h.ID("stagger"),
				h.P(h.ID("c0"), h.T("First")), h.P(h.ID("c1"), h.T("Second")),
				h.P(h.ID("c2"), h.T("Third")), h.P(h.ID("c3"), h.T("Fourth")))...),
			h.Div(spacer.Sheet()),
			widgets.Grid(ctx, widgets.GridOpts{Common: kit.Common{ID: "grid", Motion: rise.Motion}, Columns: 3, Items: []widgets.GridItem{cell("g0"), cell("g1"), cell("g2")}}))
	})
	theme := ds.Config{}
	if err := app.New(mux, app.WithGlobalCSS(theme.Globals()...)).Mount("#app"); err != nil {
		println(err.Error())
	}
}
