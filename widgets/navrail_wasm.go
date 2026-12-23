//go:build js && wasm

package widgets

import "github.com/monstercameron/GoWebFrameWerks/h"

// scrollRailCurrentIntoView scrolls only the rail container so the current item
// is visible when the rail appears, leaving the page's scroll position alone.
func scrollRailCurrentIntoView(nav *h.ElRef) {
	el, ok := nav.JS()
	if !ok {
		return
	}
	if el.Get("scrollHeight").Float() <= el.Get("clientHeight").Float() {
		return
	}
	cur := el.Call("querySelector", `[aria-current="page"], [aria-current="true"]`)
	if cur.IsNull() || cur.IsUndefined() {
		return
	}
	edge := el.Call("getBoundingClientRect")
	target := cur.Call("getBoundingClientRect")
	top := target.Get("top").Float() - edge.Get("top").Float()
	bottom := target.Get("bottom").Float() - edge.Get("bottom").Float()
	if top < 0 {
		el.Set("scrollTop", el.Get("scrollTop").Float()+top)
	} else if bottom > 0 {
		el.Set("scrollTop", el.Get("scrollTop").Float()+bottom)
	}
}
