//go:build !js || !wasm

package widgets

import (
	"context"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"
)

// watchSection does nothing off the browser: no section is read, so the server's
// HTML marks none as current.
func watchSection(context.Context, *h.ElRef, string, *rx.Signal[string], string, bool, *rx.Signal[bool]) {
}

// followSection does nothing off the browser: there is no page to move.
func followSection(string) {}

// keepLinkInRow does nothing off the browser: there is no row to scroll.
func keepLinkInRow(*h.ElRef, string) {}
