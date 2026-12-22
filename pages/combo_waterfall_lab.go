package pages

import (
	"context"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/charts"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

func init() {
	kit.Fallback("lab.combo.", func(string) map[string]string { return ComboCatalog("en") })
	kit.Fallback("lab.waterfall.", func(string) map[string]string { return WaterfallCatalog("en") })
}

// ComboLab builds the standalone Combo lab for wiring into chartLabs.
func ComboLab() *lab {
	return newLab("combo", "Combo", chartEvents([]*param{
		cText("title", "Title", "Daily balance and events"), cText("xTitle", "XTitle", "Date"), cText("yTitle", "YTitle", "Balance / change"),
		cChoice("annotations", "Annotations", "none", "none", "line", "band", "shade"),
		cChoice("placement", "Placement", "overlay", "overlay", "stacked panel"),
		cChoice("xScale", "XScale", "time", "linear", "time"),
		cChoice("curve", "Curve", "linear", "linear", "smooth", "step"),
		legendParam(), cBehaviour("dataToggle", "DataToggle", true),
	}, "OnActive", "OnActivate", "OnToggle"), func(ctx context.Context, l *lab) h.Node {
		o := charts.ComboOpts{Common: cdemo(l), Title: l.txt("title"), Annotations: annotationSets[l.s("annotations")], Series: rx.Const(comboLabData()),
			XScale:    map[string]charts.XScale{"time": charts.XTime}[l.s("xScale")],
			Placement: map[string]charts.ComboPlacement{"stacked panel": charts.ComboStackedPanel}[l.s("placement")],
			Curve:     curves[l.s("curve")],
			Legend:    legends[l.s("legend")], DataToggle: l.b("dataToggle"), XTitle: l.txt("xTitle"), YTitle: l.txt("yTitle")}
		if l.b("onActive") {
			o.OnActive = l.activeLog()
		}
		if l.b("onActivate") {
			o.OnActivate = l.activateLog()
		}
		if l.b("onToggle") {
			o.OnToggle = l.toggleLog()
		}
		return cwide(charts.Combo(ctx, o))
	}, func(t *rx.Track, l *lab) string {
		g := chartSource(t, l)
		g.str("title", "Title")
		g.add("Series", `rx.Const([]charts.ComboSeries{
			{Key: "balance", Name: kit.Lit("Balance"), Kind: charts.ComboLine, Points: []charts.Point{{X: 1735689600, Y: 82}, {X: 1735862400, Y: 91}, {X: 1736121600, Y: 76}}},
			{Key: "income", Name: kit.Lit("Income events"), Kind: charts.ComboTick, Points: []charts.Point{{X: 1735689600, Y: 14}, {X: 1736121600, Y: 8}}},
			{Key: "expense", Name: kit.Lit("Expense events"), Kind: charts.ComboTick, Points: []charts.Point{{X: 1735689600, Y: -6}, {X: 1735948800, Y: -11}}},
		})`)
		if l.sT(t, "xScale") == "time" {
			g.add("XScale", "charts.XTime")
		}
		if l.sT(t, "placement") == "stacked panel" {
			g.add("Placement", "charts.ComboStackedPanel")
		}
		g.from("curve", "Curve", curveCode)
		g.from("annotations", "Annotations", annotationCode)
		g.str("xTitle", "XTitle")
		g.str("yTitle", "YTitle")
		g.from("legend", "Legend", legendCode)
		g.yes("dataToggle", "DataToggle")
		g.on("OnActive", "func(a charts.Active) { /* inspect the aligned observation */ }")
		g.on("OnActivate", "func(a charts.Active) { /* open the selected observation */ }")
		g.on("OnToggle", "func(series int, visible bool) { /* update layer state */ }")
		return g.call("Combo")
	})
}

func comboLabData() []charts.ComboSeries {
	return []charts.ComboSeries{
		{Key: "balance", Name: kit.Msg("lab.combo.balance"), Kind: charts.ComboLine, Points: []charts.Point{{X: timeBase, Y: 82}, {X: timeBase + 48*3600, Y: 91}, {X: timeBase + 120*3600, Y: 76}}},
		{Key: "income", Name: kit.Msg("lab.combo.income"), Kind: charts.ComboTick, Points: []charts.Point{{X: timeBase, Y: 14}, {X: timeBase + 120*3600, Y: 8}}},
		{Key: "expense", Name: kit.Msg("lab.combo.expense"), Kind: charts.ComboTick, Points: []charts.Point{{X: timeBase, Y: -6}, {X: timeBase + 72*3600, Y: -11}}},
	}
}

// WaterfallLab builds the standalone Waterfall lab for wiring into chartLabs.
func WaterfallLab() *lab {
	return newLab("waterfall", "Waterfall", chartEvents([]*param{
		legendParam(), cText("title", "Title", "Balance changes"), cFlag("steps", "Subtotals", true),
		cBehaviour("dataToggle", "DataToggle", true),
	}, "OnActive", "OnActivate"), func(ctx context.Context, l *lab) h.Node {
		o := charts.WaterfallOpts{Common: cdemo(l), Title: l.txt("title"), Legend: legends[l.s("legend")], Opening: 24, OpeningLabel: kit.Lit("Opening"), ClosingLabel: kit.Lit("Closing"), Steps: rx.Const(waterfallLabData(l.b("steps"))), DataToggle: l.b("dataToggle")}
		if l.b("onActive") {
			o.OnActive = l.activeLog()
		}
		if l.b("onActivate") {
			o.OnActivate = l.activateLog()
		}
		return cwide(charts.Waterfall(ctx, o))
	}, func(t *rx.Track, l *lab) string {
		g := chartSource(t, l)
		g.str("title", "Title")
		g.from("legend", "Legend", legendCode)
		g.add("Opening", "24")
		g.add("OpeningLabel", `kit.Lit("Opening")`)
		g.add("Steps", "rx.Const([]charts.WaterfallStep{\n"+waterfallSource(l.bT(t, "steps"))+"\n})")
		g.add("ClosingLabel", `kit.Lit("Closing")`)
		g.yes("dataToggle", "DataToggle")
		g.on("OnActive", "func(a charts.Active) { /* inspect a step */ }")
		g.on("OnActivate", "func(a charts.Active) { /* open the selected step */ }")
		return g.call("Waterfall")
	})
}

func waterfallLabData(subtotals bool) []charts.WaterfallStep {
	steps := []charts.WaterfallStep{{Key: "payroll", Label: kit.Lit("Payroll"), Value: -31}, {Key: "sale", Label: kit.Lit("Sale"), Value: 18}, {Key: "refund", Label: kit.Lit("Refund"), Value: -7}}
	if !subtotals {
		return steps
	}
	return []charts.WaterfallStep{{Key: "payroll", Label: kit.Msg("lab.waterfall.payroll"), Value: -31}, {Key: "sale", Label: kit.Msg("lab.waterfall.sale"), Value: 18}, {Key: "subtotal", Label: kit.Msg("lab.waterfall.subtotal"), Kind: charts.WaterfallSubtotal}, {Key: "valuation", Label: kit.Msg("lab.waterfall.valuation"), Kind: charts.WaterfallMissing}, {Key: "reset", Label: kit.Msg("lab.waterfall.reset"), Value: 46, Kind: charts.WaterfallReset}, {Key: "refund", Label: kit.Msg("lab.waterfall.refund"), Value: -7}}
}

func waterfallSource(subtotals bool) string {
	if !subtotals {
		return `{Key:"payroll", Label:kit.Lit("Payroll"), Value:-31}, {Key:"sale", Label:kit.Lit("Sale"), Value:18}, {Key:"refund", Label:kit.Lit("Refund"), Value:-7},`
	}
	return `{Key:"payroll", Label:kit.Lit("Payroll"), Value:-31}, {Key:"sale", Label:kit.Lit("Sale"), Value:18}, {Key:"subtotal", Label:kit.Lit("Known balance"), Kind:charts.WaterfallSubtotal}, {Key:"valuation", Label:kit.Lit("Property valuation"), Kind:charts.WaterfallMissing}, {Key:"reset", Label:kit.Lit("Revalued balance"), Value:46, Kind:charts.WaterfallReset}, {Key:"refund", Label:kit.Lit("Refund"), Value:-7},`
}

// ComboCatalog returns this lab's messages for an application catalogue merge.
func ComboCatalog(locale string) map[string]string {
	switch locale {
	case "es":
		return map[string]string{"lab.combo.title": "Saldo diario y movimientos", "lab.combo.balance": "Saldo", "lab.combo.income": "Ingresos", "lab.combo.expense": "Gastos"}
	case "ar":
		return map[string]string{"lab.combo.title": "الرصيد اليومي والحركات", "lab.combo.balance": "الرصيد", "lab.combo.income": "الدخل", "lab.combo.expense": "المصروفات"}
	default:
		return map[string]string{"lab.combo.title": "Daily balance and events", "lab.combo.balance": "Balance", "lab.combo.income": "Income events", "lab.combo.expense": "Expense events"}
	}
}

// WaterfallCatalog returns this lab's messages for an application catalogue merge.
func WaterfallCatalog(locale string) map[string]string {
	switch locale {
	case "es":
		return map[string]string{"lab.waterfall.title": "Cambios de saldo", "lab.waterfall.missing": "Valoración no disponible", "lab.waterfall.payroll": "Nómina", "lab.waterfall.sale": "Venta", "lab.waterfall.subtotal": "Saldo conocido", "lab.waterfall.valuation": "Valoración de inmueble", "lab.waterfall.reset": "Saldo revaluado", "lab.waterfall.refund": "Reembolso"}
	case "ar":
		return map[string]string{"lab.waterfall.title": "تغيرات الرصيد", "lab.waterfall.missing": "التقييم غير متاح", "lab.waterfall.payroll": "الرواتب", "lab.waterfall.sale": "المبيعات", "lab.waterfall.subtotal": "الرصيد المعروف", "lab.waterfall.valuation": "تقييم العقار", "lab.waterfall.reset": "الرصيد بعد إعادة التقييم", "lab.waterfall.refund": "استرداد"}
	default:
		return map[string]string{"lab.waterfall.title": "Balance changes", "lab.waterfall.missing": "Valuation unavailable", "lab.waterfall.payroll": "Payroll", "lab.waterfall.sale": "Sale", "lab.waterfall.subtotal": "Known balance", "lab.waterfall.valuation": "Property valuation", "lab.waterfall.reset": "Revalued balance", "lab.waterfall.refund": "Refund"}
	}
}

// ComboReference documents every public Combo option.
func ComboReference() []refRow {
	return []refRow{rTitle, r("Series", "rx.Getter[[]charts.ComboSeries]", "required", "Keyed layers of dated points; each layer selects ComboLine, ComboArea, ComboBar or ComboTick. Missing x values remain blank in the aligned table. Set Axis to ComboSecondary to use the right scale.", ""), r("XScale", "charts.XScale", "XLinear", "XLinear or XTime; every layer shares the same x scale.", "xScale"), r("Placement", "charts.ComboPlacement", "ComboOverlay", "ComboOverlay shares one plot; ComboStackedPanel places bars and ticks in a lower panel.", "placement"), r("Curve", "charts.Curve", "CurveLinear", "CurveLinear, CurveSmooth or CurveStep for line and area layers.", "curve"), r("XTitle", "kit.Text", "none", "Caption of the shared time or number axis.", ""), r("YTitle", "kit.Text", "none", "Caption of the primary value axis.", ""), r("YDomain", "charts.Domain", "follows data", "Fixed primary value range; zero follows data.", ""), r("SecondaryYTitle", "kit.Text", "none", "Optional caption for the right value axis; use it to state the secondary unit.", ""), r("SecondaryYDomain", "charts.Domain", "follows data", "Optional fixed range for series with Axis ComboSecondary.", ""), rNotes, rLegend, rToggle, r("FormatX", "func(float64) string", "locale number or date", "Formats shared x labels and, unless FormatXFull is set, tooltips and the table. Without it, XTime shows the date alone when every point is at midnight UTC.", ""), r("FormatXFull", "func(float64) string", "locale number or date", "Formats x in tooltips, announcements and the table. FormatX keeps the axis.", ""), r("FormatY", "func(float64) string", "locale number", "Formats primary values and the accessible table.", ""), r("FormatSecondaryY", "func(float64) string", "locale number", "Formats secondary values and the accessible table.", ""), rActive, rActivate, rOnTog}
}

// WaterfallReference documents every public Waterfall option.
func WaterfallReference() []refRow {
	return []refRow{rTitle, r("Opening", "float64", "0", "Known starting balance.", ""), r("OpeningLabel", "kit.Text", "Opening", "Label for the starting balance.", ""), r("Steps", "rx.Getter[[]charts.WaterfallStep]", "required", "Deltas, subtotals, resets and explicitly missing valuations.", ""), r("ClosingLabel", "kit.Text", "Closing", "Label for the computed final balance.", ""), rLegend, rToggle, r("FormatValue", "func(float64) string", "locale number", "Formats balances and signed changes.", ""), rActive, rActivate}
}
