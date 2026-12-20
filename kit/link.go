package kit

import (
	"context"

	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/router"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
)

// LinkOpts parameterises Link.
type LinkOpts struct {
	Common
	Label    Text
	Href     string // a path in this app, or a full URL
	External bool   // opens in a new tab, with a spoken and a drawn hint
	Inherit  bool   // takes the type size of the text around it
	NoMark   bool   // External without the drawn arrow; the spoken hint stays
	Quiet    bool   // underlined only on hover and focus, for links inside a menu or a list
	OnClick  func() // runs before the link is followed
}

// Link renders text that navigates. A path in this app goes through the
// router, so it changes the page without a reload and marks the current page
// with aria-current; a full URL is an ordinary link. While disabled it has no
// destination and says so with aria-disabled.
func Link(ctx context.Context, o LinkOpts) h.Node {
	if ds.Dev {
		warn("Link", o.Common, o.Label, o.problems())
	}
	id := o.ElementID(ctx, "ln")
	items := []h.Item{cLink.Sheet(), h.ID(id), o.SizeAttr()}
	if o.Quiet {
		items = append(items, h.Attr("data-quiet", "true"))
	}
	if o.Inherit {
		items = append(items, h.Attr("data-inherit", "true"))
	}
	if !o.AriaLabel.Zero() {
		items = append(items, o.AriaLabel.Attr(ctx, "aria-label"))
	}
	if o.OnClick != nil {
		items = append(items, h.OnClick(func(h.Event) { o.OnClick() }))
	}
	items = append(items, describedBy(id, o.Common, false))
	if o.Disabled != nil {
		items = append(items, h.BindAttr("aria-disabled", boolStr(o.Disabled)), h.BindAttr("data-disabled", boolStr(o.Disabled)))
	}
	items = append(items, o.Attrs...)
	body := []h.Item{h.Span(cText.Sheet(), o.Label.Node(ctx))}
	if o.External {
		items = append(items, h.Target("_blank"), h.Rel("noopener noreferrer"))
		if !o.NoMark {
			body = append(body, h.Span(cLinkMark.Sheet(), h.Aria("hidden", "true"), h.T("\u2197")))
		}
		body = append(body, h.Span(ds.SrOnly, h.T(" ("), Msg("kit.newtab").Node(ctx), h.T(")")))
	}
	if o.Href == "" {
		// Without a destination an anchor is not a link, so it is a plain span.
		return o.Themed(h.Span(append(append([]h.Item{cLink.Sheet(), h.ID(id), o.SizeAttr(), h.Attr("data-disabled", "true")}, o.Attrs...), body...)...), false)
	}
	node := router.Link(o.Href, append(items, body...)...)
	if !o.Description.Zero() {
		return o.Themed(h.Fragment(node, h.Span(ds.SrOnly, h.ID(descID(id)), o.Description.Node(ctx))), false)
	}
	return o.Themed(node, false)
}

var (
	cLink = ds.Lazy{Build: func() css.Sheet {
		return csx("display: inline; min-width: 0; overflow-wrap: break-word; font-size: var(--c-text); color: var(--fw-fg); text-decoration: underline; text-decoration-color: var(--fw-steel); text-decoration-thickness: var(--fw-border-width); text-underline-offset: var(--fw-size-underline-offset); border-radius: var(--fw-radius-sm); cursor: pointer; transition: var(--fw-transition-color)",
			ds.Hover("color: var(--fw-blue); text-decoration-color: var(--fw-blue)"), ds.FocusRing,
			ds.Attr(`[data-quiet="true"]`, "text-decoration-color: transparent; color: inherit"),
			ds.Attr(`[data-inherit="true"]`, "font-size: inherit; min-height: 0"),
			css.AttrSel(`[data-quiet="true"]`, css.Hover(ds.Decl("text-decoration-color: currentColor")...)),
			ds.Attr(`[aria-current="page"]`, "font-weight: var(--fw-weight-bold)"),
			ds.Attr(`[data-disabled="true"]`, "opacity: var(--fw-opacity-disabled); cursor: not-allowed; text-decoration: none; pointer-events: none"),
			ds.Touch())
	}}
	cLinkMark = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("display: inline-block; padding-inline-start: var(--fw-space-2xs); font-size: var(--fw-text-sm); text-decoration: none")
	}}
)
