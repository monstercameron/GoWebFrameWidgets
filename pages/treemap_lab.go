package pages

import (
	"context"
	"strconv"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWidgets/charts"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// TreemapLab is the standalone interactive chart lab.
func TreemapLab() *lab {
	return newLab("treemap", "Treemap", chartEvents([]*param{
		cText("title", "Title", "Annual spending"),
		cChoice("nodes", "Example", "budget", "budget", "flat"),
	}, "OnActive", "OnDrilldown"), func(ctx context.Context, l *lab) h.Node {
		o := charts.TreemapOpts{Common: cdemo(l), Title: l.txt("title"), Nodes: rx.Const(treemapLabData(l.s("nodes")))}
		if l.b("onActive") {
			o.OnActive = func(a charts.Active) {
				l.logf("OnActive(" + a.Key + ", " + strconv.FormatFloat(a.Value, 'f', -1, 64) + ")")
			}
		}
		if l.b("onDrilldown") {
			o.OnDrilldown = func(path []string) { l.logf("OnDrilldown(" + strconv.Quote(stringsJoin(path)) + ")") }
		}
		return cwide(charts.Treemap(ctx, o))
	}, func(t *rx.Track, l *lab) string {
		g := chartSource(t, l)
		g.str("title", "Title")
		g.add("Nodes", `rx.Const([]charts.TreemapNode{{ID:"housing",Label:kit.Lit("Housing"),Children:[]charts.TreemapNode{{ID:"rent",Label:kit.Lit("Rent"),Weight:1200},{ID:"utilities",Label:kit.Lit("Utilities"),Weight:180}}},{ID:"food",Label:kit.Lit("Food"),Weight:620},{ID:"travel",Label:kit.Lit("Travel"),Weight:340}})`)
		g.on("OnActive", "func(a charts.Active) { /* selected node */ }")
		g.on("OnDrilldown", "func(path []string) { /* update the related view */ }")
		return g.call("Treemap")
	})
}

func treemapLabData(example string) []charts.TreemapNode {
	if example == "flat" {
		return []charts.TreemapNode{{ID: "research", Label: kit.Lit("Research"), Weight: 48}, {ID: "design", Label: kit.Lit("Design"), Weight: 31}, {ID: "delivery", Label: kit.Lit("Delivery"), Weight: 21}}
	}
	return []charts.TreemapNode{{ID: "housing", Label: kit.Lit("Housing"), Children: []charts.TreemapNode{{ID: "rent", Label: kit.Lit("Rent"), Weight: 1200}, {ID: "utilities", Label: kit.Lit("Utilities"), Weight: 180}, {ID: "repairs", Label: kit.Lit("Repairs"), Weight: 0}}}, {ID: "food", Label: kit.Lit("Food"), Weight: 620}, {ID: "travel", Label: kit.Lit("Travel"), Weight: 340}}
}

// TreemapCatalog returns standalone lab control labels for one locale.
func TreemapCatalog(locale string) map[string]string {
	switch locale {
	case "es":
		return map[string]string{"lab.treemap.title": "Gastos anuales", "lab.treemap.example": "Ejemplo", "lab.treemap.budget": "Presupuesto", "lab.treemap.flat": "Plano"}
	case "ar":
		return map[string]string{"lab.treemap.title": "الإنفاق السنوي", "lab.treemap.example": "مثال", "lab.treemap.budget": "الميزانية", "lab.treemap.flat": "مسطح"}
	default:
		return map[string]string{"lab.treemap.title": "Annual spending", "lab.treemap.example": "Example", "lab.treemap.budget": "Budget", "lab.treemap.flat": "Flat"}
	}
}

// TreemapReference documents every public Treemap option for catalogue merging.
func TreemapReference() []refRow {
	return []refRow{
		r("Title", "kit.Text", "none", "Visible title and accessible chart context.", "title"),
		r("Nodes", "rx.Getter[[]charts.TreemapNode]", "required", "Keyed children. Leaf Weight values are summed into their parents.", ""),
		r("FormatValue", "func(float64) string", "locale number", "Formats node values and parent totals.", ""),
		r("OnActive", "func(charts.Active)", "nil", "Called as keyboard or pointer focus moves across nodes.", "onActive"),
		r("OnDrilldown", "func([]string)", "nil", "Called with the stable ID path after Enter or Space opens a parent or returns to its parent row.", "onDrilldown"),
	}
}

func stringsJoin(v []string) string {
	if len(v) == 0 {
		return ""
	}
	var out string
	for i, s := range v {
		if i > 0 {
			out += "/"
		}
		out += s
	}
	return out
}
