//go:build js && wasm

// Command pages is the client for static hosting (GitHub Pages). There is no
// server to answer a path, so routes live in the URL fragment: /#/widgets.
package main

import (
	"github.com/monstercameron/GoWebFrameWerks/router"

	"github.com/monstercameron/GoWebFrameWidgets/ui"
)

func main() {
	a := ui.NewApp(router.WithHashMode())
	_ = a.Mount("#app")
}
