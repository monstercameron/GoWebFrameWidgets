package charts

import (
	"context"
	"math"
	"strconv"

	"github.com/monstercameron/GoWebFrameWerks/h"

	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// Mark singles out one point of a Series, such as its lowest value or the day a
// bill is due. The label is part of the point's tooltip, announcement and
// data-table cell and of the chart's description, so a mark never exists for
// the eye alone. A mark is drawn only while its series is shown and its point
// lies inside the plot.
type Mark struct {
	// Index is the point's position in Series.Points as given, whatever the
	// order of the x values and whichever points are skipped.
	Index int
	// Label names the mark. It is printed beside the point, inside the plot, and
	// left out of the drawing where it would cover another label or mark; the
	// marks listed first are placed first.
	Label kit.Text
	// HideLabel keeps Label out of the drawing, for a drawing that needs no
	// words or marks that stand close together. The tooltip, the announcement,
	// the description and the table keep it.
	HideLabel bool
	// Tone colours the mark and gives it a shape: a square for ToneGood, a
	// triangle for ToneWarning, a diamond for ToneDanger. The zero Tone is a
	// circle in the colour of the series.
	Tone Tone
	// Draw replaces the shape with SVG of your own. The origin is the point, a
	// unit is a CSS pixel, and currentColor is the mark's colour. Labels keep
	// clear of a drawing that stays within --fw-space-md of the point. It is
	// decoration: the pointer and assistive technology do not reach it.
	Draw func(ctx context.Context) h.Node
}

// describedMarks is the most marks the description names; the data table has
// them all.
const describedMarks = 8

// box is an area of the plot that a label must not cover.
type box struct{ x0, y0, x1, y1 float64 }

func (b box) meets(o box) bool { return b.x0 < o.x1 && o.x0 < b.x1 && b.y0 < o.y1 && o.y0 < b.y1 }

// crossed reports whether the segment from p to q touches the box.
func (b box) crossed(p, q pt) bool {
	t0, t1 := 0.0, 1.0
	for _, s := range [4][2]float64{{p.x - q.x, p.x - b.x0}, {q.x - p.x, b.x1 - p.x}, {p.y - q.y, p.y - b.y0}, {q.y - p.y, b.y1 - p.y}} {
		switch d, r := s[0], s[1]; {
		case d == 0 && r < 0:
			return false
		case d < 0:
			t0 = math.Max(t0, r/d)
		case d > 0:
			t1 = math.Min(t1, r/d)
		}
	}
	return t0 <= t1
}

// placedMark is a mark whose point is in the plot.
type placedMark struct {
	Mark
	slot  int
	at    pt
	low   bool // the line comes down to the point, so its label reads best below
	label string
	clear float64 // how far any mark on the same point extends, which the label stays outside
}

// reach is how far the mark extends from its point.
func (p placedMark) reach() float64 {
	if p.Draw != nil {
		return mt.pad
	}
	return mt.pointActive * 1.3
}

// placeMarks finds the drawn points of a series' marks. px are the positions of
// pts.
func placeMarks(e *env, c *cart, s Series, slot int, pts []indexedPoint, px []pt) []placedMark {
	if len(s.Marks) == 0 {
		return nil
	}
	drawn := make(map[int]int, len(pts))
	for j, p := range pts {
		if p.index >= 0 {
			drawn[p.index] = j
		}
	}
	const slack = 0.5 // rounding must not drop a mark on the plot's edge
	out := make([]placedMark, 0, len(s.Marks))
	for _, k := range s.Marks {
		j, ok := drawn[k.Index]
		if !ok {
			continue
		}
		q := px[j]
		if q.x < c.l-slack || q.x > c.r+slack || q.y < c.t-slack || q.y > c.b+slack {
			continue
		}
		m := placedMark{Mark: k, slot: slot, at: q}
		m.low = len(px) > 1 && (j == 0 || px[j-1].y <= q.y) && (j == len(px)-1 || px[j+1].y <= q.y)
		if !k.HideLabel && !k.Label.Zero() {
			m.label = truncate(e.tx(k.Label), math.Min(c.r-c.l, mt.tipMax), mt.tick)
		}
		out = append(out, m)
	}
	return out
}

// markNodes draws the marks over the series, then their labels over the marks.
func markNodes(e *env, c *cart, marks []placedMark, lines [][]pt) []h.Item {
	out := make([]h.Item, 0, 2*len(marks))
	taken := append([]box(nil), c.taken...)
	for _, m := range marks {
		r := m.reach()
		taken = append(taken, box{m.at.x - r, m.at.y - r, m.at.x + r, m.at.y + r})
		g := []h.Item{chSeries.Sheet(), chPoint.Sheet(), seriesAttr(m.slot), at("data-mark", strconv.Itoa(m.Index)), at("transform", "translate("+num(m.at.x)+" "+num(m.at.y)+")")}
		if m.Tone != "" {
			g = append(g, at("data-tone", string(m.Tone)))
		}
		if m.Draw == nil {
			g = append(g, h.Path(chPointShape.Sheet(), at("d", markerStylePath(0, toneShape(m.Tone), 0, 0, mt.pointActive))))
		} else if n := m.Draw(e.ctx); n != nil {
			g = append(g, n)
		}
		out = append(out, h.G(g...))
	}
	for _, m := range marks {
		if m.label == "" {
			continue
		}
		for _, o := range marks {
			if o.at == m.at {
				m.clear = math.Max(m.clear, o.reach())
			}
		}
		b, ok := placeLabel(m, box{c.l, c.t, c.r, c.b}, taken, lines, e.rtl)
		if !ok {
			continue
		}
		taken = append(taken, b)
		text := []h.Item{chValTx.Sheet(), at("data-mark-label", strconv.Itoa(m.Index)), atf("x", (b.x0+b.x1)/2), atf("y", (b.y0+b.y1)/2), at("text-anchor", "middle"), at("dominant-baseline", "central")}
		if e.rtl {
			// A label that mixes words and figures reads in the page's order.
			text = append(text, at("direction", "rtl"))
		}
		out = append(out, h.Elem("text", append(text, h.T(m.label))...))
	}
	return out
}

// toneShape is the shape of a tone, so the tones differ without colour.
func toneShape(t Tone) MarkerShape {
	switch t {
	case ToneGood:
		return MarkerSquare
	case ToneWarning:
		return MarkerTriangle
	case ToneDanger:
		return MarkerDiamond
	}
	return MarkerCircle
}

// placeLabel finds room for a mark's label inside the plot: above or below the
// point, then beside it. A place that meets something taken is out; of the
// rest, the first one that the fewest lines run through wins.
func placeLabel(m placedMark, plot box, taken []box, lines [][]pt, rtl bool) (box, bool) {
	w, hgt := textW(m.label, mt.tick), mt.tick*1.2
	off := m.clear + mt.tight
	above, below := pt{m.at.x, m.at.y - off - hgt/2}, pt{m.at.x, m.at.y + off + hgt/2}
	after, before := pt{m.at.x + off + w/2, m.at.y}, pt{m.at.x - off - w/2, m.at.y}
	if m.low {
		above, below = below, above
	}
	if rtl {
		after, before = before, after
	}
	best, found, fewest := box{}, false, 0
	for i, p := range [4]pt{above, below, after, before} {
		if i < 2 {
			p.x = math.Max(math.Min(p.x, plot.x1-w/2), plot.x0+w/2)
		}
		b := box{p.x - w/2, p.y - hgt/2, p.x + w/2, p.y + hgt/2}
		if b.x0 < plot.x0-1e-6 || b.x1 > plot.x1+1e-6 || b.y0 < plot.y0 || b.y1 > plot.y1 {
			continue
		}
		free := true
		for _, t := range taken {
			free = free && !b.meets(t)
		}
		if !free {
			continue
		}
		n := 0
		for _, l := range lines {
			for j := 1; j < len(l); j++ {
				if b.crossed(l[j-1], l[j]) {
					n++
				}
			}
		}
		if !found || n < fewest {
			best, found, fewest = b, true, n
		}
	}
	return best, found
}

// flatten is the straight segments a curve runs along, near enough to keep a
// label off it.
func flatten(p []pt, c Curve) []pt {
	if c != CurveStep || len(p) == 0 {
		return p
	}
	out := make([]pt, 0, 3*len(p))
	out = append(out, p[0])
	for i := 1; i < len(p); i++ {
		mid := (p[i-1].x + p[i].x) / 2
		out = append(out, pt{mid, p[i-1].y}, pt{mid, p[i].y}, p[i])
	}
	return out
}

// marked adds the labels of a point's marks to its value.
func (e *env) marked(s Series, index int, value string) string {
	for _, k := range s.Marks {
		if k.Index == index && !k.Label.Zero() {
			value = e.msg("ch.marked", "value", value, "mark", e.tx(k.Label))
		}
	}
	return value
}

// describeMarks is a sentence for each labelled mark on a point that is not
// missing, up to describedMarks of them.
func (x *xyChart) describeMarks(e *env, data []Series, all [][]indexedPoint, fx, fy func(float64) string) string {
	out, n := "", 0
	for i, s := range data {
		for _, k := range s.Marks {
			if k.Label.Zero() {
				continue
			}
			for _, p := range all[i] {
				if p.index != k.Index {
					continue
				}
				if n++; n <= describedMarks {
					out += " " + e.msg("ch.mark", "mark", e.tx(k.Label), "point", e.say(fx(p.X), e.name(s.Name, i), fy(p.Y)))
				}
				break
			}
		}
	}
	if n > describedMarks {
		out += " " + e.msg("ch.mark.more")
	}
	return out
}

// describeRefs is a sentence for each annotation, so a threshold is not only a
// line in the drawing.
func (e *env) describeRefs(list []Annotation, fx, fy func(float64) string) string {
	out := ""
	for _, a := range list {
		if !finite(a.At) || !finite(a.To) {
			continue
		}
		f := fy
		if a.Axis == AxisX {
			f = fx
		}
		label := e.msg("ch.ref")
		if !a.Label.Zero() {
			label = e.tx(a.Label)
		}
		out += " "
		switch lo, hi := a.span(); {
		case a.Shade == ShadeBelow:
			out += e.msg("ch.ref.below", "label", label, "at", f(a.At))
		case a.Shade == ShadeAbove:
			out += e.msg("ch.ref.above", "label", label, "at", f(a.At))
		case hi > lo:
			out += e.msg("ch.ref.band", "label", label, "from", f(lo), "to", f(hi))
		default:
			out += e.msg("ch.ref.line", "label", label, "at", f(a.At))
		}
	}
	return out
}
