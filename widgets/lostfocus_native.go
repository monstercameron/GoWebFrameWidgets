//go:build !js || !wasm

package widgets

import "github.com/monstercameron/GoWebFrameWerks/h"

// focusHolder is the element that has the focus. Off the browser there is none.
type focusHolder struct{}

func focusNow() focusHolder { return focusHolder{} }

func (focusHolder) moved() bool { return false }

func (focusHolder) takeBack() {}

func focusGone() bool { return false }

// focusInPlace focuses el. Off the browser nothing scrolls.
func focusInPlace(el *h.ElRef) { el.Focus() }
