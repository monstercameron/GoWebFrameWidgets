package charts

import (
	"math"

	"github.com/monstercameron/GoWebFrameWerks/css"
)

// cart draws the frame of a cartesian chart: grid, axes, tick labels and axis
// titles. The scales run left to right; fx mirrors them for right-to-left
// locales, so every x that is drawn goes through it.
type cart struct {
	e          *env
	l, t, r, b float64
	body       []*mark
	taken      []box // the reference labels, which mark labels keep clear of
}

func newCart(e *env, h float64) *cart { return &cart{e: e, l: 0, t: 0, r: e.w, b: h} }

// fx mirrors an x position in a right-to-left locale.
func (c *cart) fx(x float64) float64 {
	if c.e.rtl {
		return c.l + c.r - x
	}
	return x
}

func (c *cart) add(i ...*mark) { c.body = append(c.body, i...) }

// tickLen is the length of an axis tick mark.
func tickLen() float64 { return mt.tight }

// widestLabel is the room that the widest of some axis labels takes in any font. The
// labels end at the axis, so one that needs more is cut off by the edge of the chart.
func widestLabel(labels []string) float64 {
	widest := 0.0
	for _, s := range labels {
		widest = math.Max(widest, textMax(s, mt.tick))
	}
	return widest
}

// margins sets the plot box from the widest value label and the axis titles.
// The value axis sits at the start side of the reading direction.
func (c *cart) margins(yLabels []string, yTitle, xTitle string, h float64) {
	c.marginsFor(widestLabel(yLabels), yTitle, xTitle, h)
}

// marginsFor is margins with labels of a known width.
func (c *cart) marginsFor(widest float64, yTitle, xTitle string, h float64) {
	side := widest + tickLen() + mt.gap
	if yTitle != "" {
		side += mt.label + mt.gap
	}
	other := mt.pad
	bottom := tickLen() + mt.gap + mt.tick + mt.tight
	if xTitle != "" {
		bottom += mt.label + mt.gap
	}
	c.t = mt.pad / 2
	c.b = h - bottom
	if c.e.rtl {
		c.l, c.r = other, c.e.w-side
	} else {
		c.l, c.r = side, c.e.w-other
	}
	if c.r-c.l < mt.pad*2 {
		c.l, c.r = mt.pad, c.e.w-mt.pad
	}
}

// valueAxis draws the vertical axis: a gridline and label at every tick.
func (c *cart) valueAxis(ticks []float64, sy linear, label func(float64) string, title string, grid bool) {
	axisX, anchor, dir := c.l, "end", -1.0
	if c.e.rtl {
		axisX, anchor, dir = c.r, "start", 1.0
	}
	for _, v := range ticks {
		y := sy.at(v)
		if grid {
			c.add(mLine(st(chGrid.Sheet()), atf("x1", c.l), atf("x2", c.r), atf("y1", y), atf("y2", y)))
		}
		c.add(mLine(st(chAxis.Sheet()), atf("x1", axisX), atf("x2", axisX+dir*tickLen()), atf("y1", y), atf("y2", y)),
			txt(st(chTick.Sheet()), axisX+dir*(tickLen()+mt.tight), y, anchor, label(v)))
	}
	c.add(mLine(st(chAxis.Sheet()), atf("x1", axisX), atf("x2", axisX), atf("y1", c.t), atf("y2", c.b)))
	if title != "" {
		tx := mt.label / 2
		if c.e.rtl {
			tx = c.e.w - mt.label/2
		}
		ty := (c.t + c.b) / 2
		c.add(el("text", st(chAxisTx.Sheet()), atf("x", tx), atf("y", ty), at("text-anchor", "middle"), at("dominant-baseline", "central"),
			at("transform", turn(-quarter, tx, ty)), markText(title)))
	}
}

// baseline draws the horizontal axis line along the bottom.
func (c *cart) baseline() {
	c.add(mLine(st(chAxis.Sheet()), atf("x1", c.l), atf("x2", c.r), atf("y1", c.b), atf("y2", c.b)))
}

