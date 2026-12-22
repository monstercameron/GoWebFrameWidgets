//go:build !js || !wasm

package widgets

import (
	"context"
	"strconv"
	"strings"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/testkit"

	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

type matrixGridTestRow struct {
	ID string
	N  int
}

func TestDataGridSortingIsStableAndLeavesInputOrderAlone(t *testing.T) {
	rows := []matrixGridTestRow{{"a", 2}, {"b", 1}, {"c", 1}}
	columns := []DataGridColumn[matrixGridTestRow]{{ID: "n", Less: func(a, b matrixGridTestRow) int { return a.N - b.N }}}
	got := sortedDataGridRows(rows, columns, "n")
	if got[0].ID != "b" || got[1].ID != "c" || got[2].ID != "a" {
		t.Fatalf("sorted keys = %q %q %q, want b c a", got[0].ID, got[1].ID, got[2].ID)
	}
	if rows[0].ID != "a" {
		t.Fatalf("source first key = %q, want a", rows[0].ID)
	}
}

func TestDataGridInvalidEditDoesNotCommit(t *testing.T) {
	rows := []matrixGridTestRow{{"stable", 7}}
	validate := func(value string) string {
		if value != "8" {
			return "enter 8"
		}
		return ""
	}
	draft := "invalid"
	updated, committed := commitDataGridValue(rows, func(row matrixGridTestRow) string { return row.ID }, "stable", func(row matrixGridTestRow, value string) matrixGridTestRow { row.N = 8; return row }, validate, draft)
	if committed {
		t.Fatal("invalid value committed")
	}
	if rows[0].N != 7 || updated[0].N != 7 {
		t.Fatalf("row after rejected edit = %+v, updated %+v; want original 7", rows[0], updated[0])
	}
	if got := validateDataGridValue(validate, "8"); got != "" {
		t.Fatalf("valid value error = %q, want empty", got)
	}
	updated, committed = commitDataGridValue(rows, func(row matrixGridTestRow) string { return row.ID }, "stable", func(row matrixGridTestRow, value string) matrixGridTestRow { row.N = 8; return row }, validate, "8")
	if !committed || updated[0].N != 8 {
		t.Fatalf("valid edit = %+v, committed %t; want value 8", updated, committed)
	}
}

func TestMatrixPeriodSortUsesPeriodValues(t *testing.T) {
	rows := []MatrixRow{{ID: "z", Values: []string{"10"}}, {ID: "a", Values: []string{"2"}}}
	got := sortedMatrixRows(rows, []matrixColumn{{MatrixPeriod: MatrixPeriod{ID: "month"}}}, "month", false)
	if got[0].ID != "a" || got[1].ID != "z" {
		t.Fatalf("sorted keys = %q %q, want a z", got[0].ID, got[1].ID)
	}
}

func TestMatrixTableRendersSameKeyValueUpdates(t *testing.T) {
	rows := rx.NewEqual([]MatrixRow{{ID: "row-a", Label: kit.Lit("Old label"), Values: []string{"old value"}}}, nil)
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return MatrixTable(ctx, MatrixTableOpts{Label: kit.Lit("Comparison"), Rows: rows, Periods: []MatrixPeriod{{ID: "p1", Label: kit.Lit("Period one")}}})
	})
	row := dom.QueryAll(`[data-row-key="row-a"]`)[0]
	rows.Set([]MatrixRow{{ID: "row-a", Label: kit.Lit("New label"), Values: []string{"new value"}}})
	if got := row.Text(); got != "New labelnew value" {
		t.Fatalf("same-key MatrixTable row = %q, want updated label and value", got)
	}
}

func TestMatrixTablePeriodKeyboardNavigationAndCellNames(t *testing.T) {
	periods := make([]MatrixPeriod, 12)
	for i := range periods {
		periods[i] = MatrixPeriod{ID: strconv.Itoa(i), Label: kit.Lit("Period " + strconv.Itoa(i+1))}
	}
	active := rx.New("0")
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return MatrixTable(ctx, MatrixTableOpts{Label: kit.Lit("Comparison"), Rows: rx.NewEqual([]MatrixRow{{ID: "row", Label: kit.Lit("Budget"), Values: []string{"100"}}}, nil), Periods: periods, ActivePeriod: active})
	})
	buttons := dom.QueryAll(`[role="columnheader"] button`)
	first := buttons[0]
	first.KeyDown("End")
	if got := active.Peek(); got != "11" {
		t.Fatalf("active period after End = %q, want 11", got)
	}
	last := buttons[11]
	last.KeyDown("ArrowLeft")
	if got := active.Peek(); got != "10" {
		t.Fatalf("active period after ArrowLeft = %q, want 10", got)
	}
	cell := dom.QueryAll(`[role="gridcell"]`)[10]
	if got, _ := cell.Attr("aria-labelledby"); got == "" || len(strings.Fields(got)) != 3 {
		t.Fatalf("grid cell aria-labelledby = %q, want row, period, and value IDs", got)
	}
	if got, _ := cell.Attr("data-mobile-hidden"); got != "false" {
		t.Fatalf("selected grid cell hidden state = %q, want false", got)
	}
	if got, _ := dom.QueryAll(`[role="columnheader"][data-period-key="0"]`)[0].Attr("data-mobile-hidden"); got != "true" {
		t.Fatalf("inactive period header hidden state = %q, want true", got)
	}
}

