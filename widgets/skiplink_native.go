//go:build !js || !wasm

package widgets

// focusByID does nothing off the browser: there is no focus to move.
func focusByID(string) {}
