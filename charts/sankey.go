package charts

import (
	"context"
	"strconv"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// SankeyNode names a stage in a flow. Column is an optional zero-based
// horizontal position; nodes without a hint are placed by graph depth.
type SankeyNode struct {
	ID     string
	Label  kit.Text
	Column int
	// Slot pins the node, and the links that leave it, to palette colour 1 to 8.
	// Zero is automatic: a colour no other node holds while the palette has one
	// left. Use it to match a series of another chart, as with Values.Slot; a
	// value outside 1 to 8 is reported in development and ignored.
	Slot int
}

// SankeyLink connects two node IDs with a positive flow value.
type SankeyLink struct {
	Source, Target string
	Value          float64
}

// SankeyIssue describes an invalid link or a cyclic component in the flow.
type SankeyIssue struct {
	Link    int
	Message string
}

// SankeyTotals returns the inbound and outbound weight for every known node.
func SankeyTotals(nodes []SankeyNode, links []SankeyLink) (map[string]float64, map[string]float64) {
	in, out := make(map[string]float64, len(nodes)), make(map[string]float64, len(nodes))
	for _, n := range nodes {
		in[n.ID] = 0
		out[n.ID] = 0
	}
	for _, e := range links {
		if _, ok := out[e.Source]; !ok {
			continue
		}
		if _, ok := in[e.Target]; !ok {
			continue
		}
		if !finite(e.Value) || e.Value <= 0 {
			continue
		}
		out[e.Source] += e.Value
		in[e.Target] += e.Value
	}
	return in, out
}

// SankeyOpts configures an accessible weighted flow diagram.
type SankeyOpts struct {
	kit.Common
	Title kit.Text
	Nodes rx.Getter[[]SankeyNode]
	Links rx.Getter[[]SankeyLink]
	// FormatValue formats a link's value in the tooltip, the announcement and
	// the data table. Nil writes a number for the locale with up to two decimals.
	FormatValue func(float64) string
	OnActive    func(SankeyLink)
	OnActivate  func(SankeyLink) // explicit click, tap, Enter, Space or data-table action
}

// ValidateSankey checks endpoint integrity, positive finite weights and cycles.
// It reports all bad links and any cycle found among otherwise valid links.
func ValidateSankey(nodes []SankeyNode, links []SankeyLink) []SankeyIssue {
	ids := make(map[string]bool, len(nodes))
	var out []SankeyIssue
	for i, n := range nodes {
		if n.ID == "" || ids[n.ID] {
			out = append(out, SankeyIssue{i, "node ID is empty or duplicated"})
		}
		ids[n.ID] = true
	}
	graph := make(map[string][]string, len(nodes))
	for i, e := range links {
		if !ids[e.Source] || !ids[e.Target] {
			out = append(out, SankeyIssue{i, "unknown endpoint"})
			continue
		}
		if e.Source == e.Target {
			out = append(out, SankeyIssue{i, "cycle"})
			continue
		}
		if !finite(e.Value) || e.Value <= 0 {
			out = append(out, SankeyIssue{i, "value must be positive and finite"})
			continue
		}
		graph[e.Source] = append(graph[e.Source], e.Target)
	}
	state := map[string]uint8{}
	cycle := false
	var visit func(string)
	visit = func(id string) {
		state[id] = 1
		for _, next := range graph[id] {
			if state[next] == 1 {
				cycle = true
			} else if state[next] == 0 {
				visit(next)
			}
		}
		state[id] = 2
	}
	for id := range ids {
		if state[id] == 0 {
			visit(id)
		}
	}
	if cycle {
		out = append(out, SankeyIssue{-1, "cycle in flow graph"})
	}
	return out
}

// Sankey renders a weighted flow diagram with keyboard navigation and a data table.
func Sankey(ctx context.Context, o SankeyOpts) h.Node {
	if ds.Dev {
		warn("Sankey", o.Common, o.problems())
	}
	handler := func(fn func(SankeyLink)) func(Active) {
		if fn == nil || o.Links == nil {
			return nil
		}
		return func(a Active) {
			links := o.Links(rx.Untracked())
			if a.Index >= 0 && a.Index < len(links) {
				fn(links[a.Index])
			}
		}
	}
	return render(ctx, frameSpec{kind: "sankey", c: o.Common, title: o.Title, legend: LegendNone, toggle: true,
		onActive: handler(o.OnActive), onActivate: handler(o.OnActivate), build: o.build})
}

func (o SankeyOpts) build(e *env) *model {
	var nodes []SankeyNode
	var links []SankeyLink
	if o.Nodes != nil {
		nodes = o.Nodes(e.t)
	}
	if o.Links != nil {
		links = o.Links(e.t)
	}
	fv := o.FormatValue
	if fv == nil {
		fv = e.value
	}
	issues := ValidateSankey(nodes, links)
	labels := make(map[string]string, len(nodes))
	for _, n := range nodes {
		labels[n.ID] = n.ID
		if !n.Label.Zero() {
			labels[n.ID] = e.tx(n.Label)
		}
	}
	m := &model{w: e.w, h: e.height(), flip: e.rtl}
	m.table = tableData{corner: e.msg("ch.sankey.source"), head: []string{e.msg("ch.sankey.target"), e.msg("ch.value.col")}}
	// Invalid graphs have no consistent layout. Keep their diagnostics visible.
	if len(issues) > 0 || len(links) == 0 {
		m.desc = e.msg("ch.empty")
		if len(issues) > 0 {
			m.desc = e.msg("ch.sankey.issues", "n", strconv.Itoa(len(issues)))
		}
		m.body = []*mark{txt(st(chEmpty.Sheet()), m.w/2, m.h/2, "middle", m.desc)}
		m.empty = true
		return m
	}

	cols := sankeyColumns(nodes, links)
	counts := make(map[int]int)
	last, rows := 1, 1
	for _, n := range nodes {
		col := cols[n.ID]
		counts[col]++
		rows = max(rows, counts[col])
		last = max(last, col)
	}
	pad := mt.pad
	step := (m.w - 2*pad) / float64(last)
	m.h = max(m.h, float64(rows)*(mt.label*3+2*pad))
	type point struct{ x, y float64 }
	points := make(map[string]point, len(nodes))
	next := make(map[int]int)
	for _, n := range nodes {
		col := cols[n.ID]
		x := pad + float64(col)*step
		if e.rtl {
			x = m.w - x
		}
		y := (float64(next[col]) + 0.5) * m.h / float64(counts[col])
		points[n.ID] = point{x, y}
		next[col]++
	}
	peak := 0.0
	for _, link := range links {
		peak = max(peak, link.Value)
	}
	nodeKeys, nodePins := make([]string, len(nodes)), make([]int, len(nodes))
	for i, n := range nodes {
		nodeKeys[i], nodePins[i] = n.ID, n.Slot
	}
	nodeSlots := e.seriesSlots(nodeKeys, nodePins)
	slotOf := make(map[string]int, len(nodes))
	for i, n := range nodes {
		slotOf[n.ID] = nodeSlots[i]
	}
	row := make([]cell, 0, len(links))
	for i, link := range links {
		a, b := points[link.Source], points[link.Target]
		mid := (a.x + b.x) / 2
		d := "M " + num(a.x) + " " + num(a.y) + " C " + num(mid) + " " + num(a.y) + " " + num(mid) + " " + num(b.y) + " " + num(b.x) + " " + num(b.y)
		thick := max(2, mt.label*1.5*link.Value/peak)
		m.body = append(m.body, mGroup(st(chSeries.Sheet()), seriesAttr(slotOf[link.Source]), markKey(link.Source+"\x00"+link.Target), moving,
			mPath(at("d", d), at("fill", "none"), at("stroke", "var(--s)"), atf("stroke-width", thick), at("stroke-opacity", "var(--fw-opacity-pulse)"))))
		from, to, value := labels[link.Source], labels[link.Target], fv(link.Value)
		say := e.msg("ch.sankey.link", "source", from, "target", to, "value", value)
		c := cell{x: mid, y: (a.y + b.y) / 2, hl: d, head: from, line: to + " " + value, say: say, index: i, val: link.Value, valid: true, key: strconv.Itoa(i)}
		row = append(row, c)
		m.table.rows = append(m.table.rows, []string{from, to, value})
		m.table.cells = append(m.table.cells, []cell{{}, c})
	}
	for i, n := range nodes {
		p := points[n.ID]
		// The end columns' labels grow into the plot, whichever side they are on.
		anchor := "middle"
		if cols[n.ID] == 0 || cols[n.ID] == last {
			anchor = "start"
			if (cols[n.ID] == last) != e.rtl {
				anchor = "end"
			}
		}
		label := truncate(labels[n.ID], max(mt.label, step-mt.gap), mt.tick)
		m.body = append(m.body, mGroup(st(chSeries.Sheet()), seriesAttr(nodeSlots[i]), markKey(n.ID), moving,
			mRect(st(chSolid.Sheet()), atf("x", p.x-mt.tight), atf("y", p.y-mt.label), atf("width", 2*mt.tight), atf("height", 2*mt.label))),
			txt(st(chTick.Sheet()), p.x, p.y-mt.label-mt.gap, anchor, label, markKey(n.ID), moving))
	}
	m.grid = [][]cell{row}
	m.desc = e.msg("ch.sankey.table")
	return m
}

// sankeyColumns assigns each node after all its predecessors in a validated DAG.
func sankeyColumns(nodes []SankeyNode, links []SankeyLink) map[string]int {
	columns := make(map[string]int, len(nodes))
	pending := make(map[string]int, len(nodes))
	edges := make(map[string][]string, len(nodes))
	for _, link := range links {
		pending[link.Target]++
		edges[link.Source] = append(edges[link.Source], link.Target)
	}
	queue := make([]string, 0, len(nodes))
	for _, n := range nodes {
		columns[n.ID] = min(len(nodes), max(0, n.Column))
		if pending[n.ID] == 0 {
			queue = append(queue, n.ID)
		}
	}
	for len(queue) > 0 {
		src := queue[0]
		queue = queue[1:]
		for _, dst := range edges[src] {
			columns[dst] = max(columns[dst], columns[src]+1)
			pending[dst]--
			if pending[dst] == 0 {
				queue = append(queue, dst)
			}
		}
	}
	return columns
}

// SankeyCatalog returns the additional flow-chart strings for a locale.
// Merge its result into charts.Catalog(locale) when assembling the app bundle.
func SankeyCatalog(locale string) map[string]string {
	switch locale {
	case "es":
		return map[string]string{"ch.kind.sankey": "diagrama de flujo Sankey", "ch.sankey.link": "De {source} a {target}: {value}", "ch.sankey.source": "Origen", "ch.sankey.target": "Destino", "ch.sankey.table": "Datos de flujo", "ch.sankey.issues": "El flujo contiene {n} problemas de validación."}
	case "ar":
		return map[string]string{"ch.kind.sankey": "مخطط تدفق سانكي", "ch.sankey.link": "من {source} إلى {target}: {value}", "ch.sankey.source": "المصدر", "ch.sankey.target": "الوجهة", "ch.sankey.table": "بيانات التدفق", "ch.sankey.issues": "يحتوي التدفق على {n} من مشكلات التحقق."}
	default:
		return map[string]string{"ch.kind.sankey": "Sankey flow diagram", "ch.sankey.link": "{source} to {target}: {value}", "ch.sankey.source": "Source", "ch.sankey.target": "Target", "ch.sankey.table": "Flow data", "ch.sankey.issues": "Flow data has {n} validation issues."}
	}
}
