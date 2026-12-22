package pages

import (
	"context"
	"strconv"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/kit"
	"github.com/monstercameron/GoWebFrameWidgets/widgets"
)

// dashboardFlowLab is the standalone lab for tiles laid out by order and width.
func dashboardFlowLab() *lab {
	params := []*param{
		textParam("label", "Label", "Money", false),
		choose("tiles", "Tiles", "5", "2", "3", "4", "5", "6"),
		choose("spans", "Span of each tile", "mixed", "mixed", "quarter", "half", "full"),
		toggle("reversed", "Tiles in reverse order", false),
		toggle("fill", "Fill", false),
	}
	return widgetLab("layout", "dashboardflow", "DashboardFlow", params,
		func(ctx context.Context, l *lab) h.Node {
			tiles := dashboardFlowDemo(l.num("tiles"), l.s("spans"), l.b("reversed"))
			return wide(widgets.DashboardFlow(ctx, widgets.DashboardFlowOpts{Common: demo(l), Label: l.text("label"), Tiles: rx.Const(tiles), Fill: l.b("fill"),
				Tile: func(_ context.Context, id string) widgets.PanelOpts {
					return widgets.PanelOpts{Title: kit.Lit(dashboardFlowNames[id]), Body: func(context.Context) h.Node { return h.P(h.T("Sample figures")) }}
				}}))
		},
		func(t *rx.Track, l *lab) string {
			g := sourceFor(t, l)
			g.str("label", "Label")
			count, _ := strconv.Atoi(g.val("tiles"))
			tiles := dashboardFlowDemo(count, g.val("spans"), g.has("reversed"))
			g.add("Tiles", "rx.Const([]widgets.DashboardFlowTile{\n"+dashboardFlowCode(tiles)+"})")
			g.add("Tile", "func(ctx context.Context, id string) widgets.PanelOpts {\n\t\ttitles := map[string]string{\n"+dashboardFlowTitles(tiles)+"\t\t}\n\t\treturn widgets.PanelOpts{Title: kit.Lit(titles[id]), Body: func(context.Context) h.Node { return h.P(h.T(\"Sample figures\")) }}\n\t}")
			g.yes("fill", "Fill")
			return g.call("DashboardFlow", "DashboardFlowOpts")
		})
}

// dashboardFlowNames are the titles of the demo tiles, by ID.
var dashboardFlowNames = map[string]string{"cash": "Cash position", "activity": "Recent activity", "budgets": "Budget health", "bills": "Upcoming bills", "goals": "Savings goals", "reports": "Reports"}

var dashboardFlowIDs = []string{"cash", "activity", "budgets", "bills", "goals", "reports"}

// dashboardFlowDemo is the synthetic tile list the lab shows. The mixed spans
// leave rows that Fill can widen: quarters, a half, then a lone quarter.
func dashboardFlowDemo(count int, spans string, reversed bool) []widgets.DashboardFlowTile {
	mixed := []widgets.DashboardSpan{widgets.DashboardQuarter, widgets.DashboardQuarter, widgets.DashboardHalf, widgets.DashboardQuarter, widgets.DashboardFull, widgets.DashboardHalf}
	tiles := make([]widgets.DashboardFlowTile, 0, count)
	for i := range min(count, len(dashboardFlowIDs)) {
		span := widgets.DashboardSpan(spans)
		if spans == "mixed" {
			span = mixed[i]
		}
		tiles = append(tiles, widgets.DashboardFlowTile{ID: dashboardFlowIDs[i], Span: span})
	}
	if reversed {
		for i, j := 0, len(tiles)-1; i < j; i, j = i+1, j-1 {
			tiles[i], tiles[j] = tiles[j], tiles[i]
		}
	}
	return tiles
}

// dashboardFlowCode writes the tile list shown in the generated code.
func dashboardFlowCode(tiles []widgets.DashboardFlowTile) string {
	names := map[widgets.DashboardSpan]string{widgets.DashboardQuarter: ", Span: widgets.DashboardQuarter", widgets.DashboardHalf: ", Span: widgets.DashboardHalf"}
	code := ""
	for _, tile := range tiles {
		code += "\t{ID: " + strconv.Quote(tile.ID) + names[tile.Span] + "},\n"
	}
	return code
}

// dashboardFlowTitles writes the titles of the listed tiles for the generated code.
func dashboardFlowTitles(tiles []widgets.DashboardFlowTile) string {
	code := ""
	for _, tile := range tiles {
		code += "\t\t\t" + strconv.Quote(tile.ID) + ": " + strconv.Quote(dashboardFlowNames[tile.ID]) + ",\n"
	}
	return code
}

// dashboardFlowRef documents widgets.DashboardFlowOpts and the tile it holds.
func dashboardFlowRef() []refRow {
	return []refRow{
		{"Label", "kit.Text", `"Dashboard"`, "Accessible name of the dashboard region.", "label"},
		{"Tiles", "rx.Getter[[]widgets.DashboardFlowTile]", "nil", "The tiles in reading order, each with an ID and a Span: DashboardFull (the zero value), DashboardHalf or DashboardQuarter. The ID keys the tile: moving it, changing its Span, or hiding or adding other tiles keeps its content, state and keyboard focus. A quarter is as wide as a half below the large breakpoint, and on phones every tile takes the whole row. An empty or repeated ID is left out.", "tiles"},
		{"Tile", "func(context.Context, string) widgets.PanelOpts", "nil", "Describes the tile with that ID: heading, actions and body, drawn once per ID. Its Title is the tile's heading and its name, so give it one.", ""},
		{"Fill", "bool", "false", "The last tile of each row takes the room that is left in it, the last row included. Rows are worked out for each width, so the quarters that become halves are filled to match.", "fill"},
	}
}
