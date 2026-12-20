package widgets

import (
	"context"

	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// Crumb is one step of a trail. The last one is the current page.
type Crumb struct {
	Label   kit.Text
	Href    string
	OnClick func() // handles the press instead of following Href
}

// BreadcrumbsOpts parameterises Breadcrumbs.
type BreadcrumbsOpts struct {
	kit.Common
	Label      kit.Text // names the landmark; "Breadcrumb" when unset
	Items      []Crumb
	Separator  string // "/" when unset
	MaxItems   int    // hide the middle of a longer trail behind a button; 0 shows all
	OnNavigate func(index int)
}

var (
	crumbList = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("display: flex; flex-wrap: wrap; align-items: center; gap: var(--fw-space-2xs); margin: 0; padding: 0; list-style: none")
	}}
	crumbItem = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("display: inline-flex; align-items: center; gap: var(--fw-space-2xs); min-width: 0; overflow-wrap: break-word")
	}}
	crumbLink = ds.Lazy{Build: func() css.Sheet {
		return sized("color: var(--fw-blue); border-radius: var(--fw-radius-sm)",
			motion(css.Transition("var(--fw-transition-color)")), pointerHover("color: var(--fw-fg)"), ds.FocusRing, ds.Touch())
	}}
	crumbHere = ds.Lazy{Build: func() css.Sheet { return ds.SX("font-weight: var(--fw-weight-semibold)") }}
	crumbSep  = ds.Lazy{Build: func() css.Sheet { return ds.SX("color: var(--fw-muted)") }}
	crumbMore = ds.Lazy{Build: func() css.Sheet {
		return plainButton("padding: 0 var(--fw-space-xs); border-radius: var(--fw-radius-sm); color: var(--fw-blue)", pointerHover("background: var(--fw-subtle-hover)"))
	}}
)

// trail is the indexes to show of n crumbs, -1 standing for the hidden middle.
// A limit below 2 shows them all.
func trail(n, limit int) []int {
	if limit < 2 || n <= limit {
		all := make([]int, n)
		for i := range all {
			all[i] = i
		}
		return all
	}
	out := []int{0, -1}
	for i := n - limit + 1; i < n; i++ {
		out = append(out, i)
	}
	return out
}

// Breadcrumbs shows where the current page sits.
func Breadcrumbs(ctx context.Context, o BreadcrumbsOpts) h.Node {
	if ds.Dev {
		warn("Breadcrumbs", o.Common, o.problems())
	}
	id := o.ElementID(ctx, "crumbs")
	sep := o.Separator
	if sep == "" {
		sep = "/"
	}
	name := o.Label
	if !o.AriaLabel.Zero() {
		name = o.AriaLabel
	}
	if name.Zero() {
		name = kit.Msg("wg.breadcrumb")
	}
	all := rx.New(false)
	list := h.ForSlice(func(t *rx.Track) []int {
		if all.Get(t) {
			return trail(len(o.Items), 0)
		}
		return trail(len(o.Items), o.MaxItems)
	}, func(i int) int { return i }, func(a, b int) bool { return a == b },
		func(ctx context.Context, row rx.Read[int], _ rx.Read[int]) h.Node {
			i := row.Peek()
			item := []h.Item{crumbItem.Sheet()}
			if i != 0 {
				item = append(item, glyph(sep, crumbSep.Sheet()))
			}
			if i < 0 {
				return h.Li(append(item, h.Button(crumbMore.Sheet(), h.Type("button"), o.SizeAttr(), kit.Msg("wg.more").Attr(ctx, "aria-label"),
					h.Click(func() { all.Set(true) }), h.T("\u2026")))...)
			}
			c := o.Items[i]
			if i == len(o.Items)-1 {
				return h.Li(append(item, h.Span(crumbHere.Sheet(), h.Aria("current", "page"), c.Label.Node(ctx)))...)
			}
			href := c.Href
			if href == "" {
				href = "#"
			}
			return h.Li(append(item, h.A(crumbLink.Sheet(), h.Href(href), o.SizeAttr(), h.On("click", func(e h.Event) {
				if c.OnClick != nil {
					e.PreventDefault()
					c.OnClick()
				}
				if o.OnNavigate != nil {
					o.OnNavigate(i)
				}
			}), c.Label.Node(ctx)))...)
		})
	nav := []h.Item{root.Sheet(), h.ID(id), o.SizeAttr(), name.Attr(ctx, "aria-label")}
	nav = append(nav, o.Attrs...)
	nav = append(nav, h.Ol(crumbList.Sheet(), list), hint(ctx, o.Common, id))
	return o.Themed(h.Nav(nav...), true)
}
