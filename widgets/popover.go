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

// PopoverOpts parameterises Popover.
type PopoverOpts struct {
	kit.Common
	Open  *rx.Signal[bool] // nil keeps the state inside the widget
	Label kit.Text         // the trigger button
	// Trigger builds the trigger with the supplied ID, state, relationship, click, and disabled attributes.
	Trigger       func(context.Context, []h.Item) h.Node
	Icon          string                       // a glyph, drawn as text, such as "✓"; not an IconName
	Leading       func(context.Context) h.Node // leading icon slot on the default trigger button
	Trailing      func(context.Context) h.Node // trailing icon slot on the default trigger button
	Variant       kit.Variant
	Title         kit.Text
	Body          func(context.Context) h.Node
	Actions       []Action
	Placement     a11y.Placement // a11y.BottomStart by default; Start follows the reading direction
	MatchWidth    bool           // at least as wide as the trigger
	PanelWidth    PopoverWidth   // preset width; PopoverWidthExact follows the trigger exactly
	KeepOnOutside bool           // only Escape and the trigger close it
	OnOpenChange  func(open bool)
	OnAction      func(id string)
}

// PopoverWidth selects a token-based panel width.
type PopoverWidth string

// Popover width presets. The zero value keeps the current default width.
const (
	PopoverWidthDefault PopoverWidth = ""
	PopoverWidthSm      PopoverWidth = "sm"
	PopoverWidthLg      PopoverWidth = "lg"
	PopoverWidthExact   PopoverWidth = "exact"
)

