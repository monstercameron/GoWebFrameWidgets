//go:build js && wasm

package widgets

import (
	"context"
	"math"
	"syscall/js"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
)

// edgeStepDivisor turns how far the pointer is into the edge zone into pixels
// per frame: at the far end of the zone the container moves by a quarter of
// the zone's size in each frame.
const edgeStepDivisor = 4

// edgeScroll scrolls the nearest scrolling container, or the window, while a
// drag is held near its top or bottom edge. It runs one animation frame at a
// time for as long as the pointer stays in the zone, and calls step after each
// so that the list can choose the position under the pointer again.
type edgeScroll struct {
	frame   js.Func
	id      js.Value
	running bool
	from    *h.ElRef
	y       float64
	step    func()
}

func newEdgeScroll(ctx context.Context) *edgeScroll {
	s := &edgeScroll{}
	s.frame = js.FuncOf(func(js.Value, []js.Value) any {
		s.running = false
		s.tick()
		return nil
	})
	rx.OnCleanup(ctx, func() {
		s.Stop()
		s.frame.Release()
	})
	return s
}

// Move records where the pointer is, relative to the viewport, and starts the
// scrolling when it is not running. from is an element of the list.
func (s *edgeScroll) Move(from *h.ElRef, y float64, step func()) {
	s.from, s.y, s.step = from, y, step
	if !s.running {
		s.request()
	}
}

// Stop ends the scrolling.
func (s *edgeScroll) Stop() {
	if s.running {
		js.Global().Call("cancelAnimationFrame", s.id)
		s.running = false
	}
}

func (s *edgeScroll) request() {
	s.id = js.Global().Call("requestAnimationFrame", s.frame)
	s.running = true
}

func (s *edgeScroll) tick() {
	node, ok := s.from.JS()
	if !ok {
		return
	}
	scroller := scrollParent(node)
	view := scroller.Call("getBoundingClientRect")
	top, bottom := math.Max(0, view.Get("top").Float()), math.Min(js.Global().Get("innerHeight").Float(), view.Get("bottom").Float())
	zone := ds.Pixels("--fw-size-sortable-edge")
	var by float64
	switch {
	case s.y < top+zone:
		by = -math.Ceil(math.Min(top+zone-s.y, zone) / edgeStepDivisor)
	case s.y > bottom-zone:
		by = math.Ceil(math.Min(s.y-(bottom-zone), zone) / edgeStepDivisor)
	}
	if by == 0 {
		return
	}
	scroller.Set("scrollTop", scroller.Get("scrollTop").Float()+by)
	s.step()
	s.request()
}

// scrollParent is the nearest ancestor that scrolls vertically, and the
// document's scrolling element when there is none.
func scrollParent(node js.Value) js.Value {
	window := js.Global()
	for p := node.Get("parentElement"); p.Truthy(); p = p.Get("parentElement") {
		switch window.Call("getComputedStyle", p).Get("overflowY").String() {
		case "auto", "scroll", "overlay":
			if p.Get("scrollHeight").Int() > p.Get("clientHeight").Int() {
				return p
			}
		}
	}
	return window.Get("document").Get("scrollingElement")
}

// focusLost reports whether the focus has fallen back to the page, as it does
// when the element that had it leaves the DOM.
func focusLost() bool {
	document := js.Global().Get("document")
	active := document.Get("activeElement")
	return !active.Truthy() || active.Equal(document.Get("body"))
}

// holdsFocus reports whether the element, or one inside it, has the focus.
func holdsFocus(el *h.ElRef) bool {
	node, ok := el.JS()
	return ok && node.Call("contains", js.Global().Get("document").Get("activeElement")).Bool()
}
