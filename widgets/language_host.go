//go:build !js || !wasm

package widgets

// visit loads a page outside the app. A server render has no page to leave.
func visit(string) {}
