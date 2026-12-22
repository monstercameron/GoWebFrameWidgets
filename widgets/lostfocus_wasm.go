//go:build js && wasm

package widgets

import (
	"syscall/js"

	"github.com/monstercameron/GoWebFrameWerks/h"
)

// focusHolder is the element that has the focus now.
type focusHolder struct{ el js.Value }

func focusNow() focusHolder {
	return focusHolder{js.Global().Get("document").Get("activeElement")}
}

// focusGone reports that nothing useful has the focus: it went to the page, or it
// is on an element that is inert or disabled.
func focusGone() bool {
	active := focusNow().el
	return focusLost() || active.Call("closest", "[inert]").Truthy() || active.Call("matches", ":disabled").Bool()
}

// moved reports that the focus is now on something else than the holder. A focus
// that was only lost has not moved.
func (f focusHolder) moved() bool {
	return !focusGone() && !focusNow().el.Equal(f.el)
}

// takeBack focuses the holder again if nothing useful has the focus.
func (f focusHolder) takeBack() {
	if !f.el.Truthy() || !f.el.Get("isConnected").Bool() || f.el.Call("closest", "[inert]").Truthy() || f.el.Get("focus").Type() != js.TypeFunction {
		return
	}
	if focusGone() {
		f.el.Call("focus")
	}
}

// focusInPlace focuses el and leaves every scroll position as it is, for a focus
// that is given back rather than moved by the user.
func focusInPlace(el *h.ElRef) {
	if node, ok := el.JS(); ok {
		node.Call("focus", map[string]any{"preventScroll": true})
	}
}
