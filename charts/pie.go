package charts

import (
	"context"
	"math"
	"strconv"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// PieOpts parameterises Pie.
type PieOpts struct {
	kit.Common
	Title         kit.Text
	Labels        rx.Getter[[]kit.Text] // one label for each slice
	Keys          rx.Getter[[]string]   // stable slice keys shared with other views
	SelectedKeys  rx.Getter[[]string]   // selected slice keys, shared with other views
	Values        rx.Getter[[]float64]  // one value for each slice; negative values are skipped
	Donut         bool                  // cut a hole and print the total in it
	CenterLabel   kit.Text              // the caption under the total of a donut; "Total" by default
	ShowPercent   bool                  // print each slice's share beside it
	RingWidth     RingWidth             // inner-radius preset; zero keeps the current ratio
	SliceLabels   SliceLabelMode        // name, value or percent; zero keeps ShowPercent behavior
	MinLabelShare float64               // hide labels for slices below this share; zero uses the default threshold
	TableShares   ShareBasis            // original or visible total; zero keeps original totals
	Legend        LegendPos
	DataToggle    bool
	FormatValue   func(float64) string
	OnActive      func(Active)
	OnActivate    func(Active) // deliberate activation; arrow-key inspection only calls OnActive
	OnToggle      func(series int, visible bool)
}

// Pie renders shares of a whole as slices, or as a ring with Donut. Each slice
// is a legend entry that can be hidden, which re-divides the rest.
func Pie(ctx context.Context, o PieOpts) h.Node {
	if ds.Dev {
		warn("Pie", o.Common, o.problems())
	}
	kind := "pie"
	if o.Donut {
		kind = "donut"
	}
	return render(ctx, frameSpec{kind: kind, c: o.Common, title: o.Title, legend: legendOr(o.Legend), toggle: o.DataToggle, boxy: true,
		build: o.build, onActive: o.OnActive, onActivate: o.OnActivate, selected: o.SelectedKeys, onToggle: o.OnToggle})
}

// legendOr shows the legend of a chart whose entries are its slices or stages
// even when there is only one.
func legendOr(l LegendPos) LegendPos {
	if l == LegendAuto || l == LegendInline {
		return LegendBottom
	}
	return l
}

func (o PieOpts) build(e *env) *model {
	var labels []kit.Text
	var vals []float64
	var keys []string
	if o.Labels != nil {
		labels = o.Labels(e.t)
	}
	if o.Values != nil {
		vals = o.Values(e.t)
	}
	if o.Keys != nil {
		keys = o.Keys(e.t)
	}
	fv := o.FormatValue
	if fv == nil {
		fv = e.value
	}
	m := &model{w: e.w, h: e.height(), hatch: true}
	names := make([]string, len(vals))
	slotKeys := make([]string, len(vals))
	copy(slotKeys, keys)
	slots := e.seriesSlots(slotKeys, nil)
	total := 0.0
	for i, v := range vals {
		var label kit.Text
		if i < len(labels) {
			label = labels[i]
		}
		names[i] = e.name(label, i)
		drawable := finite(v) && v > 0
		key := ""
		if i < len(keys) {
			key = keys[i]
		}
		m.legend = append(m.legend, legendItem{name: names[i], key: seriesIdentity(key, names[i], i), stable: key != "", drawable: drawable})
		if drawable && !e.hiddenAt(i) {
			total += v
		}
	}
	basis := o.TableShares
	if basis == ShareBasisAuto {
		basis = ShareBasisOriginal
	}
	shareHead := e.msg("ch.share.all")
	if basis == ShareBasisVisible {
		shareHead = e.msg("ch.share.visible")
	}
	m.table = tableData{corner: e.msg("ch.category"), head: []string{e.msg("ch.value.col"), shareHead}}
	all := 0.0
	for _, v := range vals {
		if finite(v) && v > 0 {
			all += v
		}
	}
	for i, v := range vals {
		share := ""
		denominator := all
		if basis == ShareBasisVisible {
			denominator = total
		}
		if denominator > 0 && finite(v) && v > 0 && (basis != ShareBasisVisible || !e.hiddenAt(i)) {
			share = e.percent(v / denominator)
		}
		m.table.rows = append(m.table.rows, []string{names[i], fv(v), share})
		key := ""
		if i < len(keys) {
			key = keys[i]
		}
		m.table.cells = append(m.table.cells, []cell{{series: 0, index: i, key: key, selected: e.selectedKey(key), head: names[i], say: e.say(names[i], "", fv(v)), val: v}})
	}
	kind := "pie"
	if o.Donut {
		kind = "donut"
	}
	m.desc = e.msg("ch.auto", "kind", e.msg("ch.kind."+kind), "n", strconv.Itoa(len(vals)), "min", fv(minOf(vals)), "max", fv(maxOf(vals)))
	if total <= 0 {
		m.empty = true
		m.body = []*mark{txt(st(chEmpty.Sheet()), m.w/2, m.h/2, "middle", e.msg("ch.empty"))}
		return m
	}

	cx, cy := m.w/2, m.h/2
	margin := mt.gap
	labelMode := o.SliceLabels
	if labelMode == SliceLabelsAuto && o.ShowPercent {
		labelMode = SliceLabelsPercent
	}
	if labelMode != SliceLabelsAuto {
		margin = mt.tick*4 + mt.gap
	}
	r1 := math.Max(math.Min(m.w/2-margin, m.h/2-mt.tick-mt.gap), mt.pad)
	r0 := 0.0
	if o.Donut {
		ringRatio := mt.donut
		switch o.RingWidth {
		case RingWidthThin:
			ringRatio = mt.donutThin
		case RingWidthStandard:
			ringRatio = mt.donut
		case RingWidthThick:
			ringRatio = mt.donutThick
		}
		r0 = r1 * ringRatio
	}
	var row []cell
	body := make([]*mark, 0, len(vals)+4)
	type labelBox struct{ left, right, top, bottom float64 }
	labelBoxes := make([]labelBox, 0, len(vals))
	angle := 0.0
	for i, v := range vals {
		if !finite(v) || v <= 0 || e.hiddenAt(i) {
			continue
		}
		span := v / total * 2 * math.Pi
		a0, a1 := angle, angle+span
		angle = a1
		slice := atShape(arcShape{cx, cy, r0, r1, a0, a1})
		key := ""
		if i < len(keys) {
			key = keys[i]
		}
		body = append(body, mGroup(st(chSeries.Sheet()), seriesAttr(slots[i]), datumKey(key, i), moving,
			mPath(st(chSolid.Sheet()), at("data-selected", strconv.FormatBool(e.selectedKey(key))), slice),
			mPath(st(chHatch.Sheet()), slice, at("fill", "url(#"+hatchID(e.id, slots[i])+")"))))
		mid := (a0 + a1) / 2
		anchor := polar(cx, cy, (r0+r1)/2, mid)
		share := v / total
		minShare := o.MinLabelShare
		if minShare == 0 && labelMode == SliceLabelsPercent {
			minShare = 0.04
		}
		labelText := ""
		switch labelMode {
		case SliceLabelsName:
			labelText = names[i]
		case SliceLabelsValue:
			labelText = fv(v)
		case SliceLabelsPercent:
			labelText = e.percent(share)
		}
		if labelText != "" && share >= minShare {
			p := polar(cx, cy, r1+mt.gap, mid)
			side := "middle"
			switch s := math.Sin(mid); {
			case s > 0.15:
				side = "start"
			case s < -0.15:
				side = "end"
			}
			width := textW(labelText, mt.tick)
			left := p.x - width/2
			if side == "start" {
				left = p.x
			}
			if side == "end" {
				left = p.x - width
			}
			box := labelBox{left: left, right: left + width, top: p.y - mt.tick/2, bottom: p.y + mt.tick/2}
			collides := false
			for _, prior := range labelBoxes {
				if box.left < prior.right+mt.tight && box.right+mt.tight > prior.left && box.top < prior.bottom+mt.tight && box.bottom+mt.tight > prior.top {
					collides = true
					break
				}
			}
			if !collides {
				body = append(body, txt(st(chTick.Sheet()), p.x, p.y, side, labelText, datumKey(key, i), moving))
				labelBoxes = append(labelBoxes, box)
			}
		}
		shareText := e.percent(share)
		row = append(row, cell{x: anchor.x, y: anchor.y, hl: slice.value, head: names[i], line: fv(v) + " (" + shareText + ")",
			say: e.say(names[i], "", fv(v)+", "+shareText), series: i, index: i, key: key, valid: true, val: v})
	}
	if o.Donut && r0 > mt.big {
		caption := e.tx(o.CenterLabel)
		if o.CenterLabel.Zero() {
			caption = e.msg("ch.total")
		}
		body = append(body, txt(st(chBig.Sheet()), cx, cy-mt.tick/2, "middle", fv(total)), txt(st(chTick.Sheet()), cx, cy+mt.big/2, "middle", caption))
	}
	m.body = body
	m.grid = [][]cell{row}
	return m
}

func minOf(v []float64) float64 {
	out := math.Inf(1)
	for _, x := range v {
		if finite(x) {
			out = math.Min(out, x)
		}
	}
	if math.IsInf(out, 1) {
		return 0
	}
	return out
}

func maxOf(v []float64) float64 {
	out := math.Inf(-1)
	for _, x := range v {
		if finite(x) {
			out = math.Max(out, x)
		}
	}
	if math.IsInf(out, -1) {
		return 0
	}
	return out
}

// ---- Sparkline -----------------------------------------------------------------

// SparklineOpts parameterises Sparkline.
type SparklineOpts struct {
	kit.Common
	Title       kit.Text // its accessible name; a sparkline shows no caption
	Values      rx.Getter[[]float64]
	Area        bool         // fill under the line
	Curve       Curve        // CurveLinear, CurveSmooth or CurveStep
	Domain      Domain       // shared vertical range; zero follows this series
	Markers     SparkMarkers // readings to mark; zero preserves the last-reading marker
	FormatValue func(float64) string
	OnActive    func(Active)
}

// Sparkline renders a small word-sized line with no axes. It fills the width of
// its container, so put it in a cell or a stat. The arrow keys still read each
// value aloud, and the data table is in the page.
func Sparkline(ctx context.Context, o SparklineOpts) h.Node {
	if ds.Dev {
		warn("Sparkline", o.Common, o.problems())
	}
	return render(ctx, frameSpec{kind: "spark", c: o.Common, title: o.Title, legend: LegendNone, compact: true, build: o.build, onActive: o.OnActive})
}

func (o SparklineOpts) build(e *env) *model {
	var vals []float64
	if o.Values != nil {
		vals = o.Values(e.t)
	}
	fv := o.FormatValue
	if fv == nil {
		fv = e.value
	}
	height := mt.sparkHeights[e.size]
	if height <= 0 {
		height = mt.sparkH
	}
	m := &model{w: e.w, h: height, cross: true, flip: e.rtl, near: 'x'}
	name := e.tx(o.Title)
	if o.Title.Zero() {
		name = e.msg("ch.value.col")
	}
	m.table = tableData{corner: e.msg("ch.axis.x"), head: []string{name}}
	pts := make([]Point, 0, len(vals))
	for i, v := range vals {
		if finite(v) {
			pts = append(pts, Point{float64(i + 1), v})
		}
		m.table.rows = append(m.table.rows, []string{strconv.Itoa(i + 1), fv(v)})
	}
	if len(pts) == 0 {
		m.empty = true
		m.desc = e.msg("ch.empty")
		return m
	}
	dataLo, dataHi := minOf(vals), maxOf(vals)
	lo, hi := dataLo, dataHi
	if o.Domain.set() {
		lo, hi = o.Domain.Min, o.Domain.Max
	}
	m.desc = e.msg("ch.auto", "kind", e.msg("ch.kind.spark"), "n", strconv.Itoa(len(pts)), "min", fv(lo), "max", fv(hi))
	pad := mt.pointActive + mt.tight
	if hi == lo {
		hi, lo = hi+1, lo-1
	}
	sx := linear{1, math.Max(float64(len(vals)), 2), pad, m.w - pad}
	sy := linear{lo, hi, m.h - pad, pad}
	px := make([]pt, len(pts))
	row := make([]cell, len(pts))
	for j, p := range pts {
		x := sx.at(p.X)
		if e.rtl {
			x = m.w - x
		}
		y := math.Max(lo, math.Min(hi, p.Y))
		px[j] = pt{x, sy.at(y)}
		row[j] = cell{x: px[j].x, y: px[j].y, head: strconv.Itoa(int(p.X)), line: fv(p.Y), say: e.say(strconv.Itoa(int(p.X)), name, fv(p.Y)), index: int(p.X) - 1, valid: true, val: p.Y}
	}
	g := mGroup(st(chSeries.Sheet()), seriesAttr(0), moving, drawing)
	if o.Area {
		g.put(mPath(st(chArea.Sheet()), at("d", areaPath(px, o.Curve, m.h-pad, nil))))
	}
	g.put(mPath(st(chLine.Sheet()), at("d", linePath(px, o.Curve))))
	mode := o.Markers
	if mode == SparkMarkersAuto {
		mode = SparkMarkersLast
	}
	marked := make(map[int]bool)
	if mode == SparkMarkersLast || mode == SparkMarkersLastExtrema {
		marked[len(pts)-1] = true
	}
	if mode == SparkMarkersExtrema || mode == SparkMarkersLastExtrema {
		minAt, maxAt := 0, 0
		for i := 1; i < len(pts); i++ {
			if pts[i].Y < pts[minAt].Y {
				minAt = i
			}
			if pts[i].Y > pts[maxAt].Y {
				maxAt = i
			}
		}
		marked[minAt], marked[maxAt] = true, true
	}
	for i := range pts {
		if !marked[i] {
			continue
		}
		shape, palette := MarkerCircle, 0
		if mode == SparkMarkersExtrema || mode == SparkMarkersLastExtrema {
			if pts[i].Y == dataLo {
				shape, palette = MarkerDiamond, 1
			}
			if pts[i].Y == dataHi {
				shape, palette = MarkerTriangle, 2
			}
			if i == len(pts)-1 {
				shape, palette = MarkerCircle, 0
			}
		}
		g.put(mPath(st(chMark.Sheet()), indexKey("i", i), at("data-on", "true"), at("data-s", strconv.Itoa(palette+1)), at("d", markerStylePath(0, shape, px[i].x, px[i].y, mt.point*1.2))))
	}
	m.body = []*mark{g}
	m.grid = [][]cell{row}
	return m
}

func (o PieOpts) problems() []string {
	p := common(o.Title, o.Common, o.Legend)
	if o.Values == nil {
		return append(p, "Values is nil, so there is no data; pass rx.Const(values) or a getter")
	}
	vals := o.Values(rx.Untracked())
	p = append(p, numbers("Values", vals, true)...)
	if o.Labels != nil && len(o.Labels(rx.Untracked())) < len(vals) {
		p = append(p, "Labels has fewer entries than Values, so the other slices are numbered")
	}
	if !o.Donut && !o.CenterLabel.Zero() {
		p = append(p, "CenterLabel is only drawn with Donut")
	}
	p = append(p, unknownEnum("RingWidth", int(o.RingWidth), int(RingWidthThick))...)
	if !o.Donut && o.RingWidth != RingWidthAuto {
		p = append(p, "RingWidth only applies with Donut")
	}
	p = append(p, unknownEnum("SliceLabels", int(o.SliceLabels), int(SliceLabelsPercent))...)
	p = append(p, unknownEnum("TableShares", int(o.TableShares), int(ShareBasisVisible))...)
	if !finite(o.MinLabelShare) || o.MinLabelShare < 0 || o.MinLabelShare > 1 {
		p = append(p, "MinLabelShare must be between 0 and 1")
	}
	return p
}

func (o SparklineOpts) problems() []string {
	p := unnamed(o.Title, o.Common)
	if o.Values == nil {
		return append(p, "Values is nil, so there is no data; pass rx.Const(values) or a getter")
	}
	p = append(p, numbers("Values", o.Values(rx.Untracked()), false)...)
	p = append(p, unknownEnum("Curve", int(o.Curve), int(CurveStep))...)
	p = append(p, domainProblems(o.Domain)...)
	return append(p, unknownEnum("Markers", int(o.Markers), int(SparkMarkersLastExtrema))...)
}
