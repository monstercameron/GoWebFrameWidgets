package widgets

import (
	"cmp"
	"context"
	"strconv"
	"strings"

	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/router"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/web/observers"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/internal/feedback"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// The pieces a site is made of: the bar at the top, the colour mode
// button, the title block at the bottom and the shell around them.

// ---- NavBar --------------------------------------------------------------------

// NavLink is one link in a NavBar.
type NavLink struct {
	ID       string
	Label    kit.Text
	Href     string                       // a path in this app or a full URL; a path is current while the router is exactly there
	Current  rx.Getter[bool]              // overrides that: marks the link as the current page
	External bool                         // opens in a new tab, with a drawn mark and a spoken hint
	Trailing func(context.Context) h.Node // drawn after the label and hidden from assistive technology, such as a glyph
	NoMark   bool                         // External without the drawn mark; the spoken hint stays
	Show     NavShow                      // where the link appears; always when unset
	Attrs    []h.Item                     // extra attributes, such as lang, hreflang or data-*
	OnClick  func()
}

// NavShow chooses the widths at which a NavLink appears.
type NavShow string

// The NavLink placements.
const (
	// NavShowAlways shows the link at every width.
	NavShowAlways NavShow = ""
	// NavShowNarrow shows the link only below the split, where the bar folds.
	NavShowNarrow NavShow = "narrow"
	// NavShowWide shows the link only at the split and above.
	NavShowWide NavShow = "wide"
)

// NarrowMode controls how NavBar links behave below the split breakpoint.
type NarrowMode string

// The NavBar narrow layouts.
const (
	// NarrowScroll keeps the current horizontally scrolling link row.
	NarrowScroll NarrowMode = ""
	// NarrowWrap lets links flow onto multiple rows.
	NarrowWrap NarrowMode = "wrap"
	// NarrowDisclosure hides links behind a keyboard accessible menu button.
	NarrowDisclosure NarrowMode = "disclosure"
)

// NavMark is how a NavBar marks its current link.
type NavMark string

// The NavBar current-link marks.
const (
	// NavMarkBar draws an inset bar under the current link, as the
	// --fw-shadow-current token sets it. That token is the override to use.
	NavMarkBar NavMark = ""
	// NavMarkUnderline underlines the label of the current link only.
	NavMarkUnderline NavMark = "underline"
	// NavMarkNone draws no mark: the current link is bold and in the full text
	// colour, so it is told apart by weight as well as colour.
	NavMarkNone NavMark = "none"
)

// NavBarOpts parameterises NavBar.
type NavBarOpts struct {
	kit.Common
	Brand      kit.Text
	BrandLabel kit.Text                     // the brand link's name when not the visible text; must contain Brand (WCAG 2.5.3)
	BrandHref  string                       // where the brand goes: a path or a full URL; "/" when unset
	Mark       func(context.Context) h.Node // the logo; a dial gauge when nil
	NoMark     bool
	Version    kit.Text
	Label      kit.Text // the name of the navigation landmark; "Primary" when unset
	Links      []NavLink
	Trailing   func(context.Context) h.Node // what sits at the end, such as a ModeToggle
	// Sticky keeps the bar at the top while the page scrolls. The page then
	// scrolls what takes the focus clear of the bar, by the height it has.
	Sticky     bool
	NarrowMode NarrowMode
	// CurrentMark is how the current link is marked. The bar is drawn with
	// --fw-shadow-current, which stays the supported way to restyle it.
	CurrentMark NavMark
	// ScrollSpy marks the section of this page being read: the link whose
	// #fragment names it gets aria-current="location", drawn as the current page
	// is. The sections are the fragments of the links on the current path, and
	// the section read is the last whose top has passed a third of the viewport
	// (the last one at the end of the page). An explicit NavLink.Current wins.
	ScrollSpy bool
	MenuLabel kit.Text
	MenuOpen  *rx.Signal[bool]
	LinkGap   *Gap
	Fit       Fit
}

var (
	navBarStyle = ds.Lazy{Build: func() css.Sheet {
		return kit.SizedSheet(css.Decls("display: flex; justify-content: center; position: relative; z-index: var(--fw-z-sticky); background: var(--fw-bg); border-bottom: var(--fw-line-subtle); color: var(--fw-fg); font-size: var(--c-text)"),
			css.AttrSel(`[data-sticky="true"]`, css.Decls("position: sticky; top: 0")))
	}}
	// navBarInner leaves room for the bar's bottom border, so that the whole bar is
	// --fw-size-bar high, which is what everything placed under it counts on.
	navBarInner = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: flex; flex: 1 1 auto; flex-wrap: wrap; align-items: center; column-gap: var(--fw-space-nav); min-height: calc(var(--fw-size-bar) - var(--fw-border-width)); min-width: 0; max-width: var(--fw-size-page-site); box-sizing: border-box; padding-inline: var(--fw-gutter-site)"),
			css.AttrSel(`[data-fit="reading"]`, css.Decls("max-width: var(--fw-size-measure)")), css.AttrSel(`[data-fit="wide"]`, css.Decls("max-width: var(--fw-page-wide)")), css.AttrSel(`[data-fit="full"]`, css.Decls("max-width: none")),
			css.Media(belowSplit(), css.Decls("padding-top: var(--fw-space-brand)")))
	}}
	navBarBrand = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: inline-flex; align-items: center; gap: var(--fw-space-brand); color: var(--fw-fg); text-decoration: none; font-family: var(--fw-font-display); font-weight: var(--fw-weight-brand); font-size: var(--fw-text-brand); border-radius: var(--fw-radius-sm)"), css.Media(belowSplit(), css.Decls("font-size: var(--fw-text-brand-narrow)")), ds.FocusRing, ds.Touch())
	}}
	navBarMark = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("flex: none; width: var(--fw-size-bar-mark); height: var(--fw-size-bar-mark)"))
	}}
	navBarVer = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("font-family: var(--fw-font-display); font-size: var(--fw-text-base); font-weight: var(--fw-weight-medium); color: var(--fw-muted)"))
	}}
	navBarLinks = ds.Lazy{Build: func() css.Sheet {
		// The links have a content basis and wrap inside themselves, so when they
		// do not fit beside the brand they move to a row of their own rather than
		// drawing over it.
		return css.Style(css.Decls("display: flex; flex: 1 1 auto; flex-wrap: wrap; justify-content: flex-end; align-items: center; gap: var(--fw-space-2xs); min-width: 0"),
			css.AttrSel(`[data-link-gap=""]`, css.Decls("gap: var(--fw-space-md)")),
			css.AttrSel(`[data-link-gap="none"]`, css.Decls("gap: 0")), css.AttrSel(`[data-link-gap="xs"]`, css.Decls("gap: var(--fw-space-xs)")), css.AttrSel(`[data-link-gap="sm"]`, css.Decls("gap: var(--fw-space-sm)")), css.AttrSel(`[data-link-gap="lg"]`, css.Decls("gap: var(--fw-space-lg)")), css.AttrSel(`[data-link-gap="xl"]`, css.Decls("gap: var(--fw-space-xl)")), css.AttrSel(`[data-link-gap="links"]`, css.Decls("gap: var(--fw-space-links)")),
			css.Media(belowSplit(), css.Decls("order: 3; flex: none; flex-wrap: nowrap; justify-content: flex-start; width: 100%; gap: 0; overflow-x: auto; padding: var(--fw-pad-nav-narrow)")),
			css.Media(belowSplit(), css.AttrSel(`[data-narrow-mode="wrap"]`, css.Decls("flex-wrap: wrap; overflow: visible"))),
			css.Media(belowSplit(), css.AttrSel(`[data-narrow-mode="disclosure"]`, css.Decls("display: none; flex-direction: column; align-items: stretch; width: 100%; overflow: visible")), css.AttrSel(`[data-menu-open="true"]`, css.Decls("display: flex"))))
	}}
	// navBarGap pushes the actions to the end once the links have their own row.
	navBarGap = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: none"), css.Media(belowSplit(), css.Decls("display: block; flex: 1")))
	}}
	navBarLink = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("padding: var(--fw-pad-nav-link); color: var(--fw-fg-soft); text-decoration: none; font-size: var(--fw-text-base); font-weight: var(--fw-weight-medium); border-radius: var(--fw-radius-sm); white-space: nowrap"),
			css.Media(below("--fw-bp-narrow"), css.Decls("flex: 1 0 auto; padding: var(--fw-pad-nav-link-slim); text-align: center; font-size: var(--fw-text-md)")),
			motion(css.Transition("var(--fw-transition-fill), var(--fw-transition-shadow)")),
			pointerHover(css.Decls("color: var(--fw-fg); background: var(--fw-subtle-hover)")),
			currentLink("page"), currentLink("location"),
			css.Media(atLeast("--fw-bp-split"), css.AttrSel(`[data-show="narrow"]`, css.Decls("display: none"))),
			css.Media(belowSplit(), css.AttrSel(`[data-show="wide"]`, css.Decls("display: none"))),
			ds.FocusRing, ds.Touch())
	}}
	navBarCommand = ds.Lazy{Build: func() css.Sheet {
		return css.Style(navBarLink.Sheet(), css.Decls("appearance: none; border: 0; background: transparent; font: inherit; cursor: pointer"), pointerHover(css.Decls("color: var(--fw-fg); background: var(--fw-subtle-hover)")), ds.FocusRing, ds.Touch())
	}}
	navBarMenu = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: none; align-items: center; gap: var(--fw-space-xs); border: 0; padding: var(--fw-pad-control-sm); color: var(--fw-fg); background: transparent; font: inherit; cursor: pointer"), ds.FocusRing, ds.Touch(),
			css.Media(belowSplit(), css.Decls("display: inline-flex")))
	}}
	navBarActions = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: flex; align-items: center; gap: var(--fw-space-xs); padding-inline-start: var(--fw-space-actions)"))
	}}
)

