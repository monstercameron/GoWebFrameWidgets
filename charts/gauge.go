package charts

import (
	"context"
	"math"
	"strconv"

	"github.com/monstercameron/GoWebFrameWerks/anim"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/i18n"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// GaugeOpts parameterises Gauge.
type GaugeOpts struct {
	kit.Common
	Title            kit.Text
	Value            rx.Getter[float64]
	Style            GaugeStyle // GaugeDial (default, the site's instrument), GaugeArc or GaugeRing
	DialScale        DialScale
	DialReadout      DialReadout
	Revolution       float64  // dial: the value one turn of the needle covers; zero is 100
	Digits           int      // dial: digits in the readout; zero is 3
	Engraving        kit.Text // dial: the engraving under the counter, such as a product name
	Min, Max         float64  // arc: the scale; a Max of zero is 100
	Unit             kit.Text // arc: shown beside the value
	Bands            []Band   // arc: coloured zones with their names
	Still            bool     // jump to each reading instead of settling like a needle
	DataToggle       bool
	FormatValue      func(float64) string
	RingDiameter     GaugeDimension // GaugeRing diameter; zero uses the 200-unit default
	RingThickness    GaugeDimension // GaugeRing stroke thickness; zero uses the 16-unit default
	Sublabel         kit.Text
	Unavailable      bool     // GaugeRing: show an unavailable reading and omit aria-valuenow
	UnavailableLabel kit.Text // GaugeRing: replacement for the localized unavailable label
}

// needleSpring is tuned like a damped instrument movement: a visible settle
// (about 6% overshoot) without ringing. It is the spring of the site's dial.
var needleSpring = anim.SpringConfig{Stiffness: 110, Damping: 14, Mass: 1, Precision: 0.01}

// ring is one circle of the dial face, in the 400 by 400 viewBox of the site's
// dial: its attributes in the order the site writes them.
type ring struct {
	cx, cy, r float64
	fill      string
	stroke    string
	width     float64
	dash      string  // "on,off" for the tick rings
	turn      float64 // degrees the ring is rotated about its centre
}

// dialFace is the static face of the dial, copied from the GoWebFrameWerks site:
// the case and bezel, then the three tick rings (100 minor, 20 mid and 10 major
// graduations, rotated so zero sits at twelve), the counter dial and its ticks.
var dialFace = []ring{
	{200, 200, 194, "var(--fw-dial-face)", "var(--fw-fg)", 4, "", 0},
	{200, 200, 182, "none", "var(--fw-steel)", 1, "", 0},
	{200, 200, 164, "none", "var(--fw-border-strong)", 14, "1.1,9.2044", -90.192},
	{200, 200, 161, "none", "var(--fw-fg)", 20, "1.6,48.9796", -90.285},
	{200, 200, 158, "none", "var(--fw-fg)", 26, "3,96.274", -90.544},
	{200, 132, 30, "var(--fw-bg)", "var(--fw-border-strong)", 1, "", 0},
	{200, 132, 25, "none", "var(--fw-fg)", 6, "1,14.708", -91.146},
}

func f2(v float64) string { return strconv.FormatFloat(v, 'f', 2, 64) }
func fg(v float64) string { return strconv.FormatFloat(v, 'f', -1, 64) }

func (r ring) node() h.Node {
	items := []h.Item{at("cx", fg(r.cx)), at("cy", fg(r.cy)), at("r", fg(r.r)), at("fill", r.fill), at("stroke", r.stroke), at("stroke-width", fg(r.width))}
	if r.dash != "" {
		items = append(items, at("stroke-dasharray", r.dash), at("transform", "rotate("+fg(r.turn)+","+fg(r.cx)+","+fg(r.cy)+")"))
	}
	return h.Circle(items...)
}

// Gauge renders a value on an instrument. The default is the dial of the
// GoWebFrameWerks site; GaugeArc is a flat arc with named bands.
func Gauge(ctx context.Context, o GaugeOpts) h.Node {
	if ds.Dev {
		warn("Gauge", o.Common, o.problems())
	}
	value := o.Value
	if value == nil {
		value = rx.Const(0.0)
	}
	target := func(t *rx.Track) float64 {
		if v := value(t); finite(v) {
			return v
		}
		return 0
	}
	var needle rx.Getter[float64] = target
	if !o.Still && o.Motion.Preset != kit.MotionNone {
		spring := needleSpring
		// Changing natural frequency while preserving damping ratio keeps
		// the needle's overshoot consistent at each configured speed.
		speed := 1.0
		switch o.Motion.Speed {
		case kit.MotionFast:
			speed = float64(ds.Duration("--fw-duration-base")) / float64(ds.Duration("--fw-duration-fast"))
		case kit.MotionSlow:
			speed = float64(ds.Duration("--fw-duration-base")) / float64(ds.Duration("--fw-duration-slow"))
		}
		spring.Stiffness *= speed * speed
		spring.Damping *= speed
		needle = anim.NewSpringSignal(ctx, spring, target).Get
	}
	id := o.ElementID(ctx, "gauge")
	var plot h.Node
	var reading rx.Getter[string]
	if o.Style == GaugeArc {
		plot, reading = o.arc(ctx, id, needle, target)
	} else if o.Style == GaugeRing {
		plot, reading = o.ring(ctx, needle, target)
	} else {
		plot, reading = o.dial(ctx, id, needle, target)
	}
	bound := chGaugeBound.Sheet()
	if o.Style == GaugeArc {
		bound = chArcBound.Sheet()
	}
	items := []h.Item{chFigure.Sheet(), bound, h.ID(id), o.SizeAttr(), h.Attr("data-chart", "gauge"), h.Attr("data-gauge-style", strconv.Itoa(int(o.Style)))}
	if !o.AriaLabel.Zero() {
		items = append(items, o.AriaLabel.Attr(ctx, "aria-label"))
	} else if !o.Title.Zero() {
		items = append(items, h.Aria("labelledby", id+"-title"))
	} else {
		items = append(items, kit.Msg("ch.untitled").Attr(ctx, "aria-label"))
	}
	if !o.Description.Zero() {
		items = append(items, h.Aria("describedby", id+"-desc"))
		items = append(items, h.Div(chCaption.Sheet(), h.P(chDesc.Sheet(), h.ID(id+"-desc"), o.Description.Node(ctx))))
	}
	if !o.Title.Zero() {
		items = append(items, h.P(chTitle.Sheet(), h.ID(id+"-title"), o.Title.Node(ctx)))
	}
	items = append(items, h.Div(chPlot.Sheet(), plot), gaugeTable(ctx, id, o, reading))
	items = append(items, o.MotionItems()...)
	items = append(items, o.Attrs...)
	return o.Themed(h.Figure(items...), true)
}

// text formats a reading for the active locale, tracking it.
func (o GaugeOpts) text(ctx context.Context) func(t *rx.Track, v float64) string {
	loc := i18n.Locale(ctx)
	return func(t *rx.Track, v float64) string {
		if o.FormatValue != nil {
			return o.FormatValue(v)
		}
		return (&env{locale: loc(t)}).number(v, 1)
	}
}

// gaugeTable is the always-present table: the reading and its scale.
func gaugeTable(ctx context.Context, id string, o GaugeOpts, reading rx.Getter[string]) h.Node {
	open := rx.New(false)
	table := h.Div(chTableWrap.Sheet(), h.ID(id+"-table"), h.BindAttr("data-open", func(t *rx.Track) string { return strconv.FormatBool(open.Get(t)) }),
		h.Table(chTable.Sheet(), h.Caption(chCap.Sheet(), kit.Msg("ch.data").Node(ctx)),
			h.Thead(h.Tr(h.Th(chTh.Sheet(), at("scope", "col"), kit.Msg("ch.kind.gauge").Node(ctx)), h.Th(chTh.Sheet(), at("scope", "col"), kit.Msg("ch.value.col").Node(ctx)))),
			h.Tbody(h.Tr(h.Th(chTd.Sheet(), at("scope", "row"), o.Title.Node(ctx)), h.Td(chTd.Sheet(), h.Text(reading))))))
	if !o.DataToggle {
		return table
	}
	return h.Fragment(tableSwitch(ctx, id, o.Disabled, open), table)
}

// dial draws the site's dial indicator: a 0 to Revolution scale whose red needle
// turns once per Revolution, a counter for the revolutions, and a readout.
func (o GaugeOpts) dial(ctx context.Context, id string, needle, target rx.Getter[float64]) (h.Node, rx.Getter[string]) {
	rev := o.Revolution
	if rev <= 0 || !finite(rev) {
		rev = 100
	}
	digits := o.Digits
	if digits <= 0 || digits > 9 {
		digits = 3
	}
	turns := func(t *rx.Track) float64 { return needle(t) / rev }
	readout := func(t *rx.Track) string {
		if o.DialReadout == DialReadoutFormatted {
			s := o.text(ctx)(t, target(t))
			if !o.Unit.Zero() {
				s += " " + o.Unit.Getter(ctx)(t)
			}
			return s
		}
		v := strconv.Itoa(int(math.Max(math.Round(target(t)), 0)))
		for len(v) < digits {
			v = "0" + v
		}
		return v
	}
	name := func(t *rx.Track) string {
		return kit.Msg("ch.dial.name", i18n.Str("value", readout(t))).Getter(ctx)(t)
	}
	items := []h.Item{chDial.Sheet(), at("viewBox", "0 0 400 400"), h.Role("img"), h.BindAttr("aria-label", name)}
	for _, r := range dialFace {
		items = append(items, r.node())
	}
	items = append(items, h.SVGRect(at("x", "146"), at("y", "256"), at("width", "108"), at("height", "44"), at("rx", "3"),
		at("fill", "var(--fw-bg)"), at("stroke", "var(--fw-border-strong)"), at("stroke-width", "1")))
	for i := 0; i < 10; i++ {
		a := float64(i) * math.Pi / 5
		label := strconv.Itoa(i * 10)
		if o.DialScale == DialScaleCalibrated {
			label = fg(rev * float64(i) / 10)
		}
		items = append(items, el("text", chDialNum.Sheet(), at("x", f2(200+126*math.Sin(a))), at("y", f2(200-126*math.Cos(a))),
			at("text-anchor", "middle"), at("dominant-baseline", "central"), h.T(label)))
	}
	items = append(items,
		h.G(h.BindAttr("transform", func(t *rx.Track) string { return "rotate(" + f2(turns(t)*36) + " 200 132)" }),
			h.Line(chNeedleSm.Sheet(), at("x1", "200"), at("y1", "137"), at("x2", "200"), at("y2", "110"))),
		h.Circle(chBlue.Sheet(), at("cx", "200"), at("cy", "132"), at("r", "3.5")),
		el("text", chDialSmall.Sheet(), at("x", "200"), at("y", "176"), at("text-anchor", "middle"), h.T("\u00d7"+fg(rev))),
		el("text", chDialRead.Sheet(), at("x", "200"), at("y", "279"), at("text-anchor", "middle"), at("dominant-baseline", "central"), h.TestID(id+"-reading"), h.Text(readout)))
	if !o.Engraving.Zero() {
		items = append(items, el("text", chDialSmall.Sheet(), at("x", "200"), at("y", "247"), at("text-anchor", "middle"), o.Engraving.Node(ctx)))
	}
	items = append(items,
		h.G(h.BindAttr("transform", func(t *rx.Track) string { return "rotate(" + f2(turns(t)*360) + " 200 200)" }),
			h.Line(chNeedle.Sheet(), at("x1", "200"), at("y1", "236"), at("x2", "200"), at("y2", "42")),
			h.Circle(chRed.Sheet(), at("cx", "200"), at("cy", "228"), at("r", "7"))),
		h.Circle(chInk.Sheet(), at("cx", "200"), at("cy", "200"), at("r", "11")),
		h.Circle(chRed.Sheet(), at("cx", "200"), at("cy", "200"), at("r", "3")))
	return h.Svg(items...), readout
}

func (o GaugeOpts) ring(ctx context.Context, needle, target rx.Getter[float64]) (h.Node, rx.Getter[string]) {
	lo, hi := o.Min, o.Max
	if hi <= lo || !finite(lo) || !finite(hi) {
		lo, hi = 0, 100
	}
	d := float64(o.RingDiameter)
	if d <= 0 || !finite(d) {
		d = 200
	}
	stroke := float64(o.RingThickness)
	if stroke <= 0 || !finite(stroke) {
		stroke = 16
	}
	stroke = math.Min(stroke, d/2)
	c := d / 2
	r := c - stroke/2
	circumference := 2 * math.Pi * r
	value := func(t *rx.Track) string {
		if o.Unavailable {
			if !o.UnavailableLabel.Zero() {
				return o.UnavailableLabel.Getter(ctx)(t)
			}
			return kit.Msg("ch.gauge.unavailable").Getter(ctx)(t)
		}
		s := o.text(ctx)(t, target(t))
		if !o.Unit.Zero() {
			s += " " + o.Unit.Getter(ctx)(t)
		}
		return s
	}
	name := func(t *rx.Track) string { return kit.Msg("ch.gauge.ring", i18n.Str("value", value(t))).Getter(ctx)(t) }
	items := []h.Item{chDial.Sheet(), at("viewBox", "0 0 "+fg(d)+" "+fg(d)), h.Role("meter"), h.BindAttr("aria-label", name), h.BindAttr("aria-valuetext", value), at("aria-valuemin", fg(lo)), at("aria-valuemax", fg(hi))}
	if !o.Unavailable {
		items = append(items, h.BindAttr("aria-valuenow", func(t *rx.Track) string { return fg(math.Max(lo, math.Min(target(t), hi))) }))
	}
	items = append(items,
		h.Circle(chTrack.Sheet(), atf("cx", c), atf("cy", c), atf("r", r), atf("stroke-width", stroke), at("stroke-linecap", "butt")),
		h.Circle(chValue.Sheet(), h.BindAttr("cx", func(*rx.Track) string { return fg(c) }), h.BindAttr("cy", func(*rx.Track) string { return fg(c) }), atf("r", r), atf("stroke-width", stroke), at("stroke-linecap", "butt"), at("transform", "rotate(-90 "+fg(c)+" "+fg(c)+")"), at("stroke-dasharray", fg(circumference)), h.BindAttr("stroke-dashoffset", func(t *rx.Track) string {
			if o.Unavailable {
				return fg(circumference)
			}
			f := math.Max(0, math.Min((needle(t)-lo)/(hi-lo), 1))
			return fg(circumference * (1 - f))
		})),
		el("text", chBig.Sheet(), atf("x", c), atf("y", c), at("text-anchor", "middle"), at("dominant-baseline", "central"), h.Text(value)),
		el("text", chTick.Sheet(), atf("x", c), atf("y", c+mt.big*1.5), at("text-anchor", "middle"), at("dominant-baseline", "central"), o.Sublabel.Node(ctx)))
	return h.Svg(items...), value
}

// arc draws a 270 degree arc gauge from Min to Max with coloured, named bands.
func (o GaugeOpts) arc(ctx context.Context, id string, needle, target rx.Getter[float64]) (h.Node, rx.Getter[string]) {
	lo, hi := o.Min, o.Max
	if hi <= lo || !finite(lo) || !finite(hi) {
		lo, hi = 0, 100
	}
	const cx, cy, r = 200.0, 190.0, 140.0
	a0, a1 := -3*math.Pi/4, 3*math.Pi/4
	frac := func(v float64) float64 { return (v - lo) / (hi - lo) }
	clamp := func(f float64) float64 { return math.Min(math.Max(f, 0), 1) }
	angleAt := func(f float64) float64 { return a0 + (a1-a0)*clamp(f) }
	format := o.text(ctx)
	unit := o.Unit.Getter(ctx)
	bandAt := func(v float64) (Band, bool) {
		for i, b := range o.Bands {
			if (v >= b.From && v < b.To) || (i == len(o.Bands)-1 && v == b.To) {
				return b, true
			}
		}
		return Band{}, false
	}
	reading := func(t *rx.Track) string {
		s := format(t, target(t))
		if !o.Unit.Zero() {
			s += " " + unit(t)
		}
		return s
	}
	zone := func(t *rx.Track) string {
		if b, ok := bandAt(target(t)); ok && !b.Label.Zero() {
			return kit.Msg("ch.gauge.band", i18n.Str("band", b.Label.Getter(ctx)(t))).Getter(ctx)(t)
		}
		return ""
	}
	text := func(t *rx.Track) string {
		s := kit.Msg("ch.gauge.arc", i18n.Str("value", reading(t)), i18n.Str("max", format(t, hi))).Getter(ctx)(t)
		if z := zone(t); z != "" {
			s += ", " + z
		}
		return s
	}
	items := []h.Item{chDial.Sheet(), at("viewBox", "0 0 400 300"), h.Role("meter"), at("aria-valuemin", fg(lo)), at("aria-valuemax", fg(hi)),
		h.BindAttr("aria-valuenow", func(t *rx.Track) string { return fg(math.Max(lo, math.Min(target(t), hi))) }), h.BindAttr("aria-valuetext", text)}
	if !o.AriaLabel.Zero() {
		items = append(items, o.AriaLabel.Attr(ctx, "aria-label"))
	} else if !o.Title.Zero() {
		items = append(items, o.Title.Attr(ctx, "aria-label"))
	} else {
		items = append(items, kit.Msg("ch.untitled").Attr(ctx, "aria-label"))
	}
	items = append(items, h.Path(chTrack.Sheet(), at("d", strokeArc(cx, cy, r, a0, a1)), at("stroke-width", "var(--fw-chart-arc-width)")))
	for _, b := range o.Bands {
		f0, f1 := clamp(frac(b.From)), clamp(frac(b.To))
		if f1 <= f0 {
			continue
		}
		items = append(items, h.Path(chBandG.Sheet(), at("data-tone", string(b.Tone)), at("d", strokeArc(cx, cy, r, angleAt(f0), angleAt(f1)))))
	}
	inner := r - ds.Pixels("--fw-chart-arc-width")
	items = append(items, h.Path(chValue.Sheet(), at("d", strokeArc(cx, cy, inner, a0, a1)), at("stroke-opacity", num(mt.heatLow))),
		h.Path(chValue.Sheet(), h.BindAttr("d", func(t *rx.Track) string {
			end := angleAt(frac(target(t)))
			if end <= a0+1e-3 {
				return ""
			}
			return strokeArc(cx, cy, inner, a0, end)
		})))
	ends := []struct {
		a float64
		v float64
	}{{a0, lo}, {a1, hi}}
	for _, p := range ends {
		pp := polar(cx, cy, r, p.a)
		items = append(items, el("text", chTick.Sheet(), atf("x", pp.x), atf("y", pp.y+ds.Pixels("--fw-chart-arc-width")+mt.tick), at("text-anchor", "middle"),
			h.Text(func(t *rx.Track) string { return format(t, p.v) })))
	}
	items = append(items,
		el("text", chBig.Sheet(), atf("x", cx), atf("y", cy+mt.big*1.2), at("text-anchor", "middle"), at("dominant-baseline", "central"), h.Text(reading)),
		el("text", chTick.Sheet(), atf("x", cx), atf("y", cy+mt.big*2.2), at("text-anchor", "middle"), at("dominant-baseline", "central"), h.Text(zone)),
		h.G(h.BindAttr("transform", func(t *rx.Track) string {
			return "rotate(" + f2(angleAt(frac(needle(t)))*180/math.Pi) + " 200 190)"
		}), h.Line(chNeedle.Sheet(), atf("x1", cx), atf("y1", cy), atf("x2", cx), atf("y2", cy-inner+mt.gap))),
		h.Circle(chInk.Sheet(), atf("cx", cx), atf("cy", cy), at("r", "9")), h.Circle(chRed.Sheet(), atf("cx", cx), atf("cy", cy), at("r", "3")))
	return h.Svg(items...), text
}

func (o GaugeOpts) problems() []string {
	p := unnamed(o.Title, o.Common)
	if o.Value == nil {
		p = append(p, "Value is nil, so the gauge reads 0; pass a getter such as signal.Get")
	}
	p = append(p, unknownEnum("Style", int(o.Style), int(GaugeRing))...)
	p = append(p, unknownEnum("DialScale", int(o.DialScale), int(DialScaleCalibrated))...)
	p = append(p, unknownEnum("DialReadout", int(o.DialReadout), int(DialReadoutFormatted))...)
	if o.Style == GaugeArc {
		if o.Max != 0 && o.Max <= o.Min {
			p = append(p, "Max is not above Min, so the scale is 0 to 100")
		}
		if o.Revolution != 0 || o.Digits != 0 || !o.Engraving.Zero() || o.DialScale != DialScaleInstrument || o.DialReadout != DialReadoutCounter {
			p = append(p, "Revolution, Digits, Engraving, DialScale and DialReadout are only drawn by GaugeDial")
		}
		for i, b := range o.Bands {
			at := "Bands[" + strconv.Itoa(i) + "]"
			if b.To <= b.From {
				p = append(p, at+" has To not above From, so it is not drawn")
			}
			if b.Label.Zero() {
				p = append(p, at+" has no Label, so its zone is shown by colour alone")
			}
			if b.Tone != ToneGood && b.Tone != ToneWarning && b.Tone != ToneDanger {
				p = append(p, at+" has Tone "+strconv.Quote(string(b.Tone))+", which is not ToneGood, ToneWarning or ToneDanger")
			}
		}
		return p
	}
	if o.Style == GaugeRing {
		if o.Revolution != 0 || o.Digits != 0 || !o.Engraving.Zero() || o.DialScale != DialScaleInstrument || o.DialReadout != DialReadoutCounter {
			p = append(p, "Revolution, Digits, Engraving, DialScale and DialReadout are only drawn by GaugeDial")
		}
		if len(o.Bands) > 0 {
			p = append(p, "Bands are only drawn by GaugeArc")
		}
		return p
	}
	if o.Revolution < 0 {
		p = append(p, "Revolution is negative, so one turn covers 100")
	}
	if o.Digits < 0 || o.Digits > 9 {
		p = append(p, "Digits "+strconv.Itoa(o.Digits)+" is outside 1 to 9, so the readout shows 3")
	}
	if len(o.Bands) > 0 || (o.DialReadout != DialReadoutFormatted && !o.Unit.Zero()) || o.Min != 0 || o.Max != 0 {
		p = append(p, "Bands, Min and Max, and Unit without DialReadoutFormatted are only drawn by GaugeArc or a formatted GaugeDial")
	}
	return p
}
