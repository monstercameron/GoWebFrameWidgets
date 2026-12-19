//go:build js && wasm

package main

import (
	"github.com/monstercameron/GoWebFrameWidgets/ui"
)

func main() {
	a := ui.NewApp()
	_ = a.Mount("#app")
}
