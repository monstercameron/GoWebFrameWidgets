//go:build js && wasm

package widgets

import (
	"syscall/js"

	"github.com/monstercameron/GoWebFrameWerks/h"
)

// ScrollIntoView also moves ancestor scrollers. Only the transcript should
// follow streamed text. See GoWebFrameWerks issue #100.
func scrollTranscript(ref *h.ElRef) {
	if el, ok := ref.JS(); ok {
		el.Set("scrollTop", el.Get("scrollHeight"))
	}
}

func transcriptAtEnd(ref *h.ElRef, top float64) bool {
	el, ok := ref.JS()
	// scrollTop can be fractional, while both heights are rounded.
	return ok && el.Get("scrollHeight").Float()-el.Get("clientHeight").Float()-top <= 1
}

// passFocus focuses to, without scrolling, when from has the focus: a button
// that leaves the page would otherwise drop the focus on the body (FW-051).
func passFocus(from, to *h.ElRef) {
	el, ok := to.JS()
	if !ok || !holdsFocus(from) {
		return
	}
	opts := js.Global().Get("Object").New()
	opts.Set("preventScroll", true)
	el.Call("focus", opts)
}
