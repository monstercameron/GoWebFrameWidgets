//go:build js && wasm

package widgets

import (
	"context"
	"strconv"
	"syscall/js"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/web/observers"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
)

// farAbove is how far up the root reaches for the second observer. It is large
// enough that a mark scrolled any realistic distance above the view still counts
// as above it, rather than as below it.
const farAbove = 1000000

// watchBackToTop sets shown while the mark is above the view by more than the
// reveal distance. The first observer's root starts that far above the top of
// the scroller (or the viewport), so the mark is outside it only when it is
// further up. The second observer's root reaches far above, so the mark is inside
// it only when it is above the bottom of the view: a mark below the view is not
// far above it. Both are false until the observers report, so the button is
// hidden at first, and where the browser has no IntersectionObserver it stays
// hidden.
func watchBackToTop(ctx context.Context, el *h.ElRef, scroller string, shown *rx.Signal[bool]) {
	node, ok := el.JS()
	if !ok {
		return
	}
	var root any
	if scroller != "" {
		if pane := js.Global().Get("document").Call("getElementById", scroller); !pane.IsNull() && !pane.IsUndefined() {
			root = pane
		}
	}
	reveal := strconv.FormatFloat(ds.Pixels("--fw-size-backtotop-reveal"), 'f', -1, 64)
	above := observers.ObserveIntersection(ctx, node, observers.IntersectionOpts{Root: root, RootMargin: reveal + "px 0px 0px 0px"})
	within := observers.ObserveIntersection(ctx, node, observers.IntersectionOpts{Root: root, RootMargin: strconv.Itoa(farAbove) + "px 0px 0px 0px"})
	rx.WatchSync(ctx, func(t *rx.Track) {
		shown.Set(within(t).IsIntersecting && !above(t).IsIntersecting)
	})
}

// scrollToMark brings the mark to the top of its scroller and moves focus there.
// Focus is set without scrolling, so a smooth scroll is not cut short; the
// framework's ElRef.Focus would scroll at once (FW-0XX).
func scrollToMark(mark *h.ElRef, smooth bool) {
	node, ok := mark.JS()
	if !ok {
		return
	}
	behavior := "instant"
	if smooth {
		behavior = "smooth"
	}
	opts := js.Global().Get("Object").New()
	opts.Set("behavior", behavior)
	opts.Set("block", "start")
	node.Call("scrollIntoView", opts)
	focus := js.Global().Get("Object").New()
	focus.Set("preventScroll", true)
	node.Call("focus", focus)
}
