//go:build !js || !wasm

package kit

import "github.com/monstercameron/GoWebFrameWerks/h"

// insertInDOM has no page to edit on a native build, so the caller always sets
// the value itself.
func insertInDOM(*h.ElRef, int, int, string) bool {
	return false
}
