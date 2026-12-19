//go:build js && wasm

package main

import (
	"gowebframewidgets/ui"
)

func main() {
	a := ui.NewApp()
	_ = a.Mount("#app")
}
