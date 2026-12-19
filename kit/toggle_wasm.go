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
