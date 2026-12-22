//go:build !js || !wasm

package kit

import (
	"context"
	"math"
	"strings"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/testkit"
)

func TestTargetPercentClampsToTheBar(t *testing.T) {
	for _, tc := range []struct {
		name            string
		value, min, max float64
		want            float64
	}{
		{"middle", 50, 0, 100, 50},
		{"start", 0, 0, 100, 0},
		{"end", 100, 0, 100, 100},
		{"below the bar", -10, 0, 100, 0},
		{"above the bar", 150, 0, 100, 100},
		{"negative range", 0, -20, 50, 20.0 / 70 * 100},
		{"nan sits at the start", math.NaN(), 0, 100, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := targetPercent(tc.value, tc.min, tc.max); math.Abs(got-tc.want) > 1e-9 {
				t.Errorf("targetPercent(%v, %v, %v) got %v, want %v", tc.value, tc.min, tc.max, got, tc.want)
			}
		})
	}
}

func TestMeterTargetTickIsDecorativeAndDescribed(t *testing.T) {
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return Meter(ctx, MeterOpts{Common: Common{ID: "spend"}, Label: Lit("Groceries"), Value: rx.Const(60.0), Max: 100,
			Target: rx.Const(40.0), TargetText: Lit("Day 12 of 30")})
	})
	meter := dom.QueryAll("meter")[0]
	if got := attrOf(t, meter, "aria-describedby"); got != "spend-target" {
		t.Errorf("got aria-describedby %q, want spend-target", got)
	}
	var ticks int
	for _, el := range dom.QueryAll("span") {
		if v, _ := el.Attr("aria-hidden"); v == "true" {
			ticks++
		}
	}
	if ticks != 1 {
		t.Fatalf("got %d aria-hidden ticks, want one drawn on the track", ticks)
	}
	var found bool
	for _, el := range dom.QueryAll("p") {
		if id, _ := el.Attr("id"); id == "spend-target" {
			found = true
			if got := el.Text(); got != "Day 12 of 30" {
				t.Errorf("got target text %q, want Day 12 of 30", got)
			}
		}
	}
	if !found {
		t.Error("got no element with id spend-target, want the target text under the bar")
	}
}

func TestMeterWithoutTargetRendersNoTick(t *testing.T) {
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return Meter(ctx, MeterOpts{Common: Common{ID: "spend"}, Label: Lit("Groceries"), Value: rx.Const(60.0), Max: 100})
	})
	for _, el := range dom.QueryAll("span") {
		if v, _ := el.Attr("aria-hidden"); v == "true" {
			t.Error("got an aria-hidden span without Target, want none")
		}
	}
	if got, ok := dom.QueryAll("meter")[0].Attr("aria-describedby"); ok {
		t.Errorf("got aria-describedby %q without Description or TargetText, want none", got)
	}
}

func TestMeterDescriptionAndTargetTextAreBothDescribed(t *testing.T) {
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return Meter(ctx, MeterOpts{Common: Common{ID: "spend", Description: Lit("Monthly budget")}, Label: Lit("Groceries"),
			Value: rx.Const(60.0), Max: 100, Target: rx.Const(40.0), TargetText: Lit("Day 12 of 30")})
	})
	got := attrOf(t, dom.QueryAll("meter")[0], "aria-describedby")
	if !strings.Contains(got, "spend-desc") || !strings.Contains(got, "spend-target") {
		t.Errorf("got aria-describedby %q, want spend-desc and spend-target", got)
	}
}
