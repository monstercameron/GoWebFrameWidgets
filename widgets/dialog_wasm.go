//go:build js && wasm

package widgets

import (
	"context"
	"syscall/js"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"
)

const bodyFocusableSelector = `a[href], button:not([disabled]), input:not([disabled]):not([type="hidden"]), select:not([disabled]), textarea:not([disabled]), summary, [tabindex]:not([tabindex="-1"]), [contenteditable]:not([contenteditable="false"])`

func bodyHasFocusable(el js.Value) bool {
	list := el.Call("querySelectorAll", bodyFocusableSelector)
	n := list.Get("length").Int()
	for i := 0; i < n; i++ {
		node := list.Index(i)
		if !node.Call("closest", "[hidden], [inert], fieldset[disabled]").IsNull() {
			continue
		}
		if node.Call("getClientRects").Get("length").Int() > 0 {
			return true
		}
	}
	return false
}

func setAttrIfChanged(el js.Value, name, value string) {
	if el.Call("getAttribute", name).String() != value {
		el.Call("setAttribute", name, value)
	}
}

func removeAttrIfPresent(el js.Value, name string) {
	if el.Call("hasAttribute", name).Bool() {
		el.Call("removeAttribute", name)
	}
}

// watchScrollableBody makes a dialog or drawer body focusable when it overflows
// vertically and contains no focusable descendant, so keyboard users can scroll it.
func watchScrollableBody(ctx context.Context, bodyRef, titleRef *h.ElRef, fallbackLabel string) h.Item {
	return h.OnMount(func(ctx context.Context, _ *h.ElRef) {
		bodyEl, ok := bodyRef.JS()
		if !ok {
			return
		}
		sync := func() {
			overflows := bodyEl.Get("scrollHeight").Float() > bodyEl.Get("clientHeight").Float()+1
			if overflows && !bodyHasFocusable(bodyEl) {
				setAttrIfChanged(bodyEl, "tabindex", "0")
				setAttrIfChanged(bodyEl, "role", "region")
				if titleEl, okT := titleRef.JS(); okT {
					if tid := titleEl.Get("id").String(); tid != "" {
						setAttrIfChanged(bodyEl, "aria-labelledby", tid)
						removeAttrIfPresent(bodyEl, "aria-label")
						return
					}
				}
				if fallbackLabel != "" {
					setAttrIfChanged(bodyEl, "aria-label", fallbackLabel)
					removeAttrIfPresent(bodyEl, "aria-labelledby")
				}
				return
			}
			removeAttrIfPresent(bodyEl, "tabindex")
			removeAttrIfPresent(bodyEl, "role")
			removeAttrIfPresent(bodyEl, "aria-labelledby")
			removeAttrIfPresent(bodyEl, "aria-label")
		}
		sync()
		rx.AfterCommit(ctx, sync)

		roCB := js.FuncOf(func(js.Value, []js.Value) any {
			sync()
			return nil
		})
		moCB := js.FuncOf(func(_ js.Value, args []js.Value) any {
			if len(args) > 0 {
				records := args[0]
				n := records.Get("length").Int()
				relevant := false
				for i := 0; i < n; i++ {
					rec := records.Index(i)
					if rec.Get("type").String() == "attributes" && rec.Get("target").Equal(bodyEl) {
						continue
					}
					relevant = true
					break
				}
				if !relevant {
					return nil
				}
			}
			sync()
			return nil
		})
		var ro, mo js.Value
		if roCtor := js.Global().Get("ResizeObserver"); !roCtor.IsUndefined() {
			ro = roCtor.New(roCB)
			ro.Call("observe", bodyEl)
		}
		if moCtor := js.Global().Get("MutationObserver"); !moCtor.IsUndefined() {
			opts := js.Global().Get("Object").New()
			opts.Set("childList", true)
			opts.Set("subtree", true)
			opts.Set("characterData", true)
			opts.Set("attributes", true)
			filter := js.Global().Get("Array").New("disabled", "tabindex", "hidden", "href", "inert")
			opts.Set("attributeFilter", filter)
			mo = moCtor.New(moCB)
			mo.Call("observe", bodyEl, opts)
		}
		rx.OnCleanup(ctx, func() {
			if !ro.IsUndefined() {
				ro.Call("disconnect")
			}
			if !mo.IsUndefined() {
				mo.Call("disconnect")
			}
			roCB.Release()
			moCB.Release()
		})
	})
}
