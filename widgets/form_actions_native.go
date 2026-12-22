//go:build !js || !wasm

package widgets

import (
	"context"

	"github.com/monstercameron/GoWebFrameWerks/h"
)

// Native rendering has no layout to measure; the styles alone place the row.
func followForm(context.Context, *h.ElRef, *h.ElRef) {}
