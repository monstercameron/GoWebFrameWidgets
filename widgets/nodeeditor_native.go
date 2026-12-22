//go:build !js || !wasm

package widgets

import (
	"context"

	"github.com/monstercameron/GoWebFrameWerks/h"
)

// watchNodeSizes does nothing off the browser: there is no layout to follow.
func watchNodeSizes(context.Context, *h.ElRef, func()) {}
