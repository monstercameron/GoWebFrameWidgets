package widgets

import (
	"context"
	"slices"
	"strconv"
	"strings"

	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/router"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// bottomBarMax is the most destinations a BottomBar holds, so each stays
// within a thumb's reach.
const bottomBarMax = 5

// BottomBarItem is one destination in a BottomBar.
type BottomBarItem struct {
	ID    string
	Label kit.Text // always visible, under the icon
	Icon  string   // a glyph, drawn as text above the label; for a drawn icon use Leading with Icon
	Href  string   // a router link: a path in this app, or a full URL
	// Command marks a link that starts something instead of naming a place, such
	// as "Add" at "/transactions?open=new". It stays a link with its address, but
	// is never the current page.
	Command bool
	// Within marks the entry on pages that belong to it but have a path of their
	// own, or that a button such as "More" leads to. It gets the path of the page.
	// While it is true and no entry names the page, the entry looks current and has
	// aria-current="true". The first such entry wins.
	Within func(path string) bool
	Badge  kit.Text        // a count or status, beside the icon
	Open   rx.Getter[bool] // a button that opens something: aria-expanded while true
	// OnClick runs when a button is pressed, or a link is followed.
	OnClick func()
	Leading func(context.Context) h.Node // an icon drawn by the caller, such as an SVG, in place of Icon; hidden from assistive tech
}

// BottomBarOpts parameterises BottomBar.
type BottomBarOpts struct {
	kit.Common
	Label kit.Text        // names the landmark; "Bottom navigation" when unset
	Items []BottomBarItem // up to five, in reading order
	// Embedded puts the bar in its place in the page at every width, instead of
	// on the screen's edge, for a preview or a bar inside a frame of your own. It
	// then publishes no space.
	Embedded bool
}

var (
	bottomBarStyle = ds.Lazy{Build: func() css.Sheet {
		return kit.SizedSheet(css.Decls("display: none; position: fixed; inset-inline: 0; inset-block-end: 0; z-index: var(--fw-z-sticky); box-sizing: border-box; height: calc(var(--fw-size-bottom-bar) + env(safe-area-inset-bottom)); padding-block-end: env(safe-area-inset-bottom); padding-left: env(safe-area-inset-left); padding-right: env(safe-area-inset-right); background: var(--fw-bar-bg); color: var(--fw-bar-fg); border-block-start: var(--fw-line-subtle)"),
			css.Media(ds.BelowMD, css.Decls("display: block")),
			css.AttrSel(`[data-embedded="true"]`, css.Decls("display: block; position: relative; height: var(--fw-size-bottom-bar); padding: 0")))
	}}
	// A column is as wide as its word plus an equal share of what is left. When
	// the words do not all fit, the longest gives way first, down to the touch
	// target, or to an equal fifth where five targets do not fit.
	bottomBarList = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: grid; grid-auto-flow: column; grid-auto-columns: minmax(min(var(--fw-touch-target), 100% / 5), auto); height: 100%; margin: 0; padding: 0; list-style: none"))
	}}
	bottomBarCell = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: flex; min-width: 0; margin: 0; padding: 0"))
	}}
	// The space at the sides only keeps two words apart when the bar is full. With
	// room to spare, the share each column gets does that.
	bottomBarItem = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: flex; flex-direction: column; align-items: center; justify-content: center; box-sizing: border-box; width: 100%; min-width: 0; height: 100%; margin: 0; padding: var(--fw-space-2xs) calc(var(--fw-space-2xs) / 2) 0; font: inherit; font-size: var(--fw-text-xs); color: var(--fw-bar-fg); text-decoration: none; background: none; border: none; border-block-start: var(--fw-border-width-accent) solid transparent; border-radius: var(--fw-radius-sm); cursor: pointer"),
			motion(css.Transition("var(--fw-transition-fill)")),
			pointerHover(css.Decls("background: var(--fw-bar-hover)")),
			css.AttrSel(`[aria-current="page"]`, css.Decls("color: var(--fw-fg); font-weight: var(--fw-weight-semibold); border-block-start-color: var(--fw-bar-accent)")),
			css.AttrSel(`[aria-current="true"]`, css.Decls("color: var(--fw-fg); font-weight: var(--fw-weight-semibold); border-block-start-color: var(--fw-bar-accent)")),
			css.AttrSel(`[aria-expanded="true"]`, css.Decls("color: var(--fw-fg); font-weight: var(--fw-weight-semibold); border-block-start-color: var(--fw-bar-accent)")),
			ds.FocusRing, ds.Touch())
	}}
	// A drawn icon takes two lines of the label at most, and a taller one reaches
	// over that evenly, so it does not push the label off the bar. The space around
	// the drawing of an Icon of size sm is just that much.
	bottomBarMark = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("position: relative; display: inline-grid; place-items: center; align-content: center; max-height: calc(2 * var(--fw-text-xs)); min-width: var(--fw-text-lg); font-size: var(--fw-text-lg); line-height: var(--fw-leading-none)"))
	}}
	bottomBarBadge = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("position: absolute; inset-block-start: 0; inset-inline-start: calc(100% - var(--fw-space-xs)); min-width: var(--fw-size-badge); max-width: var(--fw-size-nav-rail-slim); overflow: hidden; padding: 0 var(--fw-space-2xs); border-radius: var(--fw-radius-full); background: var(--fw-surface-alt); color: var(--fw-fg); font-size: var(--fw-text-xs); line-height: var(--fw-leading-none); text-align: center; text-overflow: ellipsis; white-space: nowrap"))
	}}
	// The label keeps the room of both its forms, so no column moves when another
	// entry becomes the current one: the semibold form is usually the wider one,
	// but not always where letters take whole pixels. Only its ends are cut, so what
	// hangs under the line, such as the hamza of an alef, shows in any font. A
	// browser without overflow: clip cuts at the padding instead.
	bottomBarLabel = ds.Lazy{Build: func() css.Sheet {
		const room = "content: attr(data-label); display: block; height: 0; overflow: hidden; visibility: hidden; font-weight: "
		return css.Style(css.Decls("display: block; min-width: 0; max-width: 100%; overflow: hidden; overflow: clip visible; text-overflow: ellipsis; white-space: nowrap; padding-block: var(--fw-space-2xs); text-align: center; line-height: var(--fw-leading-none)"),
			css.Before(css.Decls(room+"var(--fw-weight-regular)")), css.After(css.Decls(room+"var(--fw-weight-semibold)")))
	}}
)

