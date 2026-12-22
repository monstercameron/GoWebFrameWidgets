//go:build js && wasm

package widgets

import (
	"syscall/js"

	"github.com/monstercameron/GoWebFrameWerks/h"
)

// firstInDocument is the first of the mounted elements in document order, or nil
// when there are none. The framework has no document-order comparison (FW-050).
func firstInDocument(refs []*h.ElRef) *h.ElRef {
	var first *h.ElRef
	var firstNode js.Value
	for _, ref := range refs {
		node, ok := ref.JS()
		if !ok {
			continue
		}
		// DOCUMENT_POSITION_PRECEDING: the candidate comes before the first so far.
		if first == nil || firstNode.Call("compareDocumentPosition", node).Int()&2 != 0 {
			first, firstNode = ref, node
		}
	}
	return first
}