// currentLink draws the current link of a NavBar. A page and a section of the
// page (aria-current="location") look the same.
func currentLink(state string) css.Rule {
	return css.AttrSel(`[aria-current="`+state+`"]`, css.Decls("color: var(--fw-fg); box-shadow: var(--fw-shadow-current)"),
		css.AttrSel(`[data-mark="underline"]`, css.Decls("box-shadow: none; text-decoration: underline; text-decoration-color: var(--fw-bar-accent); text-decoration-thickness: var(--fw-border-width-strong); text-underline-offset: var(--fw-size-underline-offset)")),
		css.AttrSel(`[data-mark="none"]`, css.Decls("box-shadow: none; font-weight: var(--fw-weight-bold)")))
}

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
	return h.Elem("svg", append(attr("viewBox=0 0 32 32"), h.Attr("viewBox", "0 0 32 32"), navBarMark.Sheet(), h.Aria("hidden", "true"),
		el("circle", "cx=16 cy=16 r=14 fill=none stroke=currentColor stroke-width=2"),
		el("line", "x1=16 y1=16 x2=23 y2=7 stroke=var(--fw-signal) stroke-width=2.5 stroke-linecap=round"),
		el("circle", "cx=16 cy=16 r=2.5 fill=currentColor"))...)
}

// NavBar is the bar at the top of a site: the brand, the links with an inset
// underline under the current page, and trailing actions. Under the split width
// the links drop to their own scrolling row.
func NavBar(ctx context.Context, o NavBarOpts) h.Node {
	if ds.Dev {
		warn("NavBar", o.Common, o.problems())
	}
	id := o.ElementID(ctx, "navbar")
	mode := o.NarrowMode
	menuOpen := signal(o.MenuOpen, false)
	menuRef := &h.ElRef{}
	home := cmp.Or(o.BrandHref, "/")
	brand := []h.Item{navBarBrand.Sheet()}
	switch {
	case !o.BrandLabel.Zero():
		brand = append(brand, o.BrandLabel.Attr(ctx, "aria-label"))
	case o.Brand.Zero():
		// A mark alone has no name of its own.
		brand = append(brand, kit.Msg("wg.home").Attr(ctx, "aria-label"))
	}
	if !o.NoMark {
		if o.Mark != nil {
			brand = append(brand, o.Mark(ctx))
		} else {
			brand = append(brand, dial())
		}
	}
	brand = append(brand, o.Brand.Node(ctx), text(ctx, o.Version, "span", navBarVer.Sheet()))
	logo := router.Link(home, brand...)
	name := o.Label
	if !o.AriaLabel.Zero() {
		name = o.AriaLabel
	}
	if name.Zero() {
		name = kit.Msg("wg.nav.primary")
	}
	rc := router.From(ctx)
	var section *rx.Signal[string]
	if o.ScrollSpy {
		section = rx.New("")
		if rc != nil {
			watchScrollSpy(ctx, rc, o.Links, section)
		}
	}
	links := []h.Item{navBarLinks.Sheet(), feedback.Enter(o.Common, menuOpen.Get, "fade"), h.ID(id + "-links"), name.Attr(ctx, "aria-label"), h.Attr("data-narrow-mode", string(mode)), h.Attr("data-link-gap", siteGapValue(o.LinkGap)), h.BindAttr("data-menu-open", flag(menuOpen.Get))}
	for _, l := range o.Links {
		style := navBarLink.Sheet()
		if l.Href == "" && l.OnClick != nil {
			style = navBarCommand.Sheet()
		}
		a := []h.Item{style, l.Label.Node(ctx)}
		if l.Trailing != nil {
			a = append(a, h.Span(h.Aria("hidden", "true"), l.Trailing(ctx)))
		}
		if l.ID != "" {
			a = append(a, h.ID(l.ID))
		}
		if o.CurrentMark != NavMarkBar {
			a = append(a, h.Attr("data-mark", string(o.CurrentMark)))
		}
		if l.Show != NavShowAlways {
			a = append(a, h.Attr("data-show", string(l.Show)))
		}
		a = append(a, l.Attrs...)
		if l.External && !l.NoMark {
			a = append(a, kit.NewTabMark())
		}
		if l.External {
			a = append(a, kit.NewTabHint(ctx))
		}
		if l.OnClick != nil || mode == NarrowDisclosure {
			a = append(a, h.Click(func() {
				if l.OnClick != nil {
					l.OnClick()
				}
				if mode == NarrowDisclosure {
					menuOpen.Set(false)
					if l.Href == "" {
						menuRef.Focus()
					}
				}
			}))
		}
		if l.External {
			a = append(a, h.Target("_blank"), h.Rel("noopener noreferrer"))
		}
		// Reading the path re-runs these bindings after the router's own mark
		// when the page changes, so they have the last word.
		if l.Current != nil {
			cur := l.Current
			a = append(a, h.BindAttr("aria-current", func(t *rx.Track) string {
				if rc != nil {
					rc.Path(t)
				}
				if cur(t) {
					return "page"
				}
				return ""
			}))
		} else if linkPath, frag, ok := fragmentLink(l.Href); ok {
			// The router marks a link by its path alone, which would mark every
			// section link on the page. A section is current only as the spy says.
			a = append(a, h.BindAttr("aria-current", func(t *rx.Track) string {
				current := ""
				if rc != nil {
					current = rc.Path(t)
				}
				if section != nil && onLinkPath(linkPath, current) && section.Get(t) == frag {
					return "location"
				}
				return ""
			}))
		}
		if l.Href == "" && l.OnClick != nil {
			links = append(links, h.Button(append(a, h.Type("button"))...))
		} else if l.Href == "" {
			links = append(links, h.Span(a...))
		} else {
			links = append(links, router.Link(l.Href, a...))
		}
	}
	innerItems := []h.Item{navBarInner.Sheet(), h.Attr("data-fit", string(o.Fit)), logo, h.Span(navBarGap.Sheet(), h.Aria("hidden", "true"))}
	if mode == NarrowDisclosure {
		label := o.MenuLabel
		if label.Zero() {
			label = kit.Msg("wg.nav.menu")
		}
		innerItems = append(innerItems, kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{ID: id + "-menu", Size: kit.SizeSm, Attrs: []h.Item{navBarMenu.Sheet(), h.Ref(menuRef), h.Attr("aria-controls", id+"-links"), h.BindAttr("aria-expanded", func(t *rx.Track) string {
			if menuOpen.Get(t) {
				return "true"
			}
			return "false"
		})}}, Label: label, OnClick: func() { menuOpen.Set(!menuOpen.Peek()) }}))
	}
	innerItems = append(innerItems, h.Nav(links...))
	inner := innerItems
	if o.Trailing != nil {
		inner = append(inner, h.Div(navBarActions.Sheet(), o.Trailing(ctx)))
	}
	items := append(box(ctx, kit.Common{ID: o.ID, Size: o.Size, SizeFn: o.SizeFn, Disabled: o.Disabled, Description: o.Description, Motion: o.Motion, Attrs: o.Attrs}, id, navBarStyle.Sheet()),
		h.Attr("data-sticky", strconv.FormatBool(o.Sticky)), h.Div(inner...))
	if o.Sticky {
		items = append(items, h.Data("navbar-sticky", "true"), h.OnMount(followNavBar))
	}
	if mode == NarrowDisclosure {
		// On the bar, not the links, so Escape works from the menu button too.
		// Without an open menu it is left alone for whatever else handles it.
		items = append(items, h.OnKeyDown(func(e h.Event) {
			if e.Key() == "Escape" && menuOpen.Peek() {
				e.PreventDefault()
				e.StopPropagation()
				menuOpen.Set(false)
				menuRef.Focus()
			}
		}))
	}
	return o.Themed(h.Header(items...), true)
}

