//go:build !js || !wasm

package widgets

import (
	"context"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/testkit"

	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

func TestMatrixCellAtPrefersCellsAndDrawsMissingAsEmpty(t *testing.T) {
	tests := []struct {
		name  string
		row   MatrixRow
		index int
		want  MatrixCell
	}{
		{"cells win over values", MatrixRow{Values: []string{"old"}, Cells: []MatrixCell{{Text: "new"}}}, 0, MatrixCell{Text: "new"}},
		{"values are read without cells", MatrixRow{Values: []string{"plain"}}, 0, MatrixCell{Text: "plain"}},
		{"fewer cells than periods leave the rest empty", MatrixRow{Cells: []MatrixCell{{Text: "a"}}}, 1, MatrixCell{}},
		{"fewer values than periods leave the rest empty", MatrixRow{Values: []string{"a"}}, 1, MatrixCell{}},
		{"an empty cell list falls back to values", MatrixRow{Values: []string{"a"}, Cells: []MatrixCell{}}, 0, MatrixCell{Text: "a"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.row.cellAt(tc.index); got != tc.want {
				t.Fatalf("cellAt(%d) = %+v, want %+v", tc.index, got, tc.want)
			}
		})
	}
}

func TestMatrixSortReadsCellText(t *testing.T) {
	rows := []MatrixRow{
		{ID: "z", Cells: []MatrixCell{{Text: "10", Label: "ten"}}, Values: []string{"1"}},
		{ID: "a", Cells: []MatrixCell{{Text: "2", Tone: ToneDanger}}, Values: []string{"9"}},
	}
	got := sortedMatrixRows(rows, []matrixColumn{{MatrixPeriod: MatrixPeriod{ID: "month"}}}, "month", false)
	if got[0].ID != "a" || got[1].ID != "z" {
		t.Fatalf("sorted keys = %q %q, want a z (cell text, not Values)", got[0].ID, got[1].ID)
	}
}

func TestMatrixRowsWithDifferentCellsAreNotEqual(t *testing.T) {
	ctx := context.Background()
	a := MatrixRow{ID: "row", Label: kit.Lit("Budget"), Cells: []MatrixCell{{Text: "1"}}}
	b := MatrixRow{ID: "row", Label: kit.Lit("Budget"), Cells: []MatrixCell{{Text: "1", Tone: ToneDanger}}}
	if matrixRowsEqual(ctx, a, b) {
		t.Fatal("rows that differ only in a cell tone compare equal, so the cell would not redraw")
	}
}

func TestMatrixCellToneDrawsGlyphAndDataTone(t *testing.T) {
	rows := rx.NewEqual([]MatrixRow{{ID: "budget", Label: kit.Lit("Budget"), Cells: []MatrixCell{
		{Text: "$1,240", Tone: ToneDanger, Detail: "+40", Label: "1,240 of 1,200"},
		{Text: "$980"},
	}}}, nil)
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return MatrixTable(ctx, MatrixTableOpts{Label: kit.Lit("Comparison"), Rows: rows, Periods: []MatrixPeriod{{ID: "p1", Label: kit.Lit("One")}, {ID: "p2", Label: kit.Lit("Two")}}})
	})
	cells := dom.QueryAll(`[role="gridcell"]`)
	if got, _ := cells[0].Attr("data-tone"); got != "danger" {
		t.Fatalf("toned cell data-tone = %q, want danger", got)
	}
	if got, _ := cells[1].Attr("data-tone"); got != "neutral" {
		t.Fatalf("plain cell data-tone = %q, want neutral", got)
	}
	if text := cells[0].Text(); !strings.Contains(text, "\u25b2") {
		t.Fatalf("toned cell text = %q, want the danger glyph", text)
	}
	if got := cells[1].Text(); got != "$980" {
		t.Fatalf("plain cell text = %q, want its value alone", got)
	}
	if !strings.Contains(cells[0].Text(), "+40") {
		t.Fatalf("toned cell text = %q, want the detail line", cells[0].Text())
	}
}

