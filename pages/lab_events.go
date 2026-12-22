package pages

import (
	"context"
	"github.com/monstercameron/GoWebFrameWerks/css"
	"math"
	"strconv"
	"strings"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// detail describes the interesting parts of a browser event for the log.
func detail(e h.Event) string {
	var parts []string
	var mods []string
	if e.CtrlKey() {
		mods = append(mods, "ctrl")
	}
	if e.ShiftKey() {
		mods = append(mods, "shift")
	}
	if e.AltKey() {
		mods = append(mods, "alt")
	}
	if e.MetaKey() {
		mods = append(mods, "meta")
	}
	typ := e.Type()
	switch {
	case strings.HasPrefix(typ, "key"):
		parts = append(parts, "key="+strconv.Quote(e.Key()), "code="+e.Code())
		if e.Repeat() {
			parts = append(parts, "repeat")
		}
	case strings.HasPrefix(typ, "pointer"):
		parts = append(parts, e.PointerType(), "id="+strconv.Itoa(e.PointerID()),
			"at "+strconv.Itoa(int(e.ClientX()))+","+strconv.Itoa(int(e.ClientY())))
		if p := e.Pressure(); p > 0 {
			parts = append(parts, "pressure="+strconv.FormatFloat(math.Round(p*100)/100, 'f', -1, 64))
		}
	case strings.HasPrefix(typ, "touch"):
		parts = append(parts, "touches="+strconv.Itoa(e.TouchCount()))
	case typ == "wheel":
		parts = append(parts, "dy="+strconv.Itoa(int(e.DeltaY())), "dx="+strconv.Itoa(int(e.DeltaX())))
	case strings.HasPrefix(typ, "mouse"), typ == "auxclick", typ == "contextmenu":
		parts = append(parts, "button="+strconv.Itoa(e.Button()), "at "+strconv.Itoa(int(e.ClientX()))+","+strconv.Itoa(int(e.ClientY())))
	case strings.HasPrefix(typ, "drag"), typ == "drop":
		parts = append(parts, "at "+strconv.Itoa(int(e.ClientX()))+","+strconv.Itoa(int(e.ClientY())))
	}
	if len(mods) > 0 {
		parts = append(parts, "+"+strings.Join(mods, "+"))
	}
	if len(parts) == 0 {
		return typ
	}
	return typ + " " + strings.Join(parts, " ")
}

// logEvent returns a handler that writes the event and its details to the log.
func (l *lab) logEvent() func(h.Event) { return func(e h.Event) { l.logf(detail(e)) } }

// rawEvents wires the raw browser events the form has switched on.
func rawEvents(l *lab) kit.ButtonEvents {
	var e kit.ButtonEvents
	on := l.logEvent()
	if l.b("auxClick") {
		e.OnAuxClick = on
	}
	if l.b("contextMenu") {
		e.OnContextMenu = on // raw: the browser menu still opens
	}
	if l.b("rightClick") {
		e.OnRightClick = func(ev h.Event) { l.logf("right click (" + detail(ev) + ")") }
	}
	if l.b("middleClick") {
		e.OnMiddleClick = func(ev h.Event) { l.logf("middle click (" + detail(ev) + ")") }
	}
	e.AllowNativeMenu = l.b("nativeMenu")
	if l.b("mouseDownUp") {
		e.OnMouseDown, e.OnMouseUp = on, on
	}
	if l.b("mouseMove") {
		e.OnMouseMove = on
	}
	if l.b("mouseOverOut") {
		e.OnMouseOver, e.OnMouseOut = on, on
	}
	if l.b("pointerDownUp") {
		e.OnPointerDown, e.OnPointerUp, e.OnPointerCancel = on, on, on
	}
	if l.b("pointerMove") {
		e.OnPointerMove = on
	}
	if l.b("pointerEnterLeave") {
		e.OnPointerEnter, e.OnPointerLeave, e.OnPointerOver, e.OnPointerOut = on, on, on, on
	}
	if l.b("keyDownUp") {
		e.OnKeyDown, e.OnKeyUp = on, on
	}
	if l.b("focusInOut") {
		e.OnFocusIn, e.OnFocusOut = on, on
	}
	if l.b("touch") {
		e.OnTouchStart, e.OnTouchMove, e.OnTouchEnd, e.OnTouchCancel = on, on, on, on
	}
	if l.b("wheel") {
		e.OnWheel = on
	}
	if l.b("drag") {
		e.Draggable = true
		e.OnDragStart, e.OnDrag, e.OnDragEnd = on, on, on
	}
	return e
}

// rawEventsCode renders the Events field for the generated code.
func rawEventsCode(t *rx.Track, l *lab) string {
	type ev struct{ flag, fields, note string }
	table := []ev{
		{"auxClick", "OnAuxClick", "middle or other non-primary click"},
		{"contextMenu", "OnContextMenu", "raw contextmenu event; the browser menu still opens"},
		{"rightClick", "OnRightClick", "right click or the menu key; the browser menu is suppressed"},
		{"middleClick", "OnMiddleClick", "middle button"},
		{"mouseDownUp", "OnMouseDown, OnMouseUp", "e.Button(), e.ClientX(), e.ClientY()"},
		{"mouseMove", "OnMouseMove", "throttled; e.ClientX(), e.ClientY()"},
		{"mouseOverOut", "OnMouseOver, OnMouseOut", "bubbles from child elements"},
		{"pointerDownUp", "OnPointerDown, OnPointerUp, OnPointerCancel", "e.PointerType(), e.Pressure()"},
		{"pointerMove", "OnPointerMove", "throttled"},
		{"pointerEnterLeave", "OnPointerEnter, OnPointerLeave, OnPointerOver, OnPointerOut", "mouse, pen and touch alike"},
		{"keyDownUp", "OnKeyDown, OnKeyUp", "e.Key(), e.Code(), e.CtrlKey() ..."},
		{"focusInOut", "OnFocusIn, OnFocusOut", "also for focus moving inside the button"},
		{"touch", "OnTouchStart, OnTouchMove, OnTouchEnd, OnTouchCancel", "passive; e.TouchCount()"},
		{"wheel", "OnWheel", "passive and throttled; e.DeltaY()"},
		{"drag", "OnDragStart, OnDrag, OnDragEnd", "with Draggable: true"},
	}
	var lines []string
	if l.bT(t, "nativeMenu") {
		lines = append(lines, "\t\tAllowNativeMenu: true,")
	}
	for _, r := range table {
		if !l.bT(t, r.flag) {
			continue
		}
		if r.flag == "drag" {
			lines = append(lines, "\t\tDraggable: true,")
		}
		for _, f := range strings.Split(r.fields, ", ") {
			lines = append(lines, "\t\t"+f+": func(e h.Event) { /* "+r.note+" */ },")
		}
	}
	if len(lines) == 0 {
		return ""
	}
	return "kit.ButtonEvents{\n" + strings.Join(lines, "\n") + "\n\t}"
}

var dropStyle = ds.Lazy{Build: func() css.Sheet {
	return css.Style(css.Decls("padding: var(--fw-space-md); text-align: center; font-size: var(--fw-text-md); color: var(--fw-muted); border: var(--fw-border-width-strong) dashed var(--fw-border-strong); border-radius: var(--fw-radius-md)"),
		css.AttrSel(`[data-over="true"]`, css.Decls("color: var(--fw-fg); border-color: var(--fw-signal); background: var(--fw-accent-tint)")))
}}

// dropZone is a drop target for the draggable button; it exercises the button's
// drag source events and shows the target-side ones.
func dropZone(ctx context.Context, l *lab) h.Node {
	over := rx.New(false)
	on := l.logEvent()
	return h.Div(dropStyle.Sheet(),
		h.BindAttr("data-over", func(t *rx.Track) string { return strconv.FormatBool(over.Get(t)) }),
		h.OnDragEnter(func(e h.Event) { e.PreventDefault(); over.Set(true); on(e) }),
		h.OnDragOver(func(e h.Event) { e.PreventDefault() }),
		h.OnDragLeave(func(e h.Event) { over.Set(false); on(e) }),
		h.OnDrop(func(e h.Event) { e.PreventDefault(); over.Set(false); on(e) }),
		kit.Msg("lab.dropzone").Node(ctx))
}
