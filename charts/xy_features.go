package charts

import (
	"math"
	"slices"
	"strconv"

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

// areaFill is how the area under a series is filled.
type areaFill struct {
	on       bool
	strength FillStrength
	fade     bool
}

// fillOf is the fill of series i: the chart's for Area, the line's own for Line.
func (x *xyChart) fillOf(i int) areaFill {
	switch {
	case x.kind == xyArea:
		return areaFill{true, x.fill, x.fillFade}
	case x.kind == xyLine && i < len(x.lineStyles):
		return x.lineStyles[i].areaFill()
	}
	return areaFill{}
}

func (s LineStyle) areaFill() areaFill {
	strength := FillStandard
	switch s.Fill {
	case LineFillStandard:
	case LineFillSubtle:
		strength = FillSubtle
	case LineFillStrong:
		strength = FillStrong
	default:
		return areaFill{}
	}
	return areaFill{true, strength, s.FillFade}
}

// attrs are the attributes that select the strength's opacity.
func (f areaFill) attrs() []h.Item {
	if f.strength == FillSubtle || f.strength == FillStrong {
		return []h.Item{at("data-fill", strconv.Itoa(int(f.strength)))}
	}
	return nil
}

// fadeID is the id of the fading fill of a series. It counts source series, not
// palette slots, because two series can share a slot.
func fadeID(id string, series int) string { return id + "-fade-" + strconv.Itoa(series) }

// nodes draws the filled path d with the contrast hatch over it. top is the
// upper edge of the area and low the lower one in a stack; without low the area
// ends at base. A fade is strongest where the area is furthest from zero, on
// either side of it, or in a stack at the highest point of the band.
func (f areaFill) nodes(id string, series, slot int, d string, top, low []pt, base float64) []h.Item {
	hatch := h.Path(chHatch.Sheet(), at("d", d), at("fill", "url(#"+hatchID(id, slot)+")"))
	y0, y1 := math.Inf(1), math.Inf(-1)
	for _, p := range top {
		y0, y1 = math.Min(y0, p.y), math.Max(y1, p.y)
	}
	for _, p := range low {
		y1 = math.Max(y1, p.y)
	}
	if low != nil {
		base = y1
	}
	y0, y1 = math.Min(y0, base), math.Max(y1, base)
	if !f.fade || !(y1 > y0) {
		return []h.Item{h.Path(append([]h.Item{chArea.Sheet(), at("d", d)}, f.attrs()...)...), hatch}
	}
	stop := func(offset float64, end bool) h.Item {
		i := append([]h.Item{chFade.Sheet(), at("offset", strconv.FormatFloat(offset, 'f', 4, 64))}, f.attrs()...)
		if end {
			i = append(i, at("data-end", "true"))
		}
		return el("stop", i...)
	}
	grad := []h.Item{at("id", fadeID(id, series)), at("gradientUnits", "userSpaceOnUse"), at("x1", "0"), at("x2", "0"), atf("y1", y0), atf("y2", y1)}
	if base > y0 {
		grad = append(grad, stop(0, false))
	}
	grad = append(grad, stop((base-y0)/(y1-y0), true))
	if base < y1 {
		grad = append(grad, stop(1, false))
	}
	return []h.Item{h.Defs(el("linearGradient", grad...)), h.Path(at("d", d), at("stroke", "none"), at("data-fade", "true"), at("fill", "url(#"+fadeID(id, series)+")")), hatch}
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
