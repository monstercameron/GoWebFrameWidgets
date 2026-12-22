//go:build !js || !wasm

package widgets

import "github.com/monstercameron/GoWebFrameWerks/h"

// Native rendering has no scrolling viewport.
func scrollTranscript(*h.ElRef)              {}
func transcriptAtEnd(*h.ElRef, float64) bool { return false }

// passFocus does nothing off the browser: there is no focus to move.
func passFocus(_, _ *h.ElRef) {}
