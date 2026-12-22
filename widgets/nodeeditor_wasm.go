//go:build js && wasm

package widgets

import (
	"context"
	"syscall/js"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"
)

// watchNodeSizes calls changed when the stage or any node on it changes its size,
// once for all of them in a frame (FW-059). A node that only moves has another node,
// the stage or the graph change with it.
func watchNodeSizes(ctx context.Context, stage *h.ElRef, changed func()) {
	ctor := js.Global().Get("ResizeObserver")
	node, ok := stage.JS()
	if !ok || ctor.Type() != js.TypeFunction {
		return
	}
	resized := js.FuncOf(func(js.Value, []js.Value) any {
		changed()
		return nil
	})
	observer := ctor.New(resized)
	observer.Call("observe", node)
	for _, el := range stage.FindAll("[data-node]") {
		if child, ok := el.JS(); ok {
			// The border box, so that a wider border or padding counts too.
			observer.Call("observe", child, map[string]any{"box": "border-box"})
		}
	}
	rx.OnCleanup(ctx, func() {
		observer.Call("disconnect")
		resized.Release()
	})
}
