//go:build js && wasm

package widgets

import (
	"math"
	"strconv"
	"strings"
	"syscall/js"

	"github.com/monstercameron/GoWebFrameWerks/h"
)

// bottomBarSpacePx returns the bottom viewport clearance published by a
// BottomBar (--w-bottom-bar-space) in CSS pixels, or 0 when none is active.
func bottomBarSpacePx() float64 {
	win := js.Global()
	doc := win.Get("document")
	if !doc.Truthy() {
		return 0
	}
	root := doc.Get("documentElement")
	if !root.Truthy() {
		return 0
	}
	raw := strings.TrimSpace(win.Call("getComputedStyle", root).Call("getPropertyValue", "--w-bottom-bar-space").String())
	if px, ok := parsePxLength(raw); ok {
		return px
	}
	// Stock BottomBar sets calc(var(--fw-size-bottom-bar) + env(safe-area-inset-bottom)),
	// so measure the rendered bar directly to avoid mutating the DOM.
	bars := doc.Call("querySelectorAll", "[data-bottom-bar]")
	best := 0.0
	for i := range bars.Length() {
		bar := bars.Index(i)
		if !bar.Truthy() {
			continue
		}
		if win.Call("getComputedStyle", bar).Get("display").String() == "none" {
			continue
		}
		if h := bar.Call("getBoundingClientRect").Get("height").Float(); h > best && !math.IsNaN(h) && !math.IsInf(h, 0) {
			best = h
		}
	}
	if best > 0 {
		return best
	}
	// Fallback when --w-bottom-bar-space is a relative/calc expression with no
	// visible [data-bottom-bar] element: resolve it with a transient probe.
	probe := doc.Call("createElement", "div")
	style := probe.Get("style")
	style.Call("setProperty", "position", "fixed")
	style.Call("setProperty", "top", "0")
	style.Call("setProperty", "left", "0")
	style.Call("setProperty", "width", "0")
	style.Call("setProperty", "visibility", "hidden")
	style.Call("setProperty", "pointer-events", "none")
	style.Call("setProperty", "height", "var(--w-bottom-bar-space, 0px)")
	root.Call("appendChild", probe)
	defer probe.Call("remove")
	h := probe.Call("getBoundingClientRect").Get("height").Float()
	if math.IsNaN(h) || math.IsInf(h, 0) || h <= 0 {
		return 0
	}
	return h
}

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

func computeSubmenuOffsets(anchor, popup *h.ElRef, posX, posY, gap, pad, bottomInset float64, isRTL bool) (float64, float64) {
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
	return fitSubmenuOffsets(aRect, pRect, vw, vh, posX, posY, gap, pad, bottomInset, isRTL)
}
