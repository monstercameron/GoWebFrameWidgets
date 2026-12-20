//go:build !(js && wasm)

package kit

import "github.com/monstercameron/GoWebFrameWerks/h"

// detailsOpen has no element to read outside the browser.
func detailsOpen(h.Event) (open, ok bool) { return false, false }

func resetsInput(h.Event, *h.ElRef) bool { return false }
