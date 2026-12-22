//go:build !js || !wasm

package widgets

import (
	"context"

	"github.com/monstercameron/GoWebFrameWerks/h"
)

// restore does nothing off the browser: there is no focus to give back.
func (focusHolder) restore() {}

// publishSelectionBarSpace does nothing off the browser: there is no layout to
// measure, and the server's page leaves no room for the bar.
func publishSelectionBarSpace(context.Context, *h.ElRef) {}
