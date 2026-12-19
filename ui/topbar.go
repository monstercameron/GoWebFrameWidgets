package ui

import (
	"context"
	"strconv"

	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/i18n"
	"github.com/monstercameron/GoWebFrameWerks/router"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
	"github.com/monstercameron/GoWebFrameWidgets/pages"
	"github.com/monstercameron/GoWebFrameWidgets/version"
)

// The bar is the instrument head: a fixed dark strip. Instead of styling its
// controls separately, the bar re-points the colour tokens at its own ink, so
// every kit control inside it adopts the bar palette on its own.
const barScope = "--fw-fg: var(--fw-bar-fg); --fw-fg-soft: var(--fw-bar-fg); --fw-muted: var(--fw-bar-dim); --fw-bg: var(--fw-bar-bg); " +
	"--fw-surface-elev: var(--fw-bar-well); --fw-surface-alt: var(--fw-bar-well); --fw-surface-hover: var(--fw-bar-hover); --fw-subtle-hover: var(--fw-bar-hover); " +
	"--fw-border: var(--fw-bar-line); --fw-border-strong: var(--fw-bar-line); --fw-focus: var(--fw-bar-fg); --fw-cyan: var(--fw-bar-fg); --fw-cyan-ink: var(--fw-bar-bg)"

var narrow = ds.BelowLG

var (
	barStyle = ds.SX(barScope+"; position: sticky; top: 0; z-index: var(--fw-z-sticky); padding-block: var(--fw-space-sm); background: var(--fw-bar-bg); color: var(--fw-bar-fg); border-bottom: var(--fw-border-width-accent) solid var(--fw-red); font-family: var(--fw-font-body); padding-top: max(var(--fw-space-sm), env(safe-area-inset-top))", css.Media(ds.BelowMD, ds.Decl("position: relative")...), css.Media(ds.Short, ds.Decl("position: relative")...))
	// The bar's content is centred and follows the page width, so on an ultrawide
	// screen the brand and the controls stay together instead of at the far edges.
	barInner = ds.SX("position: relative; display: flex; flex-wrap: wrap; align-items: center; gap: var(--fw-space-sm) var(--fw-space-md); max-width: var(--fw-page-max); margin: 0 auto; padding-inline: var(--fw-inset-x)", css.Media(ds.AtXL, ds.Decl("max-width: var(--fw-page-wide)")...), css.Media(ds.At2XL, ds.Decl("max-width: var(--fw-page-ultra)")...))
	brandRow = ds.SX("display: flex; flex-wrap: wrap; align-items: center; gap: var(--fw-space-sm); margin-inline-end: auto")
	brandTxt = ds.SX("margin: 0; font-family: var(--fw-font-display); font-size: var(--fw-text-2xl); font-weight: var(--fw-weight-semibold); line-height: var(--fw-leading-none)", css.Media(ds.BelowMD, ds.Decl("font-size: var(--fw-text-xl)")...))
	verPlate = ds.SX("font-family: var(--fw-font-code); font-size: var(--fw-text-xs); padding: var(--fw-space-2xs) var(--fw-space-xs); border: var(--fw-border-width) solid var(--fw-bar-line); border-radius: var(--fw-radius-sm); color: var(--fw-bar-dim); font-variant-numeric: tabular-nums")
	tabsNav  = ds.SX("display: flex; flex-wrap: wrap; gap: var(--fw-space-2xs); margin-inline-start: var(--fw-space-sm)", css.Media(ds.BelowMD, ds.Decl("margin-inline-start: 0; flex-basis: 100%; flex-wrap: nowrap; overflow-x: auto")...))
	tabLink  = ds.SX("padding: var(--fw-space-xs) var(--fw-space-sm); font-size: var(--fw-text-base); font-weight: var(--fw-weight-medium); color: var(--fw-bar-dim); text-decoration: none; border-radius: var(--fw-radius-md)",
		ds.Hover("color: var(--fw-bar-fg)"), ds.FocusRing, ds.Touch(), css.Media(ds.Coarse, ds.Decl("display: inline-flex; align-items: center; white-space: nowrap")...),
		ds.Attr(`[aria-current="page"]`, "color: var(--fw-bar-fg); background: var(--fw-bar-press); font-weight: var(--fw-weight-semibold)"))

	filterNav = ds.SX("display: flex; flex-wrap: wrap; align-items: center; gap: var(--fw-space-sm) var(--fw-space-lg)",
		css.Media(narrow, ds.Decl("display: none; flex-basis: 100%; min-width: 0; order: 5; flex-direction: column; align-items: stretch; padding-top: var(--fw-space-sm); border-top: var(--fw-border-width) solid var(--fw-bar-line)")...),
		ds.Attr(`[data-open="true"]`, "display: flex"))
	toggleWrap = ds.SX("display: none", css.Media(narrow, ds.Decl("display: block")...))
	rightGroup = ds.SX("display: flex; flex-wrap: wrap; align-items: center; gap: var(--fw-space-sm)")

	markSize  = ds.SX("width: var(--fw-size-mark); height: var(--fw-size-mark)")
	needle    = ds.SX("stroke: var(--fw-bar-accent)")
	newsBadge = ds.SX("min-width: var(--fw-space-md); padding: 0 var(--fw-space-xs); text-align: center; font-family: var(--fw-font-body); font-size: var(--fw-text-xs); font-weight: var(--fw-weight-bold); background: var(--fw-red); color: var(--fw-red-ink); border-radius: var(--fw-radius-full)")
)

