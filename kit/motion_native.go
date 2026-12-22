//go:build !js || !wasm

package kit

import (
	"context"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/web/observers"
)

// observeIntersection reports false off the browser: server output and tests
// always show the content.
func observeIntersection(context.Context, *h.ElRef) (rx.Getter[observers.IntersectionEntry], bool) {
	return nil, false
}
