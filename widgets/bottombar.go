package widgets

import (
	"context"
	"strconv"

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
	Label kit.Text        // always visible, under the icon
	Icon  string          // a glyph, drawn above the label
	Href  string          // a router link: a path in this app, or a full URL
	Badge kit.Text        // a count or status, beside the icon
	Open  rx.Getter[bool] // a button that opens something: aria-expanded while true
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
		return kit.SizedSheet(css.Decls("display: none; position: fixed; inset-inline: 0; inset-block-end: 0; z-index: var(--fw-z-sticky); box-sizing: border-box; height: calc(var(--fw-size-bottom-bar) + env(safe-area-inset-bottom)); padding-block-end: env(safe-area-inset-bottom); background: var(--fw-bar-bg); color: var(--fw-bar-fg); border-block-start: var(--fw-line-subtle)"),
			css.Media(ds.BelowMD, css.Decls("display: block")),
			css.AttrSel(`[data-embedded="true"]`, css.Decls("display: block; position: relative; height: var(--fw-size-bottom-bar); padding-block-end: 0")))
	}}
	bottomBarList = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: grid; grid-auto-flow: column; grid-auto-columns: minmax(0, 1fr); height: 100%; margin: 0; padding: 0; list-style: none"))
	}}
	bottomBarCell = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: flex; min-width: 0; margin: 0; padding: 0"))
	}}
	bottomBarItem = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: flex; flex-direction: column; align-items: center; justify-content: center; gap: var(--fw-space-2xs); box-sizing: border-box; width: 100%; min-width: 0; height: 100%; margin: 0; padding: var(--fw-space-2xs); font: inherit; font-size: var(--fw-text-xs); color: var(--fw-bar-fg); text-decoration: none; background: none; border: none; border-block-start: var(--fw-border-width-accent) solid transparent; border-radius: var(--fw-radius-sm); cursor: pointer"),
			motion(css.Transition("var(--fw-transition-fill)")),
			pointerHover(css.Decls("background: var(--fw-bar-hover)")),
			css.AttrSel(`[aria-current="page"]`, css.Decls("color: var(--fw-fg); font-weight: var(--fw-weight-semibold); border-block-start-color: var(--fw-bar-accent)")),
			css.AttrSel(`[aria-expanded="true"]`, css.Decls("color: var(--fw-fg); font-weight: var(--fw-weight-semibold); border-block-start-color: var(--fw-bar-accent)")),
			ds.FocusRing, ds.Touch(), css.Media(ds.Coarse, css.Decls("min-width: var(--fw-touch-target)")))
	}}
	bottomBarMark = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("position: relative; display: inline-grid; place-items: center; min-width: var(--fw-text-lg); font-size: var(--fw-text-lg); line-height: var(--fw-leading-none)"))
	}}
	bottomBarBadge = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("position: absolute; inset-block-start: 0; inset-inline-start: calc(100% - var(--fw-space-xs)); min-width: var(--fw-size-badge); max-width: var(--fw-size-nav-rail-slim); overflow: hidden; padding: 0 var(--fw-space-2xs); border-radius: var(--fw-radius-full); background: var(--fw-surface-alt); color: var(--fw-fg); font-size: var(--fw-text-xs); line-height: var(--fw-leading-none); text-align: center; text-overflow: ellipsis; white-space: nowrap"))
	}}
	bottomBarLabel = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: block; min-width: 0; max-width: 100%; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; line-height: var(--fw-leading-none)"))
	}}
)

// BottomBar is the navigation of a phone, fixed to the bottom edge: up to five
// destinations, each an icon with its label. A link is current on its page and on
// the pages below it, and "/" only on the home page. The bar is hidden from the medium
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
	for _, it := range o.Items {
		icon := glyph(it.Icon)
		if it.Leading != nil {
			icon = h.Span(railLeading.Sheet(), h.Aria("hidden", "true"), it.Leading(ctx))
		}
		mark := []h.Item{bottomBarMark.Sheet(), icon}
		if !it.Badge.Zero() {
			mark = append(mark, h.Span(bottomBarBadge.Sheet(), it.Badge.Node(ctx)))
		}
		row := []h.Item{bottomBarItem.Sheet(), o.SizeAttr(), h.Span(mark...), h.Span(bottomBarLabel.Sheet(), it.Label.Node(ctx))}
		click := h.Click(func() {
			if it.OnClick != nil {
				it.OnClick()
			}
		})
		var node h.Node
		if it.Href != "" {
			// The router marks the current section with aria-current="page".
			node = router.LinkWith(it.Href, router.LinkOptions{MatchPrefix: it.Href != "/"}, append(row, click)...)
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
	}
	return p
}
