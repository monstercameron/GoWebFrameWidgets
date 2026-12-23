package kit

import (
	"context"
	"runtime"

	"github.com/monstercameron/GoWebFrameWerks/anim"
	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
)

// DisclosureOpts parameterises Disclosure.
type DisclosureOpts struct {
	Common
	Summary   Text                         // always visible; toggles the body
	Open      bool                         // initially open
	State     *rx.Signal[bool]             // optional controlled open state
	Mount     DisclosureMount              // body construction policy
	Indicator DisclosureIndicator          // native marker placement
	Quiet     bool                         // the summary is text under a hairline, with no box, background or body inline padding
	Group     string                       // disclosures sharing a group name open one at a time
	Body      func(context.Context) h.Node // the content revealed
	OnToggle  func(open bool)              // the body was shown or hidden
}

// DisclosureMount controls when Disclosure constructs its body.
type DisclosureMount uint8

const (
	DisclosureEager DisclosureMount = iota
	DisclosureLazyOnce
	DisclosureDisposeOnClose
)

// DisclosureIndicator places the native disclosure marker.
type DisclosureIndicator uint8

const (
	DisclosureIndicatorStart DisclosureIndicator = iota
	DisclosureIndicatorEnd
)

// Disclosure renders the browser's own details and summary: keyboard and
// screen reader behaviour come from the platform, with no scripting.
func Disclosure(ctx context.Context, o DisclosureOpts) h.Node {
	if ds.Dev {
		warn("Disclosure", o.Common, o.Summary, o.problems())
	}
	id := o.ElementID(ctx, "dc")
	items := []h.Item{discBox.Sheet(), h.ID(id), o.SizeAttr()}
	if o.Motion.Preset != MotionNone {
		speed := string(o.Motion.Speed)
		if speed == "" {
			speed = "normal"
		}
		items = append(items, h.Attr("data-disclosure", speed))
	}
	open := o.Open
	if o.State != nil {
		open = o.State.Peek()
	}
	if open {
		items = append(items, h.Open(true))
	}
	if o.Group != "" {
		items = append(items, h.Name(o.Group))
	}
	if !o.AriaLabel.Zero() {
		items = append(items, o.AriaLabel.Attr(ctx, "aria-label"))
	}
	summary := []h.Item{discSummary.Sheet(), o.Summary.Node(ctx)}
	if o.Quiet {
		summary = append(summary, h.Attr("data-quiet", "true"))
	}
	// Native details has no disabled state. Keyboard activation of summary
	// also synthesizes a click, so prevent its default in one place.
	if o.Disabled != nil {
		items = append(items, h.BindAttr("data-disabled", boolStr(o.Disabled)))
		summary = append(summary, h.BindAttr("aria-disabled", boolStr(o.Disabled)), h.On("click", func(e h.Event) {
			if o.IsDisabled(rx.Untracked()) {
				e.PreventDefault()
			}
		}))
	}
	if o.OnToggle != nil || o.State != nil {
		// Browsers also send toggle for a disclosure that starts open, so only
		// report a change.
		was := open
		items = append(items, h.OnToggle(func(e h.Event) {
			if open, ok := detailsOpen(e); ok && open != was {
				was = open
				if o.State != nil {
					o.State.Set(open)
				}
				if o.OnToggle != nil {
					o.OnToggle(open)
				}
			}
		}))
	}
	if o.State != nil {
		items = append(items, h.BindAttr("open", func(t *rx.Track) string {
			if o.State.Get(t) {
				return "open"
			}
			return ""
		}))
	}
	if o.Indicator == DisclosureIndicatorEnd {
		items = append(items, h.Attr("data-indicator", "end"))
	}
	if o.Quiet {
		items = append(items, h.Attr("data-quiet", "true"))
	}
	items = append(items, o.Attrs...)
	render := func(bodyCtx context.Context) h.Node {
		body := []h.Item{discBody.Sheet(), slot(bodyCtx, o.Body)}
		if o.Quiet {
			body = append(body, h.Attr("data-quiet", "true"))
		}
		return h.Div(body...)
	}
	var body h.Node
	switch o.Mount {
	case DisclosureLazyOnce, DisclosureDisposeOnClose:
		mounted := rx.New(open)
		if o.State != nil {
			rx.WatchSync(ctx, func(t *rx.Track) {
				isOpen := o.State.Get(t)
				if o.Mount == DisclosureLazyOnce && isOpen {
					mounted.Set(true)
				}
				if o.Mount == DisclosureDisposeOnClose {
					mounted.Set(isOpen)
				}
			})
		}
		if o.State == nil {
			items = append(items, h.OnToggle(func(e h.Event) {
				if isOpen, ok := detailsOpen(e); ok {
					if o.Mount == DisclosureDisposeOnClose || isOpen {
						mounted.Set(isOpen)
					}
				}
			}))
		}
		if runtime.GOOS == "js" && o.Mount == DisclosureDisposeOnClose && o.Motion.Preset != MotionNone {
			// Keep the slot alive through the native close transition. Presence
			// cancels disposal if the disclosure is immediately reopened.
			exit := anim.Fade(anim.WithDuration(o.Motion.duration(ds.Duration("--fw-duration-moderate"))))
			body = anim.IfInOut(mounted.Get, anim.Transition{}, exit, render)
		} else {
			body = h.If(mounted.Get, render)
		}
	default:
		body = render(ctx)
	}
	items = append(items, h.Summary(summary...), h.Div(discTrack.Sheet(), body))
	items = append(items, o.MotionItems()...)
	return o.Themed(h.Details(items...), true)
}

