//go:build !js || !wasm

package widgets

import "github.com/monstercameron/GoWebFrameWerks/h"

// applyPopupOffsets does nothing off the browser: there is no popup to measure.
func applyPopupOffsets(*h.ElRef, float64, float64) {}
