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

// followForm publishes on what scrolls the form, for as long as ctx lives, what
// CSS cannot know: the height of the sticky rows, which wrap, and whether that is
// a drawer or a pane, whose lower edge a BottomBar does not cover (FW-062). The
// styles use it only while a sticky form is inside, so it can stay behind.
func followForm(ctx context.Context, form, dock *h.ElRef) {
	node, ok := form.JS()
	if !ok {
		return
	}
	row, ok := dock.JS()
	if !ok {
		return
	}
	var scroller js.Value
	place := func() {
		// A pane may scroll in a wide window only, so the scroller can change.
		now, page := conversationScroller(node)
		if !now.Equal(scroller) {
			if scroller.Truthy() {
				scroller.Get("style").Call("removeProperty", "--w-form-bar")
				keepFormRoom(scroller, row)
			}
			scroller = now
			if !page {
				scroller.Call("setAttribute", "data-form-scroller", "true")
				scroller.Get("style").Call("setProperty", "--w-form-bar", "0px")
			}
		}
		keepFormRoom(scroller, js.Null())
	}
	// At cleanup the row can still be in the page, so it is left out by name.
	rx.OnCleanup(ctx, func() {
		if scroller.Truthy() {
			keepFormRoom(scroller, row)
		}
	})
	listenPassive(ctx, js.Global(), "resize", place)
	size := observers.ObserveResize(ctx, row)
	rx.WatchSync(ctx, func(t *rx.Track) {
		size(t)
		place()
	})
}

// keepFormRoom publishes the height of the highest sticky row that scroller
// scrolls, without the row gone. Several forms can share a scroller, and one in a
// hidden tab has no height, so each change measures them all.
func keepFormRoom(scroller, gone js.Value) {
	height := 0.0
	rows := scroller.Call("querySelectorAll", "[data-form-sticky] > [data-form-actions]")
	for i := range rows.Length() {
		row := rows.Index(i)
		if row.Equal(gone) {
			continue
		}
		// A pane inside this scroller keeps the room of its own forms.
		if own, _ := conversationScroller(row); own.Equal(scroller) {
			height = max(height, row.Call("getBoundingClientRect").Get("height").Float())
		}
	}
	scroller.Get("style").Call("setProperty", "--w-form-dock", strconv.FormatFloat(height, 'f', -1, 64)+"px")
}
