//go:build js && wasm

package ds

import (
	"context"
	"strconv"
	"syscall/js"
	"time"

	"github.com/monstercameron/GoWebFrameWerks/rx"
)

// idScanDelay is long enough for new controls to be in the document and for a
// leaving element's exit animation to finish.
const idScanDelay = 1500 * time.Millisecond

var idScanPending bool

// CheckIDs schedules a look through the document for repeated id attributes,
// which silently break labels and aria references. Calls made while one is
// pending share it.
func CheckIDs() {
	if !Dev || idScanPending {
		return
	}
	idScanPending = true
	rx.After(context.Background(), idScanDelay, func() {
		idScanPending = false
		scanIDs()
	})
}

// scanIDs reads the document directly: the framework cannot list the ids in it
// (FRAMEWORK_ERRORS.md, FW-002).

func scanIDs() {
	nodes := js.Global().Get("document").Call("querySelectorAll", "[id]")
	seen := map[string]bool{}
	for i := 0; i < nodes.Length(); i++ {
		id := nodes.Index(i).Get("id").String()
		if seen[id] {
			Warn("duplicate id " + strconv.Quote(id) + " in the document: labels and aria references reach only the first. Give each control its own Common.ID.")
		}
		seen[id] = true
	}
}
