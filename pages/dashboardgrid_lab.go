package pages

import (
	"context"
	"strconv"
	"strings"

	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
	"github.com/monstercameron/GoWebFrameWidgets/widgets"
)

// dashboardGridLab is kept standalone so the page registry owner can merge it
// without taking ownership of the shared registry file.
func dashboardGridLab() *lab {
	params := []*param{
		choose("columns", "Columns", "4", "2", "3", "4"),
		choose("tiles", "Tiles", "4", "2", "3", "4"),
		toggle("readOnly", "ReadOnly", false),
		toggle("attrs", "Attrs", true),
	}
	return widgetLab("layout", "dashboardgrid", "DashboardGrid", events(params, "OnLayoutChange"),
		func(ctx context.Context, l *lab) h.Node {
			common := demo(l)
			if l.b("attrs") {
				common.Attrs = append(common.Attrs, h.Attr("data-dashboard-example", "synthetic"))
			}
			notes := rx.New("")
			tiles := make([]widgets.DashboardTile, 0, l.num("tiles"))
			for i := range l.num("tiles") {
				id := []string{"cash", "activity", "budgets", "upcoming"}[i%4]
				body := func(context.Context) h.Node { return h.P(dsTile.Sheet(), h.T("Sample dashboard data")) }
				if i == 0 {
					body = func(ctx context.Context) h.Node {
						return kit.TextField(ctx, kit.TextFieldOpts{Label: kit.Msg("wg.dashboard.note"), Value: notes})
					}
				}
				tiles = append(tiles, widgets.DashboardTile{ID: id, Row: 1 + i/2, Column: 1 + i%2, RowSpan: 1, ColumnSpan: 1, MinRows: 1, MinColumns: 1, MaxRows: 3, MaxColumns: 3, Label: kit.Lit([]string{"Cash position", "Recent activity", "Budget health", "Upcoming bills"}[i%4]), Body: body})
			}
			o := widgets.DashboardGridOpts{Common: common, Tiles: tiles, Columns: l.num("columns"), ReadOnly: l.b("readOnly")}
			if l.b("onLayoutChange") {
				o.OnLayoutChange = func(layout []widgets.DashboardTile) {
					l.logf("OnLayoutChange(" + widgets.DashboardLayoutKey(layout) + ")")
				}
			}
			return wide(widgets.DashboardGrid(ctx, o))
		},
		func(t *rx.Track, l *lab) string {
			g := &source{t: t, l: l}
			common := l.commonCode(t)
			if l.bT(t, "attrs") {
				if strings.Contains(common, "Attrs: []h.Item{") {
					common = strings.Replace(common, "Attrs: []h.Item{", "Attrs: []h.Item{h.Attr(\"data-dashboard-example\", \"synthetic\"), ", 1)
				} else {
					common = strings.TrimSuffix(common, "}") + ", Attrs: []h.Item{h.Attr(\"data-dashboard-example\", \"synthetic\")}}"
				}
			}
			g.add("Common", common)
			count, _ := strconv.Atoi(l.sT(t, "tiles"))
			if count < 2 {
				count = 2
			}
			if count > 4 {
				count = 4
			}
			g.number("columns", "Columns", "4")
			code := "[]widgets.DashboardTile{\n"
			for i := 0; i < count; i++ {
				id := []string{"cash", "activity", "budgets", "upcoming"}[i%4]
				name := []string{"Cash position", "Recent activity", "Budget health", "Upcoming bills"}[i%4]
				body := "func(context.Context) h.Node { return h.P(h.T(\"Sample dashboard data\")) }"
				if i == 0 {
					body = "func(ctx context.Context) h.Node { return kit.TextField(ctx, kit.TextFieldOpts{Label: kit.Msg(\"wg.dashboard.note\"), Value: rx.New(\"\")}) }"
				}
				code += "\t\t{ID: " + strconv.Quote(id) + ", Row: " + strconv.Itoa(1+i/2) + ", Column: " + strconv.Itoa(1+i%2) + ", Label: kit.Lit(" + strconv.Quote(name) + "), Body: " + body + "},\n"
			}
			g.add("Tiles", code+"\t}")
			g.yes("readOnly", "ReadOnly")
			g.on("OnLayoutChange", "func(layout []widgets.DashboardTile) { /* persist the layout */ }")
			return g.call("DashboardGrid", "DashboardGridOpts")
		})
}

var dsTile = dashboardGridLabTile()

func dashboardGridLabTile() ds.Lazy {
	return ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("padding: var(--fw-space-md); min-width: 0; background: var(--fw-surface); border-radius: var(--fw-radius-sm)"))
	}}
}

// dashboardGridRef documents the standalone DashboardGrid API for registry integration.
func dashboardGridRef() []refRow {
	return []refRow{
		{"Tiles", "[]widgets.DashboardTile", "empty", "Stable tile identity, placement, spans, constraints and content slots.", "tiles"},
		{"Columns", "int", "4", "Desktop grid column count; tile spans are clamped to the available width.", "columns"},
		{"NarrowColumns", "int", "1", "Column count below the framework medium breakpoint.", ""},
		{"Gap", "widgets.Gap", "GapMD", "Spacing between tiles from the design token scale.", ""},
		{"ReadOnly", "bool", "false", "Renders preview mode without editing handles.", "readOnly"},
		{"Label", "kit.Text", "Dashboard", "Accessible name of the dashboard region.", ""},
		{"OnAction", "func(string)", "nil", "Receives the ID of an action supplied by a tile.", ""},
		{"OnLayoutChange", "func([]widgets.DashboardTile)", "nil", "Called after a proposed layout is committed. Persist the copied snapshot and restore it through Tiles.", ""},
		{"Ref", "*widgets.DashboardGridRef", "nil", "Move, resize, inspect, commit or cancel proposed placements.", ""},
	}
}
