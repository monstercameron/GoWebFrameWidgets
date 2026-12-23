package charts

import (
	"context"
	"math"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/i18n"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/web/intl"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// metrics are the lengths and ratios the geometry needs, read once from the
// tokens. SVG geometry is numbers, so the Go side reads the same tables the CSS
// is generated from. They hold for the browser's default text size. Where the reader
// has set another one, the chart is laid out in units of that many px (frame.unit) and
// its viewBox scales the drawing, so the text and the room for it grow together.
type metrics struct {
	tick, label, big       float64 // font sizes in px
	glyph                  float64 // average glyph width as a fraction of the font size
	tickX, tickY           float64 // px per tick on each axis
	point, pointActive     float64
	pad, gap, tight, tipPd float64
	barGap, donut          float64
	donutThin, donutThick  float64
	heatLow                float64
	arc, tipMax            float64
	hatch                  float64
	sparkH, sparkW, widthD float64
	sparkHeights           map[kit.Size]float64
	widthMin               float64
	height                 map[kit.Size]float64
}

var mt = metrics{
	tick: ds.Pixels("--fw-text-xs"), label: ds.Pixels("--fw-text-sm"), big: ds.Pixels("--fw-text-2xl"),
	glyph: ds.Number("--fw-chart-glyph"), tickX: ds.Pixels("--fw-chart-tick-x"), tickY: ds.Pixels("--fw-chart-tick-y"),
	point: ds.Pixels("--fw-chart-point"), pointActive: ds.Pixels("--fw-chart-point-active"),
	pad: ds.Pixels("--fw-space-md"), gap: ds.Pixels("--fw-space-xs"), tight: ds.Pixels("--fw-space-2xs"), tipPd: ds.Pixels("--fw-chart-tip-pad"),
	barGap: ds.Number("--fw-chart-bar-gap"), donut: ds.Number("--fw-chart-donut"), donutThin: ds.Number("--fw-chart-donut-thin"), donutThick: ds.Number("--fw-chart-donut-thick"), heatLow: ds.Number("--fw-chart-heat-low"),
	arc: ds.Pixels("--fw-chart-arc-width"), tipMax: ds.Pixels("--fw-chart-tip-width"), hatch: ds.Pixels("--fw-chart-hatch-size"),
	sparkH: ds.Pixels("--fw-chart-spark"), sparkW: ds.Pixels("--fw-chart-spark-width"), widthD: ds.Pixels("--fw-chart-width"),
	sparkHeights: map[kit.Size]float64{kit.SizeSm: ds.Pixels("--fw-chart-spark-sm"), kit.SizeMd: ds.Pixels("--fw-chart-spark"), kit.SizeLg: ds.Pixels("--fw-chart-spark-lg")},
	widthMin:     ds.Pixels("--fw-chart-width-min"),
	height: map[kit.Size]float64{
		kit.SizeSm: ds.Pixels("--fw-chart-height-sm"),
		kit.SizeMd: ds.Pixels("--fw-chart-height-md"),
		kit.SizeLg: ds.Pixels("--fw-chart-height-lg"),
	},
}

// textW estimates the width of s in px at a font size: the average of the stock
// font, for layout with some slack. A fallback font can be a third wider; use
// textMax where text must not reach something else.
func textW(s string, font float64) float64 {
	return float64(utf8.RuneCountInString(s)) * font * mt.glyph
}

// textMax is the room s can take in px at a font size, in the widest fonts a page
// is likely to fall back to. The server and the browser must place text alike, and
// neither knows the font, so what must not overlap keeps this much clear.
func textMax(s string, font float64) float64 {
	w := 0.0
	for _, r := range s {
		w += runeMax(r)
	}
	return w * font
}

// runeMax is the advance of r in ems, from the bold DejaVu Sans, which is about as
// wide as Verdana. Scripts outside Latin have a rounded average, and East Asian
// letters fill the em.
func runeMax(r rune) float64 {
	switch {
	case r >= 0x1F000:
		return 1.4 // emoji
	case r >= 0x1100 && r < 0x1200, r >= 0x2E80:
		return 1
	case r >= 0x250:
		return 0.85
	case r >= 0xC0 && r < 0xDF:
		return 0.85
	}
	switch r {
	case 'W', 'm', 'M', '%', '@', '\u00BC', '\u00BD', '\u00BE', '\u00C6', '\u00E6', '\u00A9', '\u00AE':
		return 1.11
	case 'w', '&':
		return 0.95
	case 'D', 'G', 'H', 'N', 'O', 'Q', 'U', '#', '+', '<', '=', '>', '^', '~', '\u00B1', '\u00D7', '\u00F7':
		return 0.85
	case 'A', 'B', 'C', 'K', 'P', 'R', 'S', 'V', 'X', 'Y', 'Z':
		return 0.8
	case ' ', 'i', 'j', 'l', 'I', 'J', ',', '.', '/', ':', ';', '|', '\u00A0', '\u00B7':
		return 0.4
	case '!', '(', ')', '[', ']', '-', '\'', 'f', 'r', 't':
		return 0.5
	}
	if r < 0x20 || r >= 0x100 {
		return 0.85
	}
	return 0.75
}

// fit shortens s with an ellipsis until it stays within px in any font.
func fit(s string, px, font float64) string {
	if textMax(s, font) <= px {
		return s
	}
	left := px/font - runeMax('\u2026')
	for i, r := range s {
		if left -= runeMax(r); left < 0 {
			if i == 0 {
				return ""
			}
			return strings.TrimSpace(s[:i]) + "\u2026"
		}
	}
	return s
}

// env is what a chart builds from: the width it was measured at in units, which series
// are hidden, the locale and the reactive tracker, so everything the build
// reads is a dependency of the model.
type env struct {
	ctx      context.Context
	t        *rx.Track
	w        float64
	size     kit.Size
	hidden   []bool
	selected []string
	locale   string
	id       string // the figure id, which the hatch patterns live under
	rtl      bool
	slots    *slotter // the chart's palette slots, shared by every build
	texts    *texts   // the numbers and dates of this chart in words, shared by every build
}

// texts keeps formatted values. The browser formats them outside Go, which costs
// more than everything else a build does, and most of a chart's values are the
// same in the next build.
type texts struct {
	locale string
	known  map[textKey]string
}

type textKey struct {
	kind  byte
	value float64
}

// maxTexts bounds what a chart that is fed for hours keeps.
const maxTexts = 1 << 12

func (c *texts) get(locale string, k textKey, format func() string) string {
	if c == nil {
		return format()
	}
	if s, ok := c.known[k]; ok && c.locale == locale {
		return s
	}
	if c.known == nil || c.locale != locale || len(c.known) >= maxTexts {
		c.locale, c.known = locale, make(map[textKey]string)
	}
	s := format()
	c.known[k] = s
	return s
}

// seriesSlots gives the series of this build their palette slots. Every view
// of the build reads the result, so the marks, hatches and legend agree.
func (e *env) seriesSlots(keys []string, pins []int) []int {
	if e.slots == nil {
		e.slots = new(slotter)
	}
	return e.slots.assign(keys, pins)
}

func (e *env) hiddenAt(i int) bool { return i < len(e.hidden) && e.hidden[i] }

func (e *env) selectedKey(key string) bool {
	return key != "" && slices.Contains(e.selected, key)
}

// tx resolves a text for the active locale and tracks it.
func (e *env) tx(t kit.Text) string { return t.Getter(e.ctx)(e.t) }

// msg resolves a catalogue message with named arguments.
func (e *env) msg(key string, kv ...string) string {
	args := make([]i18n.Arg, 0, len(kv)/2)
	for i := 0; i+1 < len(kv); i += 2 {
		args = append(args, i18n.Str(kv[i], kv[i+1]))
	}
	return kit.Msg(key, args...).Getter(e.ctx)(e.t)
}

// name is a series' name, or "Series n" when it has none.
func (e *env) name(t kit.Text, i int) string {
	if t.Zero() {
		return e.msg("ch.series", "n", strconv.Itoa(i+1))
	}
	return e.tx(t)
}

// number formats v with at most dec fraction digits for the locale.
func (e *env) number(v float64, dec int) string {
	if dec < 0 {
		dec = 0
	}
	p := math.Pow(10, float64(dec))
	v = math.Round(v*p) / p
	if v == 0 {
		v = 0 // no negative zero
	}
	// Use only the digits the value needs, so 12.5 is not shown as 12.50. The
	// fixed digit count also keeps the native and browser formatters in step.
	need := 0
	for ; need < dec; need++ {
		q := math.Pow(10, float64(need))
		if math.Abs(math.Round(v*q)/q-v) < 1e-9 {
			break
		}
	}
	return e.texts.get(e.locale, textKey{'0' + byte(need), v}, func() string {
		return intl.FormatNumber(e.locale, v, intl.NumberOptions{MinimumFractionDigits: need, MaximumFractionDigits: need})
	})
}

// value formats a data value for a tooltip or table: up to two decimals.
func (e *env) value(v float64) string { return e.number(v, 2) }

// percent formats a fraction as a percentage.
func (e *env) percent(f float64) string {
	tenths := math.Round(f * 1000)
	need := 1
	if math.Mod(tenths, 10) == 0 {
		need = 0
	}
	return e.texts.get(e.locale, textKey{'%', tenths}, func() string {
		return intl.FormatNumber(e.locale, tenths/1000, intl.NumberOptions{Style: "percent", MinimumFractionDigits: need, MaximumFractionDigits: need})
	})
}

// tickFormatter returns the default axis label format for ticks step apart.
func (e *env) tickFormatter(step float64) func(float64) string {
	dec := decimals(step)
	return func(v float64) string { return e.number(v, dec) }
}

// timeLabel formats a time tick: the clock for short steps, the date for longer ones.
func (e *env) timeLabel(v, step float64) string {
	t := time0(v)
	opts := intl.DateTimeOptions{TimeZone: "UTC"}
	switch {
	case step < day:
		opts.TimeStyle = "short"
	case step >= 28*day:
		opts.DateStyle = "medium"
	default:
		opts.DateStyle = "short"
	}
	return intl.FormatDateTime(e.locale, t, opts)
}

// timeFull formats a time for tooltips, announcements and the table: the date
// alone when dateOnly, otherwise to the minute.
func (e *env) timeFull(dateOnly bool) func(float64) string {
	opts, kind := intl.DateTimeOptions{DateStyle: "medium", TimeStyle: "short", TimeZone: "UTC"}, byte('t')
	if dateOnly {
		opts.TimeStyle, kind = "", 'd'
	}
	return func(v float64) string {
		return e.texts.get(e.locale, textKey{kind, v}, func() string { return intl.FormatDateTime(e.locale, time0(v), opts) })
	}
}

// fullX is the format of x in tooltips, announcements and the table. The
// caller's FormatXFull wins, then FormatX, which then serves the axis too;
// with neither, a time shows the date alone when every x is at midnight UTC.
func (e *env) fullX(full, axis func(float64) string, timed bool, xs []float64) func(float64) string {
	switch {
	case full != nil:
		return full
	case axis != nil:
		return axis
	case timed:
		return e.timeFull(len(xs) > 0 && !slices.ContainsFunc(xs, func(v float64) bool { return int64(v)%int64(day) != 0 }))
	}
	return e.value
}

// height is the plot height: the size's token, shrunk on narrow containers so a
// phone does not get a tall, thin chart.
func (e *env) height() float64 {
	base := mt.height[e.size]
	if base == 0 {
		base = mt.height[kit.SizeMd]
	}
	return math.Min(base, math.Max(e.w*0.75, base*0.6))
}

// say is what the screen reader announces for a value.
func (e *env) say(head, name, value string) string {
	switch {
	case head != "" && name != "":
		return e.msg("ch.point", "label", head, "name", name, "value", value)
	case head != "":
		return e.msg("ch.value", "name", head, "value", value)
	}
	return e.msg("ch.value", "name", name, "value", value)
}

// ---- svg helpers ---------------------------------------------------------------

// hnum is a numeric attribute of an element that the framework renders.
func hnum(k string, v float64) h.Item { return h.Attr(k, num(v)) }

func seriesIdentity(key, name string, i int) string {
	if key != "" {
		return key
	}
	return name + "\x00" + strconv.Itoa(i)
}

// truncate shortens s to about px wide with an ellipsis.
func truncate(s string, px, font float64) string {
	if textW(s, font) <= px {
		return s
	}
	keep := int(px/(font*mt.glyph)) - 1
	if keep < 1 {
		return ""
	}
	r := []rune(s)
	if keep >= len(r) {
		return s
	}
	return strings.TrimSpace(string(r[:keep])) + "\u2026"
}

// finite reports whether v can be drawn.
func finite(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }
