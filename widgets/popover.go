package widgets

import (
	"context"
	"github.com/monstercameron/GoWebFrameWerks/css"
	"time"

	"github.com/monstercameron/GoWebFrameWerks/a11y"
	"github.com/monstercameron/GoWebFrameWerks/anim"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// PopoverOpts parameterises Popover.
type PopoverOpts struct {
	kit.Common
	Open          *rx.Signal[bool] // nil keeps the state inside the widget
	Label         kit.Text         // the trigger button
	Icon          string
	Variant       kit.Variant
	Title         kit.Text
	Body          func(context.Context) h.Node
	Actions       []Action
	Placement     a11y.Placement // a11y.BottomStart by default; Start follows the reading direction
	MatchWidth    bool           // at least as wide as the trigger
	KeepOnOutside bool           // only Escape and the trigger close it
	OnOpenChange  func(open bool)
	OnAction      func(id string)
}

var popoverStyle = ds.Lazy{Build: func() css.Sheet {
	return ds.SX("width: var(--fw-size-popover); min-width: var(--c-pop-w, 0); padding: var(--fw-space-md); display: flex; flex-direction: column; gap: var(--fw-space-xs)", floating.Sheet())
}}

// Popover is a panel anchored to a button, for details and small forms that do
// not need to stop the rest of the page.
func Popover(ctx context.Context, o PopoverOpts) h.Node {
	if ds.Dev {
		var p []string
		if o.Label.Zero() && o.AriaLabel.Zero() {
			p = append(p, "the trigger has no name; set Label or AriaLabel")
		}
		if o.Body == nil {
			p = append(p, "Body is nil, so the panel is empty")
		}
		warn("Popover", o.Common, p)
	}
	id := o.ElementID(ctx, "pop")
	open := signal(o.Open, false)
	set := func(v bool) {
		if open.Peek() == v {
			return
		}
		open.Set(v)
		if o.OnOpenChange != nil {
			o.OnOpenChange(v)
		}
	}
	anchor := &h.ElRef{}
	trigger := kit.Button(ctx, kit.ButtonOpts{
		Common: kit.Common{ID: id, Size: o.Size, SizeFn: o.SizeFn, Disabled: o.Disabled, AriaLabel: o.AriaLabel, Attrs: append([]h.Item{
			h.Aria("haspopup", "dialog"), h.Aria("controls", id+"-panel"),
			h.BindAttr("aria-expanded", flag(open.Get)),
		}, o.Attrs...)},
		Label: o.Label, Icon: o.Icon, Variant: o.Variant,
		OnClick: func() { set(!open.Peek()) },
	})
	panel := anim.If(open.Get, ds.FadeTrans, func(ctx context.Context) h.Node {
		items := []h.Item{popoverStyle.Sheet(), h.ID(id + "-panel"), h.Role("dialog"), h.TabIndex(-1), o.SizeAttr()}
		items = append(items, place(ctx, anchor, o.Placement, o.MatchWidth)...)
		if o.Title.Zero() {
			items = append(items, o.Label.Attr(ctx, "aria-label"))
		} else {
			items = append(items, h.Aria("labelledby", id+"-title"), h.P(titleStyle.Sheet(), h.ID(id+"-title"), o.Title.Node(ctx)))
		}
		items = append(items, hint(ctx, o.Common, id), content(ctx, o.Body))
		if len(o.Actions) > 0 {
			items = append(items, h.Div(append([]h.Item{rowEnd.Sheet()}, actions(ctx, o.Actions, o.Common, func() { set(false) }, o.OnAction)...)...))
		}
		return h.Div(items...)
	})
	outside := func() {
		if !o.KeepOnOutside {
			set(false)
		}
	}
	items := []h.Item{fit.Sheet(), h.Ref(anchor), o.SizeAttr()}
	items = append(items, dismissal(open.Peek, outside, nil)...)
	// Escape closes it even when presses outside do not.
	if o.KeepOnOutside {
		items = append(items, h.OnKeyDown(func(e h.Event) {
			if e.Key() == "Escape" && open.Peek() {
				e.PreventDefault()
				set(false)
			}
		}))
	}
	return o.Themed(h.Span(append(items, trigger, panel)...), false)
}

// TooltipOpts parameterises Tooltip.
type TooltipOpts struct {
	kit.Common
	Text    kit.Text // what the tooltip says
	Label   kit.Text // the trigger button, when For is nil
	Icon    string
	Variant kit.Variant
	// For wraps your own control: put attrs in its kit.Common.Attrs.
	For          func(ctx context.Context, attrs []h.Item) h.Node
	Placement    a11y.Placement // a11y.Top by default
	Below        bool           // prefer a11y.BottomStart, which is Placement's zero value
	Delay        time.Duration  // wait before showing on hover
	OnOpenChange func(open bool)
}

var tooltipStyle = ds.Lazy{Build: func() css.Sheet {
	return ds.SX("max-width: var(--fw-size-tooltip); padding: var(--fw-space-xs) var(--fw-space-sm); background: var(--fw-fg); color: var(--fw-bg); font-size: var(--fw-text-sm); border-radius: var(--fw-radius-sm); pointer-events: none", floating.Sheet())
}}

// Tooltip names or explains a control on hover and keyboard focus. Escape hides
// it.
func Tooltip(ctx context.Context, o TooltipOpts) h.Node {
	if ds.Dev {
		var p []string
		if o.Text.Zero() {
			p = append(p, "Text is empty, so there is nothing to show")
		}
		if o.For == nil && o.Label.Zero() && o.AriaLabel.Zero() {
			p = append(p, "the trigger has no name; set Label, AriaLabel or For")
		}
		warn("Tooltip", o.Common, p)
	}
	at := o.Placement
	if at == a11y.BottomStart && !o.Below {
		at = a11y.Top
	}
	id := o.ElementID(ctx, "tip")
	open := rx.New(false)
	var cancel func()
	set := func(v bool) {
		if cancel != nil {
			cancel()
			cancel = nil
		}
		if open.Peek() == v {
			return
		}
		open.Set(v)
		if o.OnOpenChange != nil {
			o.OnOpenChange(v)
		}
	}
	attrs := []h.Item{
		h.Aria("describedby", id+"-tip"),
		h.On("mouseenter", func(h.Event) {
			if o.Delay <= 0 {
				set(true)
				return
			}
			if cancel != nil {
				cancel()
			}
			cancel = rx.After(ctx, o.Delay, func() { set(true) })
		}),
		h.On("mouseleave", func(h.Event) { set(false) }),
		h.On("focus", func(h.Event) { set(true) }),
		h.On("blur", func(h.Event) { set(false) }),
		h.OnKeyDown(func(e h.Event) {
			if e.Key() == "Escape" && open.Peek() {
				e.PreventDefault()
				e.StopPropagation()
				set(false)
			}
		}),
	}
	anchor := &h.ElRef{}
	var trigger h.Node
	if o.For != nil {
		trigger = o.For(ctx, append(attrs, o.Attrs...))
	} else {
		trigger = kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{ID: id, Size: o.Size, SizeFn: o.SizeFn, Disabled: o.Disabled, AriaLabel: o.AriaLabel, Attrs: append(attrs, o.Attrs...)},
			Label: o.Label, Icon: o.Icon, Variant: o.Variant, IconOnly: o.Label.Zero() && o.Icon != ""})
	}
	// The description has to exist for aria-describedby even while hidden.
	said := h.Span(ds.SrOnly, h.ID(id+"-tip"), h.Role("tooltip"), o.Text.Node(ctx))
	bubble := anim.If(open.Get, anim.Fade(anim.WithDuration(ds.Duration("--fw-duration-fast"))), func(ctx context.Context) h.Node {
		return h.Span(append([]h.Item{tooltipStyle.Sheet(), h.Aria("hidden", "true"), o.SizeAttr(), o.Text.Node(ctx)}, place(ctx, anchor, at, false)...)...)
	})
	return o.Themed(h.Span(fit.Sheet(), h.Ref(anchor), o.SizeAttr(), trigger, said, bubble), false)
}
