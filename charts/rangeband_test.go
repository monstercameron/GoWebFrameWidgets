package charts

import (
	"math"
	"strings"
	"testing"
)

func TestRangeBandPathClosesEnvelope(t *testing.T) {
	top := []pt{{x: 1, y: 2}, {x: 3, y: 4}}
	bottom := []pt{{x: 1, y: 8}, {x: 3, y: 9}}
	got := rangeAreaPath(top, bottom)
	if !strings.HasPrefix(got, "M1 2L3 4") || !strings.HasSuffix(got, "Z") || !strings.Contains(got, "L3 9L1 8") {
		t.Fatalf("got %q, want a closed upper-and-lower envelope", got)
	}
	if got := rangeAreaPath(nil, nil); got != "" {
		t.Fatalf("got %q, want empty path", got)
	}
}

func TestRangePointValidityAndMissingBreak(t *testing.T) {
	points := []rangePoint{
		{RangePoint: RangePoint{X: 1, Low: 2, High: 4}},
		{RangePoint: RangePoint{X: 2, Low: math.NaN(), High: 5}},
		{RangePoint: RangePoint{X: 3, Low: 4, High: 3}},
		{RangePoint: RangePoint{X: 4, Low: 3, High: 8}},
	}
	if !validRangePoint(points[0].RangePoint) || validRangePoint(points[1].RangePoint) || validRangePoint(points[2].RangePoint) || !validRangePoint(points[3].RangePoint) {
		t.Fatal("range validity did not preserve missing and inverted interval breaks")
	}
	if !hasRangePoint(points) {
		t.Fatal("valid intervals were not detected")
	}
	if hasRangePoint([]rangePoint{{RangePoint: RangePoint{X: 1, Low: 5, High: 4}}}) {
		t.Fatal("inverted-only series was drawable")
	}
}
