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
		rules = append(rules, ds.Attr(`[data-s="`+n+`"]`, "--s: var(--fw-chart-"+n+"); --d: var(--fw-chart-dash-"+n+")"))
	}
	return rules
}

var (
	chFigure = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("position: relative; display: flex; flex-direction: column; gap: var(--fw-space-sm); min-width: 0; margin: 0; font-family: var(--fw-font-body); color: var(--fw-fg)")
	}}
	chCaption = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("display: flex; flex-direction: column; gap: var(--fw-space-2xs); min-width: 0")
	}}
	chTitle = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("margin: 0; font-family: var(--fw-font-display); font-size: var(--fw-text-lg); font-weight: var(--fw-weight-semibold); line-height: var(--fw-leading-tight); overflow-wrap: break-word")
	}}
	chDesc = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("margin: 0; max-width: var(--fw-size-measure); font-size: var(--fw-text-sm); line-height: var(--fw-leading-normal); color: var(--fw-muted)")
	}}
	chLegend = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("display: flex; flex-wrap: wrap; align-items: center; gap: var(--fw-space-2xs) var(--fw-space-xs); min-width: 0; margin: 0; padding: 0")
	}}
	chToolbar = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("display: flex; flex-wrap: wrap; align-items: center; justify-content: space-between; gap: var(--fw-space-xs) var(--fw-space-md)")
	}}

	chPlot = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("position: relative; width: 100%; min-width: 0; overflow: hidden; border-radius: var(--fw-radius-sm); touch-action: pan-y", ds.FocusRing,
			ds.Attr(`[data-disabled="true"]`, "opacity: var(--fw-opacity-disabled)"))
	}}
	chSvg = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("display: block; width: 100%; height: auto; max-width: 100%; user-select: none; direction: ltr; font-family: var(--fw-font-body)", ds.Attr(`[data-enter="true"]`, "animation: var(--fw-anim-fade)"), ds.Calm())
	}}
	chSwatch = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("order: -1; flex: none; width: var(--fw-space-md); height: var(--fw-space-md); overflow: visible",
			ds.Attr(`[data-off="true"]`, "opacity: var(--fw-opacity-hint)"))
	}}
	chDefs = ds.Lazy{Build: func() css.Sheet { return ds.SX("position: absolute; width: 0; height: 0; overflow: hidden") }}

	chTick = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("fill: var(--fw-chart-label); font-size: var(--fw-text-xs); font-variant-numeric: tabular-nums")
	}}
	chAxisTx = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("fill: var(--fw-fg-soft); font-size: var(--fw-text-sm); font-weight: var(--fw-weight-medium)")
	}}
	chValTx = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("fill: var(--fw-fg); font-size: var(--fw-text-xs); font-weight: var(--fw-weight-semibold); font-variant-numeric: tabular-nums; paint-order: stroke; stroke: var(--fw-bg); stroke-width: var(--fw-border-width-accent); stroke-linejoin: round")
	}}
	chEmpty = ds.Lazy{Build: func() css.Sheet { return ds.SX("fill: var(--fw-muted); font-size: var(--fw-text-md)") }}
	chGrid  = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("stroke: var(--fw-chart-grid); stroke-width: var(--fw-border-width); shape-rendering: crispEdges; fill: none")
	}}
	chAxis = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("stroke: var(--fw-chart-axis); stroke-width: var(--fw-border-width); shape-rendering: crispEdges; fill: none")
	}}

	chSeries = ds.Lazy{Build: func() css.Sheet { return ds.SX("", seriesRules()...) }}
	chLine   = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("fill: none; stroke: var(--s); stroke-width: var(--fw-border-width-strong); stroke-dasharray: var(--d); stroke-linejoin: round; stroke-linecap: round")
	}}
	chArea = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("fill: var(--s); fill-opacity: var(--fw-chart-fill-opacity); stroke: none")
	}}
	chSolid = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("fill: var(--s); stroke: var(--fw-bg); stroke-width: var(--fw-border-width); stroke-linejoin: round")
	}}
	chPoly = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("fill: var(--s); fill-opacity: var(--fw-chart-fill-opacity); stroke: var(--s); stroke-width: var(--fw-border-width-strong); stroke-dasharray: var(--d); stroke-linejoin: round")
	}}
	chHatch = ds.Lazy{Build: func() css.Sheet { return ds.SX("stroke: none; opacity: var(--fw-chart-hatch); pointer-events: none") }}
	chMark  = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("fill: var(--s); stroke: var(--fw-bg); stroke-width: var(--fw-border-width); opacity: var(--fw-chart-marker)", ds.Attr(`[data-on="true"]`, "opacity: 1"))
	}}
	chRef = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("stroke: var(--fw-chart-ref); stroke-width: var(--fw-border-width-strong); stroke-dasharray: var(--fw-chart-ref-dash); fill: none")
	}}
	chBand  = ds.Lazy{Build: func() css.Sheet { return ds.SX("fill: var(--fw-chart-band); stroke: none") }}
	chRefTx = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("fill: var(--fw-fg-soft); font-size: var(--fw-text-xs); font-weight: var(--fw-weight-medium)")
	}}

	chLayer = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("pointer-events: none; visibility: hidden", ds.Attr(`[data-on="true"]`, "visibility: visible"))
	}}
	chCross = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("stroke: var(--fw-chart-axis); stroke-width: var(--fw-border-width); fill: none")
	}}
	chHl = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("fill: none; stroke: var(--fw-fg); stroke-width: var(--fw-border-width-strong); stroke-linejoin: round")
	}}
	chDot = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("fill: var(--fw-bg); stroke: var(--fw-fg); stroke-width: var(--fw-border-width-strong)")
	}}
	chTipBg = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("fill: var(--fw-chart-tip); stroke: var(--fw-border-strong); stroke-width: var(--fw-border-width)")
	}}
	chTipHd = ds.Lazy{Build: func() css.Sheet { return ds.SX("fill: var(--fw-muted); font-size: var(--fw-text-xs)") }}
	chTipTx = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("fill: var(--fw-fg); font-size: var(--fw-text-sm); font-weight: var(--fw-weight-semibold); font-variant-numeric: tabular-nums")
	}}
	chHit = ds.Lazy{Build: func() css.Sheet { return ds.SX("fill: transparent; stroke: none; cursor: crosshair") }}

	chTableWrap = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("min-width: 0; overflow-x: auto; border: var(--fw-line-subtle); border-radius: var(--fw-radius-sm)",
			ds.Attr(`[data-open="false"]`, "position: absolute; width: var(--fw-border-width); height: var(--fw-border-width); margin: calc(-1 * var(--fw-border-width)); padding: 0; overflow: hidden; clip-path: inset(50%); white-space: nowrap; border: 0"))
	}}
	chTable = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("width: 100%; border-collapse: collapse; font-size: var(--fw-text-sm); font-variant-numeric: tabular-nums")
	}}
	chCap = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("padding: var(--fw-space-xs) var(--fw-space-sm); text-align: start; font-weight: var(--fw-weight-semibold); color: var(--fw-fg-soft)")
	}}
	chTh = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("padding: var(--fw-space-2xs) var(--fw-space-sm); text-align: start; font-weight: var(--fw-weight-semibold); color: var(--fw-fg-soft); background: var(--fw-surface-alt); border-bottom: var(--fw-line-default); white-space: nowrap")
	}}
	chTd = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("padding: var(--fw-space-2xs) var(--fw-space-sm); text-align: start; border-bottom: var(--fw-line-subtle)")
	}}

	chSpark = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("display: block; width: 100%; max-width: 100%; min-width: var(--fw-chart-spark-width)")
	}}
	chSr = ds.Lazy{Build: func() css.Sheet { return ds.SrOnly }}

	// The dial is drawn the way the GoWebFrameWerks site draws it.
	chDialNum = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("font-family: var(--fw-font-display); font-weight: var(--fw-weight-semibold); font-size: var(--fw-chart-dial-num); fill: var(--fw-fg)")
	}}
	chDialRead = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("font-family: var(--fw-font-display); font-weight: var(--fw-weight-semibold); font-size: var(--fw-chart-dial-read); font-variant-numeric: tabular-nums; fill: var(--fw-fg)")
	}}
	chDialSmall = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("font-family: var(--fw-font-display); font-weight: var(--fw-weight-medium); font-size: var(--fw-chart-dial-small); fill: var(--fw-muted)")
	}}
	chDial = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("display: block; width: 100%; height: auto; max-width: var(--fw-chart-dial-max); margin-inline: auto")
	}}
	chNeedle = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("stroke: var(--fw-red); stroke-width: var(--fw-border-width-accent); stroke-linecap: round")
	}}
	chNeedleSm = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("stroke: var(--fw-blue); stroke-width: var(--fw-border-width-accent); stroke-linecap: round")
	}}
	chRed   = ds.Lazy{Build: func() css.Sheet { return ds.SX("fill: var(--fw-red)") }}
	chBlue  = ds.Lazy{Build: func() css.Sheet { return ds.SX("fill: var(--fw-blue)") }}
	chInk   = ds.Lazy{Build: func() css.Sheet { return ds.SX("fill: var(--fw-fg)") }}
	chTrack = ds.Lazy{Build: func() css.Sheet { return ds.SX("fill: none; stroke: var(--fw-border); stroke-linecap: butt") }}
	chBandG = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("fill: none; stroke: var(--fw-emerald)", ds.Attr(`[data-tone="warning"]`, "stroke: var(--fw-amber)"), ds.Attr(`[data-tone="danger"]`, "stroke: var(--fw-rose)"))
	}}
	chValue = ds.Lazy{Build: func() css.Sheet { return ds.SX("fill: none; stroke: var(--fw-fg); stroke-linecap: butt") }}
	chBig   = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("fill: var(--fw-fg); font-family: var(--fw-font-display); font-size: var(--fw-text-2xl); font-weight: var(--fw-weight-semibold); font-variant-numeric: tabular-nums")
	}}
	chStopStyle = ds.Lazy{Build: func() css.Sheet { return ds.SX("stop-color: var(--fw-chart-heat)") }}
)

var chHeat = ds.Lazy{Build: func() css.Sheet {
	return ds.SX("fill: var(--fw-chart-heat); stroke: var(--fw-bg); stroke-width: var(--fw-border-width)")
}}
