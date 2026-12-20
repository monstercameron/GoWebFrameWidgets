package pages

import (
	"context"
	"strconv"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWidgets/charts"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// BoxPlotLab is the standalone BoxPlot lab for merging into chartLabs.
func BoxPlotLab() *lab {
	return newLab("boxplot", "BoxPlot", chartEvents([]*param{
		cText("title", "Title", "Response time distributions"),
		cChoice("quartileRule", "QuartileRule", "exclusive", "exclusive", "inclusive"),
		cChoice("domain", "Domain", "auto", "auto", "0 to 120"),
		cBehaviour("dataToggle", "DataToggle", true),
	}, "OnActive"), func(ctx context.Context, l *lab) h.Node {
		rule := charts.QuartileExclusive
		if l.s("quartileRule") == "inclusive" {
			rule = charts.QuartileInclusive
		}
		domain := charts.Domain{}
		if l.s("domain") == "0 to 120" {
			domain = charts.Domain{Min: 0, Max: 120}
		}
		o := charts.BoxPlotOpts{Common: cdemo(l), Title: l.txt("title"), Labels: rx.Const(kit.Lits("Control", "New build", "Canary")),
			Samples:      rx.Const([][]float64{{18, 22, 25, 27, 28, 31, 34, 38}, {20, 23, 25, 26, 27, 30, 33, 88}, {16, 20, 21, 24, 25, 26, 29, 31}}),
			QuartileRule: rule, Domain: domain, DataToggle: l.b("dataToggle")}
		if l.b("onActive") {
			o.OnActive = func(a charts.Active) {
				l.logf("OnActive(" + a.Label + ": " + strconv.FormatFloat(a.Value, 'f', -1, 64) + ")")
			}
		}
		return cwide(charts.BoxPlot(ctx, o))
	}, func(t *rx.Track, l *lab) string {
		g := chartSource(t, l)
		g.str("title", "Title")
		g.add("Labels", `rx.Const(kit.Lits("Control", "New build", "Canary"))`)
		g.add("Samples", `rx.Const([][]float64{{18,22,25,27,28,31,34,38},{20,23,25,26,27,30,33,88},{16,20,21,24,25,26,29,31}})`)
		if l.sT(t, "quartileRule") == "inclusive" {
			g.add("QuartileRule", "charts.QuartileInclusive")
		}
		if l.sT(t, "domain") == "0 to 120" {
			g.add("Domain", "charts.Domain{Min: 0, Max: 120}")
		}
		g.yes("dataToggle", "DataToggle")
		g.on("OnActive", "func(a charts.Active) { /* the distribution under inspection */ }")
		return g.call("BoxPlot")
	})
}

// BoxPlotCatalog returns translated labels for merging into the page catalogue.
func BoxPlotCatalog(locale string) map[string]string {
	switch locale {
	case "es":
		return map[string]string{"lab.boxplot.title": "Distribuciones del tiempo de respuesta", "lab.boxplot.quartileRule": "Regla de cuartiles", "lab.boxplot.domain": "Dominio"}
	case "ar":
		return map[string]string{"lab.boxplot.title": "توزيعات زمن الاستجابة", "lab.boxplot.quartileRule": "قاعدة الأرباع", "lab.boxplot.domain": "النطاق"}
	default:
		return map[string]string{"lab.boxplot.title": "Response time distributions", "lab.boxplot.quartileRule": "Quartile rule", "lab.boxplot.domain": "Domain"}
	}
}

// BoxPlotReference documents every public BoxPlot option for catalogue merging.
func BoxPlotReference() []refRow {
	return []refRow{r("Title", "kit.Text", "none", "Visible and accessible chart name.", "title"), r("Labels", "rx.Getter[[]kit.Text]", "1, 2, 3...", "One category label per distribution.", ""), r("Samples", "rx.Getter[[][]float64]", "nil", "Raw finite samples, one slice per label; ignored when Summaries is set.", ""), r("Summaries", "rx.Getter[[]charts.FiveNumberSummary]", "nil", "Precomputed ordered whisker and quartile values with optional outliers.", ""), r("QuartileRule", "charts.QuartileRule", "QuartileExclusive", "QuartileExclusive excludes an odd sample median from both halves; QuartileInclusive includes it in each half.", "quartileRule"), r("ValueTitle", "kit.Text", "none", "Caption of the numeric axis.", ""), r("Domain", "charts.Domain", "follows data", "Fixed numeric axis range.", "domain"), r("DataToggle", "bool", "false", "Offers the accessible data table switch.", "dataToggle"), r("FormatValue", "func(float64) string", "locale number", "Formats axis, table and tooltip values.", ""), r("OnActive", "func(charts.Active)", "nil", "Called when keyboard or pointer inspection changes.", "onActive")}
}
