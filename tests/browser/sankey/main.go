//go:build js && wasm

// Command sankey renders Sankey charts with formatted amounts and pinned node
// colours beside a Bar with the same slots, in the three colour modes and both
// reading directions.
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

func main() {
	mux := router.New(router.WithHashMode())
	mux.HandleIndex(func(ctx context.Context, _ *router.Context) h.Node {
		yen := func(v float64) string { return "¥" + strconv.FormatFloat(v, 'f', 0, 64) }
		pair := func(locale, mode string) h.Node {
			dir, names := "ltr", []string{"Income", "Housing", "Kept"}
			if locale == "ar" {
				dir, names = "rtl", []string{"الدخل", "السكن", "المتبقي"}
			}
			lctx, common := i18n.WithLocale(ctx, locale), func(id string) kit.Common {
				return kit.Common{ID: id + "-" + mode + "-" + locale, Mode: rx.Const(mode)}
			}
			return h.Div(h.ID("wrap-"+mode+"-"+locale), h.Attr("dir", dir), h.Lang(locale),
				charts.Sankey(lctx, charts.SankeyOpts{Common: common("sankey"), Title: kit.Lit(names[0]), FormatValue: yen,
					Nodes: rx.Const([]charts.SankeyNode{
						{ID: "in", Label: kit.Lit(names[0])},
						{ID: "home", Label: kit.Lit(names[1]), Slot: 5},
						{ID: "kept", Label: kit.Lit(names[2]), Slot: 7}}),
					Links: rx.Const([]charts.SankeyLink{{Source: "in", Target: "home", Value: 14400}, {Source: "in", Target: "kept", Value: 5600}})}),
				charts.Bar(lctx, charts.BarOpts{Common: common("bar"), Title: kit.Lit(names[0]), FormatValue: yen,
					Labels: rx.Const(kit.Lits("2026")),
					Series: rx.Const([]charts.Values{
						{Key: "kept", Name: kit.Lit(names[2]), Slot: 7, Values: []float64{5600}},
						{Key: "home", Name: kit.Lit(names[1]), Slot: 5, Values: []float64{14400}}})}))
		}
		return h.Main(h.ID("main"), h.TabIndex(-1), h.H1(h.T("Sankey")),
			pair("en", "light"), pair("en", "dark"), pair("en", "contrast"), pair("ar", "light"))
	})
	b := i18n.NewBundle("en")
	for _, locale := range []string{"en", "ar"} {
		catalog := maps.Clone(kit.Catalog(locale))
		maps.Copy(catalog, charts.Catalog(locale))
		b.AddCatalog(locale, i18n.Catalog{Messages: catalog, Plurals: kit.Plurals(locale)})
	}
	if err := app.New(mux, app.WithGlobalCSS(ds.Globals()...), app.WithI18n(i18n.Config{DefaultLocale: "en", Supported: []string{"en", "ar"}, Bundle: b})).Mount("#app"); err != nil {
		println(err.Error())
	}
}
