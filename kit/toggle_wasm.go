//go:build js && wasm

package kit

import "github.com/monstercameron/GoWebFrameWerks/h"

// detailsOpen reports whether the details element behind a toggle event is open.
func detailsOpen(e h.Event) (open, ok bool) {
	raw, ok := e.Raw()
	if !ok {
		return false, false
	}
	return raw.Get("target").Get("open").Truthy(), true
}

// resetsInput includes controls associated through the form attribute.
func resetsInput(e h.Event, ref *h.ElRef) bool {
	raw, ok := e.Raw()
	if !ok || raw.Get("defaultPrevented").Bool() {
		return false
	}
	el, ok := ref.JS()
	return ok && el.Get("form").Equal(raw.Get("target"))
}
