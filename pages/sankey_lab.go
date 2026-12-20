package pages

import (
	"context"
	"strconv"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWidgets/charts"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// SankeyLab is the standalone chart lab. Merge it into chartLabs when the
// shared lab registry is ready for this component.
func SankeyLab() *lab {
	return newLab("sankey", "Sankey", chartEvents([]*param{
		cText("title", "Title", "Annual money flow"),
		cChoice("links", "Example", "budget", "budget", "simple"),
	}, "OnActive"), func(ctx context.Context, l *lab) h.Node {
		nodes, links := sankeyLabData(l.s("links"))
		o := charts.SankeyOpts{Common: cdemo(l), Title: l.txt("title"), Nodes: rx.Const(nodes), Links: rx.Const(links)}
		if l.b("onActive") {
			o.OnActive = func(e charts.SankeyLink) {
				l.logf("OnActive(" + e.Source + " → " + e.Target + ", " + strconv.FormatFloat(e.Value, 'f', -1, 64) + ")")
			}
		}
		return cwide(charts.Sankey(ctx, o))
	}, func(t *rx.Track, l *lab) string {
		g := chartSource(t, l)
		g.str("title", "Title")
		g.add("Nodes", `rx.Const([]charts.SankeyNode{{ID:"income",Label:kit.Lit("Income")},{ID:"needs",Label:kit.Lit("Needs")},{ID:"savings",Label:kit.Lit("Savings")}})`)
		g.add("Links", `rx.Const([]charts.SankeyLink{{Source:"income",Target:"needs",Value:68},{Source:"income",Target:"savings",Value:32}})`)
		g.on("OnActive", "func(e charts.SankeyLink) { /* selected flow */ }")
		return g.call("Sankey")
	})
}

func sankeyLabData(preset string) ([]charts.SankeyNode, []charts.SankeyLink) {
	if preset == "simple" {
		return []charts.SankeyNode{{ID: "start", Label: kit.Lit("Start")}, {ID: "finish", Label: kit.Lit("Finish")}}, []charts.SankeyLink{{Source: "start", Target: "finish", Value: 100}}
	}
	return []charts.SankeyNode{{ID: "income", Label: kit.Lit("Income")}, {ID: "needs", Label: kit.Lit("Needs")}, {ID: "savings", Label: kit.Lit("Savings")}, {ID: "housing", Label: kit.Lit("Housing")}, {ID: "food", Label: kit.Lit("Food")}}, []charts.SankeyLink{{Source: "income", Target: "needs", Value: 68}, {Source: "income", Target: "savings", Value: 32}, {Source: "needs", Target: "housing", Value: 42}, {Source: "needs", Target: "food", Value: 26}}
}

// SankeyCatalog returns this lab's labels for merging into the pages catalogue.
func SankeyCatalog(locale string) map[string]string {
	switch locale {
	case "es":
		return map[string]string{"lab.sankey.title": "Flujo anual de dinero", "lab.sankey.example": "Ejemplo", "lab.sankey.budget": "Presupuesto", "lab.sankey.simple": "Simple"}
	case "ar":
		return map[string]string{"lab.sankey.title": "تدفق الأموال السنوي", "lab.sankey.example": "مثال", "lab.sankey.budget": "الميزانية", "lab.sankey.simple": "بسيط"}
	default:
		return map[string]string{"lab.sankey.title": "Annual money flow", "lab.sankey.example": "Example", "lab.sankey.budget": "Budget", "lab.sankey.simple": "Simple"}
	}
}

// SankeyReference documents every public Sankey option for catalogue merging.
func SankeyReference() []refRow {
	return []refRow{r("Title", "kit.Text", "none", "Visible title and accessible flow context.", "title"), r("Nodes", "rx.Getter[[]charts.SankeyNode]", "required", "Keyed stages with translated labels and optional column hints.", ""), r("Links", "rx.Getter[[]charts.SankeyLink]", "required", "Weighted directed flows between node IDs.", ""), r("OnActive", "func(charts.SankeyLink)", "nil", "Called when keyboard focus reaches a valid flow.", "onActive")}
}
