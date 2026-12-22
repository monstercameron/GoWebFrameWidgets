package charts

import (
	"math"
	"slices"

	"github.com/monstercameron/GoWebFrameWerks/h"
)

func lineSegments(s Series) [][]indexedPoint {
	points := make([]indexedPoint, 0, len(s.Points))
	for i, p := range s.Points {
		if finite(p.X) {
			points = append(points, indexedPoint{Point: p, index: i})
		}
	}
	slices.SortStableFunc(points, func(a, b indexedPoint) int {
		switch {
		case a.X < b.X:
			return -1
		case a.X > b.X:
			return 1
		}
		return 0
	})
	segments := make([][]indexedPoint, 0, 1)
	for _, p := range points {
		if !finite(p.Y) {
			if len(segments) > 0 && len(segments[len(segments)-1]) == 0 {
				continue
			}
			segments = append(segments, nil)
			continue
		}
		if len(segments) == 0 {
			segments = append(segments, nil)
		}
		segments[len(segments)-1] = append(segments[len(segments)-1], p)
	}
	return segments
}

// styleSeriesAttr is the palette and line attributes of a series' line.
func styleSeriesAttr(style LineStyle, slot int) []h.Item {
	return append([]h.Item{seriesAttr(slot)}, styleLineAttrs(style)...)
}

func markerRadius(weight float64, style MarkerStyle, base float64) float64 {
	if !finite(weight) || weight <= 0 {
		return base
	}
	lo, hi := markerSizeRadius(style.MinSize, base), markerSizeRadius(style.MaxSize, base)
	if style.MinSize == MarkerSizeDefault {
		lo = base * 0.5
	}
	if style.MaxSize == MarkerSizeDefault || hi <= lo {
		hi = base * 3
	}
	r := base * math.Sqrt(weight)
	return math.Min(math.Max(r, lo), hi)
}

func markerSizeRadius(size MarkerSize, base float64) float64 {
	switch size {
	case MarkerSizeSmall:
		return mt.point * 0.75
	case MarkerSizeRegular:
		return mt.point * 1.2
	case MarkerSizeLarge:
		return mt.pointActive * 1.5
	default:
		return base
	}
}

func markerStylePath(series int, shape MarkerShape, cx, cy, r float64) string {
	switch shape {
	case MarkerCircle:
		return marker(0, cx, cy, r)
	case MarkerSquare:
		return marker(1, cx, cy, r)
	case MarkerDiamond:
		return marker(3, cx, cy, r)
	case MarkerTriangle:
		return marker(2, cx, cy, r)
	default:
		return marker(series, cx, cy, r)
	}
}
