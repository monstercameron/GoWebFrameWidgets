//go:build js && wasm

package main

import (
	"context"

	"github.com/monstercameron/GoWebFrameWerks/app"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/router"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

func main() {
	mux := router.New()
	mux.Handle("/", func(ctx context.Context, _ *router.Context) h.Node {
		return kit.Button(ctx, kit.ButtonOpts{Label: kit.Lit("Measure")})
	})
	_ = app.New(mux).Mount("#app")
}
