//go:build js && wasm

package widgets

import "syscall/js"

// scrollerRoot is the IntersectionObserver root for the scroller with the ID: the
// element itself, or nil (the viewport) when the ID is empty or names no element.
func scrollerRoot(id string) any {
	if id == "" {
		return nil
	}
	if el := js.Global().Get("document").Call("getElementById", id); !el.IsNull() && !el.IsUndefined() {
		return el
	}
	return nil
}
