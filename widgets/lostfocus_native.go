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

// hasFocus reports whether ref contains the focused element. testkit rejects
// :focus selectors (Werks v1.22+), so native builds return false.
func hasFocus(*h.ElRef) bool { return false }

// focusedAttr returns ("", false) off the browser.
func focusedAttr(*h.ElRef, string, string) (string, bool) { return "", false }

// focusRadioOrSelf focuses ref itself off the browser; testkit rejects
// :checked and :enabled selectors.
func focusRadioOrSelf(ref *h.ElRef) { ref.Focus() }

// isInvalidInput returns false off the browser; testkit rejects :invalid.
func isInvalidInput(*h.ElRef) bool { return false }