// numberAxis draws the horizontal axis for numbers or times.
func (c *cart) numberAxis(ticks []float64, sx linear, label func(float64) string, title string, grid bool) {
	c.baseline()
	last := math.Inf(-1)
	for _, v := range ticks {
		x := c.fx(sx.at(v))
		if grid {
			c.add(mLine(st(chGrid.Sheet()), atf("x1", x), atf("x2", x), atf("y1", c.t), atf("y2", c.b)))
		}
		c.add(mLine(st(chAxis.Sheet()), atf("x1", x), atf("x2", x), atf("y1", c.b), atf("y2", c.b+tickLen())))
		s := label(v)
		w := textW(s, mt.tick)
		if math.Abs(x-last) < w+mt.gap {
			continue // two labels would touch: keep the first
		}
		last = x
		c.add(txt(st(chTick.Sheet()), x, c.b+tickLen()+mt.gap+mt.tick/2, "middle", s))
	}
	c.xTitle(title)
}

// bandAxis draws the category axis along the bottom, skipping labels that
// would touch.
func (c *cart) bandAxis(labels []string, b band, title string) {
	c.baseline()
	widest := 0.0
	for _, s := range labels {
		widest = math.Max(widest, textW(s, mt.tick))
	}
	stride := 1
	if step := b.step(); step > 0 {
		stride = max(1, int(math.Ceil((widest+mt.gap)/step)))
	}
	for i, s := range labels {
		x := c.fx(b.center(i))
		c.add(mLine(st(chAxis.Sheet()), atf("x1", x), atf("x2", x), atf("y1", c.b), atf("y2", c.b+tickLen())))
		if i%stride != 0 {
			continue
		}
		c.add(txt(st(chTick.Sheet()), x, c.b+tickLen()+mt.gap+mt.tick/2, "middle", truncate(s, b.step()*float64(stride), mt.tick)))
	}
	c.xTitle(title)
}

func (c *cart) xTitle(title string) {
	if title != "" {
		c.add(txt(st(chAxisTx.Sheet()), (c.l+c.r)/2, c.e.height()-mt.label/2, "middle", title))
	}
}

// rowAxis draws the category axis down the left (or right) side, for
// horizontal bars.
func (c *cart) rowAxis(labels []string, b band) {
	axisX, anchor, dir := c.l, "end", -1.0
	if c.e.rtl {
		axisX, anchor, dir = c.r, "start", 1.0
	}
	for i, s := range labels {
		y := b.center(i)
		c.add(mLine(st(chAxis.Sheet()), atf("x1", axisX), atf("x2", axisX+dir*tickLen()), atf("y1", y), atf("y2", y)),
			txt(st(chTick.Sheet()), axisX+dir*(tickLen()+mt.tight), y, anchor, truncate(s, math.Abs(axisX-c.sideEdge()), mt.tick)))
	}
	c.add(mLine(st(chAxis.Sheet()), atf("x1", axisX), atf("x2", axisX), atf("y1", c.t), atf("y2", c.b)))
}

// sideEdge is the outer edge of the label margin.
func (c *cart) sideEdge() float64 {
	if c.e.rtl {
		return c.e.w
	}
	return 0
}

// bottomAxis draws the value axis along the bottom (horizontal bars).
func (c *cart) bottomAxis(ticks []float64, sx linear, label func(float64) string, title string) {
	c.numberAxis(ticks, sx, label, title, true)
}

