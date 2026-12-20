package pages

import (
	"strings"
	"testing"
)

func TestGridPresetSourceMatchesChosenPreset(t *testing.T) {
	for _, tc := range []struct {
		name       string
		rows, cols int
	}{{"week", 4, 7}, {"big", 8, 12}, {"empty", 0, 0}} {
		t.Run(tc.name, func(t *testing.T) {
			xs, ys, cells := gridPreset(tc.name)
			if len(xs) != tc.cols || len(ys) != tc.rows || len(cells) != tc.rows {
				t.Fatalf("preset dimensions = %dx%d with %d cell rows, want %dx%d", len(ys), len(xs), len(cells), tc.rows, tc.cols)
			}
			for _, row := range cells {
				if len(row) != tc.cols {
					t.Fatalf("row has %d columns, want %d", len(row), tc.cols)
				}
			}
			if code := gridLabelsCode(xs); strings.Contains(code, "Mon") != (tc.name == "week") {
				t.Fatalf("X label source does not match %s preset: %s", tc.name, code)
			}
			if code := gridCellsCode(cells); strings.Contains(code, "[][]float64{}") != (tc.name == "empty") {
				t.Fatalf("cell source does not match %s preset: %s", tc.name, code)
			}
		})
	}
}
