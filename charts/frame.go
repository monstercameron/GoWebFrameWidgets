package charts

import (
	"context"
	"math"
	"slices"
	"strconv"

	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/i18n"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/web/observers"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/internal/feedback"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// frameSpec is what a chart hands the frame: who it is, how it is labelled and
// how to build its model from the measured width and the data.
type frameSpec struct {
	kind       string // the data-chart value and the key of ch.kind.*
	c          kit.Common
	title      kit.Text
	legend     LegendPos
	inline     bool // the chart labels its own lines, so LegendInline applies
	toggle     bool // offer the "Show data" switch
	compact    bool // a sparkline: no caption, legend or switch
	boxy       bool // legend swatches are filled boxes, not lines
	build      func(e *env) *model
	onActive   func(Active)
	onCell     func(HeatCell)
	onActivate func(Active)
	selected   rx.Getter[[]string]
	onToggle   func(series int, visible bool)
	onPoint    func(ScatterPoint)
}

// activates reports whether a deliberate activation of a datum does anything.
func (sp frameSpec) activates() bool { return sp.onActivate != nil || sp.onPoint != nil }

// sizeOf reads the chart's size step.
func sizeOf(c kit.Common, t *rx.Track) kit.Size {
	if c.SizeFn != nil {
		return kit.Size(c.SizeFn(t))
	}
	return c.Size
}

// frame is one mounted chart: its state and its model.
type frame struct {
	sp     frameSpec
	id     string
	mm     *rx.Memo[*model]
	width  *rx.Signal[float64] // the measured width in px
	unit   *rx.Signal[float64] // the px that a unit of the plot stands for: 1 at the default text size
	hidden *rx.Signal[[]bool]
	act    *rx.Signal[pos]
	open   *rx.Signal[bool]
	slots  *slotter // the palette slots of this chart, for every build
	lag    *rx.Signal[lag]
	extra  *rx.Signal[[]css.Sheet] // styles of marks that came after the first render
	again  *rx.Signal[int]         // counts the times the plot was rendered anew
	seq    int
}

// render builds the figure: caption, legend, the plot and its keyboard model,
// the live region and the data table.
func render(ctx context.Context, sp frameSpec) h.Node {
	if sp.legend == LegendInline && !sp.inline {
		sp.legend = LegendAuto
	}
	f := &frame{sp: sp, id: sp.c.ElementID(ctx, "chart"),
		hidden: rx.NewEqual([]bool(nil), slices.Equal[[]bool]), act: rx.New(pos{}), open: rx.New(false), slots: new(slotter),
		lag: rx.New(lag{}), extra: rx.NewEqual([]css.Sheet(nil), func(a, b []css.Sheet) bool { return len(a) == len(b) }), again: rx.New(0)}
	w := mt.widthD
	if sp.compact {
		w = mt.sparkW
	}
	f.width, f.unit = rx.New(w), rx.New(1.0)
	locale := i18n.Locale(ctx)
	id0, words := f.id, new(texts)
	f.mm = rx.NewMemo(ctx, func(t *rx.Track) *model {
		loc := locale(t)
		var selected []string
		if sp.selected != nil {
			selected = sp.selected(t)
		}
		e := &env{id: id0, ctx: ctx, t: t, w: unitsWide(f.width.Get(t), f.unit.Get(t)), size: sizeOf(sp.c, t), hidden: f.hidden.Get(t), selected: selected, locale: loc, rtl: i18n.Dir(loc) == "rtl", slots: f.slots, texts: words}
		m := sp.build(e)
		if m.empty {
			m.desc = e.msg("ch.empty")
		}
		f.seq++
		m.seq, m.size = f.seq, drawn{e.w, e.size, e.rtl, f.unit.Peek()}
		for i := range m.own {
			m.own[i].seq = f.seq
		}
		return m
	})
	// Explicit stable series keys retain visibility across data reorder. Legacy
	// unkeyed series keep the prior reset-on-structure-change behavior.
	var previous []legendItem
	rx.WatchSync(ctx, func(t *rx.Track) {
		m := f.mm.Get(t)
		disabled := sp.c.IsDisabled(t)
		if !slices.Equal(previous, m.legend) {
			oldHidden := f.hidden.Peek()
			nextHidden := make([]bool, len(m.legend))
			for i, item := range m.legend {
				for j, old := range previous {
					if item.stable && old.stable && item.key == old.key && j < len(oldHidden) {
						nextHidden[i] = oldHidden[j]
						break
					}
				}
			}
			previous = m.legend
			f.hidden.Set(nextHidden)
			f.act.Set(pos{})
		} else if _, ok := m.at(f.act.Peek()); disabled || !ok {
			f.act.Set(pos{})
		}
	})
	legendKey := rx.NewMemo(ctx, func(t *rx.Track) string { return f.mm.Get(t).legendKey() })
	tableShape := rx.NewMemo(ctx, func(t *rx.Track) string { return f.mm.Get(t).table.shape() })

	id := f.id
	items := []h.Item{chFigure.Sheet(), h.ID(id), sp.c.SizeAttr(), h.Attr("data-chart", sp.kind)}
	if !sp.c.AriaLabel.Zero() {
		items = append(items, sp.c.AriaLabel.Attr(ctx, "aria-label"))
	} else if !sp.title.Zero() {
		items = append(items, h.Aria("labelledby", id+"-title"))
	} else {
		items = append(items, kit.Msg("ch.untitled").Attr(ctx, "aria-label"))
	}
	desc := id + "-auto"
	if !sp.c.Description.Zero() {
		desc = id + "-desc " + desc
	}
	items = append(items, h.Aria("describedby", desc))

	if !sp.title.Zero() || !sp.c.Description.Zero() {
		style := chCaption.Sheet()
		if sp.compact {
			style = chSr.Sheet()
		}
		caption := []h.Item{style}
		if !sp.title.Zero() {
			caption = append(caption, h.P(chTitle.Sheet(), h.ID(id+"-title"), sp.title.Node(ctx)))
		}
		if !sp.c.Description.Zero() {
			caption = append(caption, h.P(chDesc.Sheet(), h.ID(id+"-desc"), sp.c.Description.Node(ctx)))
		}
		items = append(items, h.Div(caption...))
	}
	items = append(items,
		f.legendNode(ctx, legendKey.Get, LegendTop),
		f.plotNode(ctx),
		f.legendNode(ctx, legendKey.Get, LegendBottom),
		h.Div(chSr.Sheet(), h.ID(id+"-auto"), h.Text(func(t *rx.Track) string { return f.mm.Get(t).desc })),
		h.Div(chSr.Sheet(), h.Role("status"), h.Aria("live", "polite"), h.Aria("atomic", "true"), h.Text(func(t *rx.Track) string {
			p := f.act.Get(t)
			if c, ok := f.mm.Get(t).at(p); ok && p.kbd {
				return c.say
			}
			return ""
		})),
		f.tableNode(ctx, tableShape.Get),
		hatchDefs(id), f.extraStyles())
	if speed := motionSpeed(sp.c.Motion); speed != "" {
		items = append(items, h.Attr("data-chart-motion", speed))
	}
	items = append(items, sp.c.MotionItems()...)
	items = append(items, sp.c.Attrs...)
	return sp.c.Themed(h.Figure(items...), true)
}

// name is the plot's accessible name: the title and the kind of chart.
func (f *frame) name(ctx context.Context) rx.Getter[string] {
	title := f.sp.title
	if title.Zero() {
		title = f.sp.c.AriaLabel
	}
	if title.Zero() {
		title = kit.Msg("ch.untitled")
	}
	tg, kg := title.Getter(ctx), kit.Msg("ch.kind."+f.sp.kind).Getter(ctx)
	return func(t *rx.Track) string {
		return kit.Msg("ch.name", i18n.Str("title", tg(t)), i18n.Str("kind", kg(t))).Getter(ctx)(t)
	}
}

// unitsWide is how many units a plot of w px is wide. A plot that is too narrow for
// its large text keeps the least width a chart is laid out for, and is drawn smaller.
func unitsWide(w, unit float64) float64 { return math.Max(w/unit, math.Min(w, mt.widthMin)) }

// textUnit is the px a unit stands for when the text of an axis is size px high.
// Small differences are rounding, and no chart is worth drawing far from its size.
func textUnit(size float64) float64 {
	unit := math.Round(size/mt.tick*100) / 100
	if !finite(unit) || unit <= 0 || math.Abs(unit-1) < 0.03 {
		return 1
	}
	return math.Min(math.Max(unit, 0.5), 5)
}

// place is where an event happened, in the units of the plot.
func (f *frame) place(e h.Event) (x, y float64) {
	scale := unitsWide(f.width.Peek(), f.unit.Peek()) / f.width.Peek()
	return e.OffsetX() * scale, e.OffsetY() * scale
}

func (f *frame) disabled() bool { return f.sp.c.IsDisabled(rx.Untracked()) }

// plotNode is the focusable region holding the SVG.
func (f *frame) plotNode(ctx context.Context) h.Node {
	id := f.id
	entered := false
	region := h.ForSlice(func(t *rx.Track) []plotKey { return []plotKey{f.plotKey(t)} },
		func(k plotKey) plotKey { return k }, func(a, b plotKey) bool { return a == b },
		func(ctx context.Context, _ rx.Read[plotKey], _ rx.Read[int]) h.Node {
			first := !entered
			entered = true
			return f.svg(ctx, f.mm.Peek(), first)
		})
	disabled := func(t *rx.Track) string { return strconv.FormatBool(f.sp.c.IsDisabled(t)) }
	// The width of the probe is the size of the axis text, whatever set it.
	probe := h.Span(chProbe.Sheet(), h.Aria("hidden", "true"), h.OnMount(func(mctx context.Context, el *h.ElRef) {
		size := observers.ElementSize(mctx, el)
		rx.WatchSync(mctx, func(t *rx.Track) {
			if w := size(t).Width; w > 0 {
				f.unit.Set(textUnit(w))
			}
		})
	}))
	items := []h.Item{chPlot.Sheet(), h.ID(id + "-plot"), h.Role("group"), css.BindProp("--ch-unit", func(t *rx.Track) string { return num(f.unit.Get(t)) }),
		h.BindAttr("tabindex", func(t *rx.Track) string {
			if f.sp.c.IsDisabled(t) || f.mm.Get(t).empty {
				return "-1"
			}
			return "0"
		}),
		h.BindAttr("aria-label", f.name(ctx)),
		h.BindAttr("aria-describedby", func(t *rx.Track) string {
			if f.sp.c.IsDisabled(t) || f.mm.Get(t).empty {
				return id + "-auto"
			}
			return id + "-hint"
		}),
		h.BindAttr("data-disabled", disabled), h.BindAttr("aria-disabled", disabled),
		h.OnMount(func(mctx context.Context, el *h.ElRef) {
			size := observers.ElementSize(mctx, el)
			rx.WatchSync(mctx, func(t *rx.Track) {
				if w := math.Round(size(t).Width); w >= mt.widthMin {
					f.width.Set(w)
				}
			})
		}),
		h.OnKeyDown(f.keydown),
		h.OnFocus(func(h.Event) {
			if !f.disabled() && !f.act.Peek().on {
				f.set(f.mm.Peek().move(pos{}, 0, 0))
			}
		}),
		h.OnBlur(func(h.Event) { f.set(pos{}) }),
		region,
		h.OnClick(func(e h.Event) {
			if p, ok := f.mm.Peek().nearest(f.place(e)); ok {
				f.activateCell(p)
			}
		}),
		probe, h.Span(chSr.Sheet(), h.ID(id+"-hint"), kit.Msg("ch.hint").Node(ctx))}
	return h.Div(items...)
}

func (f *frame) activateCell(p pos) {
	if c, ok := f.mm.Peek().at(p); ok {
		f.activate(c)
	}
}

// set changes the active cell and tells OnActive.
func (f *frame) set(p pos) {
	if f.act.Peek() == p {
		return
	}
	f.act.Set(p)
	f.lag.Set(lag{})
	if c, ok := f.mm.Peek().at(p); ok {
		if f.sp.onActive != nil && (f.sp.onCell == nil || c.valid) {
			f.sp.onActive(activeOf(c))
		}
		if f.sp.onCell != nil {
			f.sp.onCell(HeatCell{Row: c.series, Column: c.index, Value: c.val, Valid: c.valid})
		}
	}
}

func activeOf(c cell) Active {
	return Active{Series: c.series, Index: c.index, Key: c.key, SeriesKey: c.seriesKey, Label: c.head, Value: c.val}
}

func (f *frame) activate(c cell) {
	if !f.disabled() && f.sp.onActivate != nil {
		f.sp.onActivate(activeOf(c))
	}
	if !f.disabled() && f.sp.onPoint != nil {
		f.sp.onPoint(ScatterPoint{Point: Point{X: c.xval, Y: c.val}, Series: c.series, Index: c.index, Weight: c.weight, HasWeight: c.hasWeight})
	}
}

// keydown moves through the cells: Left and Right along a series, Up and Down
// between series (the other way round when the categories run down the page),
// Home and End to the ends, Escape to leave.
func (f *frame) keydown(e h.Event) {
	if f.disabled() || e.CtrlKey() || e.MetaKey() || e.AltKey() {
		return
	}
	m := f.mm.Peek()
	if m.empty {
		return
	}
	p := f.act.Peek()
	dx, dy, handled := 0, 0, true
	switch e.Key() {
	case "ArrowRight":
		dx = 1
	case "ArrowLeft":
		dx = -1
	case "ArrowDown":
		dy = 1
	case "ArrowUp":
		dy = -1
	case "Home", "End":
		p = m.move(p, 0, 0)
		p.i = 0
		if e.Key() == "End" && p.on {
			p.i = len(m.grid[p.s]) - 1
		}
		f.set(p)
		e.PreventDefault()
		return
	case "Escape":
		f.set(pos{})
		return
	case "Enter", " ":
		if c, ok := m.at(p); ok {
			f.activate(c)
			e.PreventDefault()
		}
		return
	default:
		handled = false
	}
	if !handled {
		return
	}
	if m.vkeys {
		dx, dy = dy, dx
	} else if m.flip {
		dx = -dx
	}
	e.PreventDefault()
	f.set(m.move(p, dx, dy))
}

// pointer activates the cell nearest the pointer.
func (f *frame) pointer(e h.Event) {
	if f.disabled() {
		return
	}
	if p, ok := f.mm.Peek().nearest(f.place(e)); ok {
		f.set(p)
	}
}

// svg draws the plot. The marks are those of m; in the browser every later model
// updates them (stage), and what is around them follows the model.
func (f *frame) svg(ctx context.Context, m *model, first bool) h.Node {
	now := f.mm.Get
	items := []h.Item{chSvg.Sheet(), h.BindAttr("viewBox", func(t *rx.Track) string { return "0 0 " + num(now(t).w) + " " + num(now(t).h) }),
		h.Attr("focusable", "false"), h.Aria("hidden", "true")}
	draw := ""
	if first && f.sp.c.Motion.Preset == kit.MotionDefault {
		items = append(items, h.Attr("data-enter", "true"))
		draw = "ltr"
		if m.size.rtl {
			draw = "rtl"
		}
	}
	marks := make([]h.Item, 0, len(m.body)+1)
	own, way := rx.NewEqual(m.own, func(a, b []ownMark) bool { return len(a) == 0 && len(b) == 0 }), rx.New(1.0)
	var entered *func() // nil without an entrance
	if draw != "" {
		end := func() {}
		entered = &end
		marks = append(marks, h.OnAnimationEnd(func(h.Event) { end() }))
	}
	marks = append(marks, h.OnMount(func(ctx context.Context, el *h.ElRef) { f.follow(ctx, el, m, own, way, entered) }))
	for _, k := range m.body {
		marks = append(marks, k.node(draw))
	}
	items = append(items, h.G(marks...), ownLayer(own.Get, way.Get), f.activeLayer(m.cross),
		h.SVGRect(chHit.Sheet(), h.Attr("x", "0"), h.Attr("y", "0"), h.BindAttr("width", func(t *rx.Track) string { return num(now(t).w) }), h.BindAttr("height", func(t *rx.Track) string { return num(now(t).h) }),
			h.OnPointerMove(f.pointer, h.Throttle(ds.Duration("--fw-delay-short"))), h.OnPointerDown(f.pointer),
			h.OnPointerLeave(func(h.Event) {
				if !f.act.Peek().kbd {
					f.set(pos{})
				}
			})))
	return h.Svg(items...)
}

// activeLayer is the crosshair, the outline or dot and the tooltip, all bound
// to the active cell so moving through the data redraws nothing else.
func (f *frame) activeLayer(cross bool) h.Node {
	cur := func(t *rx.Track) (cell, bool) {
		c, ok := f.mm.Get(t).at(f.act.Get(t))
		if l := f.lag.Get(t); ok && l.on {
			c.x, c.y, c.hl = l.x, l.y, l.hl
		}
		return c, ok
	}
	val := func(read func(c cell) string) rx.Getter[string] {
		return func(t *rx.Track) string {
			if c, ok := cur(t); ok {
				return read(c)
			}
			return ""
		}
	}
	items := []h.Item{chLayer.Sheet(), h.BindAttr("data-on", func(t *rx.Track) string { _, ok := cur(t); return strconv.FormatBool(ok) }),
		feedback.Enter(f.sp.c, func(t *rx.Track) bool { _, ok := cur(t); return ok }, "scale")}
	if cross {
		items = append(items, h.Line(chCross.Sheet(), h.BindAttr("y1", func(t *rx.Track) string { return num(f.mm.Get(t).plot[1]) }), h.BindAttr("y2", func(t *rx.Track) string { return num(f.mm.Get(t).plot[3]) }),
			h.BindAttr("x1", val(func(c cell) string { return num(c.x) })), h.BindAttr("x2", val(func(c cell) string { return num(c.x) }))))
	}
	items = append(items,
		h.Path(chHl.Sheet(), h.BindAttr("d", val(func(c cell) string { return c.hl }))),
		h.Circle(chDot.Sheet(), h.BindAttr("cx", val(func(c cell) string { return num(c.x) })), h.BindAttr("cy", val(func(c cell) string { return num(c.y) })),
			h.BindAttr("r", val(func(c cell) string {
				if c.hl != "" {
					return "0"
				}
				return num(mt.pointActive)
			}))))
	// The tooltip stands at the cell's place in the data, not on a mark that is
	// still moving, so its text is never in motion.
	box := func(t *rx.Track) (x, y, w, hgt float64, ok bool) {
		m := f.mm.Get(t)
		c, ok := m.at(f.act.Get(t))
		if ok {
			x, y, w, hgt = tipBox(m, c)
		}
		return x, y, w, hgt, ok
	}
	bound := func(read func(x, y, w, hgt float64) string) rx.Getter[string] {
		return func(t *rx.Track) string {
			if x, y, w, hgt, ok := box(t); ok {
				return read(x, y, w, hgt)
			}
			return ""
		}
	}
	items = append(items, h.G(h.BindAttr("transform", bound(func(x, y, _, _ float64) string { return "translate(" + num(x) + " " + num(y) + ")" })),
		h.SVGRect(chTipBg.Sheet(), h.Attr("rx", num(ds.Pixels("--fw-radius-sm"))),
			h.BindAttr("width", bound(func(_, _, w, _ float64) string { return num(w) })),
			h.BindAttr("height", bound(func(_, _, _, hgt float64) string { return num(hgt) }))),
		h.Elem("text", chTipHd.Sheet(), hnum("x", mt.tipPd), hnum("y", mt.tipPd+mt.tick/2), h.Attr("dominant-baseline", "central"), h.Text(val(func(c cell) string { return c.head }))),
		h.Elem("text", chTipTx.Sheet(), hnum("x", mt.tipPd), hnum("y", mt.tipPd+mt.tick+mt.tight+mt.label/2), h.Attr("dominant-baseline", "central"), h.Text(val(func(c cell) string { return c.line })))))
	return h.G(items...)
}

// tipBox sizes and places the tooltip beside a cell, inside the chart.
func tipBox(m *model, c cell) (x, y, w, hgt float64) {
	w = math.Min(math.Max(textW(c.head, mt.tick), textW(c.line, mt.label))+2*mt.tipPd, mt.tipMax)
	hgt = 2*mt.tipPd + mt.tick + mt.tight + mt.label
	off := mt.gap * 2
	x, y = c.x+off, c.y-hgt-off
	if x+w > m.w-mt.tight {
		x = c.x - off - w
	}
	if y < mt.tight {
		y = c.y + off
	}
	x = math.Min(math.Max(x, mt.tight), math.Max(m.w-w-mt.tight, mt.tight))
	y = math.Min(math.Max(y, mt.tight), math.Max(m.h-hgt-mt.tight, mt.tight))
	return x, y, w, hgt
}