func siteGapValue(gap *Gap) string {
	if gap == nil {
		return "default"
	}
	return string(*gap)
}

// ---- Footer --------------------------------------------------------------------

// FooterCell is one cell of the title block.
type FooterCell struct {
	Label         kit.Text
	Value         kit.Text
	Body          func(context.Context) h.Node
	Wide          bool // spans two cells on wide screens
	Links         []FooterLink
	LinkDirection FlowDirection
}

// FooterVariant selects the footer cell treatment.
type FooterVariant string

// The footer layouts.
const (
	// FooterRuled keeps the framed cell grid.
	FooterRuled FooterVariant = ""
	// FooterPlain renders unframed columns.
	FooterPlain FooterVariant = "plain"
)

// FooterLink is a link in a footer.
type FooterLink struct {
	Label    kit.Text
	Href     string // a path in this app or a full URL
	External bool
	NoMark   bool     // External without the drawn arrow
	Attrs    []h.Item // extra attributes, such as listeners
}

// FooterOpts parameterises Footer.
type FooterOpts struct {
	kit.Common
	Label       kit.Text // the name of the block; "Title block" when unset
	Cells       []FooterCell
	Note        kit.Text // small print under the block
	Variant     FooterVariant
	CellPadding *Padding
	ColumnGap   Gap
}

