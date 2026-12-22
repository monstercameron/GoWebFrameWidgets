//go:build js && wasm

package kit

import (
	"context"
	"syscall/js"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/web/observers"
)

// observeIntersection reads el's intersection state. It reports false when the
// browser has no IntersectionObserver, so that nothing is held back where the
// observer does not exist.
func observeIntersection(ctx context.Context, el *h.ElRef) (rx.Getter[observers.IntersectionEntry], bool) {
	if js.Global().Get("IntersectionObserver").Type() != js.TypeFunction {
		return nil, false
	}
	node, ok := el.JS()
	if !ok {
		return nil, false
	}
	return observers.ObserveIntersection(ctx, node, observers.IntersectionOpts{}), true
}
