package pages

import (
	"context"
	"strconv"
	"strings"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWidgets/charts"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// SankeyLab demonstrates inspection and activation of weighted flows.
func SankeyLab() *lab {
	return newLab("sankey", "Sankey", chartEvents([]*param{
		cText("title", "Title", "Annual money flow"),
		cChoice("links", "Example", "budget", "budget", "pinned", "simple"),
		cChoice("formatValue", "FormatValue", "default", "default", "percent", "ms"),
	}, "OnActive", "OnActivate"), func(ctx context.Context, l *lab) h.Node {
		nodes, links := sankeyLabData(l.s("links"))
		o := charts.SankeyOpts{Common: cdemo(l), Title: l.txt("title"), Nodes: rx.Const(nodes), Links: rx.Const(links), FormatValue: formats[l.s("formatValue")]}
		if l.b("onActive") {
			o.OnActive = func(e charts.SankeyLink) {
				l.logf("OnActive(" + e.Source + " → " + e.Target + ", " + strconv.FormatFloat(e.Value, 'f', -1, 64) + ")")
			}
		}
		if l.b("onActivate") {
			o.OnActivate = func(link charts.SankeyLink) { l.logf("OnActivate(" + link.Source + ", " + link.Target + ")") }
		}
		return cwide(charts.Sankey(ctx, o))
	}, func(t *rx.Track, l *lab) string {
		g := chartSource(t, l)
		g.str("title", "Title")
		nodes, links := sankeyLabData(l.sT(t, "links"))
		ns := make([]string, len(nodes))
		for i, n := range nodes {
			slot := ""
			if n.Slot != 0 {
				slot = ",Slot:" + strconv.Itoa(n.Slot)
			}
			ns[i] = "{ID:" + strconv.Quote(n.ID) + ",Label:kit.Lit(" + strconv.Quote(n.Label.Resolve(context.Background())) + ")" + slot + "}"
		}
		ls := make([]string, len(links))
		for i, link := range links {
			ls[i] = "{Source:" + strconv.Quote(link.Source) + ",Target:" + strconv.Quote(link.Target) + ",Value:" + strconv.FormatFloat(link.Value, 'f', -1, 64) + "}"
		}
		g.add("Nodes", "rx.Const([]charts.SankeyNode{"+strings.Join(ns, ",")+"})")
		g.add("Links", "rx.Const([]charts.SankeyLink{"+strings.Join(ls, ",")+"})")
		g.from("formatValue", "FormatValue", formatCode)
		g.on("OnActive", "func(e charts.SankeyLink) { /* selected flow */ }")
		g.on("OnActivate", "func(e charts.SankeyLink) { /* open the selected flow */ }")
		return g.call("Sankey")
	})
}

func sankeyLabData(preset string) ([]charts.SankeyNode, []charts.SankeyLink) {
	if preset == "simple" {
		return []charts.SankeyNode{{ID: "start", Label: kit.Lit("Start")}, {ID: "finish", Label: kit.Lit("Finish")}}, []charts.SankeyLink{{Source: "start", Target: "finish", Value: 100}}
	}
	nodes := []charts.SankeyNode{{ID: "income", Label: kit.Lit("Income")}, {ID: "needs", Label: kit.Lit("Needs")}, {ID: "savings", Label: kit.Lit("Savings")}, {ID: "housing", Label: kit.Lit("Housing")}, {ID: "food", Label: kit.Lit("Food")}}
	if preset == "pinned" {
		nodes[2].Slot = 7 // savings stands apart from the spending
	}
	return nodes, []charts.SankeyLink{{Source: "income", Target: "needs", Value: 68}, {Source: "income", Target: "savings", Value: 32}, {Source: "needs", Target: "housing", Value: 42}, {Source: "needs", Target: "food", Value: 26}}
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
	return []refRow{r("Title", "kit.Text", "none", "Visible title and accessible flow context.", "title"), r("Nodes", "rx.Getter[[]charts.SankeyNode]", "required", "Keyed stages with translated labels and optional column hints. Set SankeyNode.Slot (1 to 8) to pin a colour; zero picks one.", "links"), r("Links", "rx.Getter[[]charts.SankeyLink]", "required", "Weighted directed flows between node IDs.", "links"), r("FormatValue", "func(float64) string", "locale number", "Formats values in tooltips, announcements and the table.", "formatValue"), r("OnActive", "func(charts.SankeyLink)", "nil", "Called when keyboard focus reaches a valid flow.", "onActive"), r("OnActivate", "func(charts.SankeyLink)", "nil", "Called on click, tap, Enter, Space or table activation.", "onActivate")}
}
