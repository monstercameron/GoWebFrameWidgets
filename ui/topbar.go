package ui

import (
	"context"
	"strconv"

	"github.com/monstercameron/GoWebFrameWerks/anim"
	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/i18n"
	"github.com/monstercameron/GoWebFrameWerks/router"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"gowebframewidgets/ds"
	"gowebframewidgets/kit"
	"gowebframewidgets/version"
	"gowebframewidgets/widgets"
)

// The bar is the instrument head: a fixed dark strip. Instead of styling its
// controls separately, the bar re-points the colour tokens at its own ink, so
// every kit control inside it adopts the bar palette on its own.
const barScope = "--fw-fg: var(--fw-bar-fg); --fw-fg-soft: var(--fw-bar-fg); --fw-muted: var(--fw-bar-dim); --fw-bg: var(--fw-bar-bg); " +
	"--fw-surface-elev: var(--fw-bar-well); --fw-surface-alt: var(--fw-bar-well); --fw-surface-hover: var(--fw-bar-hover); --fw-subtle-hover: var(--fw-bar-hover); " +
	"--fw-border: var(--fw-bar-line); --fw-border-strong: var(--fw-bar-line); --fw-focus: var(--fw-bar-fg); --fw-cyan: var(--fw-bar-fg); --fw-cyan-ink: var(--fw-bar-bg)"

const narrow = ds.BelowLG

var (
	barStyle = ds.SX(barScope+"; position: sticky; top: 0; z-index: var(--fw-z-sticky); padding-block: var(--fw-space-sm); background: var(--fw-bar-bg); color: var(--fw-bar-fg); border-bottom: calc(var(--fw-border-width) * 3) solid var(--fw-red); font-family: var(--fw-font-body); padding-top: max(var(--fw-space-sm), env(safe-area-inset-top))", css.Media(ds.BelowMD, ds.Decl("position: static")...))
	// The bar's content is centred and follows the page width, so on an ultrawide
	// screen the brand and the controls stay together instead of at the far edges.
	barInner = ds.SX("position: relative; display: flex; flex-wrap: wrap; align-items: center; gap: var(--fw-space-sm) var(--fw-space-lg); max-width: var(--fw-page-max); margin: 0 auto; padding-inline: var(--fw-inset-x)", css.Media(ds.AtXL, ds.Decl("max-width: var(--fw-page-wide)")...), css.Media(ds.At2XL, ds.Decl("max-width: var(--fw-page-ultra)")...))
	brandRow = ds.SX("display: flex; flex-wrap: wrap; align-items: center; gap: var(--fw-space-sm); margin-inline-end: auto")
	brandTxt = ds.SX("margin: 0; font-family: var(--fw-font-display); font-size: var(--fw-text-2xl); font-weight: var(--fw-weight-semibold); line-height: 1")
	verPlate = ds.SX("font-family: var(--fw-font-code); font-size: var(--fw-text-xs); padding: var(--fw-space-2xs) var(--fw-space-xs); border: var(--fw-border-width) solid var(--fw-bar-line); border-radius: var(--fw-radius-sm); color: var(--fw-bar-dim); font-variant-numeric: tabular-nums")
	tabsNav  = ds.SX("display: flex; flex-wrap: wrap; gap: var(--fw-space-2xs); margin-inline-start: var(--fw-space-sm)", css.Media(ds.BelowMD, ds.Decl("margin-inline-start: 0; flex-basis: 100%; flex-wrap: nowrap; overflow-x: auto")...))
	tabLink  = ds.SX("padding: var(--fw-space-xs) var(--fw-space-sm); font-size: var(--fw-text-base); font-weight: var(--fw-weight-medium); color: var(--fw-bar-dim); text-decoration: none; border-radius: var(--fw-radius-md)",
		ds.Hover("color: var(--fw-bar-fg)"), ds.FocusRing,
		ds.Attr(`[aria-current="page"]`, "color: var(--fw-bar-fg); background: var(--fw-bar-press); font-weight: var(--fw-weight-semibold)"))

	filterNav = ds.SX("display: flex; flex-wrap: wrap; align-items: center; gap: var(--fw-space-sm) var(--fw-space-lg)",
		css.Media(narrow, ds.Decl("display: none; flex-basis: 100%; order: 5; flex-direction: column; align-items: stretch; padding-top: var(--fw-space-sm); border-top: var(--fw-border-width) solid var(--fw-bar-line)")...),
		ds.Attr(`[data-open="true"]`, "display: flex"))
	toggleWrap = ds.SX("display: none", css.Media(narrow, ds.Decl("display: block")...))
	rightGroup = ds.SX("display: flex; flex-wrap: wrap; align-items: center; gap: var(--fw-space-sm)")

	newsPanel = ds.SX("position: absolute; top: calc(100% + var(--fw-border-width)); inset-inline-end: var(--fw-inset-x); width: min(25rem, calc(100vw - var(--fw-inset-x) * 2)); max-height: 70vh; overflow-y: auto; background: var(--fw-surface); color: var(--fw-fg); border: var(--fw-border-width) solid var(--fw-bar-fg); border-radius: var(--fw-radius-md); box-shadow: var(--fw-shadow-float)")
	newsEntry = ds.SX("display: grid; grid-template-columns: auto 1fr; gap: var(--fw-space-2xs) var(--fw-space-sm); padding: var(--fw-space-sm) var(--fw-space-md); border-bottom: var(--fw-border-width) solid var(--fw-border)")
	newsVer   = ds.SX("grid-row: span 3; align-self: start; font-family: var(--fw-font-code); font-size: var(--fw-text-xs); padding: var(--fw-space-2xs) var(--fw-space-xs); border: var(--fw-border-width) solid var(--fw-border-strong); border-radius: var(--fw-radius-sm); color: var(--fw-fg-soft)")
	newsBadge = ds.SX("min-width: var(--fw-space-md); padding: 0 var(--fw-space-xs); text-align: center; font-family: var(--fw-font-body); font-size: var(--fw-text-xs); font-weight: var(--fw-weight-bold); background: var(--fw-red); color: var(--fw-red-ink); border-radius: var(--fw-radius-full)")
)

