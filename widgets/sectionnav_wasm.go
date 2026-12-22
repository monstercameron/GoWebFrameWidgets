//go:build js && wasm

package widgets

import (
	"context"
	"syscall/js"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/web/observers"
)

// sectionBand is the reading line, given as a root margin, the root is shrunk to
// the strip a third of the way down its height, so a section that crosses the line
// is intersecting, and only one does at a time.
const sectionBand = "-33% 0px -66% 0px"

// watchSection keeps band equal to id while the section crosses the reading line,
// and whole true while the section is wholly in view, when whole is not nil. It
// observes the section, not the scroll, so nothing is measured per scroll frame.
func watchSection(ctx context.Context, el *h.ElRef, scroller string, band *rx.Signal[string], id string, whole *rx.Signal[bool]) {
	node, ok := el.JS()
	if !ok {
		return
	}
	root := scrollerRoot(scroller)
	across := observers.ObserveIntersection(ctx, node, observers.IntersectionOpts{Root: root, RootMargin: sectionBand})
	rx.WatchSync(ctx, func(t *rx.Track) {
		if across(t).IsIntersecting {
			band.Set(id)
		} else if band.Peek() == id {
			band.Set("")
		}
	})
	if whole == nil {
		return
	}
	all := observers.ObserveIntersection(ctx, node, observers.IntersectionOpts{Root: root, Thresholds: []float64{1}})
	rx.WatchSync(ctx, func(t *rx.Track) {
		whole.Set(all(t).Ratio >= 1)
	})
}

// followSection sets the fragment to the section's ID, as a click on a fragment link
// does: the browser scrolls the section into view and adds a history entry. Focus
// then moves to the section without a second scroll, which the framework's focus
// would cause (FW-0XX).
func followSection(id string) {
	win := js.Global()
	win.Get("location").Set("hash", id)
	if el := win.Get("document").Call("getElementById", id); !el.IsNull() && !el.IsUndefined() {
		opts := win.Get("Object").New()
		opts.Set("preventScroll", true)
		el.Call("focus", opts)
	}
}

// keepLinkInRow scrolls the navigation, when it is a row that can scroll, until
// the link of the section id is in view. Only the navigation moves, not the page.
func keepLinkInRow(nav *h.ElRef, id string) {
	element, ok := nav.JS()
	if !ok {
		return
	}
	links := element.Call("querySelectorAll", "a")
	for i := 0; i < links.Get("length").Int(); i++ {
		link := links.Index(i)
		if link.Get("dataset").Get("section").String() != id {
			continue
		}
		edge := element.Call("getBoundingClientRect")
		target := link.Call("getBoundingClientRect")
		left := target.Get("left").Float() - edge.Get("left").Float()
		right := target.Get("right").Float() - edge.Get("right").Float()
		if left < 0 {
			element.Set("scrollLeft", element.Get("scrollLeft").Float()+left)
		} else if right > 0 {
			element.Set("scrollLeft", element.Get("scrollLeft").Float()+right)
		}
		return
	}
}
