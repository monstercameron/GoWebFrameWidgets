//go:build !js || !wasm

package charts

import (
	"context"
	"math"
	"strings"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/testkit"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

func TestHeatmapMissingCellDiffersFromZero(t *testing.T) {
	active, cells := 0, []HeatCell{}
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return Heatmap(ctx, HeatmapOpts{Common: kit.Common{ID: "heat"}, Title: kit.Lit("Readings"), XLabels: rx.Const(kit.Lits("zero", "missing")),
			YLabels: rx.Const(kit.Lits("today")), Cells: rx.Const([][]float64{{0, math.NaN()}}), MissingLabel: kit.Lit("No reading"),
			OnActive: func(Active) { active++ }, OnCell: func(c HeatCell) { cells = append(cells, c) }})
	})
	if !strings.Contains(dom.HTML(), "No reading") {
		t.Fatal("missing cell is not labelled in the table")
	}
	plot := one(t, dom, "#heat-plot")
	plot.KeyDown("ArrowRight")
	plot.KeyDown("ArrowRight")
	if active != 1 {
		t.Fatalf("OnActive calls = %d, want one for the real zero", active)
	}
	if len(cells) != 2 || !cells[0].Valid || cells[0].Value != 0 || cells[1].Valid || cells[1].Column != 1 {
		t.Fatalf("OnCell events = %#v, want valid zero then missing column", cells)
	}
}

func TestHeatmapDivergingKeyUsesCenterOffset(t *testing.T) {
	html := testkit.Mount(t, func(ctx context.Context) h.Node {
		return Heatmap(ctx, HeatmapOpts{Title: kit.Lit("Change"), Cells: rx.Const([][]float64{{-10, 0, 30}}),
			Domain: Domain{Min: -10, Max: 30}, Scale: HeatDiverging, Center: 0, LowColor: HeatColorOne,
			NeutralColor: HeatColorTwo, HighColor: HeatColorThree})
	}).HTML()
	if !strings.Contains(html, `offset="0.25"`) {
		t.Fatal("neutral stop is not at one quarter of the key")
	}
	for _, tc := range []struct {
		color HeatColor
		want  string
	}{{HeatColorTwo, "--fw-chart-2"}, {HeatColorThree, "--fw-chart-3"}} {
		entries := heatColorStyle(heatColor(tc.color)).StyleEntries()
		found := false
		for _, entry := range entries {
			if strings.Contains(entry.CSS, tc.want) {
				found = true
			}
		}
		if !found {
			t.Errorf("emitted sheet for %v lacks %q: %v", tc.color, tc.want, entries)
		}
	}
}

func TestHeatmapShareSaturatesWithoutChangingValues(t *testing.T) {
	if got := heatShare(-20, -10, 30, HeatDiverging, 0); got != 0 {
		t.Fatalf("low saturation = %v, want 0", got)
	}
	if got := heatShare(40, -10, 30, HeatDiverging, 0); got != 1 {
		t.Fatalf("high saturation = %v, want 1", got)
	}
}
