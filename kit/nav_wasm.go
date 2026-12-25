//go:build js && wasm

package kit

func dispatchNav(fn func()) {
	go fn()
}
