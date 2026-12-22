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
// CSS cannot know: the height of the sticky row, which wraps, and whether that is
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
			}
			scroller = now
			if !page {
				scroller.Call("setAttribute", "data-form-scroller", "true")
				scroller.Get("style").Call("setProperty", "--w-form-bar", "0px")
			}
		}
		scroller.Get("style").Call("setProperty", "--w-form-dock", strconv.FormatFloat(dock.BoundingRect().Height, 'f', -1, 64)+"px")
	}
	listenPassive(ctx, js.Global(), "resize", place)
	size := observers.ObserveResize(ctx, row)
	rx.WatchSync(ctx, func(t *rx.Track) {
		size(t)
		place()
	})
}
