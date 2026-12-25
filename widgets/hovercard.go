package widgets

import (
	"context"
	"strings"
	"time"

	"github.com/monstercameron/GoWebFrameWerks/a11y"
	"github.com/monstercameron/GoWebFrameWerks/anim"
	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/router"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// HoverCardOpts parameterises HoverCard.
type HoverCardOpts struct {
	kit.Common
	Open         *rx.Signal[bool] // controlled visibility; nil keeps state inside the widget
	TriggerMode  HoverCardTriggerMode
	Label        kit.Text // the trigger's text
	Href         string   // makes the trigger a link; a button when empty
	Title        kit.Text
	Text         kit.Text
	Body         func(context.Context) h.Node
	Placement    a11y.Placement // a11y.BottomStart by default
	OpenDelay    time.Duration  // wait before showing; --fw-delay-hover when 0
	CloseDelay   time.Duration  // wait before hiding, so the pointer can cross to the card; --fw-delay-short when 0
	Immediate    bool           // open without the default hover delay
	Width        HoverCardWidth // token-based content width
	Padding      Padding        // content padding; PaddingMd when unset
	OnOpenChange func(open bool)
}

// HoverCardTriggerMode selects the events that open a hover card.
type HoverCardTriggerMode string

// Hover card trigger modes. The zero value preserves hover and focus behavior.
const (
	HoverCardTriggerHoverFocus HoverCardTriggerMode = ""
	HoverCardTriggerPress      HoverCardTriggerMode = "press"
	HoverCardTriggerBoth       HoverCardTriggerMode = "both"
)

// HoverCardWidth selects a token-based content width.
type HoverCardWidth string

// Hover card width presets. The zero value keeps the current width.
const (
	HoverCardWidthDefault HoverCardWidth = ""
	HoverCardWidthSm      HoverCardWidth = "sm"
	HoverCardWidthLg      HoverCardWidth = "lg"
)

var (
	hoverTrigger = ds.Lazy{Build: func() css.Sheet {
		return plainButton(css.Decls("display: inline; padding: 0; color: var(--fw-fg); text-decoration-line: underline; text-decoration-style: dotted; text-decoration-color: var(--fw-border-strong); text-underline-offset: var(--fw-size-underline-offset)"), pointerHover(css.Decls("color: var(--fw-blue)")))
	}}
	hoverCard = ds.Lazy{Build: func() css.Sheet {
		return css.Style(floating.Sheet(), css.Decls("width: var(--c-hover-w, var(--fw-size-hovercard)); max-width: calc(100vw - var(--fw-space-md) * 2); padding: var(--c-hover-pad, var(--fw-space-md)); display: flex; flex-direction: column; gap: var(--fw-space-xs)"),
			css.AttrSel(`[data-hover-width="sm"]`, css.Decls("--c-hover-w: var(--fw-size-popover)")),
			css.AttrSel(`[data-hover-width="lg"]`, css.Decls("--c-hover-w: var(--fw-size-panel)")),
			css.AttrSel(`[data-hover-pad="none"]`, css.Decls("--c-hover-pad: 0")),
			css.AttrSel(`[data-hover-pad="sm"]`, css.Decls("--c-hover-pad: var(--fw-space-sm)")),
			css.AttrSel(`[data-hover-pad="lg"]`, css.Decls("--c-hover-pad: var(--fw-space-lg)")))
	}}
)

// HoverCard shows a card of detail when the pointer rests on its trigger or the
// keyboard focuses it. The card stays while the pointer is over it or focus is
// inside it, and Escape hides it. Because a card cannot be reached by every
// input, put nothing in it that the page does not also offer.
func HoverCard(ctx context.Context, o HoverCardOpts) h.Node {
	if ds.Dev {
		var p []string
		if o.Label.Zero() && o.AriaLabel.Zero() {
			p = append(p, "the trigger has no Label")
		}
		if o.Title.Zero() && o.Text.Zero() && o.Body == nil {
			p = append(p, "has no Title, Text or Body, so the card is empty")
		}
		warn("HoverCard", o.Common, p)
	}
	id := o.ElementID(ctx, "hover")
	open := signal(o.Open, false)
	var cancel func()
	focused, triggerHover, cardHover := false, false, false
	set := func(v bool) {
		if cancel != nil {
			cancel()
			cancel = nil
		}
		if open.Peek() == v || v && o.IsDisabled(rx.Untracked()) {
			return
		}
		open.Set(v)
		if o.OnOpenChange != nil {
			o.OnOpenChange(v)
		}
	}
	later := func(v bool, wait, def time.Duration) {
		if wait <= 0 {
			wait = def
		}
		if cancel != nil {
			cancel()
		}
		cancel = rx.After(ctx, wait, func() {
			if !v && (focused || triggerHover || cardHover) {
				return
			}
			set(v)
		})
	}
	if o.Disabled != nil {
		rx.WatchSync(ctx, func(t *rx.Track) {
			if o.Disabled(t) {
				set(false)
			}
		})
	}
	show := func(h.Event) {
		triggerHover = true
		if o.TriggerMode == HoverCardTriggerPress {
			return
		}
		if o.Immediate {
			set(true)
			return
		}
		later(true, o.OpenDelay, ds.Duration("--fw-delay-hover"))
	}
	// Entering the card cancels a pending hide.
	keep := func(h.Event) {
		cardHover = true
		if cancel != nil {
			cancel()
			cancel = nil
		}
	}
	hide := func(h.Event) { triggerHover = false; later(false, o.CloseDelay, ds.Duration("--fw-delay-short")) }
	anchor := &h.ElRef{}
	description := func(t *rx.Track) string {
		if open.Get(t) {
			return id + "-card"
		}
		return ""
	}
	trigger := append([]h.Item{hoverTrigger.Sheet(), o.SizeAttr(), h.ID(id), h.BindAttr("aria-describedby", description), h.BindAttr("aria-expanded", flag(open.Get))}, o.MotionItems()...)
	trigger = append(trigger,
		h.On("mouseenter", show), h.On("mouseleave", hide), h.On("focus", func(h.Event) {
			focused = true
			if o.TriggerMode != HoverCardTriggerPress {
				set(true)
			}
		}), h.On("blur", func(e h.Event) { focused = false; hide(e) }), o.Label.Node(ctx))
	if o.TriggerMode == HoverCardTriggerPress || o.TriggerMode == HoverCardTriggerBoth {
		trigger = append(trigger, h.OnClick(func(h.Event) {
			if !o.IsDisabled(rx.Untracked()) {
				if o.TriggerMode == HoverCardTriggerBoth && (focused || triggerHover) {
					set(true)
					return
				}
				set(!open.Peek())
			}
		}))
	}
	name := o.Label
	if !o.AriaLabel.Zero() {
		name = o.AriaLabel
		trigger = append(trigger, name.Attr(ctx, "aria-label"))
	}
	trigger = append(trigger, o.Attrs...)
	var link h.Node
	if o.Href != "" {
		if o.Disabled != nil {
			rc := router.From(ctx)
			isLocal := strings.HasPrefix(o.Href, "/") && !strings.HasPrefix(o.Href, "//")
			trigger = append(trigger, h.BindAttr("aria-disabled", flag(o.Disabled)), h.BindAttr("href", func(t *rx.Track) string {
				if o.Disabled(t) {
					return ""
				}
				return o.Href
			}))
			if rc != nil && isLocal {
				trigger = append(trigger, h.On("click", func(ev h.Event) {
					if o.Disabled(rx.Untracked()) {
						ev.PreventDefault()
						return
					}
					if ev.DefaultPrevented() || ev.CtrlKey() || ev.MetaKey() || ev.ShiftKey() || ev.AltKey() || ev.Button() != 0 {
						return
					}
					ev.PreventDefault()
					rc.Navigate(o.Href)
				}))
			}
			link = h.A(trigger...)
		} else {
			link = router.Link(o.Href, trigger...)
		}
	} else {
		if o.Disabled != nil {
			trigger = append(trigger, h.DisabledIf(o.Disabled))
		}
		link = h.Button(append(trigger, h.Type("button"))...)
	}
	card := anim.Presence(open.Get, o.Transition(anim.Fade(anim.WithDuration(ds.Duration("--fw-duration-fast")))), func(ctx context.Context, phase rx.Read[anim.Phase]) h.Node {
		items := []h.Item{hoverCard.Sheet(), h.ID(id + "-card"), h.Attr("data-hover-width", string(o.Width)), h.Attr("data-hover-pad", string(o.Padding)), h.Role("group"), name.Attr(ctx, "aria-label"), o.SizeAttr(),
			h.On("mouseenter", keep), h.On("mouseleave", func(e h.Event) { cardHover = false; hide(e) }),
			h.OnFocusIn(keep), h.OnFocusOut(hide)}
		items = append(items, place(ctx, phase, anchor, o.Placement, false)...)
		items = append(items, text(ctx, o.Title, "strong", ds.Strong), text(ctx, o.Text, "span", bodyStyle.Sheet()), content(ctx, o.Body), hint(ctx, o.Common, id))
		return h.Div(items...)
	})
	wrap := []h.Item{fit.Sheet(), h.Ref(anchor), o.SizeAttr(), h.OnKeyDown(func(e h.Event) {
		if e.Key() == "Escape" && open.Peek() {
			e.PreventDefault()
			e.StopPropagation()
			set(false)
		}
	})}
	return o.Themed(h.Span(append(wrap, link, card)...), false)
}
