//go:build !js || !wasm

package widgets

import (
	"context"

	"github.com/monstercameron/GoWebFrameWerks/h"
)

// watchScrollableBody does nothing off the browser: there is no layout to measure.
func watchScrollableBody(context.Context, *h.ElRef, *h.ElRef, string) h.Item {
	return h.Fragment()
}
