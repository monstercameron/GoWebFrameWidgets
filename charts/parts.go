package charts

import (
	"context"
	"strconv"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/internal/feedback"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// hatchAngles are the directions of the hatch patterns, one for each palette
// colour, so the fills differ by texture as well as colour.
var hatchAngles = [8]float64{45, -45, 0, 90, 20, -20, 70, -70}

// hatchID is the id of a series' hatch pattern in the figure.
func hatchID(id string, series int) string { return id + "-hatch-" + strconv.Itoa(series%8+1) }

// hatchDefs defines the hatch patterns the fills and swatches refer to. The
// patterns only show in the contrast mode (--fw-chart-hatch).
func hatchDefs(id string) h.Node {
	pats := make([]h.Item, 0, 9)
	pats = append(pats, chDefs.Sheet(), h.Attr("focusable", "false"), h.Aria("hidden", "true"), h.Attr("width", "0"), h.Attr("height", "0"))
	defs := []h.Item{}
	for i, a := range hatchAngles {
		defs = append(defs, h.Elem("pattern", h.Attr("id", hatchID(id, i)), h.Attr("patternUnits", "userSpaceOnUse"), hnum("width", mt.hatch), hnum("height", mt.hatch),
			h.Attr("patternTransform", "rotate("+num(a)+")"),
			h.Line(h.Attr("x1", "0"), h.Attr("y1", "0"), h.Attr("x2", "0"), hnum("y2", mt.hatch), h.Attr("stroke", "var(--fw-bg)"), hnum("stroke-width", mt.hatch/3))))
	}
	return h.Svg(append(pats, h.Defs(defs...))...)
}

// legendNode is the legend: a button for each series that hides or shows it.
// It is rebuilt only when the entries change, so focus survives a toggle.
func (f *frame) legendNode(ctx context.Context, key rx.Getter[string], where LegendPos) h.Node {
	if f.sp.compact {
		return h.Fragment()
	}
	want := f.sp.legend
	return h.ForSlice(func(t *rx.Track) []string {
		m := f.mm.Get(t)
		n := len(m.legend)
		show := want == LegendTop || want == LegendBottom || (want == LegendAuto && n > 1) || (want == LegendInline && !m.inline)
		eff := want
		switch eff {
		case LegendAuto:
			eff = LegendBottom
		case LegendInline:
			eff = LegendTop
		}
		if n == 0 || !show || eff != where {
			return nil
		}
		return []string{key(t)}
	}, func(s string) string { return s }, func(a, b string) bool { return a == b },
		func(ctx context.Context, _ rx.Read[string], _ rx.Read[int]) h.Node {
			m := f.mm.Peek()
			btns := make([]h.Item, 0, len(m.legend)+3)
			btns = append(btns, chLegend.Sheet(), h.Role("group"), kit.Msg("ch.legend").Attr(ctx, "aria-label"))
			for i, it := range m.legend {
				btns = append(btns, f.legendButton(i, it))
			}
			return h.Div(btns...)
		})
}

func (f *frame) legendButton(i int, it legendItem) h.Node {
	disabled := f.sp.c.Disabled
	if !it.drawable {
		disabled = rx.Const(true)
	}
	visible := func(t *rx.Track) bool {
		hidden := f.hidden.Get(t)
		return it.drawable && (i >= len(hidden) || !hidden[i])
	}
	sw := []h.Item{chSwatch.Sheet(), chSeries.Sheet(), h.Attr("data-s", slotName(it.slot)), h.Attr("viewBox", "0 0 16 16"), h.Attr("focusable", "false"), h.Aria("hidden", "true"),
		h.BindAttr("data-off", func(t *rx.Track) string { return strconv.FormatBool(!visible(t)) }),
		feedback.Change(f.sp.c, visible, "fade")}
	if f.sp.boxy {
		sw = append(sw, h.SVGRect(chSolid.Sheet(), h.Attr("x", "1"), h.Attr("y", "1"), h.Attr("width", "14"), h.Attr("height", "14")),
			h.SVGRect(chHatch.Sheet(), h.Attr("x", "1"), h.Attr("y", "1"), h.Attr("width", "14"), h.Attr("height", "14"), h.Attr("fill", "url(#"+hatchID(f.id, it.slot)+")")))
	} else {
		line := []h.Item{h.Attr("x1", "0"), h.Attr("y1", "8"), h.Attr("x2", "16"), h.Attr("y2", "8")}
		if it.hasLineStyle {
			line = append(line, styleLineAttrs(it.lineStyle).items()...)
		}
		markerShape := MarkerDefault
		if it.hasMarkerStyle {
			markerShape = it.markerStyle.Shape
		}
		if fill := it.lineStyle.areaFill(); fill.on {
			sw = append(sw, h.SVGRect(append([]h.Item{chArea.Sheet(), h.Attr("x", "0"), h.Attr("y", "8"), h.Attr("width", "16"), h.Attr("height", "8")}, fill.attrs().items()...)...))
		}
		sw = append(sw, h.Line(append([]h.Item{chLine.Sheet()}, line...)...),
			h.Path(chMark.Sheet(), h.Attr("data-on", "true"), h.Attr("d", markerStylePath(i, markerShape, 8, 8, 3.5))))
	}
	entry := []h.Item{chEntry.Sheet(), h.ID(f.id + "-legend-" + strconv.Itoa(i)), h.Type("button"),
		h.BindAttr("aria-pressed", func(t *rx.Track) string { return strconv.FormatBool(visible(t)) }),
		h.Click(func() { f.toggleSeries(i) }), h.Svg(sw...), h.Span(h.T(it.name))}
	if disabled != nil {
		entry = append(entry, h.DisabledIf(disabled))
	}
	return h.Button(entry...)
}

func styleLineAttrs(style LineStyle) attrList {
	var list attrList
	if style.Weight == StrokeThin || style.Weight == StrokeStrong {
		list = append(list, at("data-weight", strconv.Itoa(int(style.Weight))))
	}
	if style.Dash != LineDashPalette {
		list = append(list, at("data-dash", strconv.Itoa(int(style.Dash))))
	}
	return list
}

// toggleSeries hides or shows a series. The last visible series stays.
func (f *frame) toggleSeries(i int) {
	m := f.mm.Peek()
	if f.disabled() || i < 0 || i >= len(m.legend) || !m.legend[i].drawable {
		return
	}
	next := make([]bool, len(m.legend))
	copy(next, f.hidden.Peek())
	shown := 0
	for j, it := range m.legend {
		if it.drawable && !next[j] {
			shown++
		}
	}
	if !next[i] && shown <= 1 {
		return
	}
	next[i] = !next[i]
	f.set(pos{})
	f.hidden.Set(next)
	if f.sp.onToggle != nil {
		f.sp.onToggle(i, !next[i])
	}
}

// tableNode is the data table, plus the switch that shows it. Without the
// switch the table is still in the page, hidden visually. Its cells are bound to
// the model, so a change of the data only writes the texts that differ, and a
// focused button stays; the table is made again when its shape changes.
func (f *frame) tableNode(ctx context.Context, shape rx.Getter[string]) h.Node {
	id := f.id
	table := h.ForSlice(func(t *rx.Track) []string { return []string{shape(t)} },
		func(s string) string { return s }, func(a, b string) bool { return a == b },
		func(_ context.Context, _ rx.Read[string], _ rx.Read[int]) h.Node {
			td := f.mm.Peek().table
			head := make([]h.Item, 0, len(td.head)+1)
			head = append(head, h.Th(chTh.Sheet(), h.Attr("scope", "col"), h.Text(func(t *rx.Track) string { return f.mm.Get(t).table.corner })))
			for j := range td.head {
				head = append(head, h.Th(chTh.Sheet(), h.Attr("scope", "col"), h.Text(func(t *rx.Track) string { return textAt(f.mm.Get(t).table.head, j) })))
			}
			body := make([]h.Item, 0, len(td.rows))
			for i, r := range td.rows {
				cells := make([]h.Item, 0, len(r))
				for j := range r {
					text := func(t *rx.Track) string {
						if rows := f.mm.Get(t).table.rows; i < len(rows) {
							return textAt(rows[i], j)
						}
						return ""
					}
					switch {
					case j == 0:
						cells = append(cells, h.Th(chTd.Sheet(), h.Attr("scope", "row"), h.Text(text)))
					case f.sp.activates() && td.cellAt(i, j-1).named():
						at := func(t *rx.Track) cell { return f.mm.Get(t).table.cellAt(i, j-1) }
						cells = append(cells, h.Td(chTd.Sheet(), kit.Button(ctx, kit.ButtonOpts{
							Common: kit.Common{ID: id + "-activate-" + strconv.Itoa(i) + "-" + strconv.Itoa(j), Size: kit.SizeSm, Disabled: f.sp.c.Disabled,
								AriaLabel: kit.Fn(func(t *rx.Track) string { return at(t).say })},
							Label: kit.Fn(text), Variant: kit.Ghost, Pressed: func(t *rx.Track) bool { return at(t).selected },
							OnClick: func() { f.activate(at(rx.Untracked())) }})))
					default:
						cells = append(cells, h.Td(chTd.Sheet(), h.Text(text)))
					}
				}
				body = append(body, h.Tr(cells...))
			}
			caption := kit.Msg("ch.data").Node(ctx)
			if !f.sp.title.Zero() {
				caption = f.sp.title.Node(ctx)
			}
			return h.Table(chTable.Sheet(), h.Caption(chCap.Sheet(), caption), h.Thead(h.Tr(head...)), h.Tbody(body...))
		})
	items := []h.Item{h.Div(chTableWrap.Sheet(), h.ID(id+"-table"),
		h.BindAttr("data-open", func(t *rx.Track) string { return strconv.FormatBool(f.open.Get(t)) }), table)}
	if !f.sp.toggle {
		return h.Fragment(items...)
	}
	return h.Fragment(tableSwitch(ctx, id, f.sp.c.Disabled, f.open), items[0])
}

// textAt is the text at an index of a table that may have changed its size.
func textAt(list []string, i int) string {
	if i < len(list) {
		return list[i]
	}
	return ""
}

func tableSwitch(ctx context.Context, id string, disabled rx.Getter[bool], open *rx.Signal[bool]) h.Node {
	sw := kit.Switch(ctx, kit.SwitchOpts{
		Common: kit.Common{ID: id + "-show", Size: kit.SizeSm, Disabled: disabled, Attrs: []h.Item{h.Aria("controls", id+"-table")}},
		Label:  kit.Msg("ch.showdata"), On: open,
	})
	return h.Div(chToolbar.Sheet(), sw)
}
