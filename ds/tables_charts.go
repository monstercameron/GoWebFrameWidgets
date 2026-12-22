package ds

// The charts tables hold the tokens only the charts in charts use, in the same formats as the
// core tables: name|light|dark, name|value, and name|contrast value. Keep a
// token here only while one area uses it; move it to ds/tables.go when a second
// area needs it.

// chartsThemedTable holds the chart palette and the quiet colours around it.
// Every series colour is at least 3:1 against the page and the surfaces in all
// three modes (charts/palette_test.go checks it). The dash tokens are "none" in
// the light and dark modes and become patterns in the contrast mode, where a
// series must not depend on its colour alone; --fw-chart-hatch and
// --fw-chart-marker switch the matching fills and markers on in the same mode.
const chartsThemedTable = `--fw-chart-1|#2148A0|#8FA9F0
--fw-chart-2|#B35A00|#FFB547
--fw-chart-3|#2D7A4C|#6FBF8A
--fw-chart-4|#B0186B|#FF6FB5
--fw-chart-5|#5B3FB5|#B9A6F5
--fw-chart-6|#0F6B6B|#5CC8C0
--fw-chart-7|#8A6D00|#E5D26A
--fw-chart-8|#4A5A63|#AEBBC2
--fw-chart-grid|var(--fw-border)|var(--fw-border)
--fw-chart-axis|var(--fw-border-strong)|var(--fw-border-strong)
--fw-chart-label|var(--fw-muted)|var(--fw-muted)
--fw-chart-ref|var(--fw-fg-soft)|var(--fw-fg-soft)
--fw-chart-band|var(--fw-accent-tint)|var(--fw-accent-tint)
--fw-chart-tip|var(--fw-surface-elev)|var(--fw-surface-elev)
--fw-chart-heat|var(--fw-blue)|var(--fw-blue)
--fw-chart-dash-1|none|none
--fw-chart-dash-2|none|none
--fw-chart-dash-3|none|none
--fw-chart-dash-4|none|none
--fw-chart-dash-5|none|none
--fw-chart-dash-6|none|none
--fw-chart-dash-7|none|none
--fw-chart-dash-8|none|none
--fw-chart-hatch|0|0
--fw-chart-marker|0|0`

// chartsFixedTable holds the sizes and ratios the charts lay out with. The Go
// side reads the lengths with ds.Pixels, because an SVG's geometry is numbers.
const chartsFixedTable = `--fw-chart-height-sm|11rem
--fw-chart-height-md|16rem
--fw-chart-height-lg|22rem
--fw-chart-width|40rem
--fw-chart-width-min|10rem
--fw-chart-share-height|0.625rem
--fw-chart-share-min|0.25rem
--fw-chart-spark|2.5rem
--fw-chart-spark-sm|2rem
--fw-chart-spark-lg|3.5rem
--fw-chart-spark-width|8rem
--fw-chart-glyph|0.58
--fw-chart-tick-x|5.5rem
--fw-chart-tick-y|3.25rem
--fw-chart-point|0.25rem
--fw-chart-point-active|0.4rem
--fw-chart-bar-gap|0.22
--fw-chart-donut|0.58
--fw-chart-donut-thin|0.74
--fw-chart-donut-thick|0.4
--fw-chart-heat-low|0.12
--fw-chart-tip-pad|0.5rem
--fw-chart-arc-width|1.5rem
--fw-chart-dial-num|22px
--fw-chart-dial-read|30px
--fw-chart-dial-small|13px
--fw-chart-hatch-size|6px
--fw-chart-fill-opacity|0.22
--fw-chart-fill-light|0.11
--fw-chart-fill-strong|0.33
--fw-chart-ref-dash|6 4
--fw-chart-tip-width|16rem
--fw-chart-dial-max|32.5rem`

// chartsContrastTable gives the contrast mode its series colours, dash patterns,
// hatch fills and markers.
const chartsContrastTable = `--fw-chart-1|#FFE14D
--fw-chart-2|#4DFF9A
--fw-chart-3|#FF6B5E
--fw-chart-4|#6FC3FF
--fw-chart-5|#FF8CF0
--fw-chart-6|#FFB347
--fw-chart-7|#B8A6FF
--fw-chart-8|#FFFFFF
--fw-chart-dash-1|none
--fw-chart-dash-2|8 4
--fw-chart-dash-3|2 3
--fw-chart-dash-4|10 3 2 3
--fw-chart-dash-5|1 4
--fw-chart-dash-6|14 4
--fw-chart-dash-7|4 2 1 2
--fw-chart-dash-8|6 6
--fw-chart-hatch|1
--fw-chart-marker|1`
