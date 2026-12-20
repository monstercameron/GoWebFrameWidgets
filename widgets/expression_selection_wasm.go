//go:build js && wasm

package widgets

import (
	"syscall/js"

	"github.com/monstercameron/GoWebFrameWerks/h"
)

func expressionSelection(ref *h.ElRef, fallback int) (int, int) {
	if value, ok := ref.JS(); ok {
		start, end := value.Get("selectionStart"), value.Get("selectionEnd")
		if start.Type() == js.TypeNumber && end.Type() == js.TypeNumber {
			return start.Int(), end.Int()
		}
	}
	return fallback, fallback
}

func setExpressionSelection(ref *h.ElRef, offset int) {
	if value, ok := ref.JS(); ok {
		value.Call("setSelectionRange", offset, offset)
	}
}
