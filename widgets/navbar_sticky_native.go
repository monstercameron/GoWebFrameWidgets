//go:build !js || !wasm

package widgets

import (
	"context"

	"github.com/monstercameron/GoWebFrameWerks/h"
)

// followNavBar measures only in a browser.
func followNavBar(context.Context, *h.ElRef) {}
