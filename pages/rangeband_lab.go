package pages

import (
	"context"
	"strconv"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWidgets/charts"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// RangeBandLab is the standalone RangeBand lab for merging into chartLabs.
func RangeBandLab() *lab {
	return newLab("rangeband", "RangeBand", chartEvents([]*param{
		cText("title", "Title", "Forecast interval"),
		cChoice("xScale", "XScale", "linear", "linear", "time"),
		cChoice("yDomain", "YDomain", "auto", "auto", "0 to 100"),
		legendParam(), cBehaviour("dataToggle", "DataToggle", true),
	}, "OnActive", "OnToggle"), func(ctx context.Context, l *lab) h.Node {
		scale := charts.XLinear
		if l.s("xScale") == "time" {
			scale = charts.XTime
		}
		domain := charts.Domain{}
		if l.s("yDomain") == "0 to 100" {
			domain = charts.Domain{Min: 0, Max: 100}
		}
		o := charts.RangeBandOpts{Common: cdemo(l), Title: l.txt("title"), XScale: scale, YDomain: domain, Legend: legends[l.s("legend")], DataToggle: l.b("dataToggle"),
			Series: rx.Const([]charts.RangeSeries{{Key: "forecast", Name: kit.Lit("Forecast"), Points: []charts.RangePoint{{X: 1, Low: 22, High: 44, Center: 32, HasCenter: true}, {X: 2, Low: 28, High: 53, Center: 39, HasCenter: true}, {X: 3, Low: 31, High: 61, Center: 46, HasCenter: true}, {X: 4, Low: 38, High: 66, Center: 51, HasCenter: true}, {X: 5, Low: 42, High: 75, Center: 58, HasCenter: true}}}, {Key: "baseline", Name: kit.Lit("Baseline"), Points: []charts.RangePoint{{X: 1, Low: 18, High: 35}, {X: 2, Low: 20, High: 39}, {X: 3, Low: 24, High: 43}, {X: 4, Low: 27, High: 47}, {X: 5, Low: 30, High: 51}}}})}
		if l.b("onActive") {
			o.OnActive = func(a charts.Active) {
				l.logf("OnActive(" + a.Label + ": " + strconv.FormatFloat(a.Value, 'f', -1, 64) + ")")
			}
		}
		if l.b("onToggle") {
			o.OnToggle = l.toggleLog()
		}
		return cwide(charts.RangeBand(ctx, o))
	}, func(t *rx.Track, l *lab) string {
		g := chartSource(t, l)
		g.str("title", "Title")
		g.add("Series", `rx.Const([]charts.RangeSeries{{Key:"forecast",Name:kit.Lit("Forecast"),Points:[]charts.RangePoint{{X:1,Low:22,High:44,Center:32,HasCenter:true},{X:2,Low:28,High:53,Center:39,HasCenter:true},{X:3,Low:31,High:61,Center:46,HasCenter:true},{X:4,Low:38,High:66,Center:51,HasCenter:true},{X:5,Low:42,High:75,Center:58,HasCenter:true}}},{Key:"baseline",Name:kit.Lit("Baseline"),Points:[]charts.RangePoint{{X:1,Low:18,High:35},{X:2,Low:20,High:39},{X:3,Low:24,High:43},{X:4,Low:27,High:47},{X:5,Low:30,High:51}}}})`)
		if l.sT(t, "xScale") == "time" {
			g.add("XScale", "charts.XTime")
		}
		if l.sT(t, "yDomain") == "0 to 100" {
			g.add("YDomain", "charts.Domain{Min: 0, Max: 100}")
		}
		g.from("legend", "Legend", legendCode)
		g.yes("dataToggle", "DataToggle")
		g.on("OnActive", "func(a charts.Active) { /* the interval under inspection */ }")
		g.on("OnToggle", "func(series int, visible bool) { /* update the legend state */ }")
		return g.call("RangeBand")
	})
}

// RangeBandCatalog returns translated labels for merging into the page catalogue.
func RangeBandCatalog(locale string) map[string]string {
	switch locale {
	case "es":
		return map[string]string{"lab.rangeband.title": "Intervalo de previsión", "lab.rangeband.xScale": "Escala X", "lab.rangeband.domain": "Dominio Y"}
	case "ar":
		return map[string]string{"lab.rangeband.title": "نطاق التنبؤ", "lab.rangeband.xScale": "مقياس المحور س", "lab.rangeband.domain": "نطاق المحور ص"}
	default:
		return map[string]string{"lab.rangeband.title": "Forecast interval", "lab.rangeband.xScale": "X scale", "lab.rangeband.domain": "Y domain"}
	}
}

// RangeBandReference documents every public RangeBand option for catalogue merging.
func RangeBandReference() []refRow {
	return []refRow{r("Title", "kit.Text", "none", "Visible and accessible chart name.", "title"), r("Series", "rx.Getter[[]charts.RangeSeries]", "required", "Named runs of numeric or epoch-second intervals; nonfinite bounds break the band.", ""), r("XScale", "charts.XScale", "XLinear", "XLinear uses numbers; XTime formats seconds since the Unix epoch as dates.", "xScale"), r("XTitle", "kit.Text", "none", "Caption of the horizontal axis.", ""), r("YTitle", "kit.Text", "none", "Caption of the vertical axis.", ""), r("YDomain", "charts.Domain", "follows data", "Fixed numeric range for low, high and central values.", "yDomain"), rLegend, rToggle, r("FormatX", "func(float64) string", "locale number or date", "Formats horizontal axis labels and, unless FormatXFull is set, tooltips and table values. Without it, XTime shows the date alone when every point is at midnight UTC.", ""), r("FormatXFull", "func(float64) string", "locale number or date", "Formats x in tooltips, announcements and the table. FormatX keeps the axis.", ""), r("FormatY", "func(float64) string", "locale number", "Formats interval bounds, axis labels and tooltips.", ""), rActive, rOnTog}
}