// BottomBar is the navigation of a phone, fixed to the bottom edge: up to five
// destinations, each an icon with its label. The columns follow the labels, so a
// long word takes the room that short ones leave. A link is current on its page
// and on the pages below it, and "/" only on the home page. One link at most is
// current: the one nearest to the page, and among links to one page the one whose
// query fits, or else the first. The bar is hidden from the medium
// width up, where the side navigation takes over. While it shows, it publishes
// its height as --w-bottom-bar-space on the document root, so the page and any
// fixed control can leave room for it. Put it in AppShellOpts.BottomBar.
func BottomBar(ctx context.Context, o BottomBarOpts) h.Node {
	if ds.Dev {
		warn("BottomBar", o.Common, o.problems())
	}
	id := o.ElementID(ctx, "bottombar")
	name := o.Label
	if name.Zero() {
		name = kit.Msg("wg.nav.bottom")
	}
	attrs := box(ctx, o.Common, id, bottomBarStyle.Sheet())
	if o.Embedded {
		attrs = append(attrs, h.Data("embedded", "true"))
	} else {
		attrs = append(attrs, h.Data("bottom-bar", "true"))
	}
	if o.AriaLabel.Zero() {
		attrs = append(attrs, name.Attr(ctx, "aria-label"))
	}
	list := []h.Item{bottomBarList.Sheet()}
	current := currentItem(ctx, o.Items)
	for i, it := range o.Items {
		icon := glyph(it.Icon)
		if it.Leading != nil {
			icon = h.Span(railLeading.Sheet(), h.Aria("hidden", "true"), it.Leading(ctx))
		}
		mark := []h.Item{bottomBarMark.Sheet(), icon}
		if !it.Badge.Zero() {
			mark = append(mark, h.Span(bottomBarBadge.Sheet(), it.Badge.Node(ctx)))
		}
		row := []h.Item{bottomBarItem.Sheet(), o.SizeAttr(), h.Span(mark...), h.Span(bottomBarLabel.Sheet(), it.Label.Attr(ctx, "data-label"), it.Label.Node(ctx))}
		click := h.Click(func() {
			if it.OnClick != nil {
				it.OnClick()
			}
		})
		if it.Href != "" || it.Within != nil {
			// This follows the router's own mark, which goes by the path alone, and
			// has the last word.
			row = append(row, h.BindAttr("aria-current", func(t *rx.Track) string {
				switch at, exact := current(t); {
				case at != i:
					return ""
				case exact:
					return "page"
				}
				return "true"
			}))
		}
		var node h.Node
		if it.Href != "" {
			node = router.Link(it.Href, append(row, click)...)
		} else {
			if it.Open != nil {
				row = append(row, h.BindAttr("aria-expanded", flag(it.Open)))
			}
			node = h.Button(append(row, h.Type("button"), click)...)
		}
		list = append(list, h.Li(bottomBarCell.Sheet(), node))
	}
	return o.Themed(h.Nav(append(attrs, h.Ul(list...))...), true)
}

