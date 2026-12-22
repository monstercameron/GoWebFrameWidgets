//go:build !js || !wasm

package charts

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

func TestWaterfallBalancesKeepUnknownDistinctFromZero(t *testing.T) {
	steps := []WaterfallStep{
		{Label: kit.Lit("Loss"), Value: -14},
		{Label: kit.Lit("Recovery"), Value: 9},
		{Label: kit.Lit("Subtotal"), Kind: WaterfallSubtotal},
		{Label: kit.Lit("Unknown valuation"), Kind: WaterfallMissing},
		{Label: kit.Lit("Reset"), Value: -3, Kind: WaterfallReset},
		{Label: kit.Lit("Gain"), Value: 8},
	}
	segments, final, known := waterfallSegments(10, steps)
	if !segments[0].known || segments[0].start != 10 || segments[0].end != -4 {
		t.Errorf("first segment = %+v, want 10 to -4", segments[0])
	}
	if segments[1].start != -4 || segments[1].end != 5 {
		t.Errorf("recovery segment = %+v, want -4 to 5", segments[1])
	}
	if !segments[2].known || segments[2].end != 5 {
		t.Errorf("subtotal = %+v, want known 5", segments[2])
	}
	if segments[3].known || segments[4].start != 0 || segments[4].end != -3 {
		t.Errorf("missing/reset segments = %+v / %+v, want unknown then reset to -3", segments[3], segments[4])
	}
	if !known || final != 5 {
		t.Errorf("final = %v known %v, want 5 known", final, known)
	}
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return Waterfall(ctx, WaterfallOpts{Title: kit.Lit("Balance bridge"), Opening: 10, OpeningLabel: kit.Lit("Start"), ClosingLabel: kit.Lit("End"), Steps: rx.Const(steps)})
	})
	html := dom.HTML()
	for _, want := range []string{"Balance bridge", "Start", "End", "Unknown valuation", "No measurement", "-4", "+9", "5"} {
		if !strings.Contains(html, want) {
			t.Errorf("render lacks %q", want)
		}
	}
	bodyAt := strings.Index(html, "<tbody")
	if bodyAt < 0 {
		t.Fatal("render has no accessible table body")
	}
	rows := strings.Split(html[bodyAt:], "<tr")
	for label, values := range map[string][]string{"Loss": {"10", "-14", "-4"}, "Recovery": {"-4", "+9", "5"}, "End": {"5"}, "Unknown valuation": {"No measurement"}} {
		found := false
		for _, row := range rows {
			if !strings.Contains(row, label) {
				continue
			}
			found = true
			for _, value := range values {
				if !strings.Contains(row, value) {
					t.Errorf("%s table row %q lacks %q", label, row, value)
				}
			}
			break
		}
		if !found {
			t.Errorf("accessible table has no %s row", label)
		}
	}
}

func TestWaterfallCrossesZeroTwiceAndDisplaysSignedBridge(t *testing.T) {
	steps := []WaterfallStep{
		{Key: "loss", Label: kit.Lit("Loss"), Value: -14},
		{Key: "recovery", Label: kit.Lit("Recovery"), Value: 9},
		{Key: "subtotal", Label: kit.Lit("Subtotal"), Kind: WaterfallSubtotal},
		{Key: "unknown", Label: kit.Lit("Unknown valuation"), Kind: WaterfallMissing},
		{Key: "reset", Label: kit.Lit("Reset"), Value: -3, Kind: WaterfallReset},
		{Key: "gain", Label: kit.Lit("Gain"), Value: 8},
	}
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return Waterfall(ctx, WaterfallOpts{Title: kit.Lit("Balance bridge"), Opening: 10,
			OpeningLabel: kit.Lit("Start"), ClosingLabel: kit.Lit("End"), Steps: rx.Const(steps)})
	})
	bodyAt := strings.Index(dom.HTML(), "<tbody")
	if bodyAt < 0 {
		t.Fatal("render has no accessible table body")
	}
	rows := strings.Split(dom.HTML()[bodyAt:], "<tr")
	for label, values := range map[string][]string{
		"Loss": {"10", "-14", "-4"}, "Recovery": {"-4", "+9", "5"},
		"Subtotal": {"5"}, "Unknown valuation": {"No measurement"}, "Reset": {"-3"}, "Gain": {"-3", "+8", "5"}, "End": {"5"},
	} {
		found := false
		for _, row := range rows {
			if strings.Contains(row, label) {
				found = true
				for _, value := range values {
					if !strings.Contains(row, value) {
						t.Errorf("%s row %q lacks %q", label, row, value)
					}
				}
				break
			}
		}
		if !found {
			t.Errorf("accessible table has no %s row", label)
		}
	}
}

