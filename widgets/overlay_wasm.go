//go:build js && wasm

package widgets

import (
	"strconv"
	"syscall/js"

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

func computeSubmenuOffsets(anchor, popup *h.ElRef, posX, posY, gap, pad float64, isRTL bool) (float64, float64) {
	aNode, okA := anchor.JS()
	pNode, okP := popup.JS()
	if !okA || !okP {
		return posX, posY
	}
	ar := aNode.Call("getBoundingClientRect")
	pr := pNode.Call("getBoundingClientRect")
	aRect := overlayRect{
		left: ar.Get("left").Float(), top: ar.Get("top").Float(),
		right: ar.Get("right").Float(), bottom: ar.Get("bottom").Float(),
		w: ar.Get("width").Float(), h: ar.Get("height").Float(),
	}
	pRect := overlayRect{
		left: pr.Get("left").Float(), top: pr.Get("top").Float(),
		right: pr.Get("right").Float(), bottom: pr.Get("bottom").Float(),
		w: pr.Get("width").Float(), h: pr.Get("height").Float(),
	}
	win := js.Global()
	vw := win.Get("innerWidth").Float()
	vh := win.Get("innerHeight").Float()
	if vw <= 0 || vh <= 0 || pRect.w <= 0 {
		return posX, posY
	}
	return fitSubmenuOffsets(aRect, pRect, vw, vh, posX, posY, gap, pad, isRTL)
}