var (
	// Put the padding inside the shrinking track so it can reach zero.
	discTrack = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("min-height: 0; min-width: 0; overflow: clip"))
	}}
	discBox = ds.Lazy{Build: func() css.Sheet {
		return SizedSheet(css.Decls("min-width: 0; overflow-wrap: break-word; background: var(--fw-surface-elev); color: var(--fw-fg); font-size: var(--c-text); border: var(--fw-line-default); border-radius: var(--fw-radius-sm)"),
			css.Decls("--c-reveal-time: var(--fw-duration-moderate); --c-reveal-from: none"),
			css.AttrSel(`[data-disclosure="fast"]`, css.Decls("--c-reveal-time: var(--fw-duration-fast)")),
			css.AttrSel(`[data-disclosure="slow"]`, css.Decls("--c-reveal-time: var(--fw-duration-slow)")),
			css.AttrSel(`[data-motion="scale"]`, css.Decls("--c-reveal-from: scale(var(--fw-scale-flat))")),
			css.AttrSel(`[data-motion="rise"]`, css.Decls("--c-reveal-from: translateY(var(--fw-motion-slide-sm))")),
			css.AttrSel(`[data-motion="drop"]`, css.Decls("--c-reveal-from: translateY(calc(-1 * var(--fw-motion-slide-sm)))")),
			css.AttrSel(`[data-motion="left"]`, css.Decls("--c-reveal-from: translateX(var(--fw-motion-slide-sm))")),
			css.AttrSel(`[data-motion="right"]`, css.Decls("--c-reveal-from: translateX(calc(-1 * var(--fw-motion-slide-sm)))")),
			motion(css.Transition("var(--fw-transition-fill)")),
			css.AttrSel(`[open]`, css.Decls("border-color: var(--fw-fg); --c-summary-fill: var(--fw-surface)")),
			// Quiet comes after [open] so its hairline keeps the token colour when open.
			css.AttrSel(`[data-quiet="true"]`, css.Decls("border: 0; border-top: var(--fw-line-subtle); border-radius: 0; background: none")),
			css.AttrSel(`[data-disabled="true"]`, css.Decls("transition: none; --c-summary-fill: transparent; --c-summary-hover: transparent")))
	}}
	discSummary = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("padding: var(--c-pad); font-weight: var(--fw-weight-semibold); cursor: pointer; background: var(--c-summary-fill, transparent)"),
			css.AttrSel(`[data-indicator="end"]`, css.Decls("list-style-position: inside; text-align: end")),
			motion(css.Transition("var(--fw-transition-fill)")),
			css.AttrSel(`[data-quiet="true"]`, css.Decls("padding: var(--fw-space-2xs) 0; min-block-size: var(--c-icon); --c-summary-fill: transparent; --c-summary-hover: transparent"),
				css.Media(ds.Coarse, css.Decls("min-block-size: max(var(--c-icon), var(--fw-touch-target))"))),
			pointerHover(css.Decls("background: var(--c-summary-hover, var(--fw-surface-hover))")), ds.FocusRing, ds.Touch(), css.AttrSel(`[aria-disabled="true"]`, css.Decls("cursor: not-allowed; transition: none")))
	}}
	discBody = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("padding: var(--c-pad); border-top: var(--fw-line-subtle); color: var(--fw-fg-soft); line-height: var(--fw-leading-normal)"),
			css.AttrSel(`[data-quiet="true"]`, css.Decls("padding-inline: 0; border-top: 0")))
	}}
)
