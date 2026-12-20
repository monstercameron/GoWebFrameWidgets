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
//	  - Give Series.Key (and Values.Key for Bar) stable series identities. Bar
//	    and Pie share category colours and selection through Keys and
//	    SelectedKeys; matching keys keep their token palette slot when data is
//	    reordered. OnActive reports inspection. OnActivate reports deliberate
//	    Enter, click, touch or data-table activation without firing on arrows.
//	  - Charts fill their container: the SVG's viewBox follows the measured width
//	    (web/observers), so text stays the same size from 320 px to 2560 px, and
//	    the layout mirrors in right-to-left locales. Numbers and dates are
//	    formatted for the active locale.
//	  - Motion respects prefers-reduced-motion: the gauge needle is an
//	    anim.SpringSignal and everything else only fades in.
//
// Options that compile but cannot work (a misspelt enum, no series, a negative
// pie value) are reported by the development checks in check.go.
package charts
