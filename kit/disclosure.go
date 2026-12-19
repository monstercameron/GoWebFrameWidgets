package kit

import (
	"context"

	"github.com/monstercameron/GoWebFrameWerks/h"

	"gowebframewidgets/ds"
)

// DisclosureOpts parameterises Disclosure.
type DisclosureOpts struct {
	Common
	Summary Text     // always visible; toggles the body
	Open    bool     // initially open
	Group   string   // disclosures sharing a group name open one at a time
	Body    []h.Item // the content revealed
}

// Disclosure renders the browser's own details and summary: keyboard and
// screen reader behaviour come from the platform, with no scripting.
func Disclosure(ctx context.Context, o DisclosureOpts) h.Node {
	id := o.id("dc", o.Summary)
	items := []h.Item{discBox, h.ID(id), o.sizeItem()}
	if o.Open {
		items = append(items, h.Attr("open", ""))
	}
	if o.Group != "" {
		items = append(items, h.Attr("name", o.Group))
	}
	if !o.AriaLabel.Zero() {
		items = append(items, o.AriaLabel.Attr(ctx, "aria-label"))
	}
	items = append(items, o.disabledItems()...)
	items = append(items, o.Attrs...)
	items = append(items, h.Elem("summary", discSummary, o.Summary.Node(ctx)), h.Div(append([]h.Item{discBody}, o.Body...)...))
	return o.themed(h.Elem("details", items...), true)
}

var (
	discBox     = csx("background: var(--fw-surface-elev); color: var(--fw-fg); font-size: var(--c-text); border: var(--fw-line-default); border-radius: var(--fw-radius-sm)")
	discSummary = ds.SX("padding: var(--c-pad); font-weight: var(--fw-weight-semibold); cursor: pointer; transition: var(--fw-transition-fill)", ds.Hover("background: var(--fw-subtle-hover)"), ds.FocusRing, ds.Touch())
	discBody    = ds.SX("padding: var(--c-pad); border-top: var(--fw-line-subtle); color: var(--fw-fg-soft); line-height: var(--fw-leading-normal); animation: var(--fw-anim-rise)", calm())
)
