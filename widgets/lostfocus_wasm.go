//go:build js && wasm

package widgets

import "syscall/js"

// focusHolder is the element that has the focus now.
type focusHolder struct{ el js.Value }

func focusNow() focusHolder {
	return focusHolder{js.Global().Get("document").Get("activeElement")}
}

// takeBack focuses the holder again if nothing useful has the focus: it went to
// the page, or to an element that is inert.
func (f focusHolder) takeBack() {
	if !f.el.Truthy() || !f.el.Get("isConnected").Bool() || f.el.Call("closest", "[inert]").Truthy() || f.el.Get("focus").Type() != js.TypeFunction {
		return
	}
	doc := js.Global().Get("document")
	active := doc.Get("activeElement")
	if active.Truthy() && !active.Equal(doc.Get("body")) && !active.Call("closest", "[inert]").Truthy() {
		return
	}
	f.el.Call("focus")
}
