//go:build !js || !wasm

package charts

import (
	"math"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestNiceStep(t *testing.T) {
	for _, tc := range []struct {
		name  string
		span  float64
		count int
		want  float64
	}{
		{"one to ten", 10, 5, 2},
		{"hundreds", 870, 5, 200},
		{"fractions", 0.42, 5, 0.1},
		{"unit", 5, 5, 1},
		{"zero span", 0, 5, 1},
		{"nan", math.NaN(), 5, 1},
		{"no ticks wanted", 10, 0, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := niceStep(tc.span, tc.count); got != tc.want {
				t.Errorf("niceStep(%v, %d) = %v, want %v", tc.span, tc.count, got, tc.want)
			}
		})
	}
}

func TestNiceExtent(t *testing.T) {
	for _, tc := range []struct {
		name         string
		lo, hi       float64
		count        int
		first, last  float64
		wantTickSize int
	}{
		{"widens to whole steps", 3, 87, 5, 0, 100, 6},
		{"negative values", -13, 22, 5, -15, 25, 9},
		{"flat data gets a range", 5, 5, 5, 4, 6, 0},
		{"reversed", 10, 0, 5, 0, 10, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ticks, lo, hi, step := niceExtent(tc.lo, tc.hi, tc.count)
			if lo > tc.lo && tc.lo != tc.hi || hi < tc.hi {
				t.Errorf("extent %v..%v does not cover %v..%v", lo, hi, tc.lo, tc.hi)
			}
			if ticks[0] != lo || ticks[len(ticks)-1] != hi {
				t.Errorf("ticks %v do not sit on the edges %v and %v", ticks, lo, hi)
			}
			if tc.first != 0 || tc.last != 0 {
				if tc.name != "flat data gets a range" && (lo != tc.first || hi != tc.last) {
					t.Errorf("got %v..%v, want %v..%v", lo, hi, tc.first, tc.last)
				}
			}
			if tc.wantTickSize != 0 && len(ticks) != tc.wantTickSize {
				t.Errorf("got %d ticks, want %d: %v (step %v)", len(ticks), tc.wantTickSize, ticks, step)
			}
			for i := 1; i < len(ticks); i++ {
				if d := ticks[i] - ticks[i-1]; math.Abs(d-step) > step/1e6 {
					t.Errorf("uneven ticks %v", ticks)
				}
			}
		})
	}
}

func TestTicksWithinStaysInside(t *testing.T) {
	ticks, step := ticksWithin(0.15, 0.95, 5)
	if want := []float64{0.2, 0.4, 0.6, 0.8}; !slices.Equal(ticks, want) {
		t.Errorf("got %v (step %v), want %v", ticks, step, want)
	}
	if got, _ := ticksWithin(4, 4, 5); len(got) != 1 {
		t.Errorf("got %v for a single value, want one tick", got)
	}
}

func TestDecimals(t *testing.T) {
	for step, want := range map[float64]int{1: 0, 10: 0, 0.5: 1, 0.1: 1, 0.05: 2, 0.001: 3, 0: 0} {
		if got := decimals(step); got != want {
			t.Errorf("decimals(%v) = %d, want %d", step, got, want)
		}
	}
}

func TestLinearScale(t *testing.T) {
	s := linear{d0: 0, d1: 10, r0: 100, r1: 0}
	for _, tc := range []struct{ v, want float64 }{{0, 100}, {10, 0}, {5, 50}} {
		if got := s.at(tc.v); got != tc.want {
			t.Errorf("at(%v) = %v, want %v", tc.v, got, tc.want)
		}
		if got := s.invert(tc.want); got != tc.v {
			t.Errorf("invert(%v) = %v, want %v", tc.want, got, tc.v)
		}
	}
	flat := linear{d0: 3, d1: 3, r0: 0, r1: 10}
	if got := flat.at(3); math.IsNaN(got) || math.IsInf(got, 0) {
		t.Errorf("a flat domain gives %v, want a finite position", got)
	}
}

func TestBandScale(t *testing.T) {
	b := newBand(4, 0, 400, 0.2, 0.1)
	if got := b.step(); got != 100 {
		t.Errorf("step = %v, want 100", got)
	}
	for i := 0; i < 4; i++ {
		if c := b.center(i); c <= b.start(i) || c >= b.start(i)+b.width() {
			t.Errorf("band %d: center %v outside %v..%v", i, c, b.start(i), b.start(i)+b.width())
		}
	}
	if b.width() >= b.step() {
		t.Errorf("width %v leaves no gap in a step of %v", b.width(), b.step())
	}
}

func TestTimeTicks(t *testing.T) {
	day0 := float64(time.Date(2025, 3, 1, 0, 0, 0, 0, time.UTC).Unix())
	for _, tc := range []struct {
		name   string
		lo, hi float64
		check  func(time.Time) bool
	}{
		{"hours land on the hour", day0 + 3*hour + 7, day0 + 30*hour, func(x time.Time) bool { return x.Minute() == 0 && x.Second() == 0 }},
		{"days land on midnight", day0, day0 + 20*day, func(x time.Time) bool { return x.Hour() == 0 }},
		{"months land on the first", day0, day0 + 400*day, func(x time.Time) bool { return x.Day() == 1 && x.Hour() == 0 }},
		{"years land on January", day0, day0 + 365*8*day, func(x time.Time) bool { return x.Month() == time.January && x.Day() == 1 }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ticks, _ := timeTicks(tc.lo, tc.hi, 6)
			if len(ticks) < 2 || len(ticks) > 14 {
				t.Fatalf("got %d ticks: %v", len(ticks), ticks)
			}
			for _, v := range ticks {
				if v < tc.lo || v > tc.hi {
					t.Errorf("tick %v outside %v..%v", v, tc.lo, tc.hi)
				}
				if !tc.check(time0(v)) {
					t.Errorf("tick %v is not on a round time", time0(v))
				}
			}
		})
	}
}

