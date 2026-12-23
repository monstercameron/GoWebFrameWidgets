//go:build !js || !wasm

package widgets

import (
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/testkit"
)

// A new order can come from the goroutine of a resource while a person moves the
// focus through the rows or grabs one. It needs the race detector to fail.
func TestSortableListOrderArrivesWhileTheFocusMoves(t *testing.T) {
	f := mountSortable(t, "en", true, true, "a", "b", "c")
	done := make(chan struct{})
	go func() {
		defer close(done)
		for range 50 {
			f.order.Set([]string{"c", "a", "b"})
			f.order.Set([]string{"a", "b", "c"})
		}
	}()
	for range 50 {
		for _, name := range []string{"Move item: a", "Move item: b"} {
			handle := f.dom.ByRole("button", name)
			handle.DispatchEventData("focus", testkit.EventData{})
			handle.KeyDown(" ")
			handle.KeyDown("Escape")
		}
	}
	<-done
}
