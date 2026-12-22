//go:build js && wasm

package widgets

import (
	"context"
	"math"
	"strconv"
	"syscall/js"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/web/observers"
)

// conversationScroller is the element that scrolls the conversation: the nearest
// ancestor that can, also while its content still fits, because that is the one
// the composer sticks to. The page scrolls when there is none.
func conversationScroller(root js.Value) (scroller js.Value, page bool) {
	win := js.Global()
	doc := win.Get("document")
	for p := root.Get("parentElement"); p.Truthy() && !p.Equal(doc.Get("body")) && !p.Equal(doc.Get("documentElement")); p = p.Get("parentElement") {
		switch win.Call("getComputedStyle", p).Get("overflowY").String() {
		case "auto", "scroll", "overlay":
			return p, false
		}
	}
	return doc.Get("scrollingElement"), true
}

// scrollPageToLatest scrolls until the last message ends above the composer.
// The composer is over the messages by exactly what is still to be scrolled, so
// no bar, keyboard or content after the conversation has to be counted.
func scrollPageToLatest(transcript, dock *h.ElRef) {
	node, ok := transcript.JS()
	if !ok {
		return
	}
	if over := pageRemaining(transcript, dock); over > 0 {
		scroller, _ := conversationScroller(node)
		to := js.Global().Get("Object").New()
		to.Set("top", scroller.Get("scrollTop").Float()+over)
		to.Set("behavior", "instant") // an app's smooth scrolling would lag behind the stream
		scroller.Call("scrollTo", to)
	}
}

// pageRemaining is how far the messages go on under the composer.
func pageRemaining(transcript, dock *h.ElRef) float64 {
	end := transcript.BoundingRect()
	return end.Top + end.Height - dock.BoundingRect().Top
}

// followPage runs the page layout for as long as ctx lives. It publishes what
// CSS cannot know, the height left for the conversation, the height of the
// composer and what the on-screen keyboard covers, and keeps following the
// scroll position. The framework has neither a visual viewport nor a scroll
// observer for the page (FW-057).
func followPage(ctx context.Context, root, transcript, dock *h.ElRef, following *rx.Signal[bool]) {
	node, ok := root.JS()
	if !ok {
		return
	}
	win := js.Global()
	viewport := win.Get("visualViewport")
	scroller, page := conversationScroller(node)
	style := node.Get("style")
	last := map[string]string{}
	set := func(name string, px float64) {
		if v := strconv.FormatFloat(px, 'f', -1, 64) + "px"; last[name] != v {
			last[name] = v
			style.Call("setProperty", name, v)
		}
	}
	if !page {
		set("--w-conversation-bar", 0)
	}
	place := func() {
		view, top := win.Get("innerHeight").Float(), node.Call("getBoundingClientRect").Get("top").Float()+scroller.Get("scrollTop").Float()
		bottom := view
		if !page {
			box := scroller.Call("getBoundingClientRect")
			top -= box.Get("top").Float()
			bottom = math.Min(view, box.Get("bottom").Float())
		}
		keyboard := 0.0
		if viewport.Truthy() {
			keyboard = math.Max(0, bottom-visibleBottom(viewport))
		}
		height, tail, dockHeight := scroller.Get("clientHeight").Float(), tailPadding(node, scroller), dock.BoundingRect().Height
		set("--w-conversation-keyboard", math.Round(keyboard))
		// With the keyboard open the page has to scroll further, or the composer
		// would cover the last message for good. The padding after it counts.
		set("--w-conversation-room", math.Max(0, math.Round(keyboard-tail)))
		set("--w-conversation-fill", math.Max(0, math.Floor(height-top-tail)))
		set("--w-conversation-dock", dockHeight)
	}
	settle := func() {
		place()
		if following.Peek() {
			scrollPageToLatest(transcript, dock)
		}
	}
	// Growing messages and a growing composer move the end without a scroll
	// event, so only a scroll upwards says that the reader left it.
	at := scroller.Get("scrollTop").Float()
	scrolled := func() {
		was := at
		at = scroller.Get("scrollTop").Float()
		if pageRemaining(transcript, dock) <= 1 {
			following.Set(true)
		} else if at < was {
			following.Set(false)
		}
	}
	source := scroller
	if page {
		source = win
	}
	listenPassive(ctx, source, "scroll", scrolled)
	listenPassive(ctx, win, "resize", settle)
	if viewport.Truthy() {
		listenPassive(ctx, viewport, "resize", settle)
		listenPassive(ctx, viewport, "scroll", settle)
	}
	for _, el := range []*h.ElRef{transcript, dock} {
		if watched, ok := el.JS(); ok {
			size := observers.ObserveResize(ctx, watched)
			rx.WatchSync(ctx, func(t *rx.Track) {
				size(t)
				settle()
			})
		}
	}
}

// visibleBottom is the bottom of what is on screen, in the pixels of the page's
// own viewport. While the reader has zoomed in, the part on screen says nothing
// about the keyboard, so its unzoomed height is used.
func visibleBottom(viewport js.Value) float64 {
	height := viewport.Get("height").Float()
	if scale := viewport.Get("scale").Float(); scale > 1 {
		return height * scale
	}
	return height + viewport.Get("offsetTop").Float()
}

// tailPadding is the padding and the borders that follow the conversation at the
// end of the elements around it, up to the scroller.
func tailPadding(node, scroller js.Value) float64 {
	total := 0.0
	for p := node.Get("parentElement"); p.Truthy(); p = p.Get("parentElement") {
		style := js.Global().Call("getComputedStyle", p)
		for _, name := range []string{"paddingBottom", "borderBottomWidth"} {
			total += js.Global().Call("parseFloat", style.Get(name)).Float()
		}
		if p.Equal(scroller) {
			break
		}
	}
	return total
}

// listenPassive calls fn for an event of a target that is not an element of the
// widget, such as the visual viewport, until ctx ends.
func listenPassive(ctx context.Context, target js.Value, event string, fn func()) {
	opts := js.Global().Get("Object").New()
	opts.Set("passive", true)
	handler := js.FuncOf(func(js.Value, []js.Value) any {
		fn()
		return nil
	})
	target.Call("addEventListener", event, handler, opts)
	rx.OnCleanup(ctx, func() {
		target.Call("removeEventListener", event, handler, opts)
		handler.Release()
	})
}
