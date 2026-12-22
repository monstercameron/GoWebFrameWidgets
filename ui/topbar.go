package ui

import (
	"context"

	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/i18n"
	"github.com/monstercameron/GoWebFrameWerks/router"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
	"github.com/monstercameron/GoWebFrameWidgets/version"
	"github.com/monstercameron/GoWebFrameWidgets/widgets"
)

// The bar is the instrument head, drawn like the GoWebFrameWerks site: the page
// colour with a hairline under it, quiet links, and the signal-red mark under
// the current page.

var narrow = ds.BelowLG

var (
	barStyle = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("position: sticky; top: 0; z-index: var(--fw-z-sticky); background: var(--fw-bar-bg); color: var(--fw-bar-fg); border-bottom: var(--fw-line-subtle); font-family: var(--fw-font-body); padding-top: env(safe-area-inset-top)"), css.Media(ds.BelowMD, css.Decls("position: relative")), css.Media(ds.Short, css.Decls("position: relative")))
	}}
	// The bar's content is centred and follows the page width, so on an ultrawide
	// screen the brand and the controls stay together instead of at the far edges.
	barInner = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("position: relative; display: flex; flex-wrap: wrap; align-items: center; gap: var(--fw-space-xs) var(--fw-space-lg); min-height: var(--fw-size-bar); max-width: var(--fw-page-max); margin: 0 auto; padding-inline: var(--fw-inset-x)"), css.Media(narrow, css.Decls("padding-block: var(--fw-space-xs)")), css.Media(ds.AtXL, css.Decls("max-width: var(--fw-page-wide)")), css.Media(ds.At2XL, css.Decls("max-width: var(--fw-page-ultra)")))
	}}
	brandRow = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: inline-flex; align-items: center; gap: var(--fw-space-sm); color: var(--fw-bar-fg)"))
	}}
	brandTxt = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("margin: 0; font-family: var(--fw-font-display); font-size: var(--fw-text-xl); font-weight: var(--fw-weight-semibold); line-height: var(--fw-leading-none)"))
	}}
	verPlate = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("font-family: var(--fw-font-display); font-size: var(--fw-text-base); font-weight: var(--fw-weight-medium); color: var(--fw-muted); font-variant-numeric: tabular-nums"))
	}}
	tabsNav = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: flex; align-items: center; gap: var(--fw-space-2xs); margin-inline-start: auto"), css.Media(narrow, css.Decls("order: 4; flex-basis: 100%; margin-inline-start: 0; flex-wrap: wrap")))
	}}
	tabLink = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("padding: var(--fw-space-xs) var(--fw-space-sm); font-size: var(--fw-text-base); font-weight: var(--fw-weight-medium); color: var(--fw-bar-dim); text-decoration: none; border-radius: var(--fw-radius-sm); white-space: nowrap"),
			css.Hover(css.Decls("color: var(--fw-bar-fg); background: var(--fw-bar-hover)")), ds.FocusRing, ds.Touch(), css.Media(ds.Coarse, css.Decls("display: inline-flex; align-items: center")),
			css.AttrSel(`[aria-current="page"]`, css.Decls("color: var(--fw-bar-fg); box-shadow: var(--fw-shadow-current)")))
	}}

	rightGroup = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: flex; flex-wrap: wrap; align-items: center; gap: var(--fw-space-sm)"), css.Media(narrow, css.Decls("margin-inline-start: auto")))
	}}

	markSize = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("width: var(--fw-size-mark); height: var(--fw-size-mark)"))
	}}
	needle    = ds.Lazy{Build: func() css.Sheet { return css.Style(css.Decls("stroke: var(--fw-bar-accent)")) }}
	newsBadge = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("min-width: var(--fw-space-md); padding: 0 var(--fw-space-xs); text-align: center; font-family: var(--fw-font-body); font-size: var(--fw-text-xs); font-weight: var(--fw-weight-bold); background: var(--fw-signal); color: var(--fw-red-ink); border-radius: var(--fw-radius-full)"))
	}}
)

// TopBar renders the sticky top bar.
func TopBar(ctx context.Context, rc *router.Context, page string, mode *widgets.ModeToggle) h.Node {
	locale := rx.New(i18n.Locale(ctx)(rx.Untracked()))

	parts := []h.Item{barInner.Sheet(),
		h.Div(brandRow.Sheet(), dialMark(), h.P(brandTxt.Sheet(), h.T("GoWebFrame Widgets")), h.Span(verPlate.Sheet(), h.T(version.Current))),
		h.Nav(tabsNav.Sheet(), kit.Msg("bar.pages").Attr(ctx, "aria-label"),
			router.Link("/", tabLink.Sheet(), kit.Msg("bar.tokens").Node(ctx)),
			router.Link("/controls", tabLink.Sheet(), kit.Msg("bar.controls").Node(ctx)),
			router.Link("/widgets", tabLink.Sheet(), kit.Msg("bar.widgets").Node(ctx)),
			router.Link("/charts", tabLink.Sheet(), kit.Msg("bar.charts").Node(ctx)),
			router.Link("/layouts", tabLink.Sheet(), kit.Msg("bar.layouts").Node(ctx)))}

	langOpts := make([]kit.Option, len(supportedLocales))
	for i, l := range supportedLocales {
		langOpts[i] = kit.Option{Value: l[0], Label: kit.Lit(l[1])}
	}
	parts = append(parts,
		h.Div(rightGroup.Sheet(),
			kit.Segmented(ctx, kit.SegmentedOpts{Common: kit.Common{Size: kit.SizeSm}, Label: kit.Msg("bar.language"), Value: locale, Options: langOpts,
				OnChange: func(code string) { i18n.SetLocale(ctx, code) }}),
			mode.Node(ctx),
			newsDrawer(ctx)))
	return h.Header(barStyle.Sheet(), h.Div(parts...))
}

// dialMark is the small gauge logo: a dial ring with a signal-red needle.
func dialMark() h.Node {
	return sv("svg", "viewBox=0,0,32,32 aria-hidden=true",
		sv("circle", "cx=16 cy=16 r=14 fill=none stroke=currentColor stroke-width=2"),
		sv("line", "x1=16 y1=16 x2=23 y2=7 stroke-width=2.5 stroke-linecap=round", needle.Sheet()),
		sv("circle", "cx=16 cy=16 r=2.5 fill=currentColor"), markSize.Sheet())
}
