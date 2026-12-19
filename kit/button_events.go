package kit

import (
	"time"

	"github.com/monstercameron/GoWebFrameWerks/h"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
)

// ButtonEvents are the raw browser events a button can handle, on top of the
// friendlier OnClick, OnDoubleClick, OnLongPress, OnHover and OnFocus.
//
// Every handler receives the framework's h.Event, which carries the details of
// the event: Key and Code and the modifier keys for the keyboard, ClientX and
// ClientY, Button and Buttons for the mouse, PointerType and Pressure for
// pointers, TouchCount for touch, DeltaX and DeltaY for the wheel.
//
// Anything not listed here can be attached with Common.Attrs and any of the
// framework's h.On... event items. Handlers on a disabled button follow the
// browser: it does not deliver mouse events to a disabled button.
//
// The high-frequency events (mouse, pointer and drag movement and the wheel)
// are throttled to MoveThrottle, and the touch and wheel listeners are passive
// so they never hold up scrolling.
type ButtonEvents struct {
	// Click family. OnClick and OnDblClick are the raw events, fired on every
	// click before the button's confirm and debounce logic.
	OnClick, OnDblClick, OnAuxClick, OnContextMenu func(h.Event)

	// OnRightClick fires on the secondary button or the keyboard menu key
	// (Shift+F10) and suppresses the browser's own context menu before the page
	// sees it; set AllowNativeMenu to keep that menu. OnContextMenu is the raw
	// event and does not suppress it. OnMiddleClick fires for the middle button.
	OnRightClick, OnMiddleClick func(h.Event)
	AllowNativeMenu             bool

	// Mouse.
	OnMouseDown, OnMouseUp, OnMouseMove, OnMouseOver, OnMouseOut func(h.Event)

	// Pointer (mouse, pen and touch through one model).
	OnPointerDown, OnPointerUp, OnPointerMove, OnPointerEnter, OnPointerLeave func(h.Event)
	OnPointerOver, OnPointerOut, OnPointerCancel                              func(h.Event)

	// Keyboard, while the button has focus.
	OnKeyDown, OnKeyUp func(h.Event)

	// Focus. OnFocusIn and OnFocusOut also fire for focus moving inside the
	// button's content.
	OnFocus, OnBlur, OnFocusIn, OnFocusOut func(h.Event)

	// Touch.
	OnTouchStart, OnTouchMove, OnTouchEnd, OnTouchCancel func(h.Event)

	// Wheel.
	OnWheel func(h.Event)

	// Drag and drop. Draggable makes the button a drag source; the On... drag
	// handlers also work on a button used as a drop target.
	Draggable                                    bool
	OnDragStart, OnDrag, OnDragEnd               func(h.Event)
	OnDragEnter, OnDragOver, OnDragLeave, OnDrop func(h.Event)

	// MoveThrottle limits the high-frequency events. Default 50ms.
	MoveThrottle time.Duration
}

// items turns the handlers that are set into event items.
func (e ButtonEvents) items() []h.Item {
	throttle := e.MoveThrottle
	if throttle == 0 {
		throttle = ds.Duration("--fw-delay-short")
	}
	var out []h.Item
	add := func(fn func(h.Event), build func(func(h.Event), ...h.EventOption) h.Item, opts ...h.EventOption) {
		if fn != nil {
			out = append(out, build(fn, opts...))
		}
	}
	thr := h.Throttle(throttle)
	passive := h.Passive()

	add(e.OnClick, h.OnClick)
	add(e.OnDblClick, h.OnDblClick)
	add(e.OnAuxClick, h.OnAuxClick)
	add(e.OnContextMenu, h.OnContextMenu)
	var rightOpts []h.EventOption
	if e.AllowNativeMenu {
		rightOpts = append(rightOpts, h.AllowDefault())
	}
	add(e.OnRightClick, h.OnRightClick, rightOpts...)
	add(e.OnMiddleClick, h.OnMiddleClick, rightOpts...)

	add(e.OnMouseDown, h.OnMouseDown)
	add(e.OnMouseUp, h.OnMouseUp)
	add(e.OnMouseMove, h.OnMouseMove, thr)
	add(e.OnMouseOver, h.OnMouseOver)
	add(e.OnMouseOut, h.OnMouseOut)

	add(e.OnPointerDown, h.OnPointerDown)
	add(e.OnPointerUp, h.OnPointerUp)
	add(e.OnPointerMove, h.OnPointerMove, thr)
	add(e.OnPointerEnter, h.OnPointerEnter)
	add(e.OnPointerLeave, h.OnPointerLeave)
	add(e.OnPointerOver, h.OnPointerOver)
	add(e.OnPointerOut, h.OnPointerOut)
	add(e.OnPointerCancel, h.OnPointerCancel)

	add(e.OnKeyDown, h.OnKeyDown)
	add(e.OnKeyUp, h.OnKeyUp)

	add(e.OnFocus, h.OnFocus)
	add(e.OnBlur, h.OnBlur)
	add(e.OnFocusIn, h.OnFocusIn)
	add(e.OnFocusOut, h.OnFocusOut)

	add(e.OnTouchStart, h.OnTouchStart, passive)
	add(e.OnTouchMove, h.OnTouchMove, passive, thr)
	add(e.OnTouchEnd, h.OnTouchEnd, passive)
	add(e.OnTouchCancel, h.OnTouchCancel, passive)

	add(e.OnWheel, h.OnWheel, passive, thr)

	if e.Draggable {
		out = append(out, h.Attr("draggable", "true"))
	}
	add(e.OnDragStart, h.OnDragStart)
	add(e.OnDrag, h.OnDrag, thr)
	add(e.OnDragEnd, h.OnDragEnd)
	add(e.OnDragEnter, h.OnDragEnter)
	add(e.OnDragOver, h.OnDragOver, thr)
	add(e.OnDragLeave, h.OnDragLeave)
	add(e.OnDrop, h.OnDrop)
	return out
}
