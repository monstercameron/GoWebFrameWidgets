//go:build js && wasm

package charts

import (
	"syscall/js"

	"github.com/monstercameron/GoWebFrameWerks/h"
)

// retained says that a stage updates the chart in the page.
const retained = true

// elem is an SVG element.
type elem struct{ v js.Value }

func elemOf(ref *h.ElRef) (elem, bool) {
	v, ok := ref.JS()
	return elem{v}, ok
}

func (e elem) set(name, value string) { e.v.Call("setAttribute", name, value) }
func (e elem) unset(name string)      { e.v.Call("removeAttribute", name) }
func (e elem) text(s string)          { e.v.Set("textContent", s) }
func (e elem) remove()                { e.v.Call("remove") }

// entering reports whether the element's animation runs, or will when a hidden
// element is shown.
func (e elem) entering() bool {
	return e.v.Call("getAnimations").Length() > 0 || e.v.Call("getClientRects").Length() == 0
}

func (e elem) children() []elem {
	list := e.v.Get("children")
	out := make([]elem, list.Length())
	for i := range out {
		out[i] = elem{list.Index(i)}
	}
	return out
}

func (e elem) create(tag string) elem {
	return elem{e.v.Get("ownerDocument").Call("createElementNS", "http://www.w3.org/2000/svg", tag)}
}

func (e elem) insert(kid elem, before *elem) {
	if before == nil {
		e.v.Call("appendChild", kid.v)
		return
	}
	e.v.Call("insertBefore", kid.v, before.v)
}
