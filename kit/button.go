package kit

import (
	"context"
	"strings"
	"time"

	"github.com/monstercameron/GoWebFrameWerks/anim"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/router"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/web/graphics"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/internal/feedback"
)

// ---- Button ----------------------------------------------------------------
//
// The button is the kit's full-court control. Beyond the shared Common options
// it takes content (label, icon and its position, badge, shortcut), appearance
// (variant, shape, width), motion (hover, press and click effects, spinner),
// behaviour (type, link, confirm step, debounce) and events (click, double
// click, long press, hover and focus changes).

// ButtonType is the HTML button type.
type ButtonType string

const (
	TypeButton ButtonType = "button"
	TypeSubmit ButtonType = "submit"
	TypeReset  ButtonType = "reset"
)

// Spinner is the busy indicator.
type Spinner string

const (
	SpinnerNone Spinner = ""
	SpinnerRing Spinner = "ring"
	SpinnerDots Spinner = "dots"
)

// IconPos is where the icon sits relative to the label.
type IconPos string

const (
	IconStart IconPos = ""
	IconEnd   IconPos = "end"
)

// ButtonAlign is the alignment of content inside a button.
type ButtonAlign string

const (
	// ButtonAlignCenter centres the button content.
	ButtonAlignCenter ButtonAlign = ""
	// ButtonAlignStart aligns the button content to the inline start.
	ButtonAlignStart ButtonAlign = "start"
)

// Shape is the button's corner treatment.
type Shape string

const (
	ShapeDefault Shape = ""
	ShapePill    Shape = "pill"
	ShapeSquare  Shape = "square"
)

// HoverFX is the pointer-over effect.
type HoverFX string

const (
	HoverNone HoverFX = ""
	HoverLift HoverFX = "lift"
	HoverGrow HoverFX = "grow"
	HoverGlow HoverFX = "glow"
)

// PressFX is the effect while the button is held down.
type PressFX string

const (
	PressNone   PressFX = ""
	PressSquash PressFX = "squash"
)

// ClickFX is the one-shot effect played when the button is activated. It runs
// through the framework's web/graphics.Animate and is skipped when the user
// prefers reduced motion.
type ClickFX string

const (
	ClickNone   ClickFX = ""
	ClickPulse  ClickFX = "pulse"
	ClickSquash ClickFX = "squash"
	ClickShake  ClickFX = "shake"
)

// ButtonOpts parameterises Button.
type ButtonOpts struct {
	Common

	// Content.
	Label    Text
	Icon     string                       // decorative glyph, hidden from assistive tech
	Leading  func(context.Context) h.Node // an icon drawn by the caller, such as an SVG, in place of Icon; hidden from assistive tech
	Trailing func(context.Context) h.Node // independent trailing content, hidden from assistive tech
	IconPos  IconPos                      // IconStart (default) or IconEnd
	IconOnly bool                         // square icon button; set AriaLabel (falls back to Label)
	Badge    Text                         // small count or tag after the label; an empty text (a Fn that returns "") hides it
	Shortcut string                       // shown as a hint and exposed as aria-keyshortcuts

	// Appearance.
	Variant Variant
	Shape   Shape
	Block   bool        // fill the container width
	Flat    bool        // the instrument-panel look: no shadow, and a hover that recolours the fill instead of brightening it
	Align   ButtonAlign // ButtonAlignCenter (default) or ButtonAlignStart

	// Motion.
	HoverFX HoverFX
	PressFX PressFX
	ClickFX ClickFX
	Spinner Spinner // indicator shown while Busy

	// States.
	Pressed   rx.Getter[bool] // non-nil makes it a toggle button (aria-pressed)
	Expanded  rx.Getter[bool] // non-nil binds aria-expanded for disclosure toggles
	Controls  string          // optional aria-controls target id
	Busy      rx.Getter[bool] // disables the button and sets aria-busy
	BusyLabel Text            // label shown while Busy

	// Behaviour.
	Type          ButtonType        // TypeButton (default), TypeSubmit or TypeReset
	Name          string            // submitted name; applies to native buttons, not links
	Value         string            // submitted value; applies to native buttons, not links
	Form          string            // id of an associated form; applies to native buttons, not links
	Href          string            // renders a link that looks like a button; a path in this app (starting with /) goes through the router
	HrefFn        rx.Getter[string] // a destination that follows state; overrides Href, and empty renders a disabled link
	Target        string            // link target, for example _blank
	External      bool              // opens link-mode button in a new tab with rel="noopener noreferrer" and a spoken new-tab hint
	ConfirmLabel  Text              // first click shows this; a second click within ConfirmWindow activates
	ConfirmWindow time.Duration     // default 2.5s
	Debounce      time.Duration     // ignore activations closer together than this
	LongPress     time.Duration     // hold this long to fire OnLongPress

	// Events.
	OnClick       func()
	OnDoubleClick func()
	OnRightClick  func() // secondary button or menu key; the native menu is suppressed
	OnLongPress   func()
	OnHover       func(over bool)
	OnFocus       func(focused bool)

	// Events are the raw browser events: mouse, pointer, keyboard, touch, wheel,
	// drag and drop. See ButtonEvents.
	Events ButtonEvents
}

