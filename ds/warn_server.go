//go:build !js || !wasm

package ds

// CheckIDs does nothing outside the browser, which has no document to look at.
func CheckIDs() {}