// currentItem gives the index of the one item that says where the reader is, or
// -1: the longest path that holds the page, then the query that fits best, then
// the first in the bar. When there is none, it is the first item the page is
// Within, and exact is false.
func currentItem(ctx context.Context, items []BottomBarItem) func(*rx.Track) (at int, exact bool) {
	rc := router.From(ctx)
	return func(t *rx.Track) (int, bool) {
		best, bestPath, bestQuery := -1, 0, 0
		if rc == nil {
			return best, false
		}
		loc := rc.Location(t)
		for i, it := range items {
			href, _, _ := strings.Cut(it.Href, "#")
			path, query, _ := strings.Cut(href, "?")
			if it.Command || path == "" || strings.HasPrefix(path, "//") || strings.Contains(path, "://") {
				continue
			}
			path = strings.TrimRight(path, "/")
			exact := path == ""
			if exact {
				// GoWebFrameWerks v1.22+ treats "" as a pathless target matching every route.
				path = "/"
			}
			if !router.Active(ctx, path, exact)(t) {
				continue
			}
			fit := queryFit(query, loc.RawQuery)
			if best < 0 || len(path) > bestPath || len(path) == bestPath && fit > bestQuery {
				best, bestPath, bestQuery = i, len(path), fit
			}
		}
		if best >= 0 {
			return best, true
		}
		return slices.IndexFunc(items, func(it BottomBarItem) bool {
			return it.Within != nil && !it.Command && it.Within(rc.Path(t))
		}), false
	}
}

// queryFit counts the parameters of want when the query have holds them all, and
// is -1 when it does not.
func queryFit(want, have string) int {
	if want == "" {
		return 0
	}
	pairs, in := strings.Split(want, "&"), strings.Split(have, "&")
	for _, pair := range pairs {
		if !slices.Contains(in, pair) {
			return -1
		}
	}
	return len(pairs)
}

func (o BottomBarOpts) problems() []string {
	var p []string
	if len(o.Items) == 0 {
		p = append(p, "Items is empty, so the bar shows nothing")
	}
	if len(o.Items) > bottomBarMax {
		p = append(p, "Items has "+strconv.Itoa(len(o.Items))+" entries, and a BottomBar holds up to five; move the rest into a Menu")
	}
	for _, it := range o.Items {
		name := strconv.Quote(it.ID)
		if it.Label.Zero() {
			p = append(p, "item "+name+" has no Label")
		}
		if it.Icon == "" && it.Leading == nil {
			p = append(p, "item "+name+" has no Icon or Leading")
		}
		if it.Href == "" && it.OnClick == nil {
			p = append(p, "item "+name+" has neither Href nor OnClick; set one")
		}
		if it.Command && it.Href == "" {
			p = append(p, "item "+name+" has Command without Href; a button is never the current page, so leave it out")
		}
		if it.Command && it.Within != nil {
			p = append(p, "item "+name+" has Within, which a Command ignores")
		}
	}
	return p
}
