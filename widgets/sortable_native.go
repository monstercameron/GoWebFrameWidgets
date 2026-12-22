//go:build !js || !wasm

package widgets

import (
	"context"

	"github.com/monstercameron/GoWebFrameWerks/h"
)

// edgeScroll does nothing off the browser: there is no page to scroll.
type edgeScroll struct{}

func newEdgeScroll(context.Context) *edgeScroll { return &edgeScroll{} }

func (*edgeScroll) Move(*h.ElRef, float64, func()) {}

func (*edgeScroll) Stop() {}

// focusLost is always true off the browser, where the focus is not moved by a
// change of the DOM: a new order gives it back to the control that had it.
func focusLost() bool { return true }

// holdsFocus is true off the browser for the same reason.
func holdsFocus(*h.ElRef) bool { return true }