func TestMatrixCellLabelIsReadInPlaceOfVisibleText(t *testing.T) {
	rows := rx.NewEqual([]MatrixRow{{ID: "budget", Label: kit.Lit("Budget"), Cells: []MatrixCell{{Text: "$1,240", Label: "1,240 of 1,200"}, {Text: "$980"}}}}, nil)
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return MatrixTable(ctx, MatrixTableOpts{Label: kit.Lit("Comparison"), Rows: rows, Periods: []MatrixPeriod{{ID: "p1", Label: kit.Lit("One")}, {ID: "p2", Label: kit.Lit("Two")}}})
	})
	if got := dom.QueryAll(`[role="gridcell"]`)[0].Text(); !strings.Contains(got, "1,240 of 1,200") || !strings.Contains(got, "$1,240") {
		t.Fatalf("labelled cell text = %q, want the label and the visible value", got)
	}
	hidden := 0
	for _, el := range dom.QueryAll(`[aria-hidden="true"]`) {
		if el.Text() == "$1,240" {
			hidden++
		}
	}
	if hidden != 1 {
		t.Fatalf("visible value with a label has %d aria-hidden copies, want 1", hidden)
	}
	if got := dom.QueryAll(`[role="gridcell"]`)[1].Text(); got != "$980" {
		t.Fatalf("unlabelled cell text = %q, want its value alone", got)
	}
}

func TestMatrixCurrentPeriodMarksHeaderAndColumn(t *testing.T) {
	rows := rx.NewEqual([]MatrixRow{{ID: "budget", Label: kit.Lit("Budget"), Values: []string{"1", "2"}}}, nil)
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return MatrixTable(ctx, MatrixTableOpts{Label: kit.Lit("Comparison"), Rows: rows, Periods: []MatrixPeriod{
			{ID: "p1", Label: kit.Lit("One")},
			{ID: "p2", Label: kit.Lit("Two"), Current: true},
		}})
	})
	current, _ := dom.QueryAll(`[role="columnheader"][data-period-key="p2"]`)[0].Attr("aria-current")
	if current != "date" {
		t.Fatalf("current header aria-current = %q, want date", current)
	}
	if _, ok := dom.QueryAll(`[role="columnheader"][data-period-key="p1"]`)[0].Attr("aria-current"); ok {
		t.Fatal("a period that is not current has aria-current")
	}
	if got, _ := dom.QueryAll(`[role="gridcell"][data-period-key="p2"]`)[0].Attr("data-current"); got != "true" {
		t.Fatalf("current cell data-current = %q, want true", got)
	}
	if got, _ := dom.QueryAll(`[role="gridcell"][data-period-key="p1"]`)[0].Attr("data-current"); got != "false" {
		t.Fatalf("other cell data-current = %q, want false", got)
	}
}

func TestMatrixAlignment(t *testing.T) {
	tests := []struct {
		name          string
		opts          MatrixTableOpts
		align, figure string
	}{
		{"the zero value starts", MatrixTableOpts{}, "", "false"},
		{"numeric ends", MatrixTableOpts{Numeric: true}, "end", "true"},
		{"numeric can be centered", MatrixTableOpts{Numeric: true, Align: AlignCenter}, "center", "true"},
		{"end without tabular figures", MatrixTableOpts{Align: AlignEnd}, "end", "false"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			o := tc.opts
			o.Label, o.Periods = kit.Lit("Comparison"), []MatrixPeriod{{ID: "p1", Label: kit.Lit("One")}}
			o.Rows = rx.NewEqual([]MatrixRow{{ID: "budget", Label: kit.Lit("Budget"), Values: []string{"1"}}}, nil)
			dom := testkit.Mount(t, func(ctx context.Context) h.Node { return MatrixTable(ctx, o) })
			for _, el := range dom.QueryAll(`[data-period-key="p1"]`) {
				if got, _ := el.Attr("data-align"); got != tc.align {
					t.Errorf("data-align = %q, want %q", got, tc.align)
				}
				if got, _ := el.Attr("data-numeric"); got != tc.figure {
					t.Errorf("data-numeric = %q, want %q", got, tc.figure)
				}
			}
			if _, ok := dom.QueryAll(`[role="rowheader"]`)[0].Attr("data-align"); ok {
				t.Error("the row label is aligned with the figures, want it at the start")
			}
		})
	}
}

func matrixValueRow(id, parent, text string, sort int64) MatrixRow {
	return MatrixRow{ID: id, ParentID: parent, Cells: []MatrixCell{{Text: text, Sort: sort}}}
}