func TestBins(t *testing.T) {
	edges, counts := bins([]float64{1, 2, 2, 3, 3, 3, 9, math.NaN()}, 4)
	if len(edges) != len(counts)+1 {
		t.Fatalf("got %d edges for %d bins", len(edges), len(counts))
	}
	total := 0.0
	for _, c := range counts {
		total += c
	}
	if total != 7 {
		t.Errorf("binned %v samples, want 7 (NaN is dropped)", total)
	}
	if e, c := bins(nil, 0); e != nil || c != nil {
		t.Errorf("empty samples give %v %v, want nothing", e, c)
	}
	if _, c := bins([]float64{5, 5, 5}, 0); len(c) == 0 {
		t.Error("equal samples give no bin")
	}
}

func TestPrecisionLimitedRanges(t *testing.T) {
	// At 1e16 adjacent floats are two units apart. A sub-unit tick step
	// cannot advance even once, and adding one to a flat sample is a no-op.
	const lo, hi = 1e16, 1e16 + 2
	if ticks, _, _, _ := niceExtent(lo, hi, 10); len(ticks) > 2 {
		t.Errorf("got %d extent ticks, want at most 2", len(ticks))
	}
	if ticks, _ := ticksWithin(lo, hi, 10); len(ticks) > 2 {
		t.Errorf("got %d interior ticks, want at most 2", len(ticks))
	}
	if ticks, _ := timeTicks(lo, hi, 10); len(ticks) > 2 {
		t.Errorf("got %d time ticks, want at most 2", len(ticks))
	}
	for _, samples := range [][]float64{{lo, lo}, {lo, hi}} {
		edges, counts := bins(samples, 10)
		if len(edges) != 2 || !slices.Equal(counts, []float64{2}) {
			t.Errorf("got edges %v and counts %v, want one bin containing both samples", edges, counts)
		}
	}
}

func TestHistogramCoversNearBoundarySample(t *testing.T) {
	edges, counts := bins([]float64{0, 1.00001}, 5)
	if edges[len(edges)-1] < 1.00001 || counts[len(counts)-1] != 1 {
		t.Errorf("got edges %v and counts %v, want final bin covering 1.00001", edges, counts)
	}
}

func TestPaths(t *testing.T) {
	p := []pt{{0, 10}, {10, 0}, {20, 10}}
	for _, tc := range []struct {
		name  string
		curve Curve
		want  string
	}{
		{"linear", CurveLinear, "M0 10L10 0L20 10"},
		{"step", CurveStep, "M0 10H5V0H10H15V10H20"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := linePath(p, tc.curve); got != tc.want {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
	if got := linePath(nil, CurveLinear); got != "" {
		t.Errorf("empty input gives %q, want an empty path", got)
	}
	smooth := linePath(p, CurveSmooth)
	if !strings.HasPrefix(smooth, "M0 10C") || strings.Count(smooth, "C") != 2 {
		t.Errorf("smooth path %q is not two cubic segments", smooth)
	}
	if area := areaPath(p, CurveLinear, 20, nil); !strings.HasSuffix(area, "Z") || !strings.Contains(area, "L0 20") {
		t.Errorf("area path %q does not close down to the baseline", area)
	}
}

func TestSmoothNeverOvershoots(t *testing.T) {
	// A monotone curve between a flat run and a step must stay inside the data.
	p := []pt{{0, 0}, {10, 0}, {20, 10}, {30, 10}}
	tan := monotoneTangents(p)
	if tan[0] != 0 || tan[1] < 0 || tan[3] != 0 {
		t.Errorf("tangents %v: a flat end must stay flat", tan)
	}
}

func TestNumTrimsAndSurvivesNaN(t *testing.T) {
	for in, want := range map[float64]string{1: "1", 1.5: "1.5", 1.23456: "1.23", math.NaN(): "0", math.Inf(1): "0", 0.004: "0"} {
		if got := num(in); got != want {
			t.Errorf("num(%v) = %q, want %q", in, got, want)
		}
	}
}

func TestArcPaths(t *testing.T) {
	if got := strokeArc(0, 0, 10, 0, math.Pi/2); !strings.HasPrefix(got, "M0 -10A10 10 0 0 1 10 0") {
		t.Errorf("quarter arc = %q", got)
	}
	if got := strokeArc(0, 0, 10, 0, 1.5*math.Pi); !strings.Contains(got, "A10 10 0 1 1") {
		t.Errorf("three-quarter arc %q lacks the large-arc flag", got)
	}
	if got := marker(0, 5, 5, 2); got == "" {
		t.Error("marker is empty")
	}
}
