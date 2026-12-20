//go:build js && wasm

package widgets

import "github.com/monstercameron/GoWebFrameWerks/h"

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