// Button renders a button, or a link styled as one when Href is set.
func Button(ctx context.Context, o ButtonOpts) h.Node {
	if ds.Dev {
		warn("Button", o.Common, o.Label, o.problems())
	}
	if o.Variant < Primary || o.Variant > Outline {
		o.Variant = Primary
	}
	var ref h.ElRef
	reduced := anim.MotionPreference(ctx)
	confirming := rx.New(false)

	isLink := o.Href != "" || o.HrefFn != nil
	target := o.Target
	if isLink && o.External && target == "" {
		target = string(LinkBlank)
	}
	blank := isLink && strings.EqualFold(target, string(LinkBlank))

	items := []h.Item{btnSheet(o.Variant), o.SizeAttr(), h.Ref(&ref)}
	id := o.ID
	if id == "" && (!o.Description.Zero() || blank && (!o.AriaLabel.Zero() || o.IconOnly)) {
		id = o.ElementID(ctx, "btn") // the description or new-tab hint has to be referenced by id
	}
	if id != "" {
		items = append(items, h.ID(id))
	}
	if o.Shape != ShapeDefault {
		items = append(items, h.Attr("data-shape", string(o.Shape)))
	}
	if o.HoverFX != HoverNone {
		items = append(items, h.Attr("data-hover", string(o.HoverFX)))
	}
	if o.PressFX != PressNone {
		items = append(items, h.Attr("data-press", string(o.PressFX)))
	}
	if o.IconOnly {
		items = append(items, h.Attr("data-icon", "true"))
	}
	if o.Block {
		items = append(items, h.Attr("data-block", "true"))
	}
	if o.Align == ButtonAlignStart {
		items = append(items, h.Attr("data-content-align", "start"))
	}
	if o.Flat {
		items = append(items, h.Attr("data-flat", "true"))
	}
	if o.Shortcut != "" {
		items = append(items, h.Attr("aria-keyshortcuts", o.Shortcut))
	}

	aria := o.AriaLabel
	if aria.Zero() && o.IconOnly {
		aria = o.Label
	}
	if !aria.Zero() {
		items = append(items, aria.Attr(ctx, "aria-label"))
	}

	// Enabled state: Disabled, or Busy, switches the control off.
	dis := o.Disabled
	if o.Busy != nil {
		base, busy := o.Disabled, o.Busy
		dis = func(t *rx.Track) bool { return orFalse(base, t) || busy(t) }
		items = append(items, h.BindAttr("aria-busy", boolStr(busy)))
	}
	isDisabled := func(t *rx.Track) bool { return orFalse(dis, t) }

	if o.HrefFn != nil {
		// A link has no disabled attribute: a disabled link has no destination.
		href := o.HrefFn
		items = append(items, boundHref(ctx, func(t *rx.Track) string {
			if isDisabled(t) {
				return ""
			}
			return href(t)
		}, target != "")...)
		if target != "" {
			items = append(items, h.Target(target))
			if blank {
				items = append(items, h.Rel("noopener noreferrer"))
			}
		}
	} else if o.Href != "" {
		// A link has no disabled attribute: drop the href and say so with aria.
		href := o.Href
		if !localPath(href) || target != "" {
			items = append(items, h.BindAttr("href", func(t *rx.Track) string {
				if isDisabled(t) {
					return ""
				}
				return href
			}))
		}
		items = append(items,
			h.BindAttr("aria-disabled", func(t *rx.Track) string {
				if isDisabled(t) {
					return "true"
				}
				return ""
			}))
		if target != "" {
			items = append(items, h.Target(target))
			if blank {
				items = append(items, h.Rel("noopener noreferrer"))
			}
		}
	} else {
		typ := o.Type
		if typ == "" {
			typ = TypeButton
		}
		items = append(items, h.Type(string(typ)))
		if o.Name != "" {
			items = append(items, h.Name(o.Name))
		}
		if o.Value != "" {
			items = append(items, h.Value(o.Value))
		}
		if o.Form != "" {
			items = append(items, h.Attr("form", o.Form))
		}
		if dis != nil {
			items = append(items, h.DisabledIf(dis))
		}
	}
	if o.Pressed != nil {
		items = append(items, h.BindAttr("aria-pressed", boolStr(o.Pressed)))
	}
	if o.Expanded != nil {
		items = append(items, h.BindAttr("aria-expanded", boolStr(o.Expanded)))
	}
	if o.Controls != "" {
		items = append(items, h.Aria("controls", o.Controls))
	}
	if blank && !aria.Zero() {
		items = append(items, describedBy(id, o.Common, false, id+"-newtab"))
	} else if !o.Description.Zero() {
		items = append(items, h.Aria("describedby", descID(id)))
	}

	// Activation: debounce, the confirm step, long-press suppression, effect, handler.
	// Preserve explicit ClickFX. A configured preset otherwise acknowledges
	// accepted actions on the label, keeping the hit area stationary.
	var activation *rx.Signal[int]
	if o.ClickFX == ClickNone && o.Motion.Preset != MotionDefault && o.Motion.Preset != MotionNone && o.OnClick != nil {
		activation = rx.New(0)
	}
	var lastClick time.Time
	longFired := false
	var cancelConfirm, cancelLong func()
	window := o.ConfirmWindow
	if window == 0 {
		window = ds.Duration("--fw-delay-confirm")
	}
	activate := func(event h.Event) {
		if orFalse(dis, rx.Untracked()) {
			event.PreventDefault()
			return
		}
		if longFired {
			longFired = false
			event.PreventDefault()
			return
		}
		if o.Debounce > 0 && time.Since(lastClick) < o.Debounce {
			event.PreventDefault()
			return
		}
		lastClick = time.Now()
		if !o.ConfirmLabel.Zero() && !confirming.Peek() {
			confirming.Set(true)
			if cancelConfirm != nil {
				cancelConfirm()
			}
			cancelConfirm = rx.After(ctx, window, func() { confirming.Set(false) })
			event.PreventDefault()
			return
		}
		confirming.Set(false)
		if o.Motion.Preset != MotionNone && !reduced(rx.Untracked()) {
			if activation != nil {
				activation.Set(activation.Peek() + 1)
			} else {
				playClick(o.ClickFX, &ref)
			}
		}
		if o.OnClick != nil {
			o.OnClick()
		}
	}
	items = append(items, h.On("click", activate))
	if o.OnDoubleClick != nil {
		items = append(items, h.On("dblclick", func(h.Event) {
			if !orFalse(dis, rx.Untracked()) {
				o.OnDoubleClick()
			}
		}))
	}
	if o.OnRightClick != nil {
		items = append(items, h.OnRightClick(func(h.Event) {
			if !orFalse(dis, rx.Untracked()) {
				o.OnRightClick()
			}
		}))
	}
	if o.LongPress > 0 && o.OnLongPress != nil {
		stop := func() {
			if cancelLong != nil {
				cancelLong()
				cancelLong = nil
			}
		}
		items = append(items,
			h.On("pointerdown", func(h.Event) {
				longFired = false
				stop()
				cancelLong = rx.After(ctx, o.LongPress, func() {
					longFired = true
					o.OnLongPress()
				})
			}),
			h.On("pointerup", func(h.Event) { stop() }), h.On("pointerleave", func(h.Event) { stop() }), h.On("pointercancel", func(h.Event) { stop() }))
	}
	if o.OnHover != nil {
		items = append(items,
			h.On("mouseenter", func(h.Event) { o.OnHover(true) }),
			h.On("mouseleave", func(h.Event) { o.OnHover(false) }))
	}
	if o.OnFocus != nil {
		items = append(items,
			h.On("focus", func(h.Event) { o.OnFocus(true) }),
			h.On("blur", func(h.Event) { o.OnFocus(false) }))
	}

	// Content: indicator or icon, label, badge, shortcut.
	var lead, trail []h.Item
	hasIcon := o.Icon != "" || o.Leading != nil
	var actionEffect h.Item
	if activation != nil {
		actionEffect = feedback.Change(o.Common, activation.Get, "scale")
	}
	icon := func() h.Node {
		var iconEffect h.Item
		if o.IconOnly {
			iconEffect = actionEffect
		}
		if o.Leading != nil {
			return h.Span(btnSlot.Sheet(), iconEffect, h.Aria("hidden", "true"), o.Leading(ctx))
		}
		return h.Span(btnSlot.Sheet(), iconEffect, h.Aria("hidden", "true"), h.T(o.Icon))
	}
	busy := o.Busy
	if busy != nil && o.Spinner != SpinnerNone {
		spin := h.If(busy, func(context.Context) h.Node { return spinnerNode(o.Spinner) })
		if hasIcon {
			// The spinner stands in for the icon while busy.
			lead = append(lead, spin, h.If(func(t *rx.Track) bool { return !busy(t) }, func(context.Context) h.Node { return icon() }))
		} else {
			lead = append(lead, spin)
		}
	} else if hasIcon {
		if o.IconPos == IconEnd && !o.IconOnly {
			trail = append(trail, icon())
		} else {
			lead = append(lead, icon())
		}
	}
	if o.Trailing != nil && !o.IconOnly {
		trail = append(trail, h.Span(btnSlot.Sheet(), h.Aria("hidden", "true"), o.Trailing(ctx)))
	}
	items = append(items, o.Events.items()...)
	items = append(items, lead...)
	if !o.IconOnly {
		label, confirm := o.Label.Getter(ctx), o.ConfirmLabel.Getter(ctx)
		busyLabel := o.BusyLabel.Getter(ctx)
		hasBusy, hasConfirm := busy != nil && !o.BusyLabel.Zero(), !o.ConfirmLabel.Zero()
		labelItems := []h.Item{cText.Sheet(), actionEffect}
		if hasBusy || hasConfirm {
			labelItems = append(labelItems, feedback.Change(o.Common, func(t *rx.Track) int {
				if hasBusy && busy(t) {
					return 2
				}
				if hasConfirm && confirming.Get(t) {
					return 1
				}
				return 0
			}, "fade"))
		}
		items = append(items, h.Span(append(labelItems, h.Text(func(t *rx.Track) string {
			if hasBusy && busy(t) {
				return busyLabel(t)
			}
			if hasConfirm && confirming.Get(t) {
				return confirm(t)
			}
			return label(t)
		}))...))
		if !o.Badge.Zero() {
			// An empty badge is hidden, not drawn as an empty pill, so a count can
			// come and go on the same element.
			badge := o.Badge.Getter(ctx)
			items = append(items, h.Span(btnBadge.Sheet(), h.HiddenIf(func(t *rx.Track) bool { return badge(t) == "" }), h.Text(badge)))
		}
		if o.Shortcut != "" {
			items = append(items, h.Span(btnKbd.Sheet(), h.Aria("hidden", "true"), h.T(o.Shortcut)))
		}
	}
	items = append(items, trail...)
	if blank {
		if !aria.Zero() {
			items = append(items, h.Span(h.ID(id+"-newtab"), h.Hidden(true), Msg("kit.newtab").Node(ctx)))
		} else {
			items = append(items, NewTabHint(ctx))
		}
	}
	items = append(items, o.Attrs...)
	items = append(items, o.MotionItems()...)

	var node h.Node
	switch {
	case localPath(o.Href) && target == "":
		// A path in this app goes through the router: no reload, the right href
		// in hash mode, aria-current on the page it names.
		if dis == nil {
			node = router.Link(o.Href, items...)
		} else {
			// router.Link always installs both an href and a navigation
			// listener, even when the activation callback returns early.
			node = h.IfElse(dis, func(context.Context) h.Node {
				return h.A(append(items, h.Role("link"))...)
			}, func(context.Context) h.Node {
				return router.Link(o.Href, items...)
			})
		}
	case o.Href != "" || o.HrefFn != nil:
		node = h.A(items...)
	default:
		node = h.Button(items...)
	}
	if !o.Description.Zero() {
		return o.Themed(h.Fragment(node, h.Span(ds.SrOnly, h.ID(descID(id)), o.Description.Node(ctx))), false)
	}
	return o.Themed(node, false)
}

