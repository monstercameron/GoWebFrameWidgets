package kit

import (
	"context"
	"math"
	"testing"
)

func TestClampNumber(t *testing.T) {
	for _, tc := range []struct {
		name                  string
		value, min, max, want float64
	}{
		{"inside", 4, 0, 10, 4}, {"below", -2, 0, 10, 0}, {"above", 12, 0, 10, 10},
		{"nan", math.NaN(), -20, 50, -20}, {"negative infinity", math.Inf(-1), -20, 50, -20}, {"positive infinity", math.Inf(1), -20, 50, 50},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := clampNumber(tc.value, tc.min, tc.max); got != tc.want {
				t.Errorf("clampNumber() got %v, want %v", got, tc.want)
			}
		})
	}
}

func TestMeterBandReflectsOptimumDirection(t *testing.T) {
	low, high := -10.0, 30.0
	for _, tc := range []struct {
		name           string
		optimum, value float64
		want           string
	}{
		{"lower is better", -20, -15, "kit.meter.good"},
		{"lower optimum makes high poor", -20, 40, "kit.meter.poor"},
		{"upper is better", 50, 40, "kit.meter.good"},
		{"upper optimum makes low poor", 50, -15, "kit.meter.poor"},
		{"midrange optimum", 10, 10, "kit.meter.good"},
		{"midrange optimum rejects boundary", 10, -15, "kit.meter.poor"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			o := MeterOpts{Min: -20, Max: 50, Low: &low, High: &high, Optimum: &tc.optimum}
			if got := meterBand(context.Background(), o, tc.value, 50).key; got != tc.want {
				t.Errorf("meterBand() got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestMeterBoundsAreValid(t *testing.T) {
	for _, tc := range []struct {
		name                       string
		min, max, wantMin, wantMax float64
	}{
		{"ordinary", -20, 50, -20, 50}, {"reversed", 10, -10, 10, 11}, {"collapsed", 4, 4, 4, 5},
		{"nan", math.NaN(), 20, 0, 1}, {"infinite", 0, math.Inf(1), 0, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			gotMin, gotMax := meterBounds(tc.min, tc.max)
			if gotMin != tc.wantMin || gotMax != tc.wantMax {
				t.Errorf("meterBounds() got (%v, %v), want (%v, %v)", gotMin, gotMax, tc.wantMin, tc.wantMax)
			}
		})
	}
}
