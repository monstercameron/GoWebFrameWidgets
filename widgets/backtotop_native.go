//go:build !js || !wasm

package widgets

import (
	"context"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"
)

// watchBackToTop does nothing off the browser: there is no scroll to watch, so
// the button stays hidden, as it is in the server's HTML.
func watchBackToTop(context.Context, *h.ElRef, string, *rx.Signal[bool]) {}

// scrollToMark does nothing off the browser: there is no page to scroll.
func scrollToMark(*h.ElRef, bool) {}
