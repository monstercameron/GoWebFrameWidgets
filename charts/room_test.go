//go:build !js || !wasm

package charts

import (
	"context"
	"math"
	"strconv"
	"strings"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/testkit"

	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

func TestTextUnit(t *testing.T) {
	for _, tt := range []struct{ size, want float64 }{
		{mt.tick, 1}, {mt.tick * 1.01, 1}, {mt.tick * 1.5, 1.5}, {mt.tick * 2, 2}, {mt.tick * 0.75, 0.75},
		{mt.tick * 40, 5}, {mt.tick * 0.1, 0.5}, {0, 1}, {math.NaN(), 1}, {math.Inf(1), 1},
	} {
		if got := textUnit(tt.size); got != tt.want {
			t.Errorf("textUnit(%v) = %v, want %v", tt.size, got, tt.want)
		}
	}
}

func TestUnitsWideKeepsTheLeastWidth(t *testing.T) {
	for _, tt := range []struct{ w, unit, want float64 }{
		{800, 1, 800}, {800, 2, 400}, {mt.widthMin, 2, mt.widthMin}, {mt.widthMin / 2, 2, mt.widthMin / 2},
	} {
		if got := unitsWide(tt.w, tt.unit); got != tt.want {
			t.Errorf("unitsWide(%v, %v) = %v, want %v", tt.w, tt.unit, got, tt.want)
		}
	}
}

// Percent signs are wider than digits, so a guess from the number of letters is too little.
func TestAxisKeepsRoomForWideLabels(t *testing.T) {
	labels := []string{"0%", "100%"}
	if got, guess := widestLabel(labels), textW("100%", mt.tick); got <= guess {
		t.Errorf("got %v for the widest label, want more than the average of %v", got, guess)
	}
}

// The description says the values as the axis does.
func TestDescriptionUsesTheChartsFormat(t *testing.T) {
	format := func(v float64) string { return "$" + strconv.FormatFloat(v, 'f', 0, 64) }
	labels, values := rx.Const(kit.Lits("Mon", "Tue")), rx.Const([]Values{{Name: kit.Lit("a"), Values: []float64{3, 5}}})
	for name, chart := range map[string]func(context.Context) h.Node{
		"Bar": func(ctx context.Context) h.Node {
			return Bar(ctx, BarOpts{Title: kit.Lit("T"), Labels: labels, Series: values, FormatValue: format})
		},
		"Line": func(ctx context.Context) h.Node {
			return Line(ctx, LineOpts{Title: kit.Lit("T"), Series: rx.Const(samplePoints()), FormatY: format})
		},
	} {
		if got := testkit.Mount(t, chart).HTML(); !strings.Contains(got, "to $") {
			t.Errorf("%s: the description does not use the format of the values", name)
		}
	}
}

func TestLegendEntriesAreQuietButtons(t *testing.T) {
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return Line(ctx, LineOpts{Common: kit.Common{ID: "m"}, Title: kit.Lit("T"), Series: rx.Const(samplePoints())})
	})
	entry := dom.QueryAll("#m-legend-0")[0]
	checkAttr(t, entry, "type", "button")
	checkAttr(t, entry, "aria-pressed", "true")
	if got := entry.Text(); got != "alpha" {
		t.Errorf("the entry reads %q, want alpha", got)
	}
	entry.Click()
	checkAttr(t, dom.QueryAll("#m-legend-0")[0], "aria-pressed", "false")
}
