package charts

import (
	"strconv"

	"github.com/monstercameron/GoWebFrameWerks/css"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
)

// Every style reads design tokens. A series sets --s (its colour) and --d (its
// dash pattern) from its data-s number, and everything drawn for the series
// reads those two.

// seriesRules is one rule for each palette colour, matched on data-s.
func seriesRules() []css.Rule {
	rules := make([]css.Rule, 0, 8)
	for i := 1; i <= 8; i++ {
		n := strconv.Itoa(i)
		rules = append(rules, css.AttrSel(`[data-s="`+n+`"]`, css.Decls("--s: var(--fw-chart-"+n+"); --d: var(--fw-chart-dash-"+n+")")))
	}
	return rules
}

var (
	chFigure = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("position: relative; display: flex; flex-direction: column; gap: var(--fw-space-sm); min-width: 0; margin: 0; font-family: var(--fw-font-body); color: var(--fw-fg); --ch-time: 0s"),
			css.Media("(prefers-reduced-motion: no-preference)",
				css.AttrSel(`[data-chart-motion="normal"]`, css.Decls("--ch-time: var(--fw-duration-base)")),
				css.AttrSel(`[data-chart-motion="fast"]`, css.Decls("--ch-time: var(--fw-duration-fast)")),
				css.AttrSel(`[data-chart-motion="slow"]`, css.Decls("--ch-time: var(--fw-duration-slow)"))))
	}}
	chCaption = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: flex; flex-direction: column; gap: var(--fw-space-2xs); min-width: 0"))
	}}
	chTitle = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("margin: 0; font-family: var(--fw-font-display); font-size: var(--fw-text-lg); font-weight: var(--fw-weight-semibold); line-height: var(--fw-leading-tight); overflow-wrap: break-word"))
	}}
	chDesc = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("margin: 0; max-width: var(--fw-size-measure); font-size: var(--fw-text-sm); line-height: var(--fw-leading-normal); color: var(--fw-muted)"))
	}}
	chLegend = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: flex; flex-wrap: wrap; align-items: center; gap: var(--fw-space-2xs) var(--fw-space-xs); min-width: 0; margin: 0; padding: 0"))
	}}
	chToolbar = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: flex; flex-wrap: wrap; align-items: center; justify-content: space-between; gap: var(--fw-space-xs) var(--fw-space-md)"))
	}}

	chPlot = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("position: relative; width: 100%; min-width: 0; overflow: hidden; border-radius: var(--fw-radius-sm); touch-action: pan-y"), ds.FocusRing,
			css.AttrSel(`[data-disabled="true"]`, css.Decls("opacity: var(--fw-opacity-disabled)")))
	}}
	chSvg = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: block; width: 100%; height: auto; max-width: 100%; user-select: none; direction: ltr; font-family: var(--fw-font-body)"),
			css.Media("(prefers-reduced-motion: no-preference)", css.AttrSel(`[data-enter="true"]`, css.Decls("animation: var(--fw-anim-fade)"))))
	}}
	chSwatch = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("order: -1; flex: none; width: var(--fw-space-md); height: var(--fw-space-md); overflow: visible; transition: opacity var(--ch-time) var(--fw-ease)"),
			css.AttrSel(`[data-off="true"]`, css.Decls("opacity: var(--fw-opacity-hint)")))
	}}
	chDefs = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("position: absolute; width: 0; height: 0; overflow: hidden"))
	}}

	chTick = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("fill: var(--fw-chart-label); font-size: var(--fw-text-xs); font-variant-numeric: tabular-nums"))
	}}
	chAxisTx = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("fill: var(--fw-fg-soft); font-size: var(--fw-text-sm); font-weight: var(--fw-weight-medium)"))
	}}
	chValTx = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("fill: var(--fw-fg); font-size: var(--fw-text-xs); font-weight: var(--fw-weight-semibold); font-variant-numeric: tabular-nums; paint-order: stroke; stroke: var(--fw-bg); stroke-width: var(--fw-border-width-accent); stroke-linejoin: round"))
	}}
	chEmpty = ds.Lazy{Build: func() css.Sheet { return css.Style(css.Decls("fill: var(--fw-muted); font-size: var(--fw-text-md)")) }}
	chGrid  = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("stroke: var(--fw-chart-grid); stroke-width: var(--fw-border-width); shape-rendering: crispEdges; fill: none"))
	}}
	chAxis = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("stroke: var(--fw-chart-axis); stroke-width: var(--fw-border-width); shape-rendering: crispEdges; fill: none"))
	}}

	// A series that draws itself in is uncovered in the reading direction: over time,
	// for a line. The room above and below is for strokes and markers, which reach
	// outside the box that the insets are measured from.
	chSeries = ds.Lazy{Build: func() css.Sheet {
		return css.Style(append(seriesRules(),
			css.Media("(prefers-reduced-motion: no-preference)", css.AttrSel(`[data-enter]`, css.Decls("animation: var(--fw-anim-draw)"))),
			css.AttrSel(`[data-enter="ltr"]`, css.Decls("--ch-from: inset(-100vmax 100% -100vmax -100vmax)")),
			css.AttrSel(`[data-enter="rtl"]`, css.Decls("--ch-from: inset(-100vmax -100vmax -100vmax 100%)")))...)
	}}
	chLine = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("fill: none; stroke: var(--s); stroke-width: var(--fw-border-width-strong); stroke-dasharray: var(--d); stroke-linejoin: round; stroke-linecap: round"),
			css.AttrSel(`[data-weight="1"]`, css.Decls("stroke-width: var(--fw-border-width)")),
			css.AttrSel(`[data-weight="2"]`, css.Decls("stroke-width: var(--fw-border-width-accent)")),
			css.AttrSel(`[data-dash="1"]`, css.Decls("stroke-dasharray: var(--fw-chart-dash-1)")),
			css.AttrSel(`[data-dash="2"]`, css.Decls("stroke-dasharray: var(--fw-chart-dash-2)")),
			css.AttrSel(`[data-dash="3"]`, css.Decls("stroke-dasharray: var(--fw-chart-dash-3)")),
			css.AttrSel(`[data-dash="4"]`, css.Decls("stroke-dasharray: var(--fw-chart-dash-4)")))
	}}
	chArea = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("fill: var(--s); fill-opacity: var(--fw-chart-fill-opacity); stroke: none"),
			css.AttrSel(`[data-fill="1"]`, css.Decls("fill-opacity: var(--fw-chart-fill-light)")),
			css.AttrSel(`[data-fill="2"]`, css.Decls("fill-opacity: var(--fw-chart-fill-strong)")))
	}}
	chSolid = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("fill: var(--s); stroke: var(--fw-bg); stroke-width: var(--fw-border-width); stroke-linejoin: round; transition: stroke var(--ch-time) var(--fw-ease), stroke-width var(--ch-time) var(--fw-ease)"),
			css.AttrSel(`[data-selected="true"]`, css.Decls("stroke: var(--fw-focus); stroke-width: var(--fw-border-width-strong)")))
	}}
	chPoly = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("fill: var(--s); fill-opacity: var(--fw-chart-fill-opacity); stroke: var(--s); stroke-width: var(--fw-border-width-strong); stroke-dasharray: var(--d); stroke-linejoin: round"))
	}}
	chHatch = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("stroke: none; opacity: var(--fw-chart-hatch); pointer-events: none"))
	}}
	chMark = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("fill: var(--s); stroke: var(--fw-bg); stroke-width: var(--fw-border-width); opacity: var(--fw-chart-marker); transition: opacity var(--ch-time) var(--fw-ease)"), css.AttrSel(`[data-on="true"]`, css.Decls("opacity: 1")))
	}}
	chRef = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("stroke: var(--fw-chart-ref); stroke-width: var(--fw-border-width-strong); stroke-dasharray: var(--fw-chart-ref-dash); fill: none"),
			css.AttrSel(`[data-tone="good"]`, css.Decls("stroke: var(--fw-emerald)")),
			css.AttrSel(`[data-tone="warning"]`, css.Decls("stroke: var(--fw-amber)")),
			css.AttrSel(`[data-tone="danger"]`, css.Decls("stroke: var(--fw-rose)")))
	}}
	chBand = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("fill: var(--fw-chart-band); stroke: none"),
			css.AttrSel(`[data-tone="good"]`, css.Decls("fill: var(--fw-emerald-tint)")),
			css.AttrSel(`[data-tone="warning"]`, css.Decls("fill: var(--fw-amber-tint)")),
			css.AttrSel(`[data-tone="danger"]`, css.Decls("fill: var(--fw-rose-tint)")))
	}}
	// A mark's colour is its series' or its tone's; a drawing of the
	// application's own reads it as currentColor.
	chPoint = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("color: var(--s); fill: currentColor"),
			css.AttrSel(`[data-tone="good"]`, css.Decls("color: var(--fw-emerald)")),
			css.AttrSel(`[data-tone="warning"]`, css.Decls("color: var(--fw-amber)")),
			css.AttrSel(`[data-tone="danger"]`, css.Decls("color: var(--fw-rose)")))
	}}
	chPointShape = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("stroke: var(--fw-bg); stroke-width: var(--fw-border-width-strong); stroke-linejoin: round"))
	}}
	// The stops of a fading fill; the zero end has data-end.
	chFade = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("stop-color: var(--s); stop-opacity: var(--fw-chart-fill-opacity)"),
			css.AttrSel(`[data-fill="1"]`, css.Decls("stop-opacity: var(--fw-chart-fill-light)")),
			css.AttrSel(`[data-fill="2"]`, css.Decls("stop-opacity: var(--fw-chart-fill-strong)")),
			css.AttrSel(`[data-end="true"]`, css.Decls("stop-opacity: 0")))
	}}
	chEndTx = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("fill: var(--fw-fg); font-size: var(--fw-text-xs); font-weight: var(--fw-weight-medium)"))
	}}
	chRefTx = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("fill: var(--fw-fg-soft); font-size: var(--fw-text-xs); font-weight: var(--fw-weight-medium); paint-order: stroke; stroke: var(--fw-bg); stroke-width: var(--fw-border-width-accent); stroke-linejoin: round"))
	}}

	chLayer = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("pointer-events: none; opacity: 0; transform-box: fill-box; transform-origin: center"), css.AttrSel(`[data-on="true"]`, css.Decls("opacity: 1")))
	}}
	chCross = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("stroke: var(--fw-chart-axis); stroke-width: var(--fw-border-width); fill: none"))
	}}
	chHl = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("fill: none; stroke: var(--fw-fg); stroke-width: var(--fw-border-width-strong); stroke-linejoin: round"))
	}}
	chDot = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("fill: var(--fw-bg); stroke: var(--fw-fg); stroke-width: var(--fw-border-width-strong)"))
	}}
	chTipBg = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("fill: var(--fw-chart-tip); stroke: var(--fw-border-strong); stroke-width: var(--fw-border-width)"))
	}}
	chTipHd = ds.Lazy{Build: func() css.Sheet { return css.Style(css.Decls("fill: var(--fw-muted); font-size: var(--fw-text-xs)")) }}
	chTipTx = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("fill: var(--fw-fg); font-size: var(--fw-text-sm); font-weight: var(--fw-weight-semibold); font-variant-numeric: tabular-nums"))
	}}
	chHit = ds.Lazy{Build: func() css.Sheet { return css.Style(css.Decls("fill: transparent; stroke: none; cursor: crosshair")) }}

	chTableWrap = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("min-width: 0; overflow-x: auto; border: var(--fw-line-subtle); border-radius: var(--fw-radius-sm)"),
			css.AttrSel(`[data-open="false"]`, css.Decls("position: absolute; width: var(--fw-border-width); height: var(--fw-border-width); margin: calc(-1 * var(--fw-border-width)); padding: 0; overflow: hidden; clip-path: inset(50%); white-space: nowrap; border: 0")))
	}}
	chTable = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("width: 100%; border-collapse: collapse; font-size: var(--fw-text-sm); font-variant-numeric: tabular-nums"))
	}}
	chCap = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("padding: var(--fw-space-xs) var(--fw-space-sm); text-align: start; font-weight: var(--fw-weight-semibold); color: var(--fw-fg-soft)"))
	}}
	chTh = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("padding: var(--fw-space-2xs) var(--fw-space-sm); text-align: start; font-weight: var(--fw-weight-semibold); color: var(--fw-fg-soft); background: var(--fw-surface-alt); border-bottom: var(--fw-line-default); white-space: nowrap"))
	}}
	chTd = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("padding: var(--fw-space-2xs) var(--fw-space-sm); text-align: start; border-bottom: var(--fw-line-subtle)"))
	}}

	chSpark = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: block; width: 100%; max-width: 100%; min-width: var(--fw-chart-spark-width)"))
	}}
	chSr = ds.Lazy{Build: func() css.Sheet { return ds.SrOnly }}

	// The dial is drawn the way the GoWebFrameWerks site draws it.
	chDialNum = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("font-family: var(--fw-font-display); font-weight: var(--fw-weight-semibold); font-size: var(--fw-chart-dial-num); fill: var(--fw-fg)"))
	}}
	chDialRead = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("font-family: var(--fw-font-display); font-weight: var(--fw-weight-semibold); font-size: var(--fw-chart-dial-read); font-variant-numeric: tabular-nums; fill: var(--fw-fg)"))
	}}
	chDialSmall = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("font-family: var(--fw-font-display); font-weight: var(--fw-weight-medium); font-size: var(--fw-chart-dial-small); fill: var(--fw-muted)"))
	}}
	chDial = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: block; width: 100%; height: auto; max-width: var(--fw-chart-dial-max); margin-inline: auto"))
	}}
	chNeedle = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("stroke: var(--fw-signal); stroke-width: var(--fw-border-width-accent); stroke-linecap: round"))
	}}
	chNeedleSm = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("stroke: var(--fw-blue); stroke-width: var(--fw-border-width-accent); stroke-linecap: round"))
	}}
	chRed   = ds.Lazy{Build: func() css.Sheet { return css.Style(css.Decls("fill: var(--fw-red)")) }}
	chBlue  = ds.Lazy{Build: func() css.Sheet { return css.Style(css.Decls("fill: var(--fw-blue)")) }}
	chInk   = ds.Lazy{Build: func() css.Sheet { return css.Style(css.Decls("fill: var(--fw-fg)")) }}
	chTrack = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("fill: none; stroke: var(--fw-border); stroke-linecap: butt"))
	}}
	chBandG = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("fill: none; stroke: var(--fw-emerald)"), css.AttrSel(`[data-tone="warning"]`, css.Decls("stroke: var(--fw-amber)")), css.AttrSel(`[data-tone="danger"]`, css.Decls("stroke: var(--fw-rose)")))
	}}
	chValue = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("fill: none; stroke: var(--fw-fg); stroke-linecap: butt"))
	}}
	chBig = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("fill: var(--fw-fg); font-family: var(--fw-font-display); font-size: var(--fw-text-2xl); font-weight: var(--fw-weight-semibold); font-variant-numeric: tabular-nums"))
	}}
)

var chGaugeBound = ds.Lazy{Build: func() css.Sheet {
	return css.Style(css.Decls("width: 100%; margin-inline: auto; max-width: var(--fw-chart-height-lg)"),
		css.AttrSel(`[data-size="sm"]`, css.Decls("max-width: var(--fw-chart-height-sm)")),
		css.AttrSel(`[data-size="lg"]`, css.Decls("max-width: var(--fw-chart-dial-max)")))
}}
var chArcBound = ds.Lazy{Build: func() css.Sheet {
	return css.Style(css.Decls("width: 100%; margin-inline: auto; max-width: var(--fw-chart-width)"),
		css.AttrSel(`[data-size="sm"]`, css.Decls("max-width: var(--fw-chart-height-md)")))
}}
