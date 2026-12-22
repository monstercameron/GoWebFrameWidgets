//go:build js && wasm

// Command endlabels renders Line charts with LegendInline in two colour modes and
// both reading directions. The browser suite looks at them in a wide and a narrow
// window, to check that the labels at the line ends stay inside the chart, do not
// overlap, and give way to the legend where they do not fit.
package main

import (
	"context"
	"maps"
	"strconv"

	"github.com/monstercameron/GoWebFrameWerks/app"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/i18n"
	"github.com/monstercameron/GoWebFrameWerks/router"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/charts"
	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

const jan1 = 1767225600 // 2026-01-01 00:00 UTC

func months(name string, values ...float64) charts.Series {
	pts := make([]charts.Point, len(values))
	for i, v := range values {
		pts[i] = charts.Point{X: jan1 + float64(i)*31*86400, Y: v}
	}
	return charts.Series{Name: kit.Lit(name), Points: pts}
}

func main() {
	mux := router.New(router.WithHashMode())
	mux.HandleIndex(func(ctx context.Context, _ *router.Context) h.Node {
		money := func(v float64) string { return "$" + strconv.FormatFloat(v, 'f', 0, 64) }
		worth := []charts.Series{months("Owned", 182000, 187500, 191200, 189800, 196400, 203900), months("Owed", 94000, 93100, 92300, 91400, 90600, 89700)}
		close := []charts.Series{months("Savings", 90000, 95000, 99000, 100000), months("Pension", 91000, 94000, 98000, 99600)}
		many := []charts.Series{months("A", 1, 2, 3), months("B", 2, 3, 4), months("C", 3, 4, 5), months("D", 4, 5, 6), months("E", 5, 6, 7)}
		chart := func(id, locale, mode string, data []charts.Series) h.Node {
			dir := "ltr"
			if locale == "ar" {
				dir = "rtl"
			}
			return h.Div(h.ID("wrap-"+id), h.Attr("dir", dir),
				charts.Line(i18n.WithLocale(ctx, locale), charts.LineOpts{Common: kit.Common{ID: id, Mode: rx.Const(mode)}, Title: kit.Lit("Net worth"),
					Series: rx.Const(data), XScale: charts.XTime, Legend: charts.LegendInline, FormatY: money}))
		}
		return h.Main(h.ID("main"), h.TabIndex(-1),
			chart("light", "en", "light", worth),
			chart("dark-ar", "ar", "dark", worth),
			chart("close", "en", "light", close),
			chart("close-ar", "ar", "dark", close),
			chart("many", "en", "light", many))
	})
	b := i18n.NewBundle("en")
	for _, locale := range []string{"en", "ar"} {
		catalog := maps.Clone(kit.Catalog(locale))
		maps.Copy(catalog, charts.Catalog(locale))
		plurals := kit.Plurals(locale)
		b.AddCatalog(locale, i18n.Catalog{Messages: catalog, Plurals: plurals})
	}
	if err := app.New(mux, app.WithGlobalCSS(ds.Globals()...), app.WithI18n(i18n.Config{DefaultLocale: "en", Supported: []string{"en", "ar"}, Bundle: b})).Mount("#app"); err != nil {
		println(err.Error())
	}
}
