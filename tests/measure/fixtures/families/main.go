//go:build js && wasm

package main

import (
	"context"

	"github.com/monstercameron/GoWebFrameWerks/app"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/router"
	"github.com/monstercameron/GoWebFrameWidgets/charts"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
	"github.com/monstercameron/GoWebFrameWidgets/widgets"
)

func main() {
	mux := router.New()
	mux.Handle("/", func(ctx context.Context, _ *router.Context) h.Node {
		return h.Div(
			kit.Button(ctx, kit.ButtonOpts{Label: kit.Lit("Action")}),
			kit.TextField(ctx, kit.TextFieldOpts{Label: kit.Lit("Name")}),
			widgets.Card(ctx, widgets.CardOpts{Title: kit.Lit("Card")}),
			charts.Line(ctx, charts.LineOpts{}),
		)
	})
	_ = app.New(mux).Mount("#app")
}