func TestMatrixSortKeepsTotalsAndComparesValues(t *testing.T) {
	total := func(id, parent string) MatrixRow {
		r := matrixValueRow(id, parent, "$0", 0)
		r.Total = true
		return r
	}
	tests := []struct {
		name    string
		rows    []MatrixRow
		byValue bool
		want    []string
	}{
		{"texts by default", []MatrixRow{matrixValueRow("a", "", "$38 over", 3800), matrixValueRow("b", "", "$1,240", 124000)}, false, []string{"b", "a"}},
		{"values when asked", []MatrixRow{matrixValueRow("b", "", "$1,240", 124000), matrixValueRow("a", "", "$38 over", 3800), matrixValueRow("c", "", "$5 under", -500)}, true, []string{"c", "a", "b"}},
		{"equal values keep their order", []MatrixRow{matrixValueRow("b", "", "x", 1), matrixValueRow("a", "", "y", 1)}, true, []string{"b", "a"}},
		{"an empty cell comes after the values", []MatrixRow{{ID: "none"}, matrixValueRow("b", "", "$2", 2), matrixValueRow("zero", "", "$0", 0)}, true, []string{"zero", "b", "none"}},
		{"a total stays last", []MatrixRow{matrixValueRow("b", "", "$2", 2), matrixValueRow("a", "", "$1", 1), total("sum", "")}, true, []string{"a", "b", "sum"}},
		{"a total stays last by text too", []MatrixRow{matrixValueRow("b", "", "$2", 2), matrixValueRow("a", "", "$1", 1), total("sum", "")}, false, []string{"a", "b", "sum"}},
		{"no row moves past a subtotal", []MatrixRow{matrixValueRow("d", "", "4", 4), matrixValueRow("c", "", "3", 3), total("first", ""), matrixValueRow("b", "", "2", 2), matrixValueRow("a", "", "1", 1), total("second", "")}, true, []string{"c", "d", "first", "a", "b", "second"}},
		{"a subtotal stays in its group", []MatrixRow{{ID: "g", Group: true}, matrixValueRow("b", "g", "2", 2), matrixValueRow("a", "g", "1", 1), total("sum", "g"), matrixValueRow("z", "", "0", 0)}, true, []string{"g", "a", "b", "sum", "z"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var got []string
			for _, r := range sortedMatrixRows(tc.rows, []matrixColumn{{MatrixPeriod: MatrixPeriod{ID: "month"}}}, "month", tc.byValue) {
				got = append(got, r.ID)
			}
			if !slices.Equal(got, tc.want) {
				t.Errorf("order = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestMatrixColumnsPlaceTheSummaryAfterThePeriods(t *testing.T) {
	tests := []struct {
		name           string
		periods, drawn int
		cell           int
	}{
		{"no periods", 0, 0, 0},
		{"a quarter", 3, 3, 3},
		{"a year", 12, 12, 12},
		{"more than a year still reads the cell after all of them", 14, 12, 14},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := MatrixTableOpts{Periods: make([]MatrixPeriod, tc.periods), Summary: &MatrixPeriod{ID: "sum"}}.columns()
			if len(got) != tc.drawn+1 {
				t.Fatalf("columns = %d, want %d", len(got), tc.drawn+1)
			}
			if last := got[len(got)-1]; !last.summary || last.ID != "sum" || last.cell != tc.cell {
				t.Errorf("last column = %+v, want the summary with cell %d", last, tc.cell)
			}
		})
	}
}

func TestMatrixSummaryAndTotalAreDrawn(t *testing.T) {
	rows := rx.NewEqual([]MatrixRow{
		{ID: "budget", Label: kit.Lit("Budget"), Cells: []MatrixCell{{Text: "$1"}, {Text: "$2"}, {Text: "$3"}, {Text: "beyond"}}},
		{ID: "all", Label: kit.Lit("All"), Total: true, Values: []string{"$1", "$2", "$3"}},
	}, nil)
	var activated string
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return MatrixTable(ctx, MatrixTableOpts{Label: kit.Lit("Comparison"), Rows: rows, Periods: []MatrixPeriod{{ID: "p1", Label: kit.Lit("One")}, {ID: "p2", Label: kit.Lit("Two")}},
			Summary: &MatrixPeriod{ID: "sum", Label: kit.Lit("Sum")}, OnActivate: func(row, column string) { activated = row + " " + column }})
	})
	cells := dom.QueryAll(`[role="gridcell"][data-period-key="sum"]`)
	if len(cells) != 2 {
		t.Fatalf("summary cells = %d, want 2", len(cells))
	}
	for _, cell := range cells {
		if got := cell.Text(); got != "$3" {
			t.Errorf("summary cell = %q, want $3", got)
		}
	}
	cells[1].Click()
	if activated != "all sum" {
		t.Errorf("OnActivate = %q, want %q", activated, "all sum")
	}
	for i, want := range []string{"false", "true"} {
		if got, _ := cells[i].Attr("data-total"); got != want {
			t.Errorf("row %d data-total = %q, want %q", i, got, want)
		}
	}
}

func TestMatrixUnsortedHasPlainHeadings(t *testing.T) {
	rows := rx.NewEqual([]MatrixRow{{ID: "z", Label: kit.Lit("Z"), Values: []string{"2"}}, {ID: "a", Label: kit.Lit("A"), Values: []string{"1"}}}, nil)
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return MatrixTable(ctx, MatrixTableOpts{Label: kit.Lit("Comparison"), Rows: rows, Unsorted: true, SortBy: rx.New("p1"), Periods: []MatrixPeriod{{ID: "p1", Label: kit.Lit("June"), Band: "2026"}}})
	})
	if got := len(dom.QueryAll(`[role="columnheader"] button`)); got != 0 {
		t.Errorf("heading buttons = %d, want none", got)
	}
	if got := len(dom.QueryAll(`[aria-sort]`)); got != 0 {
		t.Errorf("headings with aria-sort = %d, want none", got)
	}
	if got, _ := dom.QueryAll(`[role="columnheader"][data-period-key="p1"]`)[0].Attr("aria-label"); got != "2026 June" {
		t.Errorf("heading name = %q, want %q", got, "2026 June")
	}
	if got, _ := dom.QueryAll(`[data-row-key]`)[0].Attr("data-row-key"); got != "z" {
		t.Errorf("first row = %q, want z, the order given", got)
	}
}

