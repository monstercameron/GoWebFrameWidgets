//go:build js && wasm

package kit

import (
	"syscall/js"

	"github.com/monstercameron/GoWebFrameWerks/h"
)

// insertInDOM replaces the UTF-16 range start to end of the focused text control
// with text through the browser's editing command. The edit joins the control's
// undo stack and fires input. It reports false when the browser does not apply
// it, and the caller then sets the value itself. h.ElRef.ReplaceSelection is not
// used because setRangeText is not undoable (FW-045).
func insertInDOM(ref *h.ElRef, start, end int, text string) bool {
	el, ok := ref.JS()
	if !ok {
		return false
	}
	if el.Get("selectionStart").IsNull() {
		// Email and number inputs have no selection, and setSelectionRange throws.
		return false
	}
	el.Call("setSelectionRange", start, end)
	doc := js.Global().Get("document")
	if text == "" {
		return doc.Call("execCommand", "delete").Bool()
	}
	return doc.Call("execCommand", "insertText", false, text).Bool()
}
