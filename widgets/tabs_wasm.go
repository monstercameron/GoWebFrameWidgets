//go:build js && wasm

package widgets

import (
	"context"
	"strconv"
	"syscall/js"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/web/graphics"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
)

type tabSlider struct {
	anim     *graphics.AnimationHandle
	prev     string
	ro       js.Value
	roCB     js.Func
	disposed bool
}

func (s *tabSlider) disconnect() {
	if !s.ro.IsUndefined() && !s.ro.IsNull() {
		s.ro.Call("disconnect")
		s.ro = js.Undefined()
	}
	if s.roCB.Truthy() {
		s.roCB.Release()
		s.roCB = js.Func{}
	}
}

func newTabSlider(ctx context.Context) *tabSlider {
	s := &tabSlider{}
	rx.OnCleanup(ctx, func() {
		s.disposed = true
		if s.anim != nil {
			s.anim.Cancel()
			s.anim = nil
		}
		s.disconnect()
	})
	return s
}

// observe watches the tablist and every tab element for size changes (such as
// viewport resize, label updates, font loads, or hidden-to-visible transitions)
// and re-places the mark without animation.
func (s *tabSlider) observe(list, mark *h.ElRef, active func() int) {
	s.disconnect()
	if s.disposed {
		return
	}
	roCtor := js.Global().Get("ResizeObserver")
	listEl, ok := list.JS()
	if roCtor.IsUndefined() || !ok {
		return
	}
	s.roCB = js.FuncOf(func(js.Value, []js.Value) any {
		if s.disposed {
			return nil
		}
		s.place(list, mark, active(), false)
		return nil
	})
	s.ro = roCtor.New(s.roCB)
	s.ro.Call("observe", listEl)
	tabs := listEl.Call("querySelectorAll", "[role='tab']")
	for i := 0; i < tabs.Get("length").Int(); i++ {
		s.ro.Call("observe", tabs.Index(i))
	}
}

// scrollTabIntoStrip scrolls only the tab strip horizontally so the active tab
// is visible inside it without disturbing the page's vertical scroll position.
func scrollTabIntoStrip(list *h.ElRef, index int) {
	el, ok := list.JS()
	if !ok || index < 0 {
		return
	}
	tabs := el.Call("querySelectorAll", "[role='tab']")
	if index >= tabs.Get("length").Int() {
		return
	}
	tab := tabs.Index(index)
	edge := el.Call("getBoundingClientRect")
	target := tab.Call("getBoundingClientRect")
	left := target.Get("left").Float() - edge.Get("left").Float()
	right := target.Get("right").Float() - edge.Get("right").Float()
	if left < 0 {
		el.Set("scrollLeft", el.Get("scrollLeft").Float()+left)
	} else if right > 0 {
		el.Set("scrollLeft", el.Get("scrollLeft").Float()+right)
	}
}

// place moves the single underline mark to the active tab using translate and
// scale, resting immediately when animate is false or reduced motion is preferred.
func (s *tabSlider) place(list, mark *h.ElRef, index int, animate bool) {
	listEl, okL := list.JS()
	markEl, okM := mark.JS()
	if !okL || !okM || index < 0 {
		return
	}
	tabs := listEl.Call("querySelectorAll", "[role='tab']")
	if index >= tabs.Get("length").Int() {
		return
	}
	tab := tabs.Index(index)
	w := tab.Get("offsetWidth").Float()
	if w <= 0 {
		return
	}
	baseW := markEl.Get("offsetWidth").Float()
	if baseW <= 0 {
		baseW = 1
	}
	x := tab.Get("offsetLeft").Float()
	next := "translateX(" + strconv.FormatFloat(x, 'f', -1, 64) + "px) scaleX(" + strconv.FormatFloat(w/baseW, 'f', -1, 64) + ")"
	if s.anim != nil {
		s.anim.Cancel()
		s.anim = nil
	}
	style := markEl.Get("style")
	reduced := js.Global().Call("matchMedia", "(prefers-reduced-motion: reduce)").Get("matches").Bool()
	prev := s.prev
	s.prev = next
	style.Set("transform", next)
	if !animate || reduced || prev == "" || prev == next {
		return
	}
	s.anim = graphics.Animate(markEl, []graphics.Keyframe{
		{"transform": prev},
		{"transform": next},
	}, graphics.AnimOptions{
		Duration: ds.Duration("--fw-duration-base"),
		Easing:   ds.Value("--fw-ease-out"),
		Fill:     "none",
	})
}
