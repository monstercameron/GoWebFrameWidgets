package charts

import (
	"math"
	"strconv"
	"strings"
)

// pt is a position in the plot.
type pt struct{ x, y float64 }

// num formats a coordinate: two decimals at most, no trailing zeros.
func num(v float64) string {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return "0"
	}
	v = math.Round(v*100) / 100
	if v == 0 {
		return "0" // also folds negative zero
	}
	return strconv.FormatFloat(v, 'f', -1, 64)
}

func cmd(b *strings.Builder, c byte, v ...float64) {
	b.WriteByte(c)
	for i, x := range v {
		if i > 0 {
			b.WriteByte(' ')
		}
		b.WriteString(num(x))
	}
}

// linePath joins points with the curve. An empty input gives an empty path.
func linePath(p []pt, c Curve) string {
	if len(p) == 0 {
		return ""
	}
	var b strings.Builder
	cmd(&b, 'M', p[0].x, p[0].y)
	appendCurve(&b, p, c)
	return b.String()
}

// appendCurve adds the segments from p[0] to the last point.
func appendCurve(b *strings.Builder, p []pt, c Curve) {
	switch {
	case c == CurveStep:
		for i := 1; i < len(p); i++ {
			mid := (p[i-1].x + p[i].x) / 2
			cmd(b, 'H', mid)
			cmd(b, 'V', p[i].y)
			cmd(b, 'H', p[i].x)
		}
	case c == CurveSmooth && len(p) > 2:
		t := monotoneTangents(p)
		for i := 1; i < len(p); i++ {
			dx := (p[i].x - p[i-1].x) / 3
			cmd(b, 'C', p[i-1].x+dx, p[i-1].y+t[i-1]*dx, p[i].x-dx, p[i].y-t[i]*dx, p[i].x, p[i].y)
		}
	default:
		for _, q := range p[1:] {
			cmd(b, 'L', q.x, q.y)
		}
	}
}

// monotoneTangents returns the slope at each point of a monotone cubic
// (Fritsch and Carlson), so a smooth line never overshoots its data.
func monotoneTangents(p []pt) []float64 {
	n := len(p)
	d := make([]float64, n-1)
	for i := range d {
		if dx := p[i+1].x - p[i].x; dx != 0 {
			d[i] = (p[i+1].y - p[i].y) / dx
		}
	}
	m := make([]float64, n)
	m[0], m[n-1] = d[0], d[n-2]
	for i := 1; i < n-1; i++ {
		if d[i-1]*d[i] <= 0 {
			continue
		}
		m[i] = (d[i-1] + d[i]) / 2
	}
	for i := range d {
		if d[i] == 0 {
			m[i], m[i+1] = 0, 0
			continue
		}
		a, c := m[i]/d[i], m[i+1]/d[i]
		if s := a*a + c*c; s > 9 {
			k := 3 / math.Sqrt(s)
			m[i], m[i+1] = k*a*d[i], k*c*d[i]
		}
	}
	return m
}

// areaPath fills between the line through top and the baseline y. When low is
// not nil the area is bounded below by that line instead (stacked areas).
func areaPath(top []pt, c Curve, base float64, low []pt) string {
	if len(top) == 0 {
		return ""
	}
	var b strings.Builder
	cmd(&b, 'M', top[0].x, top[0].y)
	appendCurve(&b, top, c)
	if low == nil {
		cmd(&b, 'L', top[len(top)-1].x, base)
		cmd(&b, 'L', top[0].x, base)
	} else {
		rev := make([]pt, len(low))
		for i, q := range low {
			rev[len(low)-1-i] = q
		}
		cmd(&b, 'L', rev[0].x, rev[0].y)
		appendCurve(&b, rev, c)
	}
	b.WriteByte('Z')
	return b.String()
}

// polar converts an angle in radians, clockwise from twelve o'clock, to a point.
func polar(cx, cy, r, a float64) pt { return pt{cx + r*math.Sin(a), cy - r*math.Cos(a)} }