func TestComboKeepsOppositeSameTimeEventsAndMissingObservationsAligned(t *testing.T) {
	data := []ComboSeries{
		{Key: "balance", Name: kit.Lit("Balance"), Kind: ComboLine, Points: []Point{{X: 2, Y: 10}, {X: 8, Y: 12}}},
		{Key: "income", Name: kit.Lit("Income"), Kind: ComboTick, Points: []Point{{X: 0, Y: 4}, {X: 2, Y: 7}}},
		{Key: "expense", Name: kit.Lit("Expense"), Kind: ComboTick, Points: []Point{{X: 2, Y: -3}, {X: 10, Y: -5}}},
		{Key: "rate", Name: kit.Lit("Rate"), Kind: ComboLine, Axis: ComboSecondary, Points: []Point{{X: 1, Y: 2.5}, {X: 3, Y: 3.1}}},
	}
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return Combo(ctx, ComboOpts{Common: kit.Common{ID: "combo-bridge"}, Title: kit.Lit("Running balance"), Series: rx.Const(data), Legend: LegendBottom,
			SecondaryYTitle: kit.Lit("Rate (%)"), FormatSecondaryY: func(v float64) string { return strconv.FormatFloat(v, 'f', 1, 64) + "%" }})
	})
	html := dom.HTML()
	for _, want := range []string{"Running balance", "Balance", "Income", "Expense", "Rate (%)", "No measurement", ">1<", ">2<", ">3<", ">10<", ">4<", ">-3<", "2.5%"} {
		if !strings.Contains(html, want) {
			t.Errorf("combo render lacks %q", want)
		}
	}
	plot := one(t, dom, "#combo-bridge-plot")
	plot.KeyDown("Home")
	plot.KeyDown("ArrowDown")
	plot.KeyDown("Enter")
	if !strings.Contains(dom.HTML(), "Income: 4") {
		t.Error("keyboard navigation did not expose the positive event")
	}
	plot.KeyDown("ArrowDown")
	plot.KeyDown("Enter")
	if !strings.Contains(dom.HTML(), "Expense: -3") {
		t.Error("keyboard navigation did not expose the opposite-sign same-date event")
	}
	// balance is the first keyed series, so it takes the first palette slot.
	series := "1"
	paths := dom.QueryAll("#combo-bridge-plot g[data-s=\"" + series + "\"] path")
	if len(paths) == 0 {
		t.Fatal("combo has no plotted line path")
	}
	before, _ := paths[0].Attr("d")
	one(t, dom, "#combo-bridge-legend-1").Click()
	if !strings.Contains(dom.HTML(), "Income") || !strings.Contains(dom.HTML(), "Expense") {
		t.Error("hiding one layer removed aligned accessible data for the other layers")
	}
	paths = dom.QueryAll("#combo-bridge-plot g[data-s=\"" + series + "\"] path")
	if len(paths) == 0 {
		t.Fatal("balance line disappeared after hiding an event layer")
	}
	if after, _ := paths[0].Attr("d"); after != before {
		t.Errorf("balance geometry changed after layer toggle: got %q, want %q", after, before)
	}
}
