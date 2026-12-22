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

// restore focuses the holder again, whatever has the focus now, unless it has
// left the page or become inert.
func (f focusHolder) restore() {
	if !f.el.Truthy() || !f.el.Get("isConnected").Bool() || f.el.Call("closest", "[inert]").Truthy() || f.el.Get("focus").Type() != js.TypeFunction {
		return
	}
	f.el.Call("focus")
}

// publishSelectionBarSpace keeps --w-selection-bar-space on the document root at
// the bar's height, so the end of the page can leave room for a fixed bar
// (FW-0XX).
func publishSelectionBarSpace(ctx context.Context, el *h.ElRef) {
	node, ok := el.JS()
	if !ok {
		return
	}
	size := observers.ObserveResize(ctx, node)
	style := js.Global().Get("document").Get("documentElement").Get("style")
	rx.WatchSync(ctx, func(t *rx.Track) {
		size(t)
		style.Call("setProperty", "--w-selection-bar-space", strconv.FormatFloat(el.BoundingRect().Height, 'f', -1, 64)+"px")
	})
}