// annotations draws reference lines, bands and thresholds. sx and sy map data to
// px; either may be nil when the chart has no such axis. What lies outside the
// plot is not drawn. It returns the labels, for the caller to add at once or
// over the data.
func (c *cart) annotations(list []Annotation, sx, sy *linear, e *env) []*mark {
	var labels []*mark
	const slack = 0.5 // rounding must not drop a line on the plot's edge
	for _, a := range list {
		if !finite(a.At) || !finite(a.To) {
			continue
		}
		label := ""
		if !a.Label.Zero() {
			label = e.tx(a.Label)
		}
		tone := func(style css.Sheet, p ...part) []part {
			if a.Tone != "" {
				p = append(p, at("data-tone", string(a.Tone)))
			}
			return append([]part{st(style)}, p...)
		}
		lo, hi := a.span()
		switch {
		case a.Axis == AxisY && sy != nil:
			y, y2 := sy.at(lo), sy.at(hi)
			line := lo == hi && y >= c.t-slack && y <= c.b+slack
			switch a.Shade {
			case ShadeBelow:
				y2 = c.b
			case ShadeAbove:
				y2 = c.t
			}
			top, bot := math.Max(math.Min(y, y2), c.t), math.Min(math.Max(y, y2), c.b)
			if bot > top {
				c.body = append([]*mark{mRect(tone(chBand.Sheet(), atf("x", c.l), atf("y", top), atf("width", c.r-c.l), atf("height", bot-top))...)}, c.body...)
			}
			if line {
				c.add(mLine(tone(chRef.Sheet(), atf("x1", c.l), atf("x2", c.r), atf("y1", y), atf("y2", y))...))
				labels = append(labels, c.refLabel(label, y)...)
			} else if bot > top {
				labels = append(labels, c.refLabel(label, top)...)
			}
		case a.Axis == AxisX && sx != nil:
			x, x2 := c.fx(sx.at(lo)), c.fx(sx.at(hi))
			line := lo == hi && x >= c.l-slack && x <= c.r+slack
			switch a.Shade {
			case ShadeBelow:
				x2 = c.fx(c.l)
			case ShadeAbove:
				x2 = c.fx(c.r)
			}
			left, right := math.Max(math.Min(x, x2), c.l), math.Min(math.Max(x, x2), c.r)
			if right > left {
				c.body = append([]*mark{mRect(tone(chBand.Sheet(), atf("x", left), atf("y", c.t), atf("width", right-left), atf("height", c.b-c.t))...)}, c.body...)
			}
			if line {
				c.add(mLine(tone(chRef.Sheet(), atf("x1", x), atf("x2", x), atf("y1", c.t), atf("y2", c.b))...))
				labels = append(labels, c.refLabelX(label, x)...)
			} else if right > left {
				labels = append(labels, c.refLabelX(label, left)...)
			}
		}
	}
	return labels
}

// refLabel puts a reference label just above its line, at the end of the plot,
// or below the line where the plot has no room above it.
func (c *cart) refLabel(label string, y float64) []*mark {
	if label == "" {
		return nil
	}
	y -= mt.tick/2 + mt.tight
	if y-mt.tick/2 < 0 {
		y += mt.tick + 2*mt.tight
	}
	w := textMax(label, mt.tick)
	x, anchor, left := c.r-mt.tight, "end", c.r-mt.tight-w
	if c.e.rtl {
		x, anchor, left = c.l+mt.tight, "start", c.l+mt.tight
	}
	return c.refText(label, x, y, anchor, left, w)
}

// refLabelX puts a reference label at the top of its line, on the other side of
// the line where it would run out of the chart.
func (c *cart) refLabelX(label string, x float64) []*mark {
	if label == "" {
		return nil
	}
	w := textMax(label, mt.tick)
	anchor, left := "start", x+mt.tight
	x += mt.tight
	if left+w > c.e.w && left-2*mt.tight-w >= 0 {
		anchor, x = "end", x-2*mt.tight
		left = x - w
	}
	return c.refText(label, x, c.t+mt.tick/2+mt.tight, anchor, left, w)
}

func (c *cart) refText(label string, x, y float64, anchor string, left, w float64) []*mark {
	c.taken = append(c.taken, box{left, y - mt.tick*lineBox/2, left + w, y + mt.tick*lineBox/2})
	return []*mark{txt(st(chRefTx.Sheet()), x, y, anchor, label)}
}

// emptyNote is the message drawn when there is nothing to plot.
func (c *cart) emptyNote(w, hgt float64, msg string) {
	c.body = append(c.body, txt(st(chEmpty.Sheet()), w/2, hgt/2, "middle", msg))
}