var (
	footStyle = ds.Lazy{Build: func() css.Sheet {
		return kit.SizedSheet(css.Decls("display: flex; flex-direction: column; gap: var(--fw-space-xs); min-width: 0; padding-block: var(--fw-space-block); color: var(--fw-fg); font-size: var(--c-text)"))
	}}
	footBlock = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: grid; grid-template-columns: var(--fw-cols-cells); gap: var(--fw-border-width); background: var(--fw-border); border: var(--fw-line-rule)"), css.AttrSel(`[data-variant="plain"]`, css.Decls("gap: var(--w-column-gap, var(--fw-space-md)); background: transparent; border: 0; grid-template-columns: var(--fw-cols-cards)")), css.AttrSel(`[data-column-gap="none"]`, css.Decls("--w-column-gap: 0")), css.AttrSel(`[data-column-gap="xs"]`, css.Decls("--w-column-gap: var(--fw-space-xs)")), css.AttrSel(`[data-column-gap="sm"]`, css.Decls("--w-column-gap: var(--fw-space-sm)")), css.AttrSel(`[data-column-gap="lg"]`, css.Decls("--w-column-gap: var(--fw-space-lg)")), css.AttrSel(`[data-column-gap="xl"]`, css.Decls("--w-column-gap: var(--fw-space-xl)")))
	}}
	footCell = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: flex; flex-direction: column; gap: var(--fw-space-foot); min-width: 0; padding: var(--fw-pad-foot); background: var(--fw-bg); overflow-wrap: break-word"), css.AttrSel(`[data-variant="plain"]`, css.Decls("padding: var(--w-cell-padding, var(--fw-space-md)); background: transparent")), css.AttrSel(`[data-cell-padding="none"]`, css.Decls("--w-cell-padding: 0")), css.AttrSel(`[data-cell-padding="sm"]`, css.Decls("--w-cell-padding: var(--fw-space-sm)")), css.AttrSel(`[data-cell-padding="lg"]`, css.Decls("--w-cell-padding: var(--fw-space-lg)")),
			css.Media(atLeast("--fw-bp-title"), css.AttrSel(`[data-wide="true"]`, css.Decls("grid-column: span 2"))))
	}}
	footLabel = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("margin: 0; font-size: var(--fw-text-xs); color: var(--fw-muted)"))
	}}
	footValue = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("margin: 0; font-family: var(--fw-font-display); font-size: var(--fw-text-lg); font-weight: var(--fw-weight-medium); font-variant-numeric: tabular-nums; letter-spacing: var(--fw-tracking-numeric)"))
	}}
	// footItem makes the link a flex item, so it is a block with its own line height.
	footItem  = ds.Lazy{Build: func() css.Sheet { return css.Style(css.Decls("display: flex")) }}
	footLinks = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: flex; flex-wrap: wrap; gap: var(--fw-space-links); margin: 0; padding: 0; list-style: none; font-family: var(--fw-font-body); font-weight: var(--fw-weight-regular)"), css.AttrSel(`[data-link-direction="column"]`, css.Decls("flex-direction: column; align-items: flex-start")))
	}}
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
		p = append(p, unknownValue("Variant", o.Variant, FooterRuled, FooterPlain)...)
		p = append(p, unknownValue("ColumnGap", o.ColumnGap, GapMD, GapNone, GapXS, GapSM, GapLG, GapXL, GapLinks)...)
		warn("Footer", o.Common, p)
	}
	id := o.ElementID(ctx, "footer")
	name := o.Label
	if name.Zero() {
		name = kit.Msg("wg.titleblock")
	}
	grid := []h.Item{footBlock.Sheet(), h.Attr("data-variant", string(o.Variant)), h.Attr("data-column-gap", string(o.ColumnGap)), h.Role("group"), name.Attr(ctx, "aria-label")}
	if o.CellPadding != nil {
		grid = append(grid, h.Attr("data-cell-padding", string(*o.CellPadding)))
	}
	for _, c := range o.Cells {
		cell := []h.Item{footCell.Sheet(), h.Attr("data-variant", string(o.Variant)), h.Attr("data-wide", strconv.FormatBool(c.Wide)), h.P(footLabel.Sheet(), c.Label.Node(ctx))}
		if o.CellPadding != nil {
			cell = append(cell, h.Attr("data-cell-padding", string(*o.CellPadding)))
		}
		if !c.Value.Zero() {
			cell = append(cell, h.P(footValue.Sheet(), c.Value.Node(ctx)))
		}
		if c.Body != nil {
			cell = append(cell, c.Body(ctx))
		}
		if len(c.Links) > 0 {
			list := []h.Item{footLinks.Sheet(), footValue.Sheet(), h.Attr("data-link-direction", string(c.LinkDirection))}
			for _, l := range c.Links {
				list = append(list, h.Li(footItem.Sheet(), kit.Link(ctx, kit.LinkOpts{Common: kit.Common{Size: o.Size, SizeFn: o.SizeFn, Disabled: o.Disabled, Attrs: l.Attrs}, Label: l.Label, Href: l.Href, External: l.External, NoMark: l.NoMark, Inherit: true, Standalone: true})))
			}
			cell = append(cell, h.Ul(list...))
		}
		grid = append(grid, h.Div(cell...))
	}
	items := append(box(ctx, o.Common, id, footStyle.Sheet()), h.Div(grid...), text(ctx, o.Note, "p", hintStyle.Sheet()))
	return o.Themed(h.Footer(items...), true)
}

