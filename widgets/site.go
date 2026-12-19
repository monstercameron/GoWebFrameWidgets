package widgets

import (
	"context"
	"strconv"
	"strings"

	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/router"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// The pieces a site is made of: links, the bar at the top, the colour mode
// button, the title block at the bottom and the shell around them.

// ---- Link ----------------------------------------------------------------------

// LinkOpts parameterises Link.
type LinkOpts struct {
	kit.Common
	Label    kit.Text
	Href     string // a plain address
	Route    string // a page of this app; wins over Href and navigates without a reload
	External bool   // opens in a new tab and says so to screen readers
	Quiet    bool   // no underline until hovered
	OnClick  func()
}

var linkStyle = sized("color: var(--fw-fg); font-size: var(--c-text); text-decoration-line: underline; text-decoration-color: var(--fw-steel); text-underline-offset: var(--fw-size-underline-offset); text-decoration-thickness: var(--fw-border-width); border-radius: var(--fw-radius-sm); overflow-wrap: break-word; transition: var(--fw-transition-fill)",
	ds.Hover("color: var(--fw-blue); text-decoration-color: var(--fw-blue)"), ds.FocusRing,
	ds.Attr(`[data-quiet="true"]`, "text-decoration-line: none"),
	ds.Attr(`[data-disabled="true"]`, disabledLook))

// Link is the site's text link: underlined in steel, blue on hover.
func Link(ctx context.Context, o LinkOpts) h.Node {
	if ds.Dev {
		var p []string
		if o.Href == "" && o.Route == "" && o.OnClick == nil {
			p = append(p, "has no Href or Route, so it goes nowhere")
		}
		if o.Label.Zero() && o.AriaLabel.Zero() {
			p = append(p, "has no Label")
		}
		warn("Link", o.Common, p)
	}
	id := o.ElementID(ctx, "link")
	items := append(box(ctx, o.Common, id, linkStyle), h.Attr("data-quiet", strconv.FormatBool(o.Quiet)))
	if o.OnClick != nil {
		items = append(items, h.Click(o.OnClick))
	}
	items = append(items, o.Label.Node(ctx))
	if o.External {
		items = append(items, h.Target("_blank"), h.Rel("noopener noreferrer"), h.Span(ds.SrOnly, kit.Msg("wg.newtab").Node(ctx)))
	}
	if o.Route != "" {
		return o.Themed(router.Link(o.Route, items...), false)
	}
	return o.Themed(h.A(append(items, h.Href(o.Href))...), false)
}

// ---- Kbd -----------------------------------------------------------------------

// KbdOpts parameterises Kbd.
type KbdOpts struct {
	kit.Common
	Keys []string // one key cap each, such as "Ctrl" and "K"
}

var (
	kbdWrap = sized("display: inline-flex; align-items: center; gap: var(--fw-space-2xs); font-size: var(--fw-text-sm); color: var(--fw-muted)")
	kbdKey  = ds.SX("display: inline-block; min-width: var(--fw-size-key); padding: 0 var(--fw-space-xs); text-align: center; font-family: var(--fw-font-code); font-size: var(--fw-text-xs); line-height: var(--fw-leading-tight); color: var(--fw-fg); background: var(--fw-surface-alt); border: var(--fw-line-subtle); border-bottom-width: var(--fw-border-width-strong); border-radius: var(--fw-radius-sm)")
)

// Kbd shows a keyboard shortcut as key caps.
func Kbd(ctx context.Context, o KbdOpts) h.Node {
	if ds.Dev {
		var p []string
		if len(o.Keys) == 0 {
			p = append(p, "Keys is empty")
		}
		warn("Kbd", o.Common, p)
	}
	id := o.ElementID(ctx, "kbd")
	items := box(ctx, o.Common, id, kbdWrap)
	for i, k := range o.Keys {
		if i > 0 {
			items = append(items, glyph("+"))
		}
		items = append(items, h.Elem("kbd", kbdKey, h.T(k)))
	}
	return o.Themed(h.Span(items...), false)
}

// ---- NavBar --------------------------------------------------------------------

// NavLink is one link in a NavBar.
type NavLink struct {
	ID       string
	Label    kit.Text
	Route    string          // a page of this app; current while the router is exactly there
	Href     string          // a plain address, for links to other sites
	Current  rx.Getter[bool] // marks a plain link as the current page
	External bool            // opens in a new tab
	OnClick  func()
}

// NavBarOpts parameterises NavBar.
type NavBarOpts struct {
	kit.Common
	Brand      kit.Text
	BrandRoute string                       // where the brand goes in this app; "/" when unset
	BrandHref  string                       // a plain address instead
	Mark       func(context.Context) h.Node // the logo; a dial gauge when nil
	NoMark     bool
	Version    kit.Text
	Label      kit.Text // the name of the navigation landmark; "Primary" when unset
	Links      []NavLink
	Actions    func(context.Context) h.Node // what sits at the end, such as a ModeToggle
	Sticky     bool                         // stays at the top while the page scrolls
}

var (
	navBarStyle = sized("display: flex; justify-content: center; position: relative; z-index: var(--fw-z-sticky); background: var(--fw-bg); border-bottom: var(--fw-line-subtle); color: var(--fw-fg); font-size: var(--c-text)",
		ds.Attr(`[data-sticky="true"]`, "position: sticky; top: 0"))
	navBarInner = ds.SX("display: flex; flex: 1 1 auto; flex-wrap: wrap; align-items: center; column-gap: var(--fw-space-nav); min-height: var(--fw-size-bar); min-width: 0; max-width: var(--fw-size-page-site); box-sizing: border-box; padding-inline: var(--fw-gutter-site)",
		css.Media(belowSplit, ds.Decl("padding-top: var(--fw-space-sm)")...))
	navBarBrand = ds.SX("display: inline-flex; align-items: center; gap: var(--fw-space-sm); color: var(--fw-fg); text-decoration: none; font-family: var(--fw-font-display); font-weight: var(--fw-weight-semibold); font-size: var(--fw-text-brand); border-radius: var(--fw-radius-sm)", ds.FocusRing)
	navBarMark  = ds.SX("flex: none; width: var(--fw-size-bar-mark); height: var(--fw-size-bar-mark)")
	navBarVer   = ds.SX("font-family: var(--fw-font-display); font-size: var(--fw-text-base); font-weight: var(--fw-weight-medium); color: var(--fw-muted)")
	navBarLinks = ds.SX("display: flex; flex: 1; justify-content: flex-end; align-items: center; gap: var(--fw-space-2xs); min-width: 0",
		css.Media(belowSplit, ds.Decl("order: 3; flex: none; justify-content: flex-start; width: 100%; gap: 0; overflow-x: auto; padding: var(--fw-space-2xs) var(--fw-space-2xs) var(--fw-space-xs)")...))
	// navBarGap pushes the actions to the end once the links have their own row.
	navBarGap  = ds.SX("display: none", css.Media(belowSplit, ds.Decl("display: block; flex: 1")...))
	navBarLink = ds.SX("padding: var(--fw-pad-nav-link); color: var(--fw-fg-soft); text-decoration: none; font-size: var(--fw-text-base); font-weight: var(--fw-weight-medium); border-radius: var(--fw-radius-sm); white-space: nowrap",
		css.Media(below("--fw-bp-narrow"), ds.Decl("flex: 1 0 auto; padding: var(--fw-pad-nav-link-slim); text-align: center; font-size: var(--fw-text-md)")...),
		ds.Hover("color: var(--fw-fg); background: var(--fw-subtle-hover)"),
		ds.Attr(`[aria-current="page"]`, "color: var(--fw-fg); box-shadow: var(--fw-shadow-current)"), ds.FocusRing, ds.Touch())
	navBarActions = ds.SX("display: flex; align-items: center; gap: var(--fw-space-xs); padding-inline-start: var(--fw-space-xs)")
)

// dial is the gauge the library's own bar uses as its mark.
func dial() h.Node {
	attr := func(s string) []h.Item {
		var out []h.Item
		for _, kv := range strings.Fields(s) {
			if k, v, ok := strings.Cut(kv, "="); ok {
				out = append(out, h.Attr(k, v))
			}
		}
		return out
	}
	el := func(tag, a string) h.Node { return h.Elem(tag, attr(a)...) }
	return h.Elem("svg", append(attr("viewBox=0 0 32 32"), h.Attr("viewBox", "0 0 32 32"), navBarMark, h.Aria("hidden", "true"),
		el("circle", "cx=16 cy=16 r=14 fill=none stroke=currentColor stroke-width=2"),
		el("line", "x1=16 y1=16 x2=23 y2=7 stroke=var(--fw-red) stroke-width=2.5 stroke-linecap=round"),
		el("circle", "cx=16 cy=16 r=2.5 fill=currentColor"))...)
}

// NavBar is the bar at the top of a site: the brand, the links with an inset
// underline under the current page, and trailing actions. Under the split width
// the links drop to their own scrolling row.
func NavBar(ctx context.Context, o NavBarOpts) h.Node {
	if ds.Dev {
		var p []string
		if o.Brand.Zero() && o.AriaLabel.Zero() {
			p = append(p, "has no Brand")
		}
		ids := make([]string, len(o.Links))
		for i, l := range o.Links {
			ids[i] = l.ID
			if l.Label.Zero() {
				p = append(p, "Links["+strconv.Itoa(i)+"] has no Label")
			}
			if l.Route == "" && l.Href == "" && l.OnClick == nil {
				p = append(p, "Links["+strconv.Itoa(i)+"] has no Route or Href")
			}
		}
		warn("NavBar", o.Common, append(p, duplicated("NavLink", ids)...))
	}
	id := o.ElementID(ctx, "navbar")
	home := o.BrandRoute
	if home == "" && o.BrandHref == "" {
		home = "/"
	}
	brand := []h.Item{navBarBrand, kit.Msg("wg.home").Attr(ctx, "aria-label")}
	if !o.AriaLabel.Zero() {
		brand = []h.Item{navBarBrand, o.AriaLabel.Attr(ctx, "aria-label")}
	}
	if !o.NoMark {
		if o.Mark != nil {
			brand = append(brand, o.Mark(ctx))
		} else {
			brand = append(brand, dial())
		}
	}
	brand = append(brand, o.Brand.Node(ctx), text(ctx, o.Version, "span", navBarVer))
	var logo h.Node
	if home != "" {
		logo = router.Link(home, brand...)
	} else {
		logo = h.A(append(brand, h.Href(o.BrandHref))...)
	}
	name := o.Label
	if name.Zero() {
		name = kit.Msg("wg.nav.primary")
	}
	links := []h.Item{navBarLinks, name.Attr(ctx, "aria-label")}
	for _, l := range o.Links {
		a := []h.Item{navBarLink, l.Label.Node(ctx)}
		if l.OnClick != nil {
			a = append(a, h.Click(l.OnClick))
		}
		if l.External {
			a = append(a, h.Target("_blank"), h.Rel("noopener noreferrer"))
		}
		if l.Current != nil {
			cur := l.Current
			a = append(a, h.BindAttr("aria-current", func(t *rx.Track) string {
				if cur(t) {
					return "page"
				}
				return ""
			}))
		}
		if l.Route != "" {
			links = append(links, router.Link(l.Route, a...))
		} else {
			links = append(links, h.A(append(a, h.Href(l.Href))...))
		}
	}
	inner := []h.Item{navBarInner, logo, h.Span(navBarGap, h.Aria("hidden", "true")), h.Nav(links...)}
	if o.Actions != nil {
		inner = append(inner, h.Div(navBarActions, o.Actions(ctx)))
	}
	items := append(box(ctx, kit.Common{ID: o.ID, Size: o.Size, SizeFn: o.SizeFn, Disabled: o.Disabled, Description: o.Description, Attrs: o.Attrs}, id, navBarStyle),
		h.Attr("data-sticky", strconv.FormatBool(o.Sticky)), h.Div(inner...))
	return o.Themed(h.Header(items...), true)
}

// ---- Footer --------------------------------------------------------------------

// FooterCell is one cell of the title block.
type FooterCell struct {
	Label kit.Text
	Value kit.Text
	Wide  bool // spans two cells on wide screens
	Links []FooterLink
}

// FooterLink is a link in a footer.
type FooterLink struct {
	Label    kit.Text
	Href     string
	Route    string
	External bool
}

// FooterOpts parameterises Footer.
type FooterOpts struct {
	kit.Common
	Label kit.Text // the name of the block; "Title block" when unset
	Cells []FooterCell
	Note  kit.Text // small print under the block
}

var (
	footStyle = sized("display: flex; flex-direction: column; gap: var(--fw-space-xs); min-width: 0; padding-block: var(--fw-space-block); color: var(--fw-fg); font-size: var(--c-text)")
	footBlock = ds.SX("display: grid; grid-template-columns: var(--fw-cols-cells); gap: var(--fw-border-width); background: var(--fw-border); border: var(--fw-line-rule)")
	footCell  = ds.SX("display: flex; flex-direction: column; gap: var(--fw-space-2xs); min-width: 0; padding: var(--fw-space-sm) var(--fw-space-cell); background: var(--fw-bg); overflow-wrap: break-word",
		css.Media(atLeast("--fw-bp-title"), css.AttrSel(`[data-wide="true"]`, ds.Decl("grid-column: span 2")...)))
	footLabel = ds.SX("margin: 0; font-size: var(--fw-text-xs); color: var(--fw-muted)")
	footValue = ds.SX("margin: 0; font-family: var(--fw-font-display); font-size: var(--fw-text-lg); font-weight: var(--fw-weight-medium); font-variant-numeric: tabular-nums; letter-spacing: var(--fw-tracking-numeric)")
	footLinks = ds.SX("display: flex; flex-wrap: wrap; gap: var(--fw-space-xs) var(--fw-space-md); margin: 0; padding: 0; list-style: none; font-family: var(--fw-font-body); font-weight: var(--fw-weight-regular)")
)

// Footer is the site's title block: a framed grid of labelled cells on hairline
// gaps, one of which can hold the links.
func Footer(ctx context.Context, o FooterOpts) h.Node {
	if ds.Dev {
		var p []string
		if len(o.Cells) == 0 {
			p = append(p, "Cells is empty")
		}
		for i, c := range o.Cells {
			if c.Label.Zero() {
				p = append(p, "Cells["+strconv.Itoa(i)+"] has no Label")
			}
		}
		warn("Footer", o.Common, p)
	}
	id := o.ElementID(ctx, "footer")
	name := o.Label
	if name.Zero() {
		name = kit.Msg("wg.titleblock")
	}
	grid := []h.Item{footBlock, h.Role("group"), name.Attr(ctx, "aria-label")}
	for _, c := range o.Cells {
		cell := []h.Item{footCell, h.Attr("data-wide", strconv.FormatBool(c.Wide)), h.P(footLabel, c.Label.Node(ctx))}
		if !c.Value.Zero() {
			cell = append(cell, h.P(footValue, c.Value.Node(ctx)))
		}
		if len(c.Links) > 0 {
			list := []h.Item{footLinks, footValue}
			for _, l := range c.Links {
				list = append(list, h.Li(Link(ctx, LinkOpts{Common: kit.Common{Size: o.Size}, Label: l.Label, Href: l.Href, Route: l.Route, External: l.External})))
			}
			cell = append(cell, h.Ul(list...))
		}
		grid = append(grid, h.Div(cell...))
	}
	items := append(box(ctx, o.Common, id, footStyle), h.Div(grid...), text(ctx, o.Note, "p", hintStyle))
	return o.Themed(h.Footer(items...), true)
}

// ---- AppShell ------------------------------------------------------------------

// AppShellOpts parameterises AppShell.
type AppShellOpts struct {
	kit.Common
	Header    func(context.Context) h.Node // usually a NavBar
	Side      func(context.Context) h.Node // usually a NavRail
	Main      func(context.Context) h.Node
	Footer    func(context.Context) h.Node
	SkipLabel kit.Text // the skip link; "Skip to content" when unset
	Fit       Fit      // how wide the main column grows
}

var (
	shellStyle = sized("display: flex; flex-direction: column; min-height: var(--fw-size-viewport); background: var(--fw-bg); color: var(--fw-fg); font-family: var(--fw-font-body); font-size: var(--c-text); line-height: var(--fw-leading-body)")
	shellBody  = ds.SX("display: flex; flex: 1; align-items: flex-start; min-width: 0", css.Media(belowSplit, ds.Decl("flex-direction: column; align-items: stretch")...))
	shellMain  = ds.SX("flex: 1; min-width: 0; padding-block: var(--fw-space-column); outline: none")
	shellSkip  = ds.SX("position: absolute; inset-inline-start: var(--fw-space-md); top: calc(-1 * var(--fw-size-bar)); z-index: var(--fw-z-toast)", css.Focus(ds.Decl("top: var(--fw-space-sm)")...))
)

// AppShell is the frame of a page: a skip link, the header, an optional side
// navigation, the main region and the footer. It fills at least the screen, so
// the footer rests at the bottom of a short page.
func AppShell(ctx context.Context, o AppShellOpts) h.Node {
	if ds.Dev {
		var p []string
		if o.Main == nil {
			p = append(p, "Main is nil, so the page is empty")
		}
		warn("AppShell", o.Common, p)
	}
	id := o.ElementID(ctx, "shell")
	var main h.ElRef
	skip := o.SkipLabel
	if skip.Zero() {
		skip = kit.Msg("wg.skip")
	}
	items := append(box(ctx, o.Common, id, shellStyle),
		kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{ID: id + "-skip", Attrs: []h.Item{shellSkip}}, Label: skip, OnClick: func() { main.Focus() }}),
		content(ctx, o.Header))
	body := []h.Item{shellBody}
	if o.Side != nil {
		body = append(body, o.Side(ctx))
	}
	body = append(body, h.Main(shellMain, h.ID(id+"-main"), h.TabIndex(-1), h.Ref(&main),
		Container(ctx, ContainerOpts{Fit: o.Fit, Body: o.Main})))
	items = append(items, h.Div(body...), content(ctx, o.Footer))
	return o.Themed(h.Div(items...), true)
}