func TestDataGridRendersSameKeyValueUpdates(t *testing.T) {
	type row struct{ ID, Value string }
	rows := rx.NewEqual([]row{{ID: "row-a", Value: "old value"}}, nil)
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return DataGrid(ctx, DataGridOpts[row]{Label: kit.Lit("Editable rows"), Rows: rows, Key: func(r row) string { return r.ID }, Columns: []DataGridColumn[row]{{ID: "value", Label: kit.Lit("Value"), Value: func(r row) string { return r.Value }, Set: func(r row, value string) row { r.Value = value; return r }}}})
	})
	input := dom.QueryAll(`[data-column-key="value"]`)[0]
	rows.Set([]row{{ID: "row-a", Value: "new value"}})
	if got := input.Value(); got != "new value" {
		t.Fatalf("same-key DataGrid input = %q, want updated value", got)
	}
}

func TestDataGridSortFeedbackTracksColumnAction(t *testing.T) {
	type row struct{ ID, Name string }
	sortBy := rx.New("")
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return DataGrid(ctx, DataGridOpts[row]{Label: kit.Lit("Parts"), Rows: rx.NewEqual([]row{{ID: "a", Name: "Gauge"}}, nil), Key: func(r row) string { return r.ID }, SortBy: sortBy,
			Columns: []DataGridColumn[row]{{ID: "name", Label: kit.Lit("Name"), Value: func(r row) string { return r.Name }}}})
	})
	mark := dom.QueryAll(`[role="columnheader"] [aria-hidden="true"]`)[0]
	header := dom.QueryAll(`[role="columnheader"]`)[0]
	if got, _ := mark.Attr("data-active"); got != "false" {
		t.Fatalf("initial sort marker active = %q, want false", got)
	}
	dom.QueryAll(`[role="columnheader"] button`)[0].Click()
	if got, _ := mark.Attr("data-active"); got != "true" {
		t.Fatalf("sort marker active after click = %q, want true", got)
	}
	if got, _ := header.Attr("aria-sort"); got != "ascending" {
		t.Fatalf("aria-sort after click = %q, want ascending", got)
	}
}

func TestDataGridInvalidDraftSurvivesSameKeyUpdateAndSort(t *testing.T) {
	type row struct{ ID, Name, Quantity string }
	rows := rx.NewEqual([]row{{ID: "row-a", Name: "Gauge block", Quantity: "8"}, {ID: "row-b", Name: "Dial indicator", Quantity: "2"}}, nil)
	sortBy := rx.New("")
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return DataGrid(ctx, DataGridOpts[row]{Label: kit.Lit("Parts"), Rows: rows, Key: func(r row) string { return r.ID }, SortBy: sortBy, Columns: []DataGridColumn[row]{{ID: "quantity", Label: kit.Lit("Quantity"), Value: func(r row) string { return r.Quantity }, Set: func(r row, value string) row { r.Quantity = value; return r }, Validate: func(value string) string {
			if value == "invalid" {
				return "Enter a number"
			}
			return ""
		}}}})
	})
	input := dom.QueryAll(`[data-row-key="row-a"] input`)[0]
	input.Input("invalid")
	rows.Set([]row{{ID: "row-a", Name: "Gauge block updated", Quantity: "8"}, {ID: "row-b", Name: "Dial indicator", Quantity: "2"}})
	sortBy.Set("quantity")
	if got := input.Value(); got != "invalid" {
		t.Fatalf("invalid draft after same-key update and sort = %q, want preserved draft", got)
	}
	if got, _ := input.Attr("aria-invalid"); got != "true" {
		t.Fatalf("aria-invalid after rejected draft = %q, want true", got)
	}
	input.KeyDown("Escape")
	if got := input.Value(); got != "8" {
		t.Fatalf("draft after cancel = %q, want latest row value 8", got)
	}
}
