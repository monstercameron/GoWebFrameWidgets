//go:build js && wasm

package widgets

import (
	"context"
	"strconv"
	"syscall/js"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/web/observers"
)

// followNavBar publishes the height of a sticky NavBar on the document root for
// as long as ctx lives. The bar wraps and grows with the letters, so CSS knows
// its height only roughly; ds.Globals uses that until this has measured.
func followNavBar(ctx context.Context, bar *h.ElRef) {
	node, ok := bar.JS()
	if !ok {
		return
	}
	measure := func() { keepBarRoom(js.Null()) }
	// At cleanup the bar can still be in the page, so it is left out by name.
	rx.OnCleanup(ctx, func() { keepBarRoom(node) })
	// A rule of the application can let the bar scroll away in a small window.
	listenPassive(ctx, js.Global(), "resize", measure)
	size := observers.ObserveResize(ctx, node)
	rx.WatchSync(ctx, func(t *rx.Track) {
		size(t)
		measure()
	})
}

// keepBarRoom publishes the height of the highest NavBar that sticks to the
// window, without the bar gone. Two can be there while one page replaces another.
func keepBarRoom(gone js.Value) {
	win := js.Global()
	doc := win.Get("document")
	bars := doc.Call("querySelectorAll", "[data-navbar-sticky]")
	height, left := 0.0, false
	for i := range bars.Length() {
		bar := bars.Index(i)
		if bar.Equal(gone) {
			continue
		}
		left = true
		if _, page := conversationScroller(bar); page && win.Call("getComputedStyle", bar).Get("position").String() == "sticky" {
			height = max(height, bar.Call("getBoundingClientRect").Get("height").Float())
		}
	}
	style := doc.Get("documentElement").Get("style")
	if !left {
		style.Call("removeProperty", "--w-navbar-height")
		return
	}
	style.Call("setProperty", "--w-navbar-height", strconv.FormatFloat(height, 'f', -1, 64)+"px")
}
