package charts

import (
	"math"

	"github.com/monstercameron/GoWebFrameWerks/h"
)

// cart draws the frame of a cartesian chart: grid, axes, tick labels and axis
// titles. The scales run left to right; fx mirrors them for right-to-left
// locales, so every x that is drawn goes through it.
type cart struct {
	e          *env
	l, t, r, b float64
	body       []h.Item
}

func newCart(e *env, h float64) *cart { return &cart{e: e, l: 0, t: 0, r: e.w, b: h} }

// fx mirrors an x position in a right-to-left locale.
func (c *cart) fx(x float64) float64 {
	if c.e.rtl {
		return c.l + c.r - x
	}
	return x
}

func (c *cart) add(i ...h.Item) { c.body = append(c.body, i...) }

// tickLen is the length of an axis tick mark.
func tickLen() float64 { return mt.tight }

// margins sets the plot box from the widest value label and the axis titles.
// The value axis sits at the start side of the reading direction.
func (c *cart) margins(yLabels []string, yTitle, xTitle string, h float64) {
	widest := 0.0
	for _, s := range yLabels {
		widest = math.Max(widest, textW(s, mt.tick))
	}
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
			c.add(h.Line(chGrid.Sheet(), atf("x1", c.l), atf("x2", c.r), atf("y1", y), atf("y2", y)))
		}
		c.add(h.Line(chAxis.Sheet(), atf("x1", axisX), atf("x2", axisX+dir*tickLen()), atf("y1", y), atf("y2", y)),
			txt(chTick.Sheet(), axisX+dir*(tickLen()+mt.tight), y, anchor, label(v)))
	}
	c.add(h.Line(chAxis.Sheet(), atf("x1", axisX), atf("x2", axisX), atf("y1", c.t), atf("y2", c.b)))
	if title != "" {
		tx := mt.label / 2
		if c.e.rtl {
			tx = c.e.w - mt.label/2
		}
		ty := (c.t + c.b) / 2
		c.add(h.Elem("text", chAxisTx.Sheet(), atf("x", tx), atf("y", ty), at("text-anchor", "middle"), at("dominant-baseline", "central"),
			at("transform", turn(-quarter, tx, ty)), h.T(title)))
	}
}

// baseline draws the horizontal axis line along the bottom.
func (c *cart) baseline() {
	c.add(h.Line(chAxis.Sheet(), atf("x1", c.l), atf("x2", c.r), atf("y1", c.b), atf("y2", c.b)))
}

// numberAxis draws the horizontal axis for numbers or times.
func (c *cart) numberAxis(ticks []float64, sx linear, label func(float64) string, title string, grid bool) {
	c.baseline()
	last := math.Inf(-1)
	for _, v := range ticks {
		x := c.fx(sx.at(v))
		if grid {
			c.add(h.Line(chGrid.Sheet(), atf("x1", x), atf("x2", x), atf("y1", c.t), atf("y2", c.b)))
		}
		c.add(h.Line(chAxis.Sheet(), atf("x1", x), atf("x2", x), atf("y1", c.b), atf("y2", c.b+tickLen())))
		s := label(v)
		w := textW(s, mt.tick)
		if math.Abs(x-last) < w+mt.gap {
			continue // two labels would touch: keep the first
		}
		last = x
		c.add(txt(chTick.Sheet(), x, c.b+tickLen()+mt.gap+mt.tick/2, "middle", s))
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
		c.add(h.Line(chAxis.Sheet(), atf("x1", x), atf("x2", x), atf("y1", c.b), atf("y2", c.b+tickLen())))
		if i%stride != 0 {
			continue
		}
		c.add(txt(chTick.Sheet(), x, c.b+tickLen()+mt.gap+mt.tick/2, "middle", truncate(s, b.step()*float64(stride), mt.tick)))
	}
	c.xTitle(title)
}

func (c *cart) xTitle(title string) {
	if title != "" {
		c.add(txt(chAxisTx.Sheet(), (c.l+c.r)/2, c.e.height()-mt.label/2, "middle", title))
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
		c.add(h.Line(chAxis.Sheet(), atf("x1", axisX), atf("x2", axisX+dir*tickLen()), atf("y1", y), atf("y2", y)),
			txt(chTick.Sheet(), axisX+dir*(tickLen()+mt.tight), y, anchor, truncate(s, math.Abs(axisX-c.sideEdge()), mt.tick)))
	}
	c.add(h.Line(chAxis.Sheet(), atf("x1", axisX), atf("x2", axisX), atf("y1", c.t), atf("y2", c.b)))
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

// annotations draws reference lines and bands. scaleX and scaleY map data to
// px; either may be nil when the chart has no such axis.
func (c *cart) annotations(list []Annotation, sx, sy *linear, e *env) {
	for _, a := range list {
		if !finite(a.At) || !finite(a.To) {
			continue
		}
		label := ""
		if !a.Label.Zero() {
			label = e.tx(a.Label)
		}
		switch {
		case a.Axis == AxisY && sy != nil:
			y := sy.at(a.At)
			if a.To > a.At {
				y2 := sy.at(a.To)
				top, bot := math.Min(y, y2), math.Max(y, y2)
				c.body = append([]h.Item{h.SVGRect(chBand.Sheet(), atf("x", c.l), atf("y", math.Max(top, c.t)), atf("width", c.r-c.l), atf("height", math.Max(math.Min(bot, c.b)-math.Max(top, c.t), 0)))}, c.body...)
				y = top
			} else {
				c.add(h.Line(chRef.Sheet(), atf("x1", c.l), atf("x2", c.r), atf("y1", y), atf("y2", y)))
			}
			c.refLabel(label, y)
		case a.Axis == AxisX && sx != nil:
			x := c.fx(sx.at(a.At))
			if a.To > a.At {
				x2 := c.fx(sx.at(a.To))
				left, right := math.Min(x, x2), math.Max(x, x2)
				c.body = append([]h.Item{h.SVGRect(chBand.Sheet(), atf("x", math.Max(left, c.l)), atf("y", c.t), atf("width", math.Max(math.Min(right, c.r)-math.Max(left, c.l), 0)), atf("height", c.b-c.t))}, c.body...)
				x = left
			} else {
				c.add(h.Line(chRef.Sheet(), atf("x1", x), atf("x2", x), atf("y1", c.t), atf("y2", c.b)))
			}
			if label != "" {
				c.add(txt(chRefTx.Sheet(), x+mt.tight, c.t+mt.tick/2+mt.tight, "start", label))
			}
		}
	}
}

// refLabel puts a reference label just above its line, at the end of the plot.
func (c *cart) refLabel(label string, y float64) {
	if label == "" {
		return
	}
	if c.e.rtl {
		c.add(txt(chRefTx.Sheet(), c.l+mt.tight, y-mt.tick/2-mt.tight, "start", label))
		return
	}
	c.add(txt(chRefTx.Sheet(), c.r-mt.tight, y-mt.tick/2-mt.tight, "end", label))
}

// emptyNote is the message drawn when there is nothing to plot.
func (c *cart) emptyNote(w, hgt float64, msg string) {
	c.body = append(c.body, txt(chEmpty.Sheet(), w/2, hgt/2, "middle", msg))
}
