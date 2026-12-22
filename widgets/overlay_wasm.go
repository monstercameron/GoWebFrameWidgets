//go:build js && wasm

package widgets

import (
	"strconv"

	"github.com/monstercameron/GoWebFrameWerks/h"
)

// applyPopupOffsets writes a popup's offsets to its element at once. The bound
// properties hold the same values, but the framework writes those later (FW-052).
func applyPopupOffsets(el *h.ElRef, x, y float64) {
	node, ok := el.JS()
	if !ok {
		return
	}
	style := node.Get("style")
	style.Call("setProperty", "--w-popup-x", strconv.FormatFloat(x, 'f', -1, 64)+"px")
	style.Call("setProperty", "--w-popup-y", strconv.FormatFloat(y, 'f', -1, 64)+"px")
}
