//go:build !js || !wasm

package widgets

import "github.com/monstercameron/GoWebFrameWerks/h"

// applyPopupOffsets does nothing off the browser: there is no popup to measure.
func applyPopupOffsets(*h.ElRef, float64, float64) {}

func computeSubmenuOffsets(_, _ *h.ElRef, posX, posY, _, _ float64, _ bool) (float64, float64) {
	return posX, posY
}