var popoverStyle = ds.Lazy{Build: func() css.Sheet {
	return css.Style(floating.Sheet(), css.Decls("width: var(--c-panel-w, var(--fw-size-popover)); max-width: min(var(--fw-size-panel), calc(100vw - var(--fw-space-md) * 2)); min-width: var(--c-pop-w, 0); padding: var(--fw-space-md); display: flex; flex-direction: column; gap: var(--fw-space-xs)"),
		css.AttrSel(`[data-panel-width="sm"]`, css.Decls("--c-panel-w: var(--fw-size-tooltip)")),
		css.AttrSel(`[data-panel-width="lg"]`, css.Decls("--c-panel-w: var(--fw-size-panel)")),
		css.AttrSel(`[data-panel-width="exact"]`, css.Decls("--c-panel-w: var(--c-pop-w, 0); min-width: 0")))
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
		if v && o.IsDisabled(rx.Untracked()) {
			return
		}
		if open.Peek() == v {
			return
		}
		open.Set(v)
		if o.OnOpenChange != nil {
			o.OnOpenChange(v)
		}
	}
	anchor := &h.ElRef{}
	triggerAttrs := []h.Item{h.ID(id), h.Aria("haspopup", "dialog"), h.Aria("controls", id+"-panel"),
		h.BindAttr("aria-expanded", flag(open.Get)), h.OnClick(func(h.Event) {
			if !o.IsDisabled(rx.Untracked()) {
				set(!open.Peek())
			}
		}), h.BindAttr("aria-disabled", flag(o.IsDisabled)), h.DisabledIf(o.IsDisabled)}
	if !o.AriaLabel.Zero() {
		triggerAttrs = append(triggerAttrs, o.AriaLabel.Attr(ctx, "aria-label"))
	}
	triggerAttrs = append(triggerAttrs, o.Attrs...)
	checkGlyph(o.Icon)
	var trigger h.Node
	if o.Trigger != nil {
		trigger = o.Trigger(ctx, append(triggerAttrs, o.MotionItems()...))
	} else {
		trigger = kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{ID: id, Size: o.Size, SizeFn: o.SizeFn, Disabled: o.Disabled, AriaLabel: o.AriaLabel, Motion: o.Motion,
			Attrs: triggerAttrs[1:]}, Label: o.Label, Icon: o.Icon, Leading: o.Leading, Trailing: o.Trailing, Variant: o.Variant})
	}
	panel := anim.Presence(open.Get, o.Transition(ds.FadeTrans), func(ctx context.Context, phase rx.Read[anim.Phase]) h.Node {
		items := []h.Item{popoverStyle.Sheet(), h.ID(id + "-panel"), h.Role("dialog"), h.TabIndex(-1), h.Attr("data-panel-width", string(o.PanelWidth)), o.SizeAttr()}
		items = append(items, place(ctx, phase, anchor, o.Placement, o.MatchWidth)...)
		if o.PanelWidth == PopoverWidthExact {
			width := rx.New(anchor.BoundingRect().Width)
			items = append(items, css.BindPx("--c-pop-w", width.Get), h.OnMount(func(_ context.Context, _ *h.ElRef) { width.Set(anchor.BoundingRect().Width) }), h.OnWindow("resize", func(h.Event) { width.Set(anchor.BoundingRect().Width) }))
		}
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
	items = append(items, dismissal(open.Peek, outside, anchor)...)
	return o.Themed(h.Span(append(items, trigger, panel)...), false)
}

// TooltipOpts parameterises Tooltip.
type TooltipOpts struct {
	kit.Common
	Text     kit.Text                     // what the tooltip says
	Label    kit.Text                     // the trigger button, when For is nil
	Icon     string                       // a glyph, drawn as text, such as "✓"; not an IconName
	Leading  func(context.Context) h.Node // leading icon slot on the default trigger button
	Trailing func(context.Context) h.Node // trailing icon slot on the default trigger button
	Variant  kit.Variant
	// For wraps your own control: put attrs in its kit.Common.Attrs.
	For          func(ctx context.Context, attrs []h.Item) h.Node
	Placement    a11y.Placement // a11y.Top by default
	Below        bool           // prefer a11y.BottomStart, which is Placement's zero value
	Delay        time.Duration  // wait before showing on hover
	HideDelay    time.Duration  // wait before hiding after leaving trigger and bubble
	Hoverable    bool           // let the pointer enter the bubble
	MaxWidth     TooltipWidth   // token-based measure of the bubble
	OnOpenChange func(open bool)
}

// TooltipWidth selects a token-based maximum width for a tooltip.
type TooltipWidth string

// Tooltip width presets. The zero value keeps the current short-hint width.
const (
	TooltipWidthHint TooltipWidth = ""
	TooltipWidthHelp TooltipWidth = "help"
)

var tooltipStyle = ds.Lazy{Build: func() css.Sheet {
	return css.Style(floating.Sheet(), css.Decls("max-width: min(var(--c-tip-width, var(--fw-size-tooltip)), calc(100vw - var(--fw-space-md) * 2)); padding: var(--fw-space-xs) var(--fw-space-sm); background: var(--fw-fg); color: var(--fw-bg); font-size: var(--fw-text-sm); border-radius: var(--fw-radius-sm); pointer-events: none"),
		css.AttrSel(`[data-tip-width="help"]`, css.Decls("--c-tip-width: var(--fw-size-panel)")),
		css.AttrSel(`[data-hoverable="true"]`, css.Decls("pointer-events: auto")))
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
	var later func(bool)
	focused, triggerHover, bubbleHover, dismissed := false, false, false, false
	set := func(v bool) {
		if v && o.IsDisabled(rx.Untracked()) {
			return
		}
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
		h.ID(id),
		h.BindAttr("aria-disabled", flag(o.IsDisabled)), h.DisabledIf(o.IsDisabled),
		h.On("mouseenter", func(h.Event) {
			triggerHover = true
			dismissed = false
			if o.Delay <= 0 {
				set(true)
				return
			}
			if cancel != nil {
				cancel()
			}
			cancel = rx.After(ctx, o.Delay, func() { set(true) })
		}),
		h.On("mouseleave", func(h.Event) {
			triggerHover = false
			if !focused && !bubbleHover {
				later(false)
			}
		}),
		h.On("focus", func(h.Event) { focused = true; dismissed = false; set(true) }),
		h.On("blur", func(h.Event) {
			focused = false
			if !triggerHover && !bubbleHover {
				later(false)
			}
		}),
		h.OnKeyDown(func(e h.Event) {
			if e.Key() == "Escape" && open.Peek() {
				e.PreventDefault()
				e.StopPropagation()
				dismissed = true
				set(false)
			}
		}),
	}
	if !o.AriaLabel.Zero() {
		attrs = append(attrs, o.AriaLabel.Attr(ctx, "aria-label"))
	}
	later = func(v bool) {
		if cancel != nil {
			cancel()
			cancel = nil
		}
		if o.HideDelay <= 0 {
			set(v)
			return
		}
		cancel = rx.After(ctx, o.HideDelay, func() {
			if !focused && !triggerHover && !bubbleHover && !dismissed {
				set(v)
			}
		})
	}
	anchor := &h.ElRef{}
	checkGlyph(o.Icon)
	var trigger h.Node
	if o.For != nil {
		trigger = o.For(ctx, append(append(attrs, o.MotionItems()...), o.Attrs...))
	} else {
		trigger = kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{ID: id, Size: o.Size, SizeFn: o.SizeFn, Disabled: o.Disabled, AriaLabel: o.AriaLabel, Motion: o.Motion, Attrs: append(attrs, o.Attrs...)},
			Label: o.Label, Icon: o.Icon, Leading: o.Leading, Trailing: o.Trailing, Variant: o.Variant, IconOnly: o.Label.Zero() && (o.Icon != "" || o.Leading != nil)})
	}
	// The description has to exist for aria-describedby even while hidden.
	said := h.Span(ds.SrOnly, h.ID(id+"-tip"), h.Role("tooltip"), o.Text.Node(ctx))
	bubble := anim.Presence(open.Get, o.Transition(anim.Fade(anim.WithDuration(ds.Duration("--fw-duration-fast")))), func(ctx context.Context, phase rx.Read[anim.Phase]) h.Node {
		items := []h.Item{tooltipStyle.Sheet(), h.Aria("hidden", "true"), h.Attr("data-tip-width", string(o.MaxWidth)), o.SizeAttr(), o.Text.Node(ctx)}
		if o.Hoverable {
			items = append(items, h.Attr("data-hoverable", "true"), h.On("mouseenter", func(h.Event) {
				bubbleHover = true
				if cancel != nil {
					cancel()
					cancel = nil
				}
			}), h.On("mouseleave", func(h.Event) {
				bubbleHover = false
				if !focused && !triggerHover {
					later(false)
				}
			}))
		}
		return h.Span(append(items, place(ctx, phase, anchor, at, false)...)...)
	})
	return o.Themed(h.Span(fit.Sheet(), h.Ref(anchor), o.SizeAttr(), trigger, said, bubble), false)
}
