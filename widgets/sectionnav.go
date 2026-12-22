package widgets

import (
	"context"
	"strings"

	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// SectionLink is one entry of a SectionNav: the ID of a section of the page and
// the text of its link.
type SectionLink struct {
	ID    string
	Label kit.Text
}

// SectionNavOpts parameterises SectionNav.
type SectionNavOpts struct {
	kit.Common
	// Scroller is the ID of the element that scrolls when it is a pane rather
	// than the window. Empty means the window.
	Scroller string
}

// sectionNavColumn is the index beside the content: a column of links on a wide
// screen, and a row that scrolls sideways on a phone.
var sectionNavColumn = ds.Lazy{Build: func() css.Sheet {
	return css.Style(css.Decls("position: sticky; inset-block-start: var(--fw-space-md); align-self: start; width: var(--fw-size-nav-rail); max-width: 100%; min-width: 0"),
		css.Media(ds.BelowMD, css.Decls("position: static; width: 100%; overflow-x: auto; scrollbar-width: none")))
}}

var sectionNavList = ds.Lazy{Build: func() css.Sheet {
	return css.Style(css.Decls("display: flex; flex-direction: column; gap: var(--fw-space-2xs); margin: 0; padding: 0; list-style: none"),
		css.Media(ds.BelowMD, css.Decls("flex-direction: row; flex-wrap: nowrap; white-space: nowrap")))
}}

// sectionNavLink marks the link of the section being read with a rule in the
// accent colour, which is drawn at the start of a column and under a row.
var sectionNavLink = ds.Lazy{Build: func() css.Sheet {
	return css.Style(css.Decls("display: block; padding: var(--fw-pad-control-sm); color: var(--fw-muted); font-family: var(--fw-font-body); font-size: var(--fw-text-sm); text-decoration: none; border-inline-start: var(--fw-border-width-strong) solid transparent"),
		css.AttrSel(`[aria-current="location"]`, css.Decls("color: var(--fw-fg); font-weight: var(--fw-weight-semibold); border-inline-start-color: var(--fw-blue)")),
		css.Media(ds.BelowMD, css.Decls("border-inline-start: 0; border-block-end: var(--fw-border-width-strong) solid transparent"),
			css.AttrSel(`[aria-current="location"]`, css.Decls("border-block-end-color: var(--fw-blue)"))),
		ds.FocusRing, ds.Touch())
}}

// sectionFocus keeps the focus ring of a section that a link has moved focus to.
var sectionFocus = ds.Lazy{Build: func() css.Sheet {
	return css.Style(css.Decls("outline-offset: var(--fw-space-2xs)"), ds.FocusRing)
}}

// SectionNav is an "on this page" index. Its links are fragment links to the
// sections, so they work before the client loads. Once the client runs, the link
// of the section being read gets aria-current="location", and following a link
// scrolls the section into view, moves focus to it and updates the fragment as
// the browser does. A section must be marked with Mark, which sets its ID.
//
// The section being read is the last one whose start is above a line a third of the
// way down the scroller, so the space after a section still belongs to it. The last section is read instead once all of it is in view, which
// is how a short final section becomes current at the end of the page. Both are
// watched with IntersectionObserver, so nothing is measured per scroll frame.
type SectionNav struct {
	opts  SectionNavOpts
	links []SectionLink
	// started holds, for each link, whether the start of its section is above the
	// reading line.
	started []*rx.Signal[bool]
	// firstWhole and lastWhole report whether the first and the last section are
	// wholly in view.
	firstWhole, lastWhole *rx.Signal[bool]
}

// NewSectionNav creates an index for the sections in links, in page order. Its
// Node renders the index and Mark marks each section.
func NewSectionNav(ctx context.Context, links []SectionLink, o SectionNavOpts) *SectionNav {
	if ds.Dev {
		var ids []string
		var p []string
		for _, l := range links {
			ids = append(ids, l.ID)
		}
		p = duplicated("section link", ids)
		if strings.ContainsAny(o.Scroller, " \t\r\n") {
			p = append(p, "Scroller is an element ID, so it cannot contain spaces")
		}
		warn("SectionNav", o.Common, p)
	}
	started := make([]*rx.Signal[bool], len(links))
	for i := range started {
		started[i] = rx.New(false)
	}
	return &SectionNav{opts: o, links: links, started: started, firstWhole: rx.New(false), lastWhole: rx.New(false)}
}

// Current is the ID of the section being read, or "" before the client has
// watched the page. The last section is read once all of it is in view, unless
// the first is too: then the page fits and the reading line decides, so the
// reader at the top is not told they are at the end.
func (n *SectionNav) Current(t *rx.Track) string {
	if len(n.links) == 0 {
		return ""
	}
	if n.lastWhole.Get(t) && !n.firstWhole.Get(t) {
		return n.links[len(n.links)-1].ID
	}
	current := ""
	for i, l := range n.links {
		if n.started[i].Get(t) {
			current = l.ID
		}
	}
	return current
}

// Mark makes the element a section named id: it sets the ID and tabindex -1,
// which lets following a link focus the section, and it watches the element.
// Mark is an item of the section's own attributes, as h.ID is.
func (n *SectionNav) Mark(id string) h.Item {
	return h.Group(h.ID(id), h.TabIndex(-1), sectionFocus.Sheet(), h.OnMount(func(ctx context.Context, el *h.ElRef) {
		i := n.index(id)
		if i < 0 {
			return
		}
		var whole *rx.Signal[bool]
		switch {
		case n.last(id):
			whole = n.lastWhole
		case i == 0:
			whole = n.firstWhole
		}
		watchSection(ctx, el, n.opts.Scroller, n.started[i], whole)
	}))
}

// Node renders the index with label as its accessible name. It is a column beside
// the content, and a row that scrolls sideways on a phone. On the phone the
// current link is kept in view without moving the page.
func (n *SectionNav) Node(ctx context.Context, label kit.Text) h.Node {
	items := make([]h.Item, 0, len(n.links))
	for _, l := range n.links {
		id := l.ID
		link := []h.Item{sectionNavLink.Sheet(), h.Href("#" + id), h.Attr("data-section", id), h.BindAttr("aria-current", func(t *rx.Track) string {
			if n.Current(t) == id {
				return "location"
			}
			return ""
		}), h.On("click", func(ev h.Event) {
			if ev.CtrlKey() || ev.MetaKey() || ev.ShiftKey() || ev.AltKey() {
				return
			}
			ev.PreventDefault()
			followSection(id)
		}), l.Label.Node(ctx)}
		items = append(items, h.Li(h.A(link...)))
	}
	attrs := append(box(ctx, n.opts.Common, n.opts.ElementID(ctx, "sectionnav"), sectionNavColumn.Sheet()), label.Attr(ctx, "aria-label"),
		h.OnMount(func(ctx context.Context, el *h.ElRef) {
			rx.WatchSync(ctx, func(t *rx.Track) {
				if id := n.Current(t); id != "" {
					keepLinkInRow(el, id)
				}
			})
		}))
	return n.opts.Themed(h.Nav(append(attrs, h.Ul(sectionNavList.Sheet(), h.Group(items...)))...), false)
}

// index is the position of the section with id in the page's links, or -1.
func (n *SectionNav) index(id string) int {
	for i, l := range n.links {
		if l.ID == id {
			return i
		}
	}
	return -1
}

// last reports whether id is the last section of the page's links.
func (n *SectionNav) last(id string) bool {
	return len(n.links) > 0 && n.links[len(n.links)-1].ID == id
}
