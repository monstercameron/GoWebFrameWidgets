//go:build js && wasm

package ds

import "syscall/js"

// Copy writes text to the clipboard and reports whether the browser allowed
// it. done runs exactly once.
func Copy(text string, done func(ok bool)) {
	clip := js.Global().Get("navigator").Get("clipboard")
	if clip.IsUndefined() || clip.IsNull() {
		done(false)
		return
	}
	var resolved, rejected js.Func
	settle := func(ok bool) js.Func {
		return js.FuncOf(func(js.Value, []js.Value) any {
			resolved.Release()
			rejected.Release()
			done(ok)
			return nil
		})
	}
	resolved, rejected = settle(true), settle(false)
	clip.Call("writeText", text).Call("then", resolved, rejected)
}
