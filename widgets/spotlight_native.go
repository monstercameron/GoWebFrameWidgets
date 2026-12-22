//go:build !js || !wasm

package widgets

import "github.com/monstercameron/GoWebFrameWerks/h"

// firstInDocument has no document off the browser, so no control is ever
// mounted: it returns the first reference it is given.
func firstInDocument(refs []*h.ElRef) *h.ElRef {
	if len(refs) == 0 {
		return nil
	}
	return refs[0]
}
