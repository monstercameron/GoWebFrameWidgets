package pages

import (
	"context"
	"strconv"
	"time"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// confirmDefault is the button's own confirm window, in the lab's milliseconds.
var confirmDefault = strconv.FormatInt(ds.Duration("--fw-delay-confirm").Milliseconds(), 10)

func ms(s string) time.Duration {
	n, _ := strconv.Atoi(s)
	return time.Duration(n) * time.Millisecond
}

func variantOf(s string) kit.Variant {
	switch s {
	case "secondary":
		return kit.Secondary
	case "ghost":
		return kit.Ghost
	case "danger":
		return kit.Danger
	}
	return kit.Primary
}

// buttonLab is the full-court button: content, appearance, motion, states,
// behaviour and events, all adjustable at runtime. Every event the button can
// fire lands in the event log beside the preview.
func buttonLab() *lab {
	l := newLab("button", "Button", []*param{
		textParam("label", "Label", "Save changes", false).in("content"),
		textParam("icon", "Icon", "", true).in("content"),
		flagParam("leading", "Leading sample icon", false, true).in("content"),
		flagParam("trailing", "Trailing indicator", false, true).in("content"),
		choiceParam("iconPos", "IconPos", "start", true, "start", "end").in("content"),
		flagParam("iconOnly", "IconOnly", false, true).in("content"),
		textParam("badge", "Badge", "", true).in("content"),
		textParam("shortcut", "Shortcut", "", true).in("content"),

		choiceParam("variant", "Variant", "primary", true, "primary", "secondary", "ghost", "danger").in("appearance"),
		choiceParam("shape", "Shape", "default", true, "default", "pill", "square").in("appearance"),
		flagParam("block", "Block", false, true).in("appearance"),
		flagParam("flat", "Flat", false, true).in("appearance"),
		choiceParam("align", "Content alignment", "center", true, "center", "start").in("appearance"),

		choiceParam("hoverFX", "HoverFX", "none", true, "none", "lift", "grow", "glow").in("motion"),
		choiceParam("pressFX", "PressFX", "none", true, "none", "squash").in("motion"),
		choiceParam("clickFX", "ClickFX", "none", true, "none", "pulse", "squash", "shake").in("motion"),
		choiceParam("spinner", "Spinner", "ring", true, "none", "ring", "dots").in("motion"),

		flagParam("busy", "Busy (loading)", false, false).in("states"),
		textParam("busyLabel", "BusyLabel", "Saving\u2026", false).in("states"),
		flagParam("toggle", "Pressed (toggle)", false, true).in("states"),
		flagParam("pressedInitial", "Pressed initially", false, true).in("states"),

		choiceParam("type", "Type", "button", true, "button", "submit", "reset").in("behaviour"),
		textParam("name", "Name", "", true).in("behaviour"),
		textParam("value", "Value", "", true).in("behaviour"),
		textParam("form", "Form id", "", true).in("behaviour"),
		textParam("href", "Href", "", true).in("behaviour"),
		flagParam("hrefFn", "HrefFn", false, true).in("behaviour"),
		choiceParam("target", "Target", "self", true, "self", "_blank").in("behaviour"),
		textParam("confirmLabel", "ConfirmLabel", "", true).in("behaviour"),
		choiceParam("confirmWindow", "ConfirmWindow (ms)", confirmDefault, true, "1000", confirmDefault, "5000").in("behaviour"),
		choiceParam("debounce", "Debounce (ms)", "0", true, "0", "300", "1000").in("behaviour"),
		choiceParam("longPress", "LongPress (ms)", "0", true, "0", "500", "1000").in("behaviour"),

		flagParam("onClick", "OnClick", true, true).in("events"),
		flagParam("onDoubleClick", "OnDoubleClick", true, true).in("events"),
		flagParam("onRightClick", "OnRightClick", true, true).in("events"),
		flagParam("onLongPress", "OnLongPress", true, true).in("events"),
		flagParam("onHover", "OnHover", true, true).in("events"),
		flagParam("onFocus", "OnFocus", true, true).in("events"),

		flagParam("auxClick", "OnAuxClick", true, true).in("rawevents"),
		flagParam("contextMenu", "OnContextMenu (raw)", false, true).in("rawevents"),
		flagParam("rightClick", "Events.OnRightClick", false, true).in("rawevents"),
		flagParam("middleClick", "Events.OnMiddleClick", true, true).in("rawevents"),
		flagParam("nativeMenu", "AllowNativeMenu", false, true).in("rawevents"),
		flagParam("mouseDownUp", "OnMouseDown / Up", true, true).in("rawevents"),
		flagParam("mouseMove", "OnMouseMove", false, true).in("rawevents"),
		flagParam("mouseOverOut", "OnMouseOver / Out", false, true).in("rawevents"),
		flagParam("pointerDownUp", "OnPointerDown / Up / Cancel", false, true).in("rawevents"),
		flagParam("pointerMove", "OnPointerMove", false, true).in("rawevents"),
		flagParam("pointerEnterLeave", "OnPointerEnter / Leave / Over / Out", false, true).in("rawevents"),
		flagParam("keyDownUp", "OnKeyDown / Up", true, true).in("rawevents"),
		flagParam("focusInOut", "OnFocusIn / Out", false, true).in("rawevents"),
		flagParam("touch", "OnTouchStart / Move / End / Cancel", true, true).in("rawevents"),
		flagParam("wheel", "OnWheel", true, true).in("rawevents"),
		flagParam("drag", "Draggable + OnDrag... (with a drop zone)", true, true).in("rawevents"),
	}, func(ctx context.Context, l *lab) h.Node {
		o := kit.ButtonOpts{
			Common: l.common(), Label: l.text("label"), Variant: variantOf(l.s("variant")), IconOnly: l.b("iconOnly"), Block: l.b("block"), Flat: l.b("flat"),
			Icon: l.s("icon"), Busy: l.bFn("busy"), BusyLabel: l.text("busyLabel"),
			Shortcut: l.s("shortcut"), Debounce: ms(l.s("debounce")), LongPress: ms(l.s("longPress")),
		}
		if l.b("leading") {
			o.Leading = func(context.Context) h.Node { return h.Span(h.T("✓")) }
		}
		if l.b("trailing") {
			o.Trailing = func(context.Context) h.Node { return h.Span(h.T("⌄")) }
		}
		if l.s("align") == "start" {
			o.Align = kit.ButtonAlignStart
		}
		if l.s("iconPos") == "end" {
			o.IconPos = kit.IconEnd
		}
		if o.IconOnly && o.Icon == "" {
			o.Icon = "+"
		}
		if b := l.s("badge"); b != "" {
			o.Badge = kit.Lit(b)
		}
		switch l.s("shape") {
		case "pill":
			o.Shape = kit.ShapePill
		case "square":
			o.Shape = kit.ShapeSquare
		}
		if v := l.s("hoverFX"); v != "none" {
			o.HoverFX = kit.HoverFX(v)
		}
		if v := l.s("pressFX"); v != "none" {
			o.PressFX = kit.PressFX(v)
		}
		if v := l.s("clickFX"); v != "none" {
			o.ClickFX = kit.ClickFX(v)
		}
		switch l.s("spinner") {
		case "ring":
			o.Spinner = kit.SpinnerRing
		case "dots":
			o.Spinner = kit.SpinnerDots
		}
		o.Type = kit.ButtonType(l.s("type"))
		o.Name, o.Value, o.Form = l.s("name"), l.s("value"), l.s("form")
		if href := l.s("href"); href != "" || l.b("hrefFn") {
			if l.b("hrefFn") {
				o.HrefFn = l.sFn("href")
			} else {
				o.Href = href
			}
			if l.s("target") == "_blank" {
				o.Target = "_blank"
			}
			// Keep the preview on this page: a real link would navigate away.
			o.Attrs = append(o.Attrs, h.On("click", func(ev h.Event) { ev.PreventDefault() }))
		}
		if c := l.s("confirmLabel"); c != "" {
			o.ConfirmLabel = kit.Lit(c)
			o.ConfirmWindow = ms(l.s("confirmWindow"))
		}
		var pressed *rx.Signal[bool]
		if l.b("toggle") {
			pressed = rx.New(l.b("pressedInitial"))
			o.Pressed = func(t *rx.Track) bool { return pressed.Get(t) }
		}
		if pressed != nil || l.b("onClick") {
			o.OnClick = func() {
				if pressed != nil {
					pressed.Update(func(v bool) bool { return !v })
				}
				if l.b("onClick") {
					l.logf("click")
				}
			}
		}
		if l.b("onDoubleClick") {
			o.OnDoubleClick = func() { l.logf("double click") }
		}
		if l.b("onRightClick") {
			o.OnRightClick = func() { l.logf("right click (OnRightClick)") }
		}
		if l.b("onLongPress") && o.LongPress > 0 {
			o.OnLongPress = func() { l.logf("long press") }
		}
		if l.b("onHover") {
			o.OnHover = func(over bool) {
				if over {
					l.logf("hover enter")
				} else {
					l.logf("hover leave")
				}
			}
		}
		if l.b("onFocus") {
			o.OnFocus = func(f bool) {
				if f {
					l.logf("focus")
				} else {
					l.logf("blur")
				}
			}
		}
		ev := rawEvents(l)
		o.Events = ev
		btn := kit.Button(ctx, o)
		if !l.b("drag") {
			return btn
		}
		return h.Div(ds.ColStack, btn, dropZone(ctx, l))
	}, func(t *rx.Track, l *lab) string {
		g := &literal{}
		g.add("Common", l.commonCode(t))
		g.add("Label", quote(l.sT(t, "label")))
		if i := l.sT(t, "icon"); i != "" || l.bT(t, "iconOnly") {
			if i == "" {
				i = "+"
			}
			g.add("Icon", strconv.Quote(i))
		}
		if l.sT(t, "iconPos") == "end" {
			g.add("IconPos", "kit.IconEnd")
		}
		if l.bT(t, "iconOnly") {
			g.add("IconOnly", "true")
		}
		if b := l.sT(t, "badge"); b != "" {
			g.add("Badge", quote(b))
		}
		if s := l.sT(t, "shortcut"); s != "" {
			g.add("Shortcut", strconv.Quote(s))
		}
		if v := l.sT(t, "variant"); v != "primary" {
			g.add("Variant", "kit."+title(v))
		}
		if v := l.sT(t, "shape"); v != "default" {
			g.add("Shape", "kit.Shape"+title(v))
		}
		if l.bT(t, "block") {
			g.add("Block", "true")
		}
		if l.bT(t, "flat") {
			g.add("Flat", "true")
		}
		if l.sT(t, "align") == "start" {
			g.add("Align", "kit.ButtonAlignStart")
		}
		if l.bT(t, "leading") {
			g.add("Leading", "func(context.Context) h.Node { return h.Span(h.T(\"✓\")) }")
		}
		if l.bT(t, "trailing") {
			g.add("Trailing", "func(context.Context) h.Node { return h.Span(h.T(\"⌄\")) }")
		}
		if v := l.sT(t, "hoverFX"); v != "none" {
			g.add("HoverFX", "kit.Hover"+title(v))
		}
		if v := l.sT(t, "pressFX"); v != "none" {
			g.add("PressFX", "kit.Press"+title(v))
		}
		if v := l.sT(t, "clickFX"); v != "none" {
			g.add("ClickFX", "kit.Click"+title(v))
		}
		if l.bT(t, "busy") || l.sT(t, "spinner") != "none" {
			if v := l.sT(t, "spinner"); v != "none" {
				g.add("Spinner", "kit.Spinner"+title(v))
			}
		}
		if l.bT(t, "busy") {
			g.add("Busy", "saving // rx.Getter[bool]")
			g.add("BusyLabel", quote(l.sT(t, "busyLabel")))
		}
		if l.bT(t, "toggle") {
			g.add("Pressed", "pressed // rx.Getter[bool]")
		}
		if v := l.sT(t, "type"); v != "button" {
			g.add("Type", "kit.Type"+title(v))
		}
		if v := l.sT(t, "name"); v != "" {
			g.add("Name", strconv.Quote(v))
		}
		if v := l.sT(t, "value"); v != "" {
			g.add("Value", strconv.Quote(v))
		}
		if v := l.sT(t, "form"); v != "" {
			g.add("Form", strconv.Quote(v))
		}
		if href := l.sT(t, "href"); href != "" || l.bT(t, "hrefFn") {
			if l.bT(t, "hrefFn") {
				g.add("HrefFn", "rx.Const("+strconv.Quote(href)+")")
			} else {
				g.add("Href", strconv.Quote(href))
			}
			if l.sT(t, "target") == "_blank" {
				g.add("Target", `"_blank"`)
			}
		}
		if c := l.sT(t, "confirmLabel"); c != "" {
			g.add("ConfirmLabel", quote(c))
			if w := l.sT(t, "confirmWindow"); w != confirmDefault {
				g.add("ConfirmWindow", w+" * time.Millisecond")
			}
		}
		if d := l.sT(t, "debounce"); d != "0" {
			g.add("Debounce", d+" * time.Millisecond")
		}
		if d := l.sT(t, "longPress"); d != "0" {
			g.add("LongPress", d+" * time.Millisecond")
		}
		if l.bT(t, "onClick") || l.bT(t, "toggle") {
			g.add("OnClick", "func() { /* click */ }")
		}
		if l.bT(t, "onDoubleClick") {
			g.add("OnDoubleClick", "func() { /* double click */ }")
		}
		if l.bT(t, "onRightClick") {
			g.add("OnRightClick", "func() { /* right click or menu key; native menu suppressed */ }")
		}
		if l.bT(t, "onLongPress") && l.sT(t, "longPress") != "0" {
			g.add("OnLongPress", "func() { /* held */ }")
		}
		if l.bT(t, "onHover") {
			g.add("OnHover", "func(over bool) { /* pointer in or out */ }")
		}
		if l.bT(t, "onFocus") {
			g.add("OnFocus", "func(focused bool) { /* focus in or out */ }")
		}
		if ev := rawEventsCode(t, l); ev != "" {
			g.add("Events", ev)
		}
		return g.render("kit.Button(ctx, kit.ButtonOpts")
	})
	return l
}
