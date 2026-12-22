package kit

import "math"

// meterBounds returns a finite, strictly increasing native meter range. Invalid
// endpoints fall back to the documented zero-to-one range.
func meterBounds(min, max float64) (float64, float64) {
	if math.IsNaN(min) || math.IsInf(min, 0) || math.IsNaN(max) || math.IsInf(max, 0) {
		return 0, 1
	}
	if max <= min {
		upper := min + 1
		if math.IsInf(upper, 0) {
			return 0, 1
		}
		return min, upper
	}
	return min, max
}

// targetPercent places v on a bar that runs from min to max, as a percentage
// of the bar's length from its start edge. A value outside the range sits at
// the nearest end.
func targetPercent(v, min, max float64) float64 {
	return (clampNumber(v, min, max) - min) / (max - min) * 100
}
