package kit

import (
	"context"

	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
)

// DisclosureOpts parameterises Disclosure.
type DisclosureOpts struct {
	Common
	Summary  Text                         // always visible; toggles the body
	Open     bool                         // initially open
	Group    string                       // disclosures sharing a group name open one at a time
	Body     func(context.Context) h.Node // the content revealed
	OnToggle func(open bool)              // the body was shown or hidden
}

// Disclosure renders the browser's own details and summary: keyboard and
// screen reader behaviour come from the platform, with no scripting.
func Disclosure(ctx context.Context, o DisclosureOpts) h.Node {
	if ds.Dev {
		warn("Disclosure", o.Common, o.Summary, o.problems())
	}
	id := o.ElementID(ctx, "dc")
	items := []h.Item{discBox.Sheet(), h.ID(id), o.SizeAttr()}
	if o.Open {
		items = append(items, h.Open(true))
	}
	if o.Group != "" {
		items = append(items, h.Name(o.Group))
	}
	if !o.AriaLabel.Zero() {
		items = append(items, o.AriaLabel.Attr(ctx, "aria-label"))
	}
	summary := []h.Item{discSummary.Sheet(), o.Summary.Node(ctx)}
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
	if o.OnToggle != nil {
		// Browsers also send toggle for a disclosure that starts open, so only
		// report a change.
		was := o.Open
		items = append(items, h.OnToggle(func(e h.Event) {
			if open, ok := detailsOpen(e); ok && open != was {
				was = open
				o.OnToggle(open)
			}
		}))
	}
	items = append(items, o.Attrs...)
	items = append(items, h.Summary(summary...), h.Div(discBody.Sheet(), slot(ctx, o.Body)))
	return o.Themed(h.Details(items...), true)
}

var (
	discBox = ds.Lazy{Build: func() css.Sheet {
		return csx("min-width: 0; overflow-wrap: break-word; background: var(--fw-surface-elev); color: var(--fw-fg); font-size: var(--c-text); border: var(--fw-line-default); border-radius: var(--fw-radius-sm)",
			motion(css.Transition("var(--fw-transition-fill)")),
			ds.Attr(`[open]`, "border-color: var(--fw-fg); --c-summary-fill: var(--fw-surface)"),
			ds.Attr(`[data-disabled="true"]`, "transition: none; --c-summary-fill: transparent; --c-summary-hover: transparent"))
	}}
	discSummary = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("padding: var(--c-pad); font-weight: var(--fw-weight-semibold); cursor: pointer; background: var(--c-summary-fill, transparent)",
			motion(css.Transition("var(--fw-transition-fill)")),
			pointerHover("background: var(--c-summary-hover, var(--fw-surface-hover))"), ds.FocusRing, ds.Touch(), ds.Attr(`[aria-disabled="true"]`, "cursor: not-allowed; transition: none"))
	}}
	discBody = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("padding: var(--c-pad); border-top: var(--fw-line-subtle); color: var(--fw-fg-soft); line-height: var(--fw-leading-normal)")
	}}
)
