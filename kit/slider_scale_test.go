//go:build !js || !wasm

package kit

import (
	"strings"
	"testing"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
)

// TestRangesTakeThePrimaryColour keeps every range input, and the bar of a
// RangeSlider, in the colour of the primary button. A sheet that sets none would
// show the browser's own blue.
func TestRangesTakeThePrimaryColour(t *testing.T) {
	for name, sheet := range map[string]*ds.Lazy{
		"horizontal": &cRange, "vertical": &cRangeVertical, "opacity": &colorAlpha, "bar": &cRangeFill,
	} {
		var out strings.Builder
		for _, entry := range sheet.Sheet().StyleEntries() {
			out.WriteString(entry.CSS)
		}
		if got := out.String(); !strings.Contains(got, "var(--fw-cyan)") || strings.Contains(got, "--fw-signal") {
			t.Errorf("%s is drawn with %q, want var(--fw-cyan) and no --fw-signal", name, got)
		}
	}
}

func TestNormalizedRange(t *testing.T) {
	tests := []struct {
		name                              string
		min, max, step, wantMax, wantStep float64
	}{
		{"defaults", 0, 0, 0, 100, 1},
		{"reversed", 10, 2, -1, 110, 1},
		{"valid", -5, 5, .25, 5, .25},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, max, step := normalizedRange(tt.min, tt.max, tt.step)
			if max != tt.wantMax || step != tt.wantStep {
				t.Errorf("got (%v, %v), want (%v, %v)", max, step, tt.wantMax, tt.wantStep)
			}
		})
	}
}

func TestNearestMark(t *testing.T) {
	marks := []SliderMark{{Value: 0}, {Value: 2.5}, {Value: 5}}
	for _, tt := range []struct{ value, want float64 }{{1.2, 0}, {1.3, 2.5}, {4.9, 5}} {
		if got := nearestMark(tt.value, marks); got != tt.want {
			t.Errorf("nearestMark(%v) = %v, want %v", tt.value, got, tt.want)
		}
	}
}
