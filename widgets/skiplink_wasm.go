//go:build js && wasm

package widgets

import "syscall/js"

// focusByID moves keyboard focus to the element with the ID, if there is one.
func focusByID(id string) {
	if el := js.Global().Get("document").Call("getElementById", id); !el.IsNull() && !el.IsUndefined() {
		el.Call("focus")
	}
}
