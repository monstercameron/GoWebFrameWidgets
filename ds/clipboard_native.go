//go:build !js || !wasm

package ds

// Copy reports failure on the server; only browsers have a clipboard.
func Copy(_ string, done func(ok bool)) { done(false) }
