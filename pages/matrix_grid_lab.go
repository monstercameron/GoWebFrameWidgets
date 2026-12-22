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
	params := []*param{content("label", "Label", "Annual budget comparison"), toggle("numeric", "Numeric", true), choose("align", "Align", "start", "start", "center", "end"), callback("onActivate", "OnActivate"), browser(onKey, false), browser(onFocus, false)}
	return widgetLab("data", "matrixtable", "MatrixTable", params, func(ctx context.Context, l *lab) h.Node {
		months := []string{"january", "february", "march", "april", "may", "june", "july", "august", "september", "october", "november", "december"}
		periods := make([]widgets.MatrixPeriod, len(months))
		for i, month := range months {
			periods[i] = widgets.MatrixPeriod{ID: month, Label: kit.Msg("wg.matrix." + month), Band: "2026", Current: month == "june"}
		}
		rows := []widgets.MatrixRow{{ID: "group", Label: kit.Msg("wg.matrix.group"), Group: true}, {ID: "rent", ParentID: "group", Label: kit.Msg("wg.matrix.rent"), Values: []string{"$1,200", "$1,250", "$1,250", "$1,250", "$1,300", "$1,300", "$1,300", "$1,300", "$1,350", "$1,350", "$1,350", "$1,350"}}, {ID: "parts", ParentID: "group", Label: kit.Msg("wg.matrix.parts"), Cells: []widgets.MatrixCell{{Text: "$460"}, {Text: "$510", Tone: widgets.ToneDanger, Detail: "+10", Label: "510 of 500"}, {Text: "$475"}, {Text: "$490"}, {Text: "$525", Tone: widgets.ToneDanger, Detail: "+25", Label: "525 of 500"}, {Text: "$480"}, {Text: "$530", Tone: widgets.ToneDanger, Detail: "+30", Label: "530 of 500"}, {Text: "$515", Tone: widgets.ToneDanger, Detail: "+15", Label: "515 of 500"}, {Text: "$500"}, {Text: "$545", Tone: widgets.ToneDanger, Detail: "+45", Label: "545 of 500"}, {Text: "$520", Tone: widgets.ToneDanger, Detail: "+20", Label: "520 of 500"}, {Text: "$560", Tone: widgets.ToneDanger, Detail: "+60", Label: "560 of 500"}}}, {ID: "sales", Label: kit.Msg("wg.matrix.sales"), Values: []string{"$2,800", "$2,950", "$3,100", "$2,900", "$3,200", "$3,050", "$3,300", "$3,250", "$3,400", "$3,350", "$3,600", "$3,800"}}}
		o := widgets.MatrixTableOpts{Common: demo(l), Label: l.text("label"), Rows: rx.NewEqual(rows, nil), Periods: periods, Numeric: l.b("numeric"), Align: widgets.Align(l.enum("align", "start"))}
		if l.b("onActivate") {
			o.OnActivate = func(r, c string) { l.logf("OnActivate(" + strconv.Quote(r) + ", " + strconv.Quote(c) + ")") }
		}
		return wide(widgets.MatrixTable(ctx, o))
	}, func(t *rx.Track, l *lab) string {
		g := sourceFor(t, l)
		g.str("label", "Label")
		g.add("Rows", `rx.NewEqual([]widgets.MatrixRow{{ID: "group", Label: kit.Msg("wg.matrix.group"), Group: true},
  {ID: "rent", ParentID: "group", Label: kit.Msg("wg.matrix.rent"), Values: []string{"$1,200", "$1,250", "$1,250", "$1,250", "$1,300", "$1,300", "$1,300", "$1,300", "$1,350", "$1,350", "$1,350", "$1,350"}},
  {ID: "parts", ParentID: "group", Label: kit.Msg("wg.matrix.parts"), Cells: []widgets.MatrixCell{{Text: "$460"}, {Text: "$510", Tone: widgets.ToneDanger, Detail: "+10", Label: "510 of 500"}, {Text: "$475"}, {Text: "$490"}, {Text: "$525", Tone: widgets.ToneDanger, Detail: "+25", Label: "525 of 500"}, {Text: "$480"}, {Text: "$530", Tone: widgets.ToneDanger, Detail: "+30", Label: "530 of 500"}, {Text: "$515", Tone: widgets.ToneDanger, Detail: "+15", Label: "515 of 500"}, {Text: "$500"}, {Text: "$545", Tone: widgets.ToneDanger, Detail: "+45", Label: "545 of 500"}, {Text: "$520", Tone: widgets.ToneDanger, Detail: "+20", Label: "520 of 500"}, {Text: "$560", Tone: widgets.ToneDanger, Detail: "+60", Label: "560 of 500"}}},
  {ID: "sales", Label: kit.Msg("wg.matrix.sales"), Values: []string{"$2,800", "$2,950", "$3,100", "$2,900", "$3,200", "$3,050", "$3,300", "$3,250", "$3,400", "$3,350", "$3,600", "$3,800"}}}, nil)`)
		g.add("Periods", `[]widgets.MatrixPeriod{
  {ID:"january", Label:kit.Msg("wg.matrix.january"), Band:"2026"},
  {ID:"february", Label:kit.Msg("wg.matrix.february"), Band:"2026"},
  {ID:"march", Label:kit.Msg("wg.matrix.march"), Band:"2026"},
  {ID:"april", Label:kit.Msg("wg.matrix.april"), Band:"2026"},
  {ID:"may", Label:kit.Msg("wg.matrix.may"), Band:"2026"},
  {ID:"june", Label:kit.Msg("wg.matrix.june"), Band:"2026", Current:true},
  {ID:"july", Label:kit.Msg("wg.matrix.july"), Band:"2026"},
  {ID:"august", Label:kit.Msg("wg.matrix.august"), Band:"2026"},
  {ID:"september", Label:kit.Msg("wg.matrix.september"), Band:"2026"},
  {ID:"october", Label:kit.Msg("wg.matrix.october"), Band:"2026"},
  {ID:"november", Label:kit.Msg("wg.matrix.november"), Band:"2026"},
  {ID:"december", Label:kit.Msg("wg.matrix.december"), Band:"2026"},
 }`)
		g.yes("numeric", "Numeric")
		g.from("align", "Align", map[string]string{"center": "widgets.AlignCenter", "end": "widgets.AlignEnd"})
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
