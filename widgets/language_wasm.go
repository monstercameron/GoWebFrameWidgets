//go:build js && wasm

package widgets

import "syscall/js"

// visit loads a page outside the app.
func visit(to string) { js.Global().Get("location").Call("assign", to) }