// localPath reports whether href is a path in this app rather than a full URL.
func localPath(href string) bool {
	return strings.HasPrefix(href, "/") && !strings.HasPrefix(href, "//")
}

func spinnerNode(kind Spinner) h.Node {
	if kind == SpinnerDots {
		return h.Span(btnDots.Sheet(), h.Aria("hidden", "true"), h.Span(btnDot1.Sheet()), h.Span(btnDot2.Sheet()), h.Span(btnDot3.Sheet()))
	}
	return h.Span(btnRing.Sheet(), h.Aria("hidden", "true"))
}

// playClick runs the one-shot click effect through the framework's own
// animation API, which takes values rather than var(), so they are read from the
// token table.
func playClick(fx ClickFX, ref *h.ElRef) {
	var frames []graphics.Keyframe
	dur := ds.Duration("--fw-duration-slow")
	move := func(transforms ...string) {
		for _, t := range transforms {
			frames = append(frames, graphics.Keyframe{"transform": t})
		}
	}
	scale := func(x, y string) string { return "scale(" + ds.Value(x) + ", " + ds.Value(y) + ")" }
	const rest = "scale(1)"
	switch fx {
	case ClickPulse:
		move(rest, "scale("+ds.Value("--fw-scale-pop")+")", rest)
	case ClickSquash:
		move(rest, scale("--fw-scale-wide", "--fw-scale-flat"), scale("--fw-scale-narrow", "--fw-scale-tall"), rest)
	case ClickShake:
		x := func(sign, name string) string { return "translateX(" + sign + ds.Value(name) + ")" }
		move("translateX(0)", x("-", "--fw-motion-shake"), x("", "--fw-motion-shake"),
			x("-", "--fw-motion-settle"), x("", "--fw-motion-settle"), "translateX(0)")
		dur = ds.Duration("--fw-duration-long")
	default:
		return
	}
	graphics.Animate(ref, frames, graphics.AnimOptions{Duration: dur, Easing: ds.Value("--fw-ease")})
}
