package charts

import (
	"context"
	"math"
	"slices"
	"strconv"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// TreemapNode is a keyed part of a hierarchy. A node with children gets its
// value from their summed weights; Weight is used for leaf nodes.
type TreemapNode struct {
	ID       string
	Label    kit.Text
	Weight   float64
	Children []TreemapNode
}

// TreemapOpts parameterises Treemap.
type TreemapOpts struct {
	kit.Common
	Title       kit.Text
	Nodes       rx.Getter[[]TreemapNode]
	FormatValue func(float64) string
	OnActive    func(Active)
	OnDrilldown func(path []string)
}

// Treemap renders a keyboard-drillable hierarchy with stable node identities,
// computed parent totals and a matching accessible data table. Enter or Space
// opens the active node; the first cell at a nested level returns to its parent.
func Treemap(ctx context.Context, o TreemapOpts) h.Node {
	path := rx.NewEqual([]string(nil), slices.Equal[[]string])
	drill := func(a Active) {
		current := path.Peek()
		if a.Key == "@treemap-parent" {
			if len(current) > 0 {
				current = current[:len(current)-1]
			}
		} else {
			nodes := []TreemapNode(nil)
			if o.Nodes != nil {
				nodes = o.Nodes(rx.Untracked())
			}
			found := false
			var hasChildren func([]TreemapNode) bool
			hasChildren = func(list []TreemapNode) bool {
				for _, n := range list {
					if n.ID == a.Key {
						found = len(n.Children) > 0
						return true
					}
					if hasChildren(n.Children) {
						return true
					}
				}
				return false
			}
			hasChildren(nodes)
			if !found {
				return
			}
			current = append(append([]string(nil), current...), a.Key)
		}
		path.Set(current)
		if o.OnDrilldown != nil {
			o.OnDrilldown(slicesClone(current))
		}
	}
	return render(ctx, frameSpec{kind: "treemap", c: o.Common, title: o.Title,
		legend: LegendNone, boxy: true, onActive: o.OnActive, onActivate: drill,
		build: func(e *env) *model { return o.build(e, path.Get(e.t)) }})
}

func slicesClone(v []string) []string { return append([]string(nil), v...) }

type treemapEntry struct {
	node  TreemapNode
	label string
	key   string
	total float64
}

func (o TreemapOpts) build(e *env, path []string) *model {
	var roots []TreemapNode
	if o.Nodes != nil {
		roots = o.Nodes(e.t)
	}
	fv := o.FormatValue
	if fv == nil {
		fv = e.value
	}
	byID := make(map[string]TreemapNode)
	var index func([]TreemapNode)
	index = func(nodes []TreemapNode) {
		for _, n := range nodes {
			byID[n.ID] = n
			index(n.Children)
		}
	}
	index(roots)
	level := roots
	for _, id := range path {
		n, ok := byID[id]
		if !ok || len(n.Children) == 0 {
			path = path[:0]
			level = roots
			break
		}
		level = n.Children
	}
	entries := make([]treemapEntry, 0, len(level))
	for _, n := range level {
		label := n.ID
		if !n.Label.Zero() {
			label = e.tx(n.Label)
		}
		total := n.Weight
		if len(n.Children) > 0 {
			total = treemapTotal(n.Children)
		}
		entries = append(entries, treemapEntry{node: n, label: label, key: n.ID, total: total})
	}
	if len(path) > 0 {
		parent := byID[path[len(path)-1]]
		parentTotal := parent.Weight
		if len(parent.Children) > 0 {
			parentTotal = treemapTotal(parent.Children)
		}
		entries = append([]treemapEntry{{label: e.msg("ch.treemap.parent"), key: "@treemap-parent", total: parentTotal}}, entries...)
	}
	total := 0.0
	for _, it := range entries {
		if it.key != "@treemap-parent" && finite(it.total) && it.total > 0 {
			total += it.total
		}
	}
	m := &model{w: e.w, h: e.height(), hatch: true}
	m.table = tableData{corner: e.msg("ch.category"), head: []string{e.msg("ch.value.col"), e.msg("ch.treemap.share")}}
	for _, it := range entries {
		share := ""
		if it.key != "@treemap-parent" && total > 0 && finite(it.total) && it.total > 0 {
			share = e.percent(it.total / total)
		}
		m.table.rows = append(m.table.rows, []string{it.label, fv(it.total), share})
		m.table.cells = append(m.table.cells, []cell{{head: it.label, line: fv(it.total), say: e.say(it.label, "", fv(it.total)), key: it.key, index: len(m.table.cells), valid: true, val: it.total}})
	}
	m.desc = e.msg("ch.treemap.summary", "n", strconv.Itoa(len(level)), "total", fv(total))
	if total <= 0 {
		m.empty = true
		m.body = []*mark{txt(st(chEmpty.Sheet()), m.w/2, m.h/2, "middle", e.msg("ch.empty"))}
		return m
	}
	pad := mt.tight
	x0, y0, x1, y1 := pad, pad, m.w-pad, m.h-pad
	positive := make([]treemapEntry, 0, len(entries))
	for _, it := range entries {
		if it.key == "@treemap-parent" || finite(it.total) && it.total > 0 {
			positive = append(positive, it)
		}
	}
	boxes := treemapLayout(positive, x0, y0, x1, y1)
	if e.rtl {
		for key, b := range boxes {
			b.x = m.w - b.x - b.w
			boxes[key] = b
		}
	}
	row := make([]cell, 0, len(entries))
	body := make([]*mark, 0, len(positive))
	entryKeys := make([]string, len(entries))
	for i, it := range entries {
		entryKeys[i] = it.key
	}
	slots := e.seriesSlots(entryKeys, nil)
	for idx, it := range entries {
		if it.key == "@treemap-parent" {
			b := treemapBox{x: x0, y: y0, w: x1 - x0, h: mt.label + 2*mt.tight}
			hl := "M " + num(b.x) + " " + num(b.y) + " h " + num(b.w) + " v " + num(b.h) + " h -" + num(b.w) + " Z"
			row = append(row, cell{x: b.x + b.w/2, y: b.y + b.h/2, hl: hl, head: it.label, line: e.msg("ch.treemap.parent"), say: it.label, key: it.key, index: 0, valid: true})
			body = append(body, mGroup(st(chSeries.Sheet()), seriesAttr(slots[idx]), markKey(it.key), moving, mRect(st(chSolid.Sheet()), atf("x", b.x), atf("y", b.y), atf("width", b.w), atf("height", b.h)), el("text", st(chTick.Sheet()), atf("x", b.x+mt.tight), atf("y", b.y+mt.label), markText(it.label))))
			continue
		}
		b, shown := boxes[it.key]
		shareText := e.percent(0)
		if total > 0 && it.total > 0 {
			shareText = e.percent(it.total / total)
		}
		x, y := pad, pad
		if shown {
			x, y = b.x+b.w/2, b.y+b.h/2
		}
		hl := ""
		if shown {
			hl = "M " + num(b.x) + " " + num(b.y) + " h " + num(b.w) + " v " + num(b.h) + " h -" + num(b.w) + " Z"
		}
		row = append(row, cell{x: x, y: y, hl: hl, head: it.label, line: fv(it.total) + " (" + shareText + ")", say: e.say(it.label, "", fv(it.total)+", "+shareText), key: it.key, index: len(row), valid: true, val: it.total})
		if shown {
			body = append(body, mGroup(st(chSeries.Sheet()), seriesAttr(slots[idx]), markKey(it.key), moving,
				mRect(st(chSolid.Sheet()), atf("x", b.x), atf("y", b.y), atf("width", b.w), atf("height", b.h), at("data-selected", "false")),
				el("text", st(chTick.Sheet()), atf("x", b.x+mt.tight), atf("y", b.y+mt.label+mt.tight), at("text-anchor", "start"), markText(it.label)),
				el("text", st(chTick.Sheet()), atf("x", b.x+mt.tight), atf("y", b.y+mt.label+mt.gap), at("text-anchor", "start"), markText(fv(it.total)))))
		}
	}
	m.body = body
	m.grid = [][]cell{row}
	return m
}

func treemapTotal(nodes []TreemapNode) float64 {
	total := 0.0
	for _, n := range nodes {
		v := n.Weight
		if len(n.Children) > 0 {
			v = treemapTotal(n.Children)
		}
		if finite(v) && v > 0 {
			total += v
		}
	}
	return total
}

type treemapBox struct{ x, y, w, h float64 }

func treemapLayout(entries []treemapEntry, x0, y0, x1, y1 float64) map[string]treemapBox {
	boxes := make(map[string]treemapBox, len(entries))
	total := 0.0
	for _, it := range entries {
		if it.key == "@treemap-parent" {
			continue
		}
		total += math.Max(it.total, 0)
	}
	if total <= 0 {
		return boxes
	}
	if len(entries) > 0 && entries[0].key == "@treemap-parent" {
		y0 += mt.label + 2*mt.tight
	}
	var place func([]treemapEntry, float64, float64, float64, float64, float64)
	place = func(items []treemapEntry, left, top, right, bottom, sum float64) {
		if len(items) == 0 || sum <= 0 {
			return
		}
		if len(items) == 1 {
			boxes[items[0].key] = treemapBox{x: left, y: top, w: right - left, h: bottom - top}
			return
		}
		mid, acc := 0, 0.0
		for mid < len(items)-1 && acc+math.Max(items[mid].total, 0) < sum/2 {
			acc += math.Max(items[mid].total, 0)
			mid++
		}
		if mid == 0 {
			acc = math.Max(items[0].total, 0)
			mid = 1
		}
		fraction := acc / sum
		if right-left >= bottom-top {
			x := left + (right-left)*fraction
			place(items[:mid], left, top, x, bottom, acc)
			place(items[mid:], x, top, right, bottom, sum-acc)
		} else {
			y := top + (bottom-top)*fraction
			place(items[:mid], left, top, right, y, acc)
			place(items[mid:], left, y, right, bottom, sum-acc)
		}
	}
	clean := make([]treemapEntry, 0, len(entries))
	for _, it := range entries {
		if it.key != "@treemap-parent" && finite(it.total) && it.total > 0 {
			clean = append(clean, it)
		}
	}
	place(clean, x0, y0, x1, y1, total)
	return boxes
}

// TreemapCatalog returns the chart strings for the supplied locale.
func TreemapCatalog(locale string) map[string]string {
	switch locale {
	case "es":
		return map[string]string{"ch.kind.treemap": "mapa de árbol", "ch.treemap.parent": "Volver al grupo anterior", "ch.treemap.share": "Parte del total", "ch.treemap.summary": "{n} elementos, total {total}"}
	case "ar":
		return map[string]string{"ch.kind.treemap": "مخطط شجري", "ch.treemap.parent": "العودة إلى المجموعة السابقة", "ch.treemap.share": "الحصة من الإجمالي", "ch.treemap.summary": "{n} عناصر، الإجمالي {total}"}
	default:
		return map[string]string{"ch.kind.treemap": "treemap", "ch.treemap.parent": "Return to parent group", "ch.treemap.share": "Share of total", "ch.treemap.summary": "{n} items, total {total}"}
	}
}
