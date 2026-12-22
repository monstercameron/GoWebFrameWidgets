package charts

import (
	"context"
	"math"
	"strconv"

	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// HeatmapOpts parameterises Heatmap.
type HeatmapOpts struct {
	kit.Common
	Title        kit.Text
	XLabels      rx.Getter[[]kit.Text]  // one label for each column; an empty label draws nothing, and labels that would overlap are left out
	YLabels      rx.Getter[[]kit.Text]  // one label for each row
	Cells        rx.Getter[[][]float64] // rows of values, top row first
	ShowValues   bool                   // print the value in each cell that has room
	Domain       Domain                 // the range the colour covers; the zero Domain follows the data
	Scale        HeatScale              // sequential (default) or diverging around Center
	Center       float64                // neutral point for HeatDiverging; must lie inside the effective domain
	LowColor     HeatColor              // stock chart token at the low end
	NeutralColor HeatColor              // stock chart token at the diverging centre
	HighColor    HeatColor              // stock chart token at the high end
	MissingLabel kit.Text               // accessible and table label for absent cells
	MissingStyle HeatMissingStyle       // blank (default) or hatched
	DataToggle   bool
	FormatValue  func(float64) string
	OnActive     func(Active)
	OnCell       func(HeatCell) // reports present and missing active cells
}

// Heatmap renders a grid whose cells are shaded by value. Every cell is also in
// the data table and has a tooltip, so the shade is never the only signal.
func Heatmap(ctx context.Context, o HeatmapOpts) h.Node {
	if ds.Dev {
		warn("Heatmap", o.Common, o.problems())
	}
	return render(ctx, frameSpec{kind: "heat", c: o.Common, title: o.Title, legend: LegendNone, toggle: o.DataToggle, boxy: true,
		build: o.build, onActive: o.OnActive, onCell: o.OnCell})
}

func (o HeatmapOpts) build(e *env) *model {
	var rows [][]float64
	if o.Cells != nil {
		rows = o.Cells(e.t)
	}
	labels := func(get rx.Getter[[]kit.Text], n int) []string {
		var out []string
		if get != nil {
			for _, l := range get(e.t) {
				out = append(out, e.tx(l))
			}
		}
		for i := len(out); i < n; i++ {
			out = append(out, strconv.Itoa(i+1))
		}
		return out
	}
	cols := 0
	for _, r := range rows {
		cols = max(cols, len(r))
	}
	xl, yl := labels(o.XLabels, cols), labels(o.YLabels, len(rows))
	cols, nrows := len(xl), len(yl)
	fv := o.FormatValue
	if fv == nil {
		fv = e.value
	}
	m := &model{w: e.w, h: e.height(), flip: e.rtl}
	value := func(y, x int) (float64, bool) {
		if y < len(rows) && x < len(rows[y]) && finite(rows[y][x]) {
			return rows[y][x], true
		}
		return 0, false
	}
	lo, hi := math.Inf(1), math.Inf(-1)
	m.table = tableData{corner: e.msg("ch.axis.y") + " / " + e.msg("ch.axis.x"), head: xl}
	for y := 0; y < nrows; y++ {
		line := []string{yl[y]}
		for x := 0; x < cols; x++ {
			if v, ok := value(y, x); ok {
				lo, hi = math.Min(lo, v), math.Max(hi, v)
				line = append(line, fv(v))
			} else {
				line = append(line, o.missingText(e))
			}
		}
		m.table.rows = append(m.table.rows, line)
	}
	if cols == 0 || nrows == 0 || math.IsInf(lo, 1) {
		m.empty = true
		m.desc = e.msg("ch.empty")
		m.body = []*mark{txt(st(chEmpty.Sheet()), m.w/2, m.h/2, "middle", e.msg("ch.empty"))}
		return m
	}
	m.desc = e.msg("ch.auto", "kind", e.msg("ch.kind.heat"), "n", strconv.Itoa(cols*nrows), "min", fv(lo), "max", fv(hi))
	if o.Domain.set() {
		lo, hi = o.Domain.Min, o.Domain.Max
	}
	if hi == lo {
		hi = lo + 1
	}
	scale := o.Scale
	if scale == HeatDiverging && !(finite(o.Center) && o.Center > lo && o.Center < hi) {
		scale = HeatSequential
	}
	lowColor, neutralColor, highColor := heatColor(o.LowColor), heatColor(o.NeutralColor), heatColor(o.HighColor)
	if scale == HeatDiverging && o.LowColor == HeatColorBlue && o.NeutralColor == HeatColorBlue && o.HighColor == HeatColorBlue {
		lowColor, neutralColor, highColor = heatColor(HeatColorOne), heatColor(HeatColorEight), heatColor(HeatColorTwo)
	}

	widest := 0.0
	for _, s := range yl {
		widest = math.Max(widest, textW(s, mt.tick))
	}
	side := math.Min(widest, m.w*0.3) + tickLen() + mt.gap
	keyH := mt.tick + mt.gap
	l, r := side, m.w-mt.tight
	if e.rtl {
		l, r = mt.tight, m.w-side
	}
	// The colour key sits beside its ramp when both end labels fit in the room
	// either side of it, and otherwise on a row above a full-width ramp.
	keyW := math.Min(r-l, mt.pad*10)
	kl := l
	if e.rtl {
		kl = r - keyW
	}
	lowText, highText := e.msg("ch.heat.low")+" "+fv(lo), fv(hi)+" "+e.msg("ch.heat.high")
	lowRoom, highRoom := kl-mt.gap-mt.tight, m.w-mt.tight-(kl+keyW+mt.gap)
	if e.rtl {
		lowRoom, highRoom = highRoom, lowRoom
	}
	key := heatKeyLayout(lowRoom, highRoom, m.w-2*mt.tight, lowText, highText, mt.tick, mt.gap)
	keyRows := 1.0
	if key.stacked {
		keyRows, kl, keyW = 2, mt.tight, m.w-2*mt.tight
	}
	t, b := mt.tight, m.h-(mt.tick+mt.gap*2)-keyRows*keyH-mt.gap
	cw, chh := (r-l)/float64(cols), (b-t)/float64(nrows)
	fx := func(x float64) float64 {
		if e.rtl {
			return l + r - x
		}
		return x
	}
	labelX, labelAnchor := l-tickLen()-mt.tight, "end"
	if e.rtl {
		labelX, labelAnchor = r+tickLen()+mt.tight, "start"
	}
	var body []*mark
	missingPattern := e.id + "-heat-missing"
	if o.MissingStyle == HeatMissingHatch {
		body = append(body, el("defs", el("pattern", at("id", missingPattern), at("patternUnits", "userSpaceOnUse"), atf("width", mt.hatch), atf("height", mt.hatch),
			at("patternTransform", "rotate(45)"), mLine(at("x1", "0"), at("y1", "0"), at("x2", "0"), atf("y2", mt.hatch), at("stroke", "var(--fw-fg-soft)"), at("stroke-width", num(mt.hatch/3))))))
	}
	// The cells share a few colours, and making a style is slow next to drawing a cell.
	fills := make(map[string]part)
	fillOf := func(color string) part {
		if fills[color] == nil {
			fills[color] = st(css.Style(css.Decls("fill: var(" + color + "); stroke: var(--fw-bg); stroke-width: var(--fw-border-width)")))
		}
		return fills[color]
	}
	grid := make([][]cell, nrows)
	for y := 0; y < nrows; y++ {
		body = append(body, txt(st(chTick.Sheet()), labelX, t+chh*(float64(y)+0.5), labelAnchor, truncate(yl[y], side-tickLen()-mt.gap, mt.tick)))
		grid[y] = make([]cell, cols)
		for x := 0; x < cols; x++ {
			v, ok := value(y, x)
			id := indexKey(strconv.Itoa(y)+",", x)
			x0 := l + cw*float64(x)
			cx0 := math.Min(fx(x0), fx(x0+cw))
			share := heatShare(v, lo, hi, scale, o.Center)
			color := highColor
			if scale == HeatDiverging {
				if v < o.Center {
					color = lowColor
				} else {
					color = highColor
				}
				if math.Abs(v-o.Center) < math.Abs(hi-lo)*0.000001 {
					color = neutralColor
				}
			} else if share < 0.5 {
				color = lowColor
			}
			if !ok {
				color, share = heatColor(HeatColorBlue), 0
			}
			opacity := mt.heatLow + (1-mt.heatLow)*share
			if scale == HeatDiverging && ok {
				extent := math.Max(o.Center-lo, hi-o.Center)
				if extent > 0 {
					distance := math.Min(math.Abs(v-o.Center)/extent, 1)
					opacity = 1 - (1-mt.heatLow)*distance
				}
			}
			if !ok {
				opacity = 0
			}
			body = append(body, mRect(fillOf(color), id, moving, atf("x", cx0), atf("y", t+chh*float64(y)), atf("width", cw), atf("height", chh), atf("fill-opacity", opacity)))
			if !ok && o.MissingStyle == HeatMissingHatch {
				body = append(body, mRect(st(css.Style(css.Decls("pointer-events: none"))), id+"-missing", atf("x", cx0), atf("y", t+chh*float64(y)), atf("width", cw), atf("height", chh), at("fill", "url(#"+missingPattern+")")))
			}
			text := ""
			if ok {
				text = fv(v)
				if o.ShowValues && cw > textW(text, mt.tick)+mt.gap && chh > mt.tick+mt.gap {
					body = append(body, txt(st(chValTx.Sheet()), cx0+cw/2, t+chh*(float64(y)+0.5), "middle", text, id))
				}
			}
			head := yl[y] + " / " + xl[x]
			lineText, say := text, e.say(head, "", text)
			if !ok {
				lineText, say = o.missingText(e), e.say(head, "", o.missingText(e))
			}
			grid[y][x] = cell{x: cx0 + cw/2, y: t + chh*(float64(y)+0.5), hl: rectPath(cx0, t+chh*float64(y), cw, chh), head: head, line: lineText,
				say: say, series: y, index: x, val: v, valid: ok}
		}
	}
	// Column labels: the non-empty ones that fit, each clear of the last one drawn.
	centres := make([]float64, cols)
	for x := range centres {
		centres[x] = fx(l + cw*(float64(x)+0.5))
	}
	for _, a := range thinLabels(xl, centres, mt.tick, mt.gap, 0, m.w) {
		body = append(body, txt(st(chTick.Sheet()), a.x, b+mt.gap+mt.tick/2, "middle", a.text))
	}
	// The colour key: a ramp from low to high with its end values.
	ky := m.h - keyH/2 - mt.tight
	labelY := ky
	if key.stacked {
		labelY = ky - keyH
	}
	g1, g2 := "0", "1"
	if e.rtl {
		g1, g2 = "1", "0"
	}
	gid := e.id + "-heatkey"
	stops := []part{heatStop("0", lowColor, num(mt.heatLow))}
	if scale == HeatDiverging {
		stops = append(stops, heatStop(fg((o.Center-lo)/(hi-lo)), neutralColor, "1"))
	}
	highOpacity := "1"
	if scale == HeatDiverging {
		highOpacity = num(mt.heatLow)
	}
	stops = append(stops, heatStop("1", highColor, highOpacity))
	gradientItems := []part{at("id", gid), at("x1", g1), at("x2", g2), at("y1", "0"), at("y2", "0")}
	gradientItems = append(gradientItems, stops...)
	body = append(body, el("defs", el("linearGradient", gradientItems...)),
		mRect(st(css.Style(css.Decls("stroke: var(--fw-bg); stroke-width: var(--fw-border-width)"))), atf("x", kl), atf("y", ky-keyH/4), atf("width", keyW), atf("height", keyH/2), at("fill", "url(#"+gid+")"), at("fill-opacity", "1")))
	// End labels: outside the ramp when it is beside them, else at the row's ends.
	lowX, highX, lowA, highA := kl-mt.gap, kl+keyW+mt.gap, "end", "start"
	if e.rtl {
		lowX, highX, lowA, highA = kl+keyW+mt.gap, kl-mt.gap, "start", "end"
	}
	if key.stacked {
		lowX, highX, lowA, highA = mt.tight, m.w-mt.tight, "start", "end"
		if e.rtl {
			lowX, highX, lowA, highA = m.w-mt.tight, mt.tight, "end", "start"
		}
	}
	body = append(body, txt(st(chTick.Sheet()), lowX, labelY, lowA, key.low), txt(st(chTick.Sheet()), highX, labelY, highA, key.high))
	m.body, m.grid, m.plot = body, grid, [4]float64{l, t, r, b}
	return m
}

func heatStop(offset, color, opacity string) part {
	return el("stop", st(heatColorStyle(color)), at("offset", offset), at("stop-opacity", opacity))
}

func heatColorStyle(color string) css.Sheet {
	return css.Style(css.Decls("stop-color: var(" + color + ")"))
}

func (o HeatmapOpts) missingText(e *env) string {
	if !o.MissingLabel.Zero() {
		return e.tx(o.MissingLabel)
	}
	return e.msg("ch.heat.missing")
}

func heatColor(c HeatColor) string {
	if c < HeatColorBlue || c > HeatColorEight {
		c = HeatColorBlue
	}
	if c == HeatColorBlue {
		return "--fw-chart-heat"
	}
	return "--fw-chart-" + strconv.Itoa(int(c))
}

func heatShare(v, lo, hi float64, scale HeatScale, center float64) float64 {
	if hi <= lo {
		return 0.5
	}
	if scale != HeatDiverging || !finite(center) || center <= lo || center >= hi {
		return math.Min(math.Max((v-lo)/(hi-lo), 0), 1)
	}
	if v <= center {
		return 0.5 * math.Min(math.Max((v-lo)/(center-lo), 0), 1)
	}
	return 0.5 + 0.5*math.Min(math.Max((v-center)/(hi-center), 0), 1)
}

func (o HeatmapOpts) problems() []string {
	p := unnamed(o.Title, o.Common)
	p = append(p, unknownEnum("Scale", int(o.Scale), int(HeatDiverging))...)
	p = append(p, unknownEnum("MissingStyle", int(o.MissingStyle), int(HeatMissingHatch))...)
	p = append(p, unknownEnum("LowColor", int(o.LowColor), int(HeatColorEight))...)
	p = append(p, unknownEnum("NeutralColor", int(o.NeutralColor), int(HeatColorEight))...)
	p = append(p, unknownEnum("HighColor", int(o.HighColor), int(HeatColorEight))...)
	if o.Cells == nil {
		return append(p, "Cells is nil, so there is no data; pass rx.Const(rows) or a getter")
	}
	rows := o.Cells(rx.Untracked())
	width := 0
	for i, r := range rows {
		if width != 0 && len(r) != width {
			p = append(p, "Cells["+strconv.Itoa(i)+"] has "+strconv.Itoa(len(r))+" values but the rows before it have "+strconv.Itoa(width)+", so the grid is ragged")
			break
		}
		width = len(r)
		p = append(p, numbers("Cells["+strconv.Itoa(i)+"]", r, false)...)
	}
	if o.XLabels != nil && width > 0 && len(o.XLabels(rx.Untracked())) != width {
		p = append(p, "XLabels has "+strconv.Itoa(len(o.XLabels(rx.Untracked())))+" labels for "+strconv.Itoa(width)+" columns")
	}
	if o.YLabels != nil && len(rows) > 0 && len(o.YLabels(rx.Untracked())) != len(rows) {
		p = append(p, "YLabels has "+strconv.Itoa(len(o.YLabels(rx.Untracked())))+" labels for "+strconv.Itoa(len(rows))+" rows")
	}
	return append(p, domainProblems(o.Domain)...)
}

// heatKey is the colour key's end labels as drawn: stacked when they sit on a
// row above the ramp rather than beside it, with each text shortened to fit
// its share of the row.
type heatKey struct {
	stacked   bool
	low, high string
}

// heatKeyLayout chooses how the colour key's labels sit. They stay beside the
// ramp when low fits in lowRoom and high in highRoom, the px either side of the
// ramp less the gap. Otherwise both sit on one row of width px, each shortened
// to half of it.
func heatKeyLayout(lowRoom, highRoom, width float64, low, high string, font, gap float64) heatKey {
	if textW(low, font) <= lowRoom && textW(high, font) <= highRoom {
		return heatKey{low: low, high: high}
	}
	half := (width - gap) / 2
	return heatKey{stacked: true, low: truncate(low, half, font), high: truncate(high, half, font)}
}

// axisLabel is a column label to draw: its text, and the x it is centred on.
type axisLabel struct {
	x    float64
	text string
}

// thinLabels picks the column labels to draw. labels[i] is the text of the
// column centred on centres[i], and empty labels are skipped. Centres run in
// order, left to right or, in a right-to-left chart, right to left. A label is
// drawn when its text clears the last label drawn by at least gap, so drawn
// labels never overlap, and the first one always is. A label that would leave
// the span lo to hi is shortened to fit it, and is dropped when nothing of it
// is left.
func thinLabels(labels []string, centres []float64, font, gap, lo, hi float64) []axisLabel {
	var out []axisLabel
	var drawn [2]float64 // the extent of the last label drawn
	has := false
	for i, s := range labels {
		if s == "" || i >= len(centres) {
			continue
		}
		c := centres[i]
		text := truncate(s, 2*math.Min(c-lo, hi-c), font)
		if text == "" {
			continue
		}
		half := textW(text, font) / 2
		if has && c-half < drawn[1]+gap && c+half+gap > drawn[0] {
			continue
		}
		out = append(out, axisLabel{x: c, text: text})
		drawn, has = [2]float64{c - half, c + half}, true
	}
	return out
}