// ---- AppShell ------------------------------------------------------------------

// AppShellOpts parameterises AppShell.
type AppShellOpts struct {
	kit.Common
	Header func(context.Context) h.Node // usually a NavBar
	// Side is usually a NavRail. With NarrowSideDrawer it is drawn again when the
	// drawer opens; the column is taken out first, so an ID inside it stays unique.
	Side       func(context.Context) h.Node
	Main       func(context.Context) h.Node
	Footer     func(context.Context) h.Node
	BottomBar  func(context.Context) h.Node // usually a BottomBar; the page keeps clear of it while it shows
	SkipLabel  kit.Text                     // the skip link; "Skip to content" when unset
	Fit        Fit                          // how wide the main column grows
	Embedded   bool                         // fit the parent and omit the page-level main landmark
	NarrowSide NarrowSide
	SideOpen   *rx.Signal[bool]
	// HideSideTrigger leaves the drawer button under the header out, for an app
	// that opens the drawer itself through SideOpen.
	HideSideTrigger bool
	SideLabel       kit.Text
	SidePosition    SidePosition
	MainPadding     *Padding
	MainGutter      Gutter
}

// NarrowSide controls how AppShell presents side content on narrow screens.
type NarrowSide string

// The narrow side layouts.
const (
	// NarrowSideStacked keeps side content above the main region.
	NarrowSideStacked NarrowSide = ""
	// NarrowSideDrawer opens side content in a modal drawer.
	NarrowSideDrawer NarrowSide = "drawer"
)

