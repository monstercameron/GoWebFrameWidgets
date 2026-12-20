package charts

import (
	"context"
	"github.com/monstercameron/GoWebFrameWerks/css"
	"math"
	"strconv"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/i18n"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// SankeyNode names a stage in a flow. Column is an optional zero-based
// horizontal position; nodes without a hint are placed by graph depth.
type SankeyNode struct {
	ID     string
	Label  kit.Text
	Column int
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
	Title    kit.Text
	Nodes    rx.Getter[[]SankeyNode]
	Links    rx.Getter[[]SankeyLink]
	OnActive func(SankeyLink)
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

// Sankey renders weighted flows with a keyboard-traversable SVG and a visible
// data table, so flow values remain available without interpreting the drawing.
func Sankey(ctx context.Context, o SankeyOpts) h.Node {
	nodes, links := []SankeyNode(nil), []SankeyLink(nil)
	if o.Nodes != nil {
		nodes = o.Nodes(rx.Untracked())
	}
	if o.Links != nil {
		links = o.Links(rx.Untracked())
	}
	issues := ValidateSankey(nodes, links)
	idx := make(map[string]int, len(nodes))
	labels := make(map[string]string, len(nodes))
	for i, n := range nodes {
		idx[n.ID] = i
		labels[n.ID] = n.ID
		if !n.Label.Zero() {
			labels[n.ID] = n.Label.Getter(ctx)(rx.Untracked())
		}
	}
	cols := make([]int, len(nodes))
	depth := make([]int, len(nodes))
	for pass := 0; pass < len(nodes); pass++ {
		changed := false
		for _, e := range links {
			a, aok := idx[e.Source]
			b, bok := idx[e.Target]
			if aok && bok && depth[b] < depth[a]+1 && depth[b] < len(nodes) {
				depth[b] = depth[a] + 1
				changed = true
			}
		}
		if !changed {
			break
		}
	}
	maxCol := 1
	for i, n := range nodes {
		cols[i] = depth[i]
		if n.Column > 0 {
			cols[i] = n.Column
		}
		maxCol = max(maxCol, cols[i])
	}
	width, height := 640.0, max(150.0, float64(len(nodes))*46)
	x := func(i int) float64 { return 35 + float64(cols[i])*570/float64(maxCol) }
	y := func(i int) float64 { return 28 + float64(i)*min(42, (height-40)/float64(max(1, len(nodes)-1))) }
	items := []h.Item{h.Attr("role", "group"), kit.Msg("ch.kind.sankey").Attr(ctx, "aria-label")}
	items = append(items, h.Svg(h.Attr("viewBox", "0 0 "+num(width)+" "+num(height)), h.Attr("preserveAspectRatio", "xMidYMid meet"), h.Attr("width", "100%"),
		func() h.Node {
			var children []h.Item
			for i, e := range links {
				a, aok := idx[e.Source]
				b, bok := idx[e.Target]
				if !aok || !bok || !finite(e.Value) || e.Value <= 0 {
					continue
				}
				thick := math.Max(2, math.Sqrt(e.Value)*3)
				mid := (x(a) + x(b)) / 2
				d := "M " + num(x(a)) + " " + num(y(a)) + " C " + num(mid) + " " + num(y(a)) + " " + num(mid) + " " + num(y(b)) + " " + num(x(b)) + " " + num(y(b))
				children = append(children, h.Path(css.Style(css.Decls("fill: none; stroke: var(--fw-chart-1); stroke-opacity: var(--fw-opacity-pulse); stroke-width: "+num(thick))), h.Attr("d", d), h.Attr("tabindex", "0"), h.Attr("role", "graphics-symbol"), kit.Msg("ch.sankey.link", i18n.Str("source", labels[e.Source]), i18n.Str("target", labels[e.Target]), i18n.Str("value", strconv.FormatFloat(e.Value, 'f', -1, 64))).Attr(ctx, "aria-label"), h.OnFocus(func(h.Event) {
					if o.OnActive != nil {
						o.OnActive(links[i])
					}
				})))
			}
			for i, n := range nodes {
				children = append(children, h.SVGRect(css.Style(css.Decls("fill: var(--fw-chart-2); stroke: var(--fw-border-strong); stroke-width: var(--fw-border-width)")), h.Attr("x", num(x(i)-4)), h.Attr("y", num(y(i)-10)), h.Attr("width", "8"), h.Attr("height", "20")), txt(css.Style(css.Decls("fill: var(--fw-fg); font-size: var(--fw-text-sm)")), x(i)+8, y(i), "start", labels[n.ID]))
			}
			return h.G(children...)
		}()))
	rows := []h.Item{h.Tr(h.Th(kit.Msg("ch.sankey.source").Node(ctx)), h.Th(kit.Msg("ch.sankey.target").Node(ctx)), h.Th(kit.Msg("ch.value.col").Node(ctx)))}
	for _, e := range links {
		if _, a := idx[e.Source]; !a {
			continue
		}
		if _, b := idx[e.Target]; !b {
			continue
		}
		rows = append(rows, h.Tr(h.Td(h.T(labels[e.Source])), h.Td(h.T(labels[e.Target])), h.Td(h.T(strconv.FormatFloat(e.Value, 'f', -1, 64)))))
	}
	items = append(items, h.Table(css.Style(css.Decls("width: 100%; border-collapse: collapse")), h.Caption(kit.Msg("ch.sankey.table").Node(ctx)), h.Thead(rows[0]), h.Tbody(rows[1:]...)))
	if len(issues) > 0 {
		items = append(items, h.P(h.Attr("role", "status"), kit.Msg("ch.sankey.issues", i18n.Str("n", strconv.Itoa(len(issues)))).Node(ctx)))
	}
	if !o.Title.Zero() {
		items = append([]h.Item{o.Title.Node(ctx)}, items...)
	}
	return o.Themed(h.Figure(items...), true)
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
