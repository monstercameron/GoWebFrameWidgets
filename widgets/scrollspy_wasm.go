//go:build js && wasm

package widgets

import (
	"math"
	"syscall/js"
)

// sectionTops reads the top edge of each section in viewport pixels (NaN when
// the page has no element with that ID), the line a third of the way down the
// viewport, and whether the reader is at the end of the page. It only reads.
func sectionTops(ids []string) (tops []float64, line float64, atEnd bool) {
	win := js.Global()
	doc := win.Get("document")
	tops = make([]float64, len(ids))
	for i, id := range ids {
		tops[i] = math.NaN()
		if el := doc.Call("getElementById", id); !el.IsNull() && !el.IsUndefined() {
			tops[i] = el.Call("getBoundingClientRect").Get("top").Float()
		}
	}
	height := win.Get("innerHeight").Float()
	scrolled := win.Get("scrollY").Float() + height
	total := doc.Get("documentElement").Get("scrollHeight").Float()
	return tops, height / 3, scrolled >= total-1
}

// listenSections calls fn once on the next animation frame, when the sections
// that the render has just placed are in the page, and then once per frame in
// which the window scrolls or resizes, until the returned stop is called. The
// listener is passive, so it never delays scrolling. The framework has no
// scroll observer (FW-0XX).
func listenSections(fn func()) (stop func()) {
	win := js.Global()
	opts := js.Global().Get("Object").New()
	opts.Set("passive", true)
	stopped, queued := false, false
	var frame, onEvent js.Func
	frame = js.FuncOf(func(js.Value, []js.Value) any {
		queued = false
		if stopped {
			frame.Release()
			return nil
		}
		fn()
		return nil
	})
	onEvent = js.FuncOf(func(js.Value, []js.Value) any {
		if !queued && !stopped {
			queued = true
			win.Call("requestAnimationFrame", frame)
		}
		return nil
	})
	win.Call("addEventListener", "scroll", onEvent, opts)
	win.Call("addEventListener", "resize", onEvent, opts)
	queued = true
	win.Call("requestAnimationFrame", frame)
	return func() {
		if stopped {
			return
		}
		stopped = true
		win.Call("removeEventListener", "scroll", onEvent, opts)
		win.Call("removeEventListener", "resize", onEvent, opts)
		onEvent.Release()
		if !queued {
			frame.Release()
		}
	}
}