// TopBar renders the sticky top bar. filter is non-nil on the widgets page.
func TopBar(ctx context.Context, rc *router.Context, page string, filter *widgets.Filter) h.Node {
	filtersOpen := rx.New(false)
	newsOpen := rx.New(false)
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
		typeOpts := make([]kit.Option, len(widgets.Types))
		for i, t := range widgets.Types {
			typeOpts[i] = kit.Option{Value: t[0], Label: kit.Msg("type." + t[0])}
		}
		parts = append(parts, h.Nav(filterNav, h.ID("widget-filters"), kit.Msg("bar.filters").Attr(ctx, "aria-label"),
			h.BindAttr("data-open", func(t *rx.Track) string { return strconv.FormatBool(filtersOpen.Get(t)) }),
			kit.Segmented(ctx, kit.SegmentedOpts{Common: kit.Common{Size: kit.SizeSm}, Label: kit.Msg("bar.type"), Value: filter.Type, Options: typeOpts}),
			kit.Switch(ctx, kit.SwitchOpts{Common: kit.Common{Size: kit.SizeSm}, Label: kit.Msg("bar.latest"), On: filter.Latest, OnText: kit.Lit("v" + version.Current)})))
	}

	langOpts := make([]kit.Option, len(supportedLocales))
	for i, l := range supportedLocales {
		langOpts[i] = kit.Option{Value: l[0], Label: kit.Lit(l[1])}
	}
	parts = append(parts,
		h.Div(rightGroup,
			kit.Segmented(ctx, kit.SegmentedOpts{Common: kit.Common{Size: kit.SizeSm}, Label: kit.Msg("bar.language"), Value: locale, Options: langOpts,
				OnChange: func(code string) { i18n.SetLocale(ctx, code) }}),
			kit.Button(ctx, kit.ButtonOpts{
				Common: kit.Common{Size: kit.SizeSm, Attrs: []h.Item{
					h.Aria("controls", "news-panel"),
					h.BindAttr("aria-expanded", func(t *rx.Track) string { return strconv.FormatBool(newsOpen.Get(t)) }),
					h.Span(newsBadge, h.T(strconv.Itoa(len(newsItems))))}},
				Label: kit.Msg("bar.news"), Variant: kit.Secondary,
				OnClick: func() { newsOpen.Update(func(v bool) bool { return !v }) }})),
		anim.If(newsOpen.Get, ds.FadeTrans, func(context.Context) h.Node { return newsList(ctx) }))
	return h.Header(barStyle, h.Div(parts...))
}

func tab(ctx context.Context, rc *router.Context, page, id, path, key string) h.Node {
	items := []h.Item{tabLink, h.Href(path), h.On("click", func(ev h.Event) {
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

// newsList is the release ledger shown from the News button.
func newsList(ctx context.Context) h.Node {
	items := []h.Item{newsPanel, h.ID("news-panel"), h.Role("region"), kit.Msg("bar.news").Attr(ctx, "aria-label")}
	for _, n := range newsItems {
		items = append(items, h.Div(newsEntry,
			h.Span(newsVer, h.T("v"+n.Version)),
			h.Strong(ds.Strong, h.T(n.Title)),
			h.Span(ds.Muted, h.T(n.Date)),
			h.Span(ds.Soft, h.T(n.Body))))
	}
	return h.Div(items...)
}

type newsItem struct{ Version, Date, Title, Body string }

var newsItems = []newsItem{
	{"0.10.0", "19 Dec 2026", "Controls kit, tokens and a configurator", "Buttons, checkboxes, radios, switches, selects and text fields, each with size, enable state, accessibility text and translations, plus a per-control colour mode."},
	{"0.9.0", "19 Dec 2026", "Accordion, progress and toast", "The accordion animates with anim.Collapse. Progress and toast announce changes politely."},
	{"0.8.0", "19 Dec 2026", "First widgets", "Dialog, drawer, menu and tooltip, lifted from the GoWebFrameWerks showcase."},
}

// dialMark is the small gauge logo: a dial ring with a signal-red needle.
func dialMark() h.Node {
	return sv("svg", "viewBox=0,0,32,32 width=28 height=28 aria-hidden=true",
		sv("circle", "cx=16 cy=16 r=14 fill=none stroke=currentColor stroke-width=2"),
		sv("line", "x1=16 y1=16 x2=23 y2=7 stroke=#FF5B45 stroke-width=2.5 stroke-linecap=round"),
		sv("circle", "cx=16 cy=16 r=2.5 fill=currentColor"))
}
