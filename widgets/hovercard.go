package widgets

import (
	"context"
	"time"

	"github.com/monstercameron/GoWebFrameWerks/a11y"
	"github.com/monstercameron/GoWebFrameWerks/anim"
	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// HoverCardOpts parameterises HoverCard.
type HoverCardOpts struct {
	kit.Common
	Label        kit.Text // the trigger's text
	Href         string   // makes the trigger a link; a button when empty
	Title        kit.Text
	Text         kit.Text
	Body         func(context.Context) h.Node
	Placement    a11y.Placement // a11y.BottomStart by default
	OpenDelay    time.Duration  // wait before showing; --fw-delay-hover when 0
	CloseDelay   time.Duration  // wait before hiding, so the pointer can cross to the card; --fw-delay-short when 0
	OnOpenChange func(open bool)
}

var (
	hoverTrigger = ds.Lazy{Build: func() css.Sheet {
		return plainButton("display: inline; padding: 0; color: var(--fw-fg); text-decoration-line: underline; text-decoration-style: dotted; text-decoration-color: var(--fw-border-strong); text-underline-offset: var(--fw-size-underline-offset)", pointerHover("color: var(--fw-blue)"))
	}}
	hoverCard = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("width: var(--fw-size-hovercard); padding: var(--fw-space-md); display: flex; flex-direction: column; gap: var(--fw-space-xs)", floating.Sheet())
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
	open := rx.New(false)
	var cancel func()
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
		cancel = rx.After(ctx, wait, func() { set(v) })
	}
	if o.Disabled != nil {
		rx.WatchSync(ctx, func(t *rx.Track) {
			if o.Disabled(t) {
				set(false)
			}
		})
	}
	show := func(h.Event) { later(true, o.OpenDelay, ds.Duration("--fw-delay-hover")) }
	// Entering the card cancels a pending hide.
	keep := func(h.Event) {
		if cancel != nil {
			cancel()
			cancel = nil
		}
	}
	hide := func(h.Event) { later(false, o.CloseDelay, ds.Duration("--fw-delay-short")) }
	anchor := &h.ElRef{}
	description := func(t *rx.Track) string {
		if open.Get(t) {
			return id + "-card"
		}
		return ""
	}
	trigger := []h.Item{hoverTrigger.Sheet(), o.SizeAttr(), h.ID(id), h.BindAttr("aria-describedby", description), h.BindAttr("aria-expanded", flag(open.Get)),
		h.On("mouseenter", show), h.On("mouseleave", hide), h.On("focus", func(h.Event) { set(true) }), h.On("blur", hide), o.Label.Node(ctx)}
	name := o.Label
	if !o.AriaLabel.Zero() {
		name = o.AriaLabel
		trigger = append(trigger, name.Attr(ctx, "aria-label"))
	}
	trigger = append(trigger, o.Attrs...)
	var link h.Node
	if o.Href != "" {
		if o.Disabled != nil {
			trigger = append(trigger, h.BindAttr("aria-disabled", flag(o.Disabled)), h.BindAttr("href", func(t *rx.Track) string {
				if o.Disabled(t) {
					return ""
				}
				return o.Href
			}))
		} else {
			trigger = append(trigger, h.Href(o.Href))
		}
		link = h.A(trigger...)
	} else {
		if o.Disabled != nil {
			trigger = append(trigger, h.DisabledIf(o.Disabled))
		}
		link = h.Button(append(trigger, h.Type("button"))...)
	}
	card := anim.If(open.Get, anim.Fade(anim.WithDuration(ds.Duration("--fw-duration-fast"))), func(ctx context.Context) h.Node {
		items := []h.Item{hoverCard.Sheet(), h.ID(id + "-card"), h.Role("group"), name.Attr(ctx, "aria-label"), o.SizeAttr(),
			h.On("mouseenter", keep), h.On("mouseleave", hide),
			h.OnFocusIn(keep), h.OnFocusOut(hide)}
		items = append(items, place(ctx, anchor, o.Placement, false)...)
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