// arcPath is a ring slice between radii r0 and r1 from angle a0 to a1; r0 of
// zero makes a pie slice. A full circle is drawn as two halves.
func arcPath(cx, cy, r0, r1, a0, a1 float64) string {
	if a1-a0 >= 2*math.Pi-1e-6 {
		a1 = a0 + 2*math.Pi - 1e-4
	}
	large := 0.0
	if a1-a0 > math.Pi {
		large = 1
	}
	var b strings.Builder
	o0, o1 := polar(cx, cy, r1, a0), polar(cx, cy, r1, a1)
	cmd(&b, 'M', o0.x, o0.y)
	cmd(&b, 'A', r1, r1, 0, large, 1, o1.x, o1.y)
	if r0 <= 0 {
		cmd(&b, 'L', cx, cy)
	} else {
		i1, i0 := polar(cx, cy, r0, a1), polar(cx, cy, r0, a0)
		cmd(&b, 'L', i1.x, i1.y)
		cmd(&b, 'A', r0, r0, 0, large, 0, i0.x, i0.y)
	}
	b.WriteByte('Z')
	return b.String()
}

// strokeArc is the open arc of radius r from a0 to a1, for gauge tracks.
func strokeArc(cx, cy, r, a0, a1 float64) string {
	large := 0.0
	if a1-a0 > math.Pi {
		large = 1
	}
	var b strings.Builder
	s, e := polar(cx, cy, r, a0), polar(cx, cy, r, a1)
	cmd(&b, 'M', s.x, s.y)
	cmd(&b, 'A', r, r, 0, large, 1, e.x, e.y)
	return b.String()
}

// rectPath is a closed rectangle.
func rectPath(x, y, w, h float64) string {
	var b strings.Builder
	cmd(&b, 'M', x, y)
	cmd(&b, 'h', w)
	cmd(&b, 'v', h)
	cmd(&b, 'h', -w)
	b.WriteByte('Z')
	return b.String()
}

// polyPath is a closed polygon through the points.
func polyPath(p []pt) string {
	if len(p) == 0 {
		return ""
	}
	var b strings.Builder
	cmd(&b, 'M', p[0].x, p[0].y)
	for _, q := range p[1:] {
		cmd(&b, 'L', q.x, q.y)
	}
	b.WriteByte('Z')
	return b.String()
}

// marker is the path of series s's point shape, centred on (cx, cy): circle,
// square, triangle, diamond, plus, cross, pentagon, hexagon. A series always
// has the same shape, so the shapes tell series apart without colour.
func marker(s int, cx, cy, r float64) string {
	var b strings.Builder
	switch s % 8 {
	case 0:
		cmd(&b, 'M', cx-r, cy)
		cmd(&b, 'a', r, r, 0, 1, 0, 2*r, 0)
		cmd(&b, 'a', r, r, 0, 1, 0, -2*r, 0)
		b.WriteByte('Z')
	case 1:
		return rectPath(cx-r, cy-r, 2*r, 2*r)
	case 2:
		return polyPath([]pt{{cx, cy - r*1.15}, {cx + r*1.1, cy + r*0.85}, {cx - r*1.1, cy + r*0.85}})
	case 3:
		return polyPath([]pt{{cx, cy - r*1.3}, {cx + r*1.3, cy}, {cx, cy + r*1.3}, {cx - r*1.3, cy}})
	case 4:
		t := r * 0.4
		return polyPath([]pt{{cx - t, cy - r}, {cx + t, cy - r}, {cx + t, cy - t}, {cx + r, cy - t}, {cx + r, cy + t}, {cx + t, cy + t},
			{cx + t, cy + r}, {cx - t, cy + r}, {cx - t, cy + t}, {cx - r, cy + t}, {cx - r, cy - t}, {cx - t, cy - t}})
	case 5:
		t := r * 0.4
		return polyPath([]pt{{cx - r, cy - r + t}, {cx - r + t, cy - r}, {cx, cy - t}, {cx + r - t, cy - r}, {cx + r, cy - r + t}, {cx + t, cy},
			{cx + r, cy + r - t}, {cx + r - t, cy + r}, {cx, cy + t}, {cx - r + t, cy + r}, {cx - r, cy + r - t}, {cx - t, cy}})
	case 6:
		return ngon(cx, cy, r*1.1, 5)
	default:
		return ngon(cx, cy, r*1.1, 6)
	}
	return b.String()
}

func ngon(cx, cy, r float64, n int) string {
	p := make([]pt, n)
	for i := range p {
		p[i] = polar(cx, cy, r, 2*math.Pi*float64(i)/float64(n))
	}
	return polyPath(p)
}

// quarter is a right angle in degrees.
const quarter = 90

// turn is an SVG rotate transform of deg degrees about (x, y).
func turn(deg, x, y float64) string {
	return "rotate(" + num(deg) + " " + num(x) + " " + num(y) + ")"
}
