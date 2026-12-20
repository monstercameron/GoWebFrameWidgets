package charts

import (
	"math"
	"slices"
	"strings"
	"testing"
)

func TestHistogramExplicitEdgesAndMeasures(t *testing.T) {
	edges := []float64{0, 10, 30}
	samples := []float64{0, 10, 30}
	if !validHistogramEdges(edges) {
		t.Fatal("valid increasing edges were rejected")
	}
	counts := histogramCounts(samples, edges)
	if want := []float64{1, 2}; !slices.Equal(counts, want) {
		t.Fatalf("counts = %v, want %v", counts, want)
	}
	density := histogramMeasures(counts, edges, HistogramDensity)
	area := density[0]*(edges[1]-edges[0]) + density[1]*(edges[2]-edges[1])
	if math.Abs(area-1) > 1e-12 {
		t.Errorf("density area = %v, want 1", area)
	}
	frequency := histogramMeasures(counts, edges, HistogramRelativeFrequency)
	if want := []float64{1.0 / 3, 2.0 / 3}; !slices.Equal(frequency, want) {
		t.Errorf("relative frequency = %v, want %v", frequency, want)
	}
}

func TestHistogramRejectsInvalidEdgesAndHandlesEmptyData(t *testing.T) {
	for _, edges := range [][]float64{{0}, {0, 0}, {10, 0}, {0, math.NaN()}, {0, math.Inf(1)}} {
		if validHistogramEdges(edges) {
			t.Errorf("accepted invalid edges %v", edges)
		}
	}
	if counts := histogramCounts(nil, []float64{0, 1}); !slices.Equal(counts, []float64{0}) {
		t.Errorf("empty counts = %v, want [0]", counts)
	}
	problems := (HistogramOpts{Edges: []float64{2, 1}}).problems()
	if !slices.ContainsFunc(problems, func(problem string) bool { return strings.Contains(problem, "Edges") }) {
		t.Errorf("invalid edges diagnostic = %v, want an Edges warning", problems)
	}
}