func TestMatrixTableProblems(t *testing.T) {
	periods := func(n int) []MatrixPeriod {
		out := make([]MatrixPeriod, n)
		for i := range out {
			out[i].ID = "p" + strconv.Itoa(i)
		}
		return out
	}
	rows := func(r MatrixRow) *rx.Signal[[]MatrixRow] { return rx.NewEqual([]MatrixRow{r}, nil) }
	tests := []struct {
		name string
		opts MatrixTableOpts
		want string // "" for no problem
	}{
		{"a year with a summary", MatrixTableOpts{Periods: periods(12), Summary: &MatrixPeriod{ID: "sum"}}, ""},
		{"thirteen periods", MatrixTableOpts{Periods: periods(13)}, "only the first 12"},
		{"a summary with the ID of a period", MatrixTableOpts{Periods: periods(2), Summary: &MatrixPeriod{ID: "p1"}}, "its own ID"},
		{"an unknown alignment", MatrixTableOpts{Align: "left"}, "Align"},
		{"unsorted with SortBy", MatrixTableOpts{Unsorted: true, SortBy: rx.New("")}, "SortBy has no effect"},
		{"unsorted with SortByValue", MatrixTableOpts{Unsorted: true, SortByValue: true}, "SortByValue has no effect"},
		{"values without Sort", MatrixTableOpts{SortByValue: true, Rows: rows(MatrixRow{ID: "a", Values: []string{"1"}})}, "give it Cells"},
		{"a total of plain values", MatrixTableOpts{SortByValue: true, Rows: rows(MatrixRow{ID: "a", Total: true, Values: []string{"1"}})}, ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			tc.opts.Label = kit.Lit("Budgets")
			got := tc.opts.problems()
			if tc.want == "" && len(got) != 0 || tc.want != "" && (len(got) != 1 || !strings.Contains(got[0], tc.want)) {
				t.Errorf("problems = %q, want one with %q", got, tc.want)
			}
		})
	}
}
