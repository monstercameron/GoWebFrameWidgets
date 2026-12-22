//go:build js && wasm

// Command matrix renders MatrixTable with row labels of very different lengths, in
// English (the page at "/") and in Arabic (the page at "/ar"), so that the browser
// suite can compare where the cells of every row start with where the heading does.
package main

import (
	"context"
	"maps"
	"slices"
	"strconv"

	"github.com/monstercameron/GoWebFrameWerks/app"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/i18n"
	"github.com/monstercameron/GoWebFrameWerks/router"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
	"github.com/monstercameron/GoWebFrameWidgets/widgets"
)

var months = []string{"january", "february", "march", "april", "may", "june", "july", "august", "september", "october", "november", "december"}

func periods(count int) []widgets.MatrixPeriod {
	out := make([]widgets.MatrixPeriod, count)
	for i := range out {
		out[i] = widgets.MatrixPeriod{ID: months[i], Label: kit.Msg("wg.matrix." + months[i]), Current: i == 1}
	}
	return out
}

// row is a budget with an amount for each month that grows by step, and their sum.
func row(id, parent, label string, first, step int) widgets.MatrixRow {
	r := widgets.MatrixRow{ID: id, ParentID: parent, Label: kit.Lit(label)}
	sum := 0
	for i := range months {
		r.Cells = append(r.Cells, widgets.MatrixCell{Text: "$" + strconv.Itoa(first+i*step), Sort: int64(first + i*step)})
		sum += first + i*step
	}
	r.Cells = append(r.Cells, widgets.MatrixCell{Text: "$" + strconv.Itoa(sum), Sort: int64(sum)})
	return r
}

func page(locale string) func(context.Context, *router.Context) h.Node {
	return func(ctx context.Context, _ *router.Context) h.Node {
		dir := "ltr"
		if locale == "ar" {
			dir = "rtl"
		}
		ctx = i18n.WithLocale(ctx, locale)
		rows := []widgets.MatrixRow{
			row("short", "", "A", 5, 7),
			row("long", "", "A much longer row label", 90, 100),
			{ID: "home", Label: kit.Lit("Home"), Group: true},
			row("child", "home", "Baby & Childcare", 1040, 3),
			row("wrap", "home", "Splurges, getaways and everything else that has no budget of its own", 38, 1),
			row("word", "", "Donaudampfschifffahrtsgesellschaftskapitänsversicherung", 1, 1),
		}
		rows[1].Cells[1] = widgets.MatrixCell{Text: "$1,240", Detail: "+40", Tone: widgets.ToneDanger, Label: "1,240 of 1,200"}
		total := row("total", "", "All budgets", 1135, 110)
		total.Total = true
		totals := append(slices.Clone(rows[:2]), row("mid", "", "Baby & Childcare", 38, 3), total)
		opened := rx.New("")
		return h.Main(h.ID("main"), h.TabIndex(-1), h.Attr("dir", dir),
			widgets.MatrixTable(ctx, widgets.MatrixTableOpts{Common: kit.Common{ID: "year"}, Label: kit.Lit("Budgets"), Rows: rx.NewEqual(rows, nil), Periods: periods(12)}),
			widgets.MatrixTable(ctx, widgets.MatrixTableOpts{Common: kit.Common{ID: "quarter"}, Label: kit.Lit("Quarter"), Rows: rx.NewEqual(rows, nil), Periods: periods(3), Numeric: true}),
			widgets.MatrixTable(ctx, widgets.MatrixTableOpts{Common: kit.Common{ID: "totals"}, Label: kit.Lit("Budgets and their sum"), Rows: rx.NewEqual(totals, nil), Periods: periods(12), Numeric: true, SortByValue: true,
				Summary: &widgets.MatrixPeriod{ID: "sum", Label: kit.Msg("wg.matrix.year")}, OnActivate: func(row, column string) { opened.Set(row + " " + column) }}),
			h.P(h.ID("opened"), h.Text(opened.Get)),
			widgets.MatrixTable(ctx, widgets.MatrixTableOpts{Common: kit.Common{ID: "fixed"}, Label: kit.Lit("In this order"), Rows: rx.NewEqual(totals, nil), Periods: periods(3), Unsorted: true}))
	}
}

func main() {
	mux := router.New(router.WithHashMode())
	mux.HandleIndex(page("en"))
	mux.Handle("/ar", page("ar"))
	b := i18n.NewBundle("en")
	for _, locale := range []string{"en", "ar"} {
		catalog := maps.Clone(kit.Catalog(locale))
		maps.Copy(catalog, widgets.Catalog(locale))
		b.AddCatalog(locale, i18n.Catalog{Messages: catalog, Plurals: kit.Plurals(locale)})
	}
	if err := app.New(mux, app.WithGlobalCSS(ds.Globals()...), app.WithI18n(i18n.Config{DefaultLocale: "en", Supported: []string{"en", "ar"}, Bundle: b})).Mount("#app"); err != nil {
		println(err.Error())
	}
}
