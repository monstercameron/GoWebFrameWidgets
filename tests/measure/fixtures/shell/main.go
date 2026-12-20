//go:build js && wasm

package main

import (
	"context"

	"github.com/monstercameron/GoWebFrameWerks/app"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/router"
)

func main() {
	mux := router.New()
	mux.Handle("/", func(context.Context, *router.Context) h.Node { return h.Div() })
	_ = app.New(mux).Mount("#app")
}
