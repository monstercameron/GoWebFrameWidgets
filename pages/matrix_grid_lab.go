package pages

import (
	"context"
	"slices"
	"strconv"
	"strings"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
	"github.com/monstercameron/GoWebFrameWidgets/widgets"
)

type gridLabRecord struct{ ID, Name, Amount string }

// matrixLabRow is one row of the MatrixTable demo, as whole dollars per month.
type matrixLabRow struct {
	id, parent   string
	group, total bool
	limit        int // months above it are marked
	amounts      []int
}

var matrixLabRows = []matrixLabRow{
	{id: "group", group: true},
	{id: "rent", parent: "group", amounts: []int{1200, 1250, 1250, 1250, 1300, 1300, 1300, 1300, 1350, 1350, 1350, 1350}},
	{id: "parts", parent: "group", limit: 500, amounts: []int{460, 510, 475, 490, 525, 480, 530, 515, 500, 545, 520, 560}},
	{id: "total", parent: "group", total: true, amounts: []int{1660, 1760, 1725, 1740, 1825, 1780, 1830, 1815, 1850, 1895, 1870, 1910}},
	{id: "sales", amounts: []int{2800, 2950, 3100, 2900, 3200, 3050, 3300, 3250, 3400, 3350, 3600, 3800}},
}

var matrixLabMonths = []string{"january", "february", "march", "april", "may", "june", "july", "august", "september", "october", "november", "december"}

// cells are the months of the row and, with summary, their sum.
func (r matrixLabRow) cells(summary bool) []widgets.MatrixCell {
	var out []widgets.MatrixCell
	sum := 0
	for _, amount := range r.amounts {
		cell := widgets.MatrixCell{Text: matrixLabMoney(amount), Sort: int64(amount)}
		if r.limit > 0 && amount > r.limit {
			cell.Tone, cell.Detail, cell.Label = widgets.ToneDanger, "+"+strconv.Itoa(amount-r.limit), strconv.Itoa(amount)+" of "+strconv.Itoa(r.limit)
		}
		out = append(out, cell)
		sum += amount
	}
	if summary && len(out) > 0 {
		out = append(out, widgets.MatrixCell{Text: matrixLabMoney(sum), Sort: int64(sum)})
	}
	return out
}

func matrixLabMoney(amount int) string {
	digits := strconv.Itoa(amount)
	if len(digits) > 3 {
		digits = digits[:len(digits)-3] + "," + digits[len(digits)-3:]
	}
	return "$" + digits
}

// matrixLabCode writes the demo's rows as Go source.
func matrixLabCode(summary bool) string {
	var b strings.Builder
	b.WriteString("rx.NewEqual([]widgets.MatrixRow{\n")
	for _, r := range matrixLabRows {
		b.WriteString("  {ID: " + strconv.Quote(r.id))
		if r.parent != "" {
			b.WriteString(", ParentID: " + strconv.Quote(r.parent))
		}
		b.WriteString(`, Label: kit.Msg("wg.matrix.` + r.id + `")`)
		if r.group {
			b.WriteString(", Group: true")
		}
		if r.total {
			b.WriteString(", Total: true")
		}
		if cells := r.cells(summary); len(cells) > 0 {
			b.WriteString(", Cells: []widgets.MatrixCell{")
			for i, c := range cells {
				if i > 0 {
					b.WriteString(", ")
				}
				b.WriteString("{Text: " + strconv.Quote(c.Text) + ", Sort: " + strconv.FormatInt(c.Sort, 10))
				if c.Tone == widgets.ToneDanger {
					b.WriteString(", Tone: widgets.ToneDanger, Detail: " + strconv.Quote(c.Detail) + ", Label: " + strconv.Quote(c.Label))
				}
				b.WriteString("}")
			}
			b.WriteString("}")
		}
		b.WriteString("},\n")
	}
	b.WriteString(" }, nil)")
	return b.String()
}

func matrixTableLab() *lab {
	params := []*param{content("label", "Label", "Annual budget comparison"), toggle("summary", "Summary", true), toggle("numeric", "Numeric", true), choose("align", "Align", "start", "start", "center", "end"),
		toggle("sortByValue", "SortByValue", true), toggle("unsorted", "Unsorted", false), choose("printPeriods", "PrintPeriods", "0", "0", "2"), callback("onActivate", "OnActivate"), browser(onKey, false), browser(onFocus, false)}
	return widgetLab("data", "matrixtable", "MatrixTable", params, func(ctx context.Context, l *lab) h.Node {
		periods := make([]widgets.MatrixPeriod, len(matrixLabMonths))
		for i, month := range matrixLabMonths {
			periods[i] = widgets.MatrixPeriod{ID: month, Label: kit.Msg("wg.matrix." + month), Band: "2026", Current: month == "june"}
		}
		rows := make([]widgets.MatrixRow, len(matrixLabRows))
		for i, r := range matrixLabRows {
			rows[i] = widgets.MatrixRow{ID: r.id, ParentID: r.parent, Label: kit.Msg("wg.matrix." + r.id), Group: r.group, Total: r.total, Cells: r.cells(l.b("summary"))}
		}
		o := widgets.MatrixTableOpts{Common: demo(l), Label: l.text("label"), Rows: rx.NewEqual(rows, nil), Periods: periods, Numeric: l.b("numeric"), Align: widgets.Align(l.enum("align", "start")),
			SortByValue: l.b("sortByValue"), Unsorted: l.b("unsorted"), PrintPeriods: l.num("printPeriods")}
		if l.b("summary") {
			o.Summary = &widgets.MatrixPeriod{ID: "year", Label: kit.Msg("wg.matrix.year")}
		}
		if l.b("onActivate") {
			o.OnActivate = func(r, c string) { l.logf("OnActivate(" + strconv.Quote(r) + ", " + strconv.Quote(c) + ")") }
		}
		return wide(widgets.MatrixTable(ctx, o))
	}, func(t *rx.Track, l *lab) string {
		g := sourceFor(t, l)
		g.str("label", "Label")
		g.add("Rows", matrixLabCode(g.has("summary")))
		periods := "[]widgets.MatrixPeriod{\n"
		for _, month := range matrixLabMonths {
			periods += "  {ID: " + strconv.Quote(month) + `, Label: kit.Msg("wg.matrix.` + month + `"), Band: "2026"`
			if month == "june" {
				periods += ", Current: true"
			}
			periods += "},\n"
		}
		g.add("Periods", periods+" }")
		if g.has("summary") {
			g.add("Summary", `&widgets.MatrixPeriod{ID: "year", Label: kit.Msg("wg.matrix.year")}`)
		}
		g.yes("numeric", "Numeric")
		g.from("align", "Align", map[string]string{"center": "widgets.AlignCenter", "end": "widgets.AlignEnd"})
		g.yes("sortByValue", "SortByValue")
		g.yes("unsorted", "Unsorted")
		g.number("printPeriods", "PrintPeriods", "0")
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
