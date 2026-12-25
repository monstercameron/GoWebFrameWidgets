//go:build js && wasm

package widgets

import "github.com/monstercameron/GoWebFrameWerks/h"

// scrollMatrixCurrentIntoView centers the current period column horizontally
// inside grid without scrolling any ancestor container (Werks #100).
func scrollMatrixCurrentIntoView(gridRef, currentRef *h.ElRef) {
	grid, ok := gridRef.JS()
	if !ok {
		return
	}
	cur, ok := currentRef.JS()
	if !ok {
		return
	}
	scrollW := grid.Get("scrollWidth").Float()
	clientW := grid.Get("clientWidth").Float()
	if scrollW <= clientW {
		return
	}
	target := cur.Get("offsetLeft").Float() - (clientW-cur.Get("offsetWidth").Float())/2
	if target < 0 {
		target = 0
	}
	maxScroll := scrollW - clientW
	if target > maxScroll {
		target = maxScroll
	}
	grid.Set("scrollLeft", target)
}
