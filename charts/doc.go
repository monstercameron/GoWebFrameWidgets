// Package charts is the chart library: line, area, bar, pie and donut,
// sparkline, scatter, gauge, heatmap, histogram, radar and funnel charts drawn
// as SVG from design tokens.
//
// Every chart is a function taking a context and an options struct, like the
// controls in kit:
//
//		charts.Line(ctx, charts.LineOpts{
//			Title:  kit.Lit("Requests"),
//			Series: rx.Const([]charts.Series{{Name: kit.Lit("api"), Points: points}}),
//		})
//
//	  - Data arrives as reactive getters, so a chart follows its signals. rx.Const
//	    wraps data that never changes.
//	  - A zero options value with data renders a sensible chart; every other
//	    option has a safe zero value.
//	  - Every chart is a figure with an accessible name and description, can be
//	    explored with the arrow keys (the value is announced), and always has a
//	    data table: visually hidden, or shown with DataToggle.
//	  - Colour is never the only signal. The palette is --fw-chart-1 to
//	    --fw-chart-8; in the contrast mode each series also gets a dash pattern,
//	    a hatch and a marker shape.
//	  - Give Series.Key (and Values.Key for Bar) stable series identities. A
//	    keyed series takes the next free palette slot, keeps it as series come,
//	    go and reorder, and so does a series whose key returns. Unkeyed series
//	    keep their position. Two charts given the same keys in the same order
//	    agree on colours. Set Series.Slot, Values.Slot or SankeyNode.Slot (1 to
//	    8) to pin a colour where that cannot be relied on, for example when two
//	    charts' data arrive in different orders. Hiding a series does not change
//	    any slot. Bar and Pie share selection through Keys and SelectedKeys.
//	    OnActive reports inspection. OnActivate reports deliberate Enter, click,
//	    touch or data-table activation without firing on arrows.
//	  - Charts fill their container: the SVG's viewBox follows the measured width
//	    (web/observers), so text stays the same size from 320 px to 2560 px, and
//	    the layout mirrors in right-to-left locales. Numbers and dates are
//	    formatted for the active locale.
//	  - Series.Marks single out points with a label, a tone or a drawing, and an
//	    Annotation is a reference line, a band or a threshold with a shaded side.
//	    Both are also told in words: in the description, and marks in the
//	    tooltip, the announcement and the data table.
//	  - Marks stay mounted while the data changes. They move from where they are to
//	    their new place over --fw-duration-long; axes, grid and annotations change
//	    at once. A line moves point by point while it has as many points as
//	    before; else, and after a resize, the chart jumps. Give series and data keys
//	    so that a mark follows its datum when the order changes.
//	  - Motion respects prefers-reduced-motion and kit.MotionNone. The gauge needle
//	    is an anim.SpringSignal; lines draw themselves in once, in the direction of
//	    the axis, and everything else fades in.
//
// Options that compile but cannot work (a misspelt enum, no series, a negative
// pie value) are reported by the development checks in check.go.
package charts