// TopBar renders the sticky top bar. filter is non-nil on the widgets page.
func TopBar(ctx context.Context, rc *router.Context, page string, filter *pages.Filter) h.Node {
	filtersOpen := rx.New(false)
	locale := rx.New(i18n.Locale(ctx)(rx.Untracked()))

	parts := []h.Item{barInner,
		h.Div(brandRow, dialMark(), h.P(brandTxt, h.T("GoWebFrame Widgets")), h.Span(verPlate, h.T("v"+version.Current)),
			h.Nav(tabsNav, kit.Msg("bar.pages").Attr(ctx, "aria-label"),
				tab(ctx, rc, page, "tokens", "/", "bar.tokens"),
				tab(ctx, rc, page, "controls", "/controls", "bar.controls"),
				tab(ctx, rc, page, "widgets", "/widgets", "bar.widgets")))}

	if filter != nil {
		parts = append(parts, h.Div(toggleWrap, kit.Button(ctx, kit.ButtonOpts{
			Common: kit.Common{Size: kit.SizeSm, Attrs: []h.Item{
				h.Aria("controls", "widget-filters"),
				h.BindAttr("aria-expanded", func(t *rx.Track) string { return strconv.FormatBool(filtersOpen.Get(t)) })}},
			Label: kit.Msg("bar.filters"), Variant: kit.Secondary,
			OnClick: func() { filtersOpen.Update(func(v bool) bool { return !v }) }})))
		typeOpts := make([]kit.Option, len(pages.Types))
		for i, t := range pages.Types {
			typeOpts[i] = kit.Option{Value: t, Label: kit.Msg("type." + t)}
		}
		parts = append(parts, h.Nav(filterNav, h.ID("widget-filters"), kit.Msg("bar.filters").Attr(ctx, "aria-label"),
			h.BindAttr("data-open", func(t *rx.Track) string { return strconv.FormatBool(filtersOpen.Get(t)) }),
			kit.Segmented(ctx, kit.SegmentedOpts{Common: kit.Common{Size: kit.SizeSm}, Label: kit.Msg("bar.type"), Value: filter.Type, Options: typeOpts, Wrap: true})))
	}

	langOpts := make([]kit.Option, len(supportedLocales))
	for i, l := range supportedLocales {
		langOpts[i] = kit.Option{Value: l[0], Label: kit.Lit(l[1])}
	}
	parts = append(parts,
		h.Div(rightGroup,
			kit.Segmented(ctx, kit.SegmentedOpts{Common: kit.Common{Size: kit.SizeSm}, Label: kit.Msg("bar.language"), Value: locale, Options: langOpts,
				OnChange: func(code string) { i18n.SetLocale(ctx, code) }}),
			newsDrawer(ctx)))
	return h.Header(barStyle, h.Div(parts...))
}

func tab(ctx context.Context, rc *router.Context, page, id, path, key string) h.Node {
	items := []h.Item{tabLink, h.Href(linkPrefix + path), h.On("click", func(ev h.Event) {
		if ev.DefaultPrevented() || ev.CtrlKey() || ev.MetaKey() || ev.ShiftKey() || ev.AltKey() || ev.Button() != 0 {
			return
		}
		ev.PreventDefault()
		if rc != nil {
			rc.Navigate(path)
		}
	}), kit.Msg(key).Node(ctx)}
	if page == id {
		items = append(items, h.Aria("current", "page"))
	}
	return h.A(items...)
}

// dialMark is the small gauge logo: a dial ring with a signal-red needle.
func dialMark() h.Node {
	return sv("svg", "viewBox=0,0,32,32 aria-hidden=true",
		sv("circle", "cx=16 cy=16 r=14 fill=none stroke=currentColor stroke-width=2"),
		sv("line", "x1=16 y1=16 x2=23 y2=7 stroke-width=2.5 stroke-linecap=round", needle),
		sv("circle", "cx=16 cy=16 r=2.5 fill=currentColor"), markSize)
}
