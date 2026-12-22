//go:build !js || !wasm

package widgets

import "math"

// sectionTops has no page to read off the browser, so no section has passed the
// line: every top is NaN.
func sectionTops(ids []string) (tops []float64, line float64, atEnd bool) {
	tops = make([]float64, len(ids))
	for i := range tops {
		tops[i] = math.NaN()
	}
	return tops, 0, false
}

// listenSections does nothing off the browser: nothing scrolls.
func listenSections(func()) func() { return func() {} }
