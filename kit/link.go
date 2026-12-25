package kit

import (
	"context"
	"strings"

	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/router"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/sanitize"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
)

// LinkOpts parameterises Link.
type LinkOpts struct {
	Common
	Label    Text
	Leading  func(context.Context) h.Node // optional decorative content before the label, hidden from assistive tech
	Trailing func(context.Context) h.Node // optional decorative content after the label, hidden from assistive tech
	Href     string                       // a path in this app, or a full URL (set External, or Target: LinkSelf to keep it in this tab)
	HrefFn   rx.Getter[string]            // a destination that follows state; overrides Href, and empty renders a disabled link
	External bool                         // opens in a new tab, with a spoken and a drawn hint
	Inherit  bool                         // takes the type size of the text around it
	NoMark   bool                         // External without the drawn arrow; the spoken hint stays
	Quiet    bool                         // underlined only on hover and focus, for links inside a menu or a list
	// Standalone is for a link on its own line or in a row of controls: a finger
	// gets the full touch target. Leave it off inside a sentence, where the link
	// has to wrap with the text.
	Standalone bool
	OnClick    func() // runs before the link is followed
	Target     LinkTarget
	Download   string
	Rel        LinkRel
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
// for a new tab, or Target: LinkSelf to keep it in this tab on purpose. HrefFn
// follows a getter instead of Href, on the same anchor, so the link is not
// rebuilt when the destination changes. While disabled it has no destination
// and says so with aria-disabled.
//
// A link is inline, so it wraps with the sentence around it and is as tall as
// its text. Set Standalone on a link outside running text: under a coarse
// pointer it is then at least --fw-touch-target tall and wide. It combines with
// Inherit, which is only about the type size.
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
	if o.Standalone {
		items = append(items, h.Attr("data-standalone", "true"))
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
		parts := make([]h.Item, 0, 3)
		if o.Leading != nil {
			parts = append(parts, h.Span(cLinkSlotLead.Sheet(), h.Aria("hidden", "true"), o.Leading(ctx)))
		}
		parts = append(parts, h.Span(cText.Sheet(), o.Label.Node(ctx)))
		if o.Trailing != nil {
			parts = append(parts, h.Span(cLinkSlotTrail.Sheet(), h.Aria("hidden", "true"), o.Trailing(ctx)))
		}
		return h.Span(append(attrs, parts...)...)
	}
	live := items[:len(items):len(items)]
	if o.OnClick != nil {
		live = append(live, h.OnClick(func(h.Event) { o.OnClick() }))
	}
	body := make([]h.Item, 0, 5)
	if o.Leading != nil {
		body = append(body, h.Span(cLinkSlotLead.Sheet(), h.Aria("hidden", "true"), o.Leading(ctx)))
	}
	body = append(body, h.Span(cText.Sheet(), o.Label.Node(ctx)))
	if target != "" {
		live = append(live, h.Target(string(target)))
	}
	if rel := linkRelationship(o.Rel, blank); rel != "" {
		live = append(live, h.Rel(rel))
	}
	if o.External && !o.NoMark {
		body = append(body, NewTabMark())
	}
	if o.Trailing != nil {
		body = append(body, h.Span(cLinkSlotTrail.Sheet(), h.Aria("hidden", "true"), o.Trailing(ctx)))
	}
	// aria-label replaces the accessible text of an anchor. In that case,
	// expose the hint through the description only while navigation is live.
	if hint && !o.AriaLabel.Zero() {
		live = append(live, describedBy(id, o.Common, false, id+"-newtab"))
		body = append(body, h.Span(h.ID(id+"-newtab"), h.Hidden(true), Msg("kit.newtab").Node(ctx)))
	} else {
		live = append(live, describedBy(id, o.Common, false))
		if hint {
			body = append(body, NewTabHint(ctx))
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
	// bound is the anchor for a reactive destination. Its href follows the getter,
	// so a change never rebuilds the element.
	bound := func(context.Context) h.Node {
		attrs := append(live[:len(live):len(live)], boundHref(ctx, o.HrefFn, target != "" || o.Download != "")...)
		attrs = append(attrs, h.BindAttr("data-disabled", func(t *rx.Track) string {
			if safeHref(o.HrefFn(t)) == "" {
				return "true"
			}
			return ""
		}))
		return h.A(append(attrs, body...)...)
	}
	var node h.Node
	switch {
	case o.HrefFn != nil && o.Disabled == nil:
		node = bound(ctx)
	case o.HrefFn != nil:
		node = h.IfElse(o.Disabled, passive, bound)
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

// safeHref is the destination an anchor may carry. A blocked scheme is no
// destination at all: the framework would send it to about:blank instead.
func safeHref(raw string) string {
	safe, ok := sanitize.URL(raw)
	if !ok {
		return ""
	}
	return safe
}

// boundHref makes an anchor follow a reactive destination. router.Link fixes
// its href when it is built, so an app path is followed here on a plain click,
// as the router would follow it, and aria-current follows the router's path.
// An empty destination, after the sanitising every URL attribute gets, leaves
// the anchor without an href and marks it aria-disabled. native is true when
// the browser follows the link itself: a new browsing context or a download.
func boundHref(ctx context.Context, href rx.Getter[string], native bool) []h.Item {
	rc := router.From(ctx)
	return []h.Item{
		h.BindAttr("href", func(t *rx.Track) string { return safeHref(href(t)) }),
		h.BindAttr("aria-disabled", func(t *rx.Track) string {
			if safeHref(href(t)) == "" {
				return "true"
			}
			return ""
		}),
		h.BindAttr("aria-current", func(t *rx.Track) string {
			if rc == nil || native || !localPath(href(t)) || !router.Active(ctx, href(t), true)(t) {
				return ""
			}
			return "page"
		}),
		h.On("click", func(ev h.Event) {
			to := href(rx.Untracked())
			if rc == nil || native || !localPath(to) || ev.DefaultPrevented() || ev.CtrlKey() || ev.MetaKey() || ev.ShiftKey() || ev.AltKey() || ev.Button() != 0 {
				return
			}
			ev.PreventDefault()
			dispatchNav(func() {
				rc.Navigate(to)
			})
		}),
	}
}

// NewTabMark is the drawn arrow that marks a link which opens in a new tab.
// Assistive technology skips it and hears NewTabHint instead.
func NewTabMark() h.Node {
	return h.Span(cLinkMark.Sheet(), h.Aria("hidden", "true"), h.T("\u2197"))
}

// NewTabHint is the visually hidden "(opens in a new tab)" that a screen reader
// reads after the label of a link which opens in a new tab.
func NewTabHint(ctx context.Context) h.Node {
	return h.Span(ds.SrOnly, h.T(" ("), Msg("kit.newtab").Node(ctx), h.T(")"))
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
			// This reaches a link that a flex or grid parent makes a block. An
			// inline box has no minimum height, hence Standalone.
			ds.Touch(),
			// A block, not a flex container: the label and the arrow stay one
			// run of text, so the arrow follows the last word when they wrap.
			css.AttrSel(`[data-standalone="true"]`, css.Media(ds.Coarse, css.Decls("display: inline-block; align-content: center; min-width: var(--fw-touch-target); min-height: var(--fw-touch-target)"))))
	}}
	cLinkMark = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: inline-block; padding-inline-start: var(--fw-space-2xs); font-size: var(--fw-text-sm); text-decoration: none"))
	}}
	cLinkSlotLead = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: inline-flex; align-items: center; vertical-align: middle; padding-inline-end: var(--fw-space-2xs); text-decoration: none"))
	}}
	cLinkSlotTrail = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: inline-flex; align-items: center; vertical-align: middle; padding-inline-start: var(--fw-space-2xs); text-decoration: none"))
	}}
)
