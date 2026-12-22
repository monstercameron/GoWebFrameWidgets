package kit

import (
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
			if got := meterBand(o, tc.value).key; got != tc.want {
				t.Errorf("meterBand() got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestMeterBandWithOneThreshold(t *testing.T) {
	for _, tc := range []struct {
		name               string
		low, high, optimum *float64
		value              float64
		want               string
	}{
		{"low alone, below", F(20), nil, nil, 10, "kit.meter.low"},
		{"low alone, at max", F(20), nil, nil, 100, "kit.meter.mid"},
		{"high alone, at min", nil, F(80), nil, 0, "kit.meter.mid"},
		{"high alone, above", nil, F(80), nil, 90, "kit.meter.high"},
		{"low, optimum at max, full", F(20), nil, F(100), 100, "kit.meter.good"},
		{"low, optimum at max, low value", F(20), nil, F(100), 10, "kit.meter.poor"},
		{"low, optimum at min, low value", F(20), nil, F(0), 10, "kit.meter.good"},
		{"low, optimum at min, full", F(20), nil, F(0), 100, "kit.meter.caution"},
		{"high, optimum at min, empty", nil, F(80), F(0), 0, "kit.meter.good"},
		{"high, optimum at min, high value", nil, F(80), F(0), 90, "kit.meter.poor"},
		{"high, optimum at max, high value", nil, F(80), F(100), 90, "kit.meter.good"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			o := MeterOpts{Max: 100, Low: tc.low, High: tc.high, Optimum: tc.optimum}
			if got := meterBand(o, tc.value).key; got != tc.want {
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
