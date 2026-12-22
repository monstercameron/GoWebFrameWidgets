package kit

import (
	"context"
	"strings"

	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/router"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
)

// LinkOpts parameterises Link.
type LinkOpts struct {
	Common
	Label    Text
	Href     string // a path in this app, or a full URL (set External, or Target: LinkSelf to keep it in this tab)
	External bool   // opens in a new tab, with a spoken and a drawn hint
	Inherit  bool   // takes the type size of the text around it
	NoMark   bool   // External without the drawn arrow; the spoken hint stays
	Quiet    bool   // underlined only on hover and focus, for links inside a menu or a list
	OnClick  func() // runs before the link is followed
	Target   LinkTarget
	Download string
	Rel      LinkRel
}

// LinkTarget is a browser browsing context for a link.
type LinkTarget string

const (
	LinkSelf   LinkTarget = "_self"
	LinkBlank  LinkTarget = "_blank"
	LinkParent LinkTarget = "_parent"
	LinkTop    LinkTarget = "_top"
)

// LinkRel describes the relationship of the linked resource.
type LinkRel string

const (
	LinkNoOpener    LinkRel = "noopener"
	LinkNoReferrer  LinkRel = "noreferrer"
	LinkExternalRel LinkRel = "external"
	LinkNoFollow    LinkRel = "nofollow"
)

// Link renders text that navigates. A path in this app goes through the
// router, so it changes the page without a reload and marks the current page
// with aria-current; a full URL is an ordinary link. A full URL without
// External opens in this tab and draws a warning in dev builds: set External
// for a new tab, or Target: LinkSelf to keep it in this tab on purpose. While
// disabled it has no destination and says so with aria-disabled.
func Link(ctx context.Context, o LinkOpts) h.Node {
	if ds.Dev {
		warn("Link", o.Common, o.Label, o.problems())
	}
	id := o.ElementID(ctx, "ln")
	items := []h.Item{cLink.Sheet(), h.ID(id), o.SizeAttr()}
	if o.Download != "" {
		items = append(items, h.Attr("download", o.Download))
	}
	if o.Quiet {
		items = append(items, h.Attr("data-quiet", "true"))
	}
	if o.Inherit {
		items = append(items, h.Attr("data-inherit", "true"))
	}
	if !o.AriaLabel.Zero() {
		items = append(items, o.AriaLabel.Attr(ctx, "aria-label"))
	}
	target := o.Target
	if o.External && target == "" {
		target = LinkBlank
	}
	blank := strings.EqualFold(string(target), string(LinkBlank))
	hint := blank && o.Download == ""
	items = append(items, o.Attrs...)
	items = append(items, o.inlineMotionItems()...)
	// CSS alone leaves the link reachable via Enter and the router's
	// delegated click handler. Remove the anchor while it has no destination.
	passive := func(ctx context.Context) h.Node {
		attrs := append(items[:len(items):len(items)], h.Role("link"), h.Aria("disabled", "true"), h.Data("disabled", "true"), describedBy(id, o.Common, false))
		return h.Span(append(attrs, h.Span(cText.Sheet(), o.Label.Node(ctx)))...)
	}
	live := items[:len(items):len(items)]
	if o.OnClick != nil {
		live = append(live, h.OnClick(func(h.Event) { o.OnClick() }))
	}
	body := []h.Item{h.Span(cText.Sheet(), o.Label.Node(ctx))}
	if target != "" {
		live = append(live, h.Target(string(target)))
	}
	if rel := linkRelationship(o.Rel, blank); rel != "" {
		live = append(live, h.Rel(rel))
	}
	if o.External && !o.NoMark {
		body = append(body, h.Span(cLinkMark.Sheet(), h.Aria("hidden", "true"), h.T("\u2197")))
	}
	// aria-label replaces the accessible text of an anchor. In that case,
	// expose the hint through the description only while navigation is live.
	if hint && !o.AriaLabel.Zero() {
		live = append(live, describedBy(id, o.Common, false, id+"-newtab"))
		body = append(body, h.Span(h.ID(id+"-newtab"), h.Hidden(true), Msg("kit.newtab").Node(ctx)))
	} else {
		live = append(live, describedBy(id, o.Common, false))
		if hint {
			body = append(body, h.Span(ds.SrOnly, h.T(" ("), Msg("kit.newtab").Node(ctx), h.T(")")))
		}
	}
	anchor := func(context.Context) h.Node {
		// The router rewrites internal paths for hash mode and lets the browser
		// handle non-self targets. A download always refers to the actual file.
		if o.Download == "" {
			return router.Link(o.Href, append(live, body...)...)
		}
		attrs := append(live[:len(live):len(live)], h.Href(o.Href))
		return h.A(append(attrs, body...)...)
	}
	var node h.Node
	switch {
	case o.Href == "":
		node = passive(ctx)
	case o.Disabled == nil:
		node = anchor(ctx)
	default:
		node = h.IfElse(o.Disabled, passive, anchor)
	}
	if !o.Description.Zero() {
		return o.Themed(h.Fragment(node, h.Span(ds.SrOnly, h.ID(descID(id)), o.Description.Node(ctx))), false)
	}
	return o.Themed(node, false)
}

// Emit one rel attribute so a caller's policy cannot replace the protections
// for a new browsing context during hydration.
func linkRelationship(rel LinkRel, blank bool) string {
	if !blank {
		return string(rel)
	}
	tokens := []string{"noopener", "noreferrer"}
	for _, token := range strings.Fields(string(rel)) {
		switch strings.ToLower(token) {
		case "opener", "noopener", "noreferrer":
			continue
		}
		tokens = append(tokens, token)
	}
	return strings.Join(tokens, " ")
}

var (
	cLink = ds.Lazy{Build: func() css.Sheet {
		return SizedSheet(css.Decls("display: inline; min-width: 0; overflow-wrap: break-word; font-size: var(--c-text); color: var(--fw-fg); text-decoration: underline; text-decoration-color: var(--fw-steel); text-decoration-thickness: var(--fw-border-width); text-underline-offset: var(--fw-size-underline-offset); border-radius: var(--fw-radius-sm); cursor: pointer"),
			motion(css.Transition("var(--fw-transition-color), text-decoration-color var(--fw-duration-fast) var(--fw-ease)")),
			pointerHover(css.Decls("color: var(--fw-blue); text-decoration-color: var(--fw-blue)")), ds.FocusRing,
			css.AttrSel(`[data-quiet="true"]`, css.Decls("text-decoration-color: transparent; color: inherit")),
			css.AttrSel(`[data-inherit="true"]`, css.Decls("font-size: inherit; min-height: 0")),
			css.AttrSel(`[data-quiet="true"]`, pointerHover(css.Decls("text-decoration-color: currentColor")), css.FocusVisible(css.Decls("text-decoration-color: currentColor"))),
			css.AttrSel(`[aria-current="page"]`, css.Decls("font-weight: var(--fw-weight-bold)")),
			css.AttrSel(`[data-disabled="true"]`, css.Decls("opacity: var(--fw-opacity-disabled); cursor: not-allowed; text-decoration: none; pointer-events: none")),
			ds.Touch())
	}}
	cLinkMark = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: inline-block; padding-inline-start: var(--fw-space-2xs); font-size: var(--fw-text-sm); text-decoration: none"))
	}}
)