// SidePosition places the side region on a logical edge of the main region.
type SidePosition string

// The side positions.
const (
	// SideStart places side content before main content.
	SideStart SidePosition = ""
	// SideEnd places side content after main content.
	SideEnd SidePosition = "end"
)

var (
	shellStyle = ds.Lazy{Build: func() css.Sheet {
		return kit.SizedSheet(css.Decls("display: flex; flex-direction: column; min-height: var(--fw-size-viewport); background: var(--fw-bg); color: var(--fw-fg); font-family: var(--fw-font-body); font-size: var(--c-text); line-height: var(--fw-leading-body)"),
			css.AttrSel(`[data-embedded="true"]`, css.Decls("position: relative; min-height: 0")),
			css.AttrSel(`[data-has-bottom-bar="true"]`, css.Decls("padding-block-end: var(--w-bottom-bar-space, var(--fw-inset-bar))")))
	}}
	shellBody = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: flex; flex: 1; align-items: flex-start; min-width: 0"), css.Media(belowSplit(), css.Decls("flex-direction: column; align-items: stretch")))
	}}
	shellMain = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("flex: 1; min-width: 0; padding-block: var(--fw-space-column); outline: none; font-size: var(--fw-text-body)"), css.AttrSel(`[data-side-position="end"]`, css.Decls("order: 1")), css.AttrSel(`[data-main-padding="none"]`, css.Decls("padding-block: 0")), css.AttrSel(`[data-main-padding="sm"]`, css.Decls("padding-block: var(--fw-space-sm)")), css.AttrSel(`[data-main-padding="lg"]`, css.Decls("padding-block: var(--fw-space-lg)")))
	}}
	shellSide = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: block; flex: none; align-self: stretch"), css.AttrSel(`[data-side-position="end"]`, css.Decls("order: 2")), css.Media(belowSplit(), css.AttrSel(`[data-narrow-side="drawer"]`, css.Decls("display: none"))))
	}}
	shellSideTrigger = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: none; align-items: center; gap: var(--fw-space-xs)"), ds.Touch(), ds.FocusRing,
			css.Media(belowSplit(), css.Decls("display: inline-flex")))
	}}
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
		p = append(p, unknownValue("NarrowSide", o.NarrowSide, NarrowSideStacked, NarrowSideDrawer)...)
		p = append(p, unknownValue("SidePosition", o.SidePosition, SideStart, SideEnd)...)
		p = append(p, unknownValue("Fit", o.Fit, FitSite, FitReading, FitWide, FitFull)...)
		p = append(p, unknownValue("MainGutter", o.MainGutter, GutterSite, GutterNone, GutterCompact, GutterRoomy)...)
		if o.HideSideTrigger && o.NarrowSide != NarrowSideDrawer {
			p = append(p, "HideSideTrigger only applies to NarrowSideDrawer")
		} else if o.HideSideTrigger && o.SideOpen == nil {
			p = append(p, "HideSideTrigger is set and SideOpen is nil, so nothing can open the side drawer")
		}
		warn("AppShell", o.Common, p)
	}
	id := o.ElementID(ctx, "shell")
	sideOpen := signal(o.SideOpen, false)
	sideLabel := o.SideLabel
	if sideLabel.Zero() {
		sideLabel = kit.Msg("wg.nav.side")
	}
	var main h.ElRef
	var sideTrigger h.ElRef
	items := append(box(ctx, o.Common, id, shellStyle.Sheet()),
		SkipLink(ctx, SkipLinkOpts{Common: kit.Common{ID: id + "-skip"}, Target: id + "-main", Label: o.SkipLabel}))
	if o.BottomBar != nil {
		items = append(items, h.Data("has-bottom-bar", "true"))
	}
	header := content(ctx, o.Header)
	body := []h.Item{shellBody.Sheet(), h.Attr("data-narrow-side", string(o.NarrowSide)), h.Attr("data-side-position", string(o.SidePosition))}
	if o.Side != nil {
		if o.NarrowSide == NarrowSideDrawer {
			wide := observers.MatchMedia(ctx, "(min-width: "+ds.Value("--fw-bp-split")+")")
			rx.WatchSync(ctx, func(t *rx.Track) {
				if wide(t) && sideOpen.Get(t) {
					sideOpen.Set(false)
				}
			})
			// CSS hides the column on a narrow screen, whose width the server does not
			// know. It leaves the page when the drawer first opens, and comes back only
			// on a wide screen: while a closing drawer slides out it is still there.
			column := rx.New(true)
			rx.WatchSync(ctx, func(t *rx.Track) {
				if wide(t) {
					column.Set(true)
				} else if sideOpen.Get(t) {
					column.Set(false)
				}
			})
			body = append(body, h.If(column.Get, func(ctx context.Context) h.Node {
				return h.Div(shellSide.Sheet(), h.Attr("data-narrow-side", string(o.NarrowSide)), h.Attr("data-side-position", string(o.SidePosition)), o.Side(ctx))
			}))
			lastOpen := false
			rx.WatchSync(ctx, func(t *rx.Track) {
				isOpen := sideOpen.Get(t)
				if lastOpen && !isOpen {
					if wide(t) {
						// The modal trap restores its previous focus on close.
						// Wait until it releases the rest of the page.
						rx.AfterCommit(ctx, func() {
							if !sideOpen.Peek() {
								main.Focus()
							}
						})
					} else if !o.HideSideTrigger {
						// Without the trigger, the trap returns focus to what opened it.
						sideTrigger.Focus()
					}
				}
				lastOpen = isOpen
			})
			edge := EdgeStart
			if o.SidePosition == SideEnd {
				edge = EdgeEnd
			}
			panel, panelID := drawer(ctx, DrawerOpts{SurfaceOpts: SurfaceOpts{Common: kit.Common{ID: id + "-side-drawer", Mode: o.Common.Mode, AriaLabel: sideLabel}, Open: sideOpen, Title: sideLabel, Body: o.Side}, Edge: edge})
			body = append(body, panel)
			if !o.HideSideTrigger {
				header = h.Div(header, kit.Button(ctx, kit.ButtonOpts{
					Common: kit.Common{ID: id + "-side-trigger", AriaLabel: sideLabel, Attrs: []h.Item{
						shellSideTrigger.Sheet(), h.Ref(&sideTrigger), h.Aria("controls", panelID), h.Aria("haspopup", "dialog"),
						h.BindAttr("aria-expanded", flag(sideOpen.Get)),
					}},
					Label: sideLabel, OnClick: func() { sideOpen.Set(!sideOpen.Peek()) },
				}))
			}
		} else {
			body = append(body, h.Div(shellSide.Sheet(), h.Attr("data-side-position", string(o.SidePosition)), o.Side(ctx)))
		}
	}
	items = append(items, header)
	tag := "main"
	if o.Embedded {
		tag = "div"
		items = append(items, h.Data("embedded", "true"))
	}
	mainAttrs := []h.Item{shellMain.Sheet(), h.ID(id + "-main"), h.TabIndex(-1), h.Ref(&main), h.Attr("data-side-position", string(o.SidePosition))}
	if o.MainPadding != nil {
		mainAttrs = append(mainAttrs, h.Attr("data-main-padding", string(*o.MainPadding)))
	}
	body = append(body, h.Elem(tag, append(mainAttrs,
		Container(ctx, ContainerOpts{Fit: o.Fit, Gutter: o.MainGutter, Body: o.Main}))...))
	items = append(items, h.Div(body...))
	if o.BottomBar != nil {
		items = append(items, o.BottomBar(ctx))
	}
	items = append(items, content(ctx, o.Footer))
	return o.Themed(h.Div(items...), true)
}
