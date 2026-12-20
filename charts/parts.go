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
	pats = append(pats, chDefs.Sheet(), at("focusable", "false"), h.Aria("hidden", "true"), at("width", "0"), at("height", "0"))
	defs := []h.Item{}
	for i, a := range hatchAngles {
		defs = append(defs, el("pattern", at("id", hatchID(id, i)), at("patternUnits", "userSpaceOnUse"), atf("width", mt.hatch), atf("height", mt.hatch),
			at("patternTransform", "rotate("+num(a)+")"),
			h.Line(at("x1", "0"), at("y1", "0"), at("x2", "0"), atf("y2", mt.hatch), at("stroke", "var(--fw-bg)"), atf("stroke-width", mt.hatch/3))))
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
		n := len(f.mm.Get(t).legend)
		show := want == LegendTop || want == LegendBottom || (want == LegendAuto && n > 1)
		eff := want
		if eff == LegendAuto {
			eff = LegendBottom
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
				btns = append(btns, f.legendButton(ctx, i, it))
			}
			return h.Div(btns...)
		})
}

func (f *frame) legendButton(ctx context.Context, i int, it legendItem) h.Node {
	disabled := f.sp.c.Disabled
	if !it.drawable {
		disabled = rx.Const(true)
	}
	visible := func(t *rx.Track) bool {
		hidden := f.hidden.Get(t)
		return it.drawable && (i >= len(hidden) || !hidden[i])
	}
	palette := seriesAttr(i)
	if it.stable {
		palette = keyedSeriesAttr(i, it.key)
	}
	if it.hasLineStyle && it.lineStyle.Palette >= 1 && it.lineStyle.Palette <= 8 {
		palette = at("data-s", strconv.Itoa(it.lineStyle.Palette))
	}
	if it.hasMarkerStyle && it.markerStyle.Palette >= 1 && it.markerStyle.Palette <= 8 {
		palette = at("data-s", strconv.Itoa(it.markerStyle.Palette))
	}
	sw := []h.Item{chSwatch.Sheet(), chSeries.Sheet(), palette, at("viewBox", "0 0 16 16"), at("focusable", "false"), h.Aria("hidden", "true"),
		h.BindAttr("data-off", func(t *rx.Track) string { return strconv.FormatBool(!visible(t)) }),
		feedback.Change(f.sp.c, visible, "fade")}
	if f.sp.boxy {
		sw = append(sw, h.SVGRect(chSolid.Sheet(), at("x", "1"), at("y", "1"), at("width", "14"), at("height", "14")),
			h.SVGRect(chHatch.Sheet(), at("x", "1"), at("y", "1"), at("width", "14"), at("height", "14"), at("fill", "url(#"+hatchID(f.id, paletteSlot(i, it.key))+")")))
	} else {
		line := []h.Item{at("x1", "0"), at("y1", "8"), at("x2", "16"), at("y2", "8")}
		if it.hasLineStyle {
			line = append(line, styleLineAttrs(it.lineStyle)...)
		}
		markerShape := MarkerDefault
		if it.hasMarkerStyle {
			markerShape = it.markerStyle.Shape
		}
		sw = append(sw, h.Line(append([]h.Item{chLine.Sheet()}, line...)...),
			h.Path(chMark.Sheet(), at("data-on", "true"), at("d", markerStylePath(i, markerShape, 8, 8, 3.5))))
	}
	return kit.Button(ctx, kit.ButtonOpts{
		Common:  kit.Common{ID: f.id + "-legend-" + strconv.Itoa(i), Size: kit.SizeSm, Disabled: disabled, Attrs: []h.Item{h.Svg(sw...)}},
		Label:   kit.Lit(it.name),
		Variant: kit.Ghost,
		Pressed: visible,
		OnClick: func() { f.toggleSeries(i) },
	})
}

func styleLineAttrs(style LineStyle) []h.Item {
	var attrs []h.Item
	if style.Weight == StrokeThin || style.Weight == StrokeStrong {
		attrs = append(attrs, at("data-weight", strconv.Itoa(int(style.Weight))))
	}
	if style.Dash != LineDashPalette {
		attrs = append(attrs, at("data-dash", strconv.Itoa(int(style.Dash))))
	}
	return attrs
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
// switch the table is still in the page, hidden visually.
func (f *frame) tableNode(ctx context.Context, key rx.Getter[string]) h.Node {
	id := f.id
	table := h.ForSlice(func(t *rx.Track) []string { return []string{key(t)} },
		func(s string) string { return s }, func(a, b string) bool { return a == b },
		func(_ context.Context, _ rx.Read[string], _ rx.Read[int]) h.Node {
			td := f.mm.Peek().table
			head := make([]h.Item, 0, len(td.head)+1)
			head = append(head, h.Th(chTh.Sheet(), at("scope", "col"), h.T(td.corner)))
			for _, s := range td.head {
				head = append(head, h.Th(chTh.Sheet(), at("scope", "col"), h.T(s)))
			}
			body := make([]h.Item, 0, len(td.rows))
			for _, r := range td.rows {
				cells := make([]h.Item, 0, len(r))
				rowIndex := len(body)
				for j, s := range r {
					if j == 0 {
						cells = append(cells, h.Th(chTd.Sheet(), at("scope", "row"), h.T(s)))
						continue
					}
					var content h.Node = h.T(s)
					if (f.sp.onActivate != nil || f.sp.onPoint != nil) && rowIndex < len(td.cells) && j-1 < len(td.cells[rowIndex]) {
						c := td.cells[rowIndex][j-1]
						if c.key != "" || c.head != "" {
							id := f.id + "-activate-" + strconv.Itoa(rowIndex) + "-" + strconv.Itoa(j)
							content = kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{ID: id, Size: kit.SizeSm, Disabled: f.sp.c.Disabled, AriaLabel: kit.Lit(c.say)},
								Label: kit.Lit(s), Variant: kit.Ghost, Pressed: rx.Const(c.selected), OnClick: func() { f.activate(c) }})
						}
					}
					cells = append(cells, h.Td(chTd.Sheet(), content))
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

func tableSwitch(ctx context.Context, id string, disabled rx.Getter[bool], open *rx.Signal[bool]) h.Node {
	sw := kit.Switch(ctx, kit.SwitchOpts{
		Common: kit.Common{ID: id + "-show", Size: kit.SizeSm, Disabled: disabled, Attrs: []h.Item{h.Aria("controls", id+"-table")}},
		Label:  kit.Msg("ch.showdata"), On: open,
	})
	return h.Div(chToolbar.Sheet(), sw)
}
