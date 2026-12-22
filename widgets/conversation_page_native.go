//go:build !js || !wasm

package widgets

import (
	"context"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"
)

// Native rendering has no page to follow; the styles alone place the composer.
func followPage(context.Context, *h.ElRef, *h.ElRef, *h.ElRef, *rx.Signal[bool]) {}
func scrollPageToLatest(_, _ *h.ElRef)                                           {}
