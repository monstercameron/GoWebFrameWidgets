//go:build !js || !wasm

package widgets

import (
	"context"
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
	got := sortedMatrixRows(rows, []MatrixPeriod{{ID: "month"}}, "month")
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
	if text := cells[0].Text(); !strings.Contains(text, "\u00d7") {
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
