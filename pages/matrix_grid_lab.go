package pages

import (
	"context"
	"slices"
	"strconv"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
	"github.com/monstercameron/GoWebFrameWidgets/widgets"
)

type gridLabRecord struct{ ID, Name, Amount string }

func matrixTableLab() *lab {
	params := []*param{content("label", "Label", "Annual budget comparison"), callback("onActivate", "OnActivate"), browser(onKey, false), browser(onFocus, false)}
	return widgetLab("data", "matrixtable", "MatrixTable", params, func(ctx context.Context, l *lab) h.Node {
		rows := []widgets.MatrixRow{{ID: "group", Label: kit.Msg("wg.matrix.group"), Group: true}, {ID: "rent", ParentID: "group", Label: kit.Msg("wg.matrix.rent"), Values: []string{"$1,200", "$1,250", "$1,250"}}, {ID: "parts", ParentID: "group", Label: kit.Msg("wg.matrix.parts"), Values: []string{"$460", "$510", "$475"}}, {ID: "sales", Label: kit.Msg("wg.matrix.sales"), Values: []string{"$2,800", "$2,950", "$3,100"}}}
		o := widgets.MatrixTableOpts{Common: demo(l), Label: l.text("label"), Rows: rx.NewEqual(rows, nil), Periods: []widgets.MatrixPeriod{{ID: "jan", Label: kit.Msg("wg.matrix.january"), Band: "Q1"}, {ID: "feb", Label: kit.Msg("wg.matrix.february"), Band: "Q1"}, {ID: "mar", Label: kit.Msg("wg.matrix.march"), Band: "Q1"}}}
		if l.b("onActivate") {
			o.OnActivate = func(r, c string) { l.logf("OnActivate(" + strconv.Quote(r) + ", " + strconv.Quote(c) + ")") }
		}
		return wide(widgets.MatrixTable(ctx, o))
	}, func(t *rx.Track, l *lab) string {
		g := sourceFor(t, l)
		g.str("label", "Label")
		g.add("Rows", `rx.NewEqual([]widgets.MatrixRow{{ID:"rent", Label:kit.Lit("Workshop rent"), Values:[]string{"$1,200", "$1,250", "$1,250"}}, {ID:"parts", Label:kit.Lit("Replacement parts"), Values:[]string{"$460", "$510", "$475"}}}, nil)`)
		g.add("Periods", `[]widgets.MatrixPeriod{{ID:"jan", Label:kit.Lit("January")}, {ID:"feb", Label:kit.Lit("February")}, {ID:"mar", Label:kit.Lit("March")}}`)
		g.on("OnActivate", "func(rowID, periodID string) { /* open the month detail */ }")
		return g.call("MatrixTable", "MatrixTableOpts")
	})
}

func dataGridLab() *lab {
	params := []*param{content("label", "Label", "Parts register"), callback("onEdit", "OnEdit"), browser(onKey, false), browser(onFocus, false)}
	return widgetLab("data", "datagrid", "DataGrid", params, func(ctx context.Context, l *lab) h.Node {
		rows := rx.NewEqual([]gridLabRecord{{"row-a", kit.Msg("wg.datagrid.gauge").Getter(ctx)(rx.Untracked()), "12"}, {"row-b", kit.Msg("wg.datagrid.dial").Getter(ctx)(rx.Untracked()), "0"}, {"row-c", kit.Msg("wg.datagrid.probe").Getter(ctx)(rx.Untracked()), "3"}}, func(a, b []gridLabRecord) bool { return slices.Equal(a, b) })
		cols := []widgets.DataGridColumn[gridLabRecord]{{ID: "name", Label: kit.Msg("wg.datagrid.part"), Value: func(r gridLabRecord) string { return r.Name }, Set: func(r gridLabRecord, v string) gridLabRecord { r.Name = v; return r }}, {ID: "amount", Label: kit.Msg("wg.datagrid.quantity"), Value: func(r gridLabRecord) string { return r.Amount }, Set: func(r gridLabRecord, v string) gridLabRecord { r.Amount = v; return r }, Validate: func(v string) string {
			if _, err := strconv.Atoi(v); err != nil {
				return kit.Msg("wg.datagrid.whole").Getter(ctx)(rx.Untracked())
			}
			return ""
		}, Less: func(a, b gridLabRecord) int { return compareGridText(a.Amount, b.Amount) }}}
		o := widgets.DataGridOpts[gridLabRecord]{Common: demo(l), Label: l.text("label"), Rows: rows, Key: func(r gridLabRecord) string { return r.ID }, Columns: cols}
		if l.b("onEdit") {
			o.OnEdit = func(r, c, v string) {
				l.logf("OnEdit(" + strconv.Quote(r) + ", " + strconv.Quote(c) + ", " + strconv.Quote(v) + ")")
			}
		}
		return wide(widgets.DataGrid(ctx, o))
	}, func(t *rx.Track, l *lab) string {
		g := sourceFor(t, l)
		g.str("label", "Label")
		g.add("Rows", `rx.NewEqual([]Part{{ID:"row-a", Name:"Gauge block", Quantity:"12"}, {ID:"row-b", Name:"Dial indicator", Quantity:"0"}}, nil)`)
		g.add("Key", "func(r Part) string { return r.ID }")
		g.add("Columns", `[]widgets.DataGridColumn[Part]{{ID:"name", Label:kit.Lit("Part"), Value:func(r Part)string{return r.Name}, Set:func(r Part,v string)Part{r.Name=v;return r}}, {ID:"quantity", Label:kit.Lit("Quantity"), Value:func(r Part)string{return r.Quantity}, Set:func(r Part,v string)Part{r.Quantity=v;return r}, Validate:func(v string)string{if _,err:=strconv.Atoi(v);err!=nil{return "Enter a whole number."};return ""}}}`)
		g.on("OnEdit", "func(rowKey, columnID, value string) { /* persist the valid edit */ }")
		return "type Part struct { ID, Name, Quantity string }\n\n" + g.call("DataGrid", "DataGridOpts[Part]")
	})
}

func compareGridText(a, b string) int {
	if a < b {
		return -1
	}
	if a > b {
		return 1
	}
	return 0
}
