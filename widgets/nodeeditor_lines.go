package widgets

import (
	"context"
	"maps"
	"strconv"
	"strings"

	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/i18n"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
)

// EditorLines is how a NodeEditor shows the connections among the nodes.
type EditorLines string

// The connection lines.
const (
	// EditorLinesNone lists the connections in the inspector only. It is the zero value.
	EditorLinesNone EditorLines = ""
	// EditorLinesDrawn also draws them as lines with arrowheads behind the nodes,
	// with more room between the nodes for them. The lines of the selected node
	// stand out. They are hidden from screen readers, which have the inspector.
	EditorLinesDrawn EditorLines = "drawn"
)

// nodeEditorGap is the room between two nodes when lines run in it. The drawing
// measures in the same unit.
const nodeEditorGap = "--fw-space-lg"

// The lines are painted before the list, and the list is positioned so that the
// nodes cover them.
var nodeEditorStage = ds.Lazy{Build: func() css.Sheet {
	return css.Style(css.Decls("position: relative; min-width: min-content; padding: var(--fw-space-lg)"))
}}
var nodeEditorLines = ds.Lazy{Build: func() css.Sheet {
	return css.Style(css.Decls("position: absolute; inset: 0; width: 100%; height: 100%; overflow: visible; pointer-events: none; fill: none; stroke: var(--fw-muted); stroke-width: var(--fw-border-width-strong)"))
}}
var nodeEditorLine = ds.Lazy{Build: func() css.Sheet {
	return css.Style(css.AttrSel(`[data-selected="true"]`, css.Decls("stroke: var(--fw-focus); stroke-width: var(--fw-border-width-accent)")))
}}

// drawn puts the lines behind the list of nodes. View holds the zoom and the
// pan, which move both.
func (e *nodeEditor) drawn(ctx context.Context, view []h.Item, list h.Node) h.Node {
	stage := &h.ElRef{}
	drawing := rx.New(editorSize{})
	paths := rx.NewEqual(map[string]string{}, maps.Equal[map[string]string])
	resized := rx.New(uint64(0))
	measure := func() {
		d := e.measure(ctx, stage)
		drawing.Set(editorSize{d.width, d.height})
		paths.Set(d.lines(e.edges.Peek()))
	}
	rx.WatchSync(ctx, func(t *rx.Track) {
		e.nodes.Get(t)
		e.edges.Get(t)
		e.zoom.Get(t)
		e.compact(t)
		i18n.Locale(ctx)(t)
		resized.Get(t)
		// The nodes are where they belong once the change is on the page.
		rx.AfterCommit(ctx, measure)
	})
	return h.Div(append(view, nodeEditorStage.Sheet(), h.Ref(stage),
		h.OnMount(func(ctx context.Context, el *h.ElRef) {
			watchNodeSizes(ctx, el, func() { resized.Update(func(n uint64) uint64 { return n + 1 }) })
		}),
		h.Key(func(t *rx.Track) string { return edgeKey(e.edges.Get(t)) }, func(_ context.Context, _ string) h.Node {
			// A row of a list does not become an SVG element (FW-058), so the drawing is
			// made again when a connection comes or goes. All else sets attributes.
			items := []h.Item{nodeEditorLines.Sheet(), h.Aria("hidden", "true"), h.Attr("focusable", "false"), h.Attr("preserveAspectRatio", "none"),
				h.BindAttr("viewBox", func(t *rx.Track) string { return drawing.Get(t).viewBox() })}
			for _, edge := range e.edges.Peek() {
				items = append(items, h.Path(nodeEditorLine.Sheet(), h.Data("line", edge.ID),
					h.BindAttr("d", func(t *rx.Track) string { return paths.Get(t)[edge.ID] }),
					h.BindAttr("data-selected", flag(func(t *rx.Track) bool {
						node := e.selected().Get(t)
						return node != "" && (edge.FromNode == node || edge.ToNode == node)
					}))))
			}
			return h.Svg(items...)
		}),
		list)...)
}

// edgeKey changes when another set of edges, or another edge under an old ID, is on
// the page.
func edgeKey(edges []EditorEdge) string {
	var b strings.Builder
	for _, edge := range edges {
		for _, part := range [...]string{edge.ID, edge.FromNode, edge.ToNode} {
			b.WriteString(strconv.Quote(part))
		}
	}
	return b.String()
}

// editorSize is the size of the drawing without the zoom.
type editorSize struct{ width, height float64 }

func (s editorSize) viewBox() string {
	return "0 0 " + strconv.FormatFloat(max(s.width, 1), 'f', 1, 64) + " " + strconv.FormatFloat(max(s.height, 1), 'f', 1, 64)
}

// measure reads where the nodes are. The size of the drawing and the boxes come
// from the same measurement and the SVG is stretched over the stage, so the lines
// meet the nodes whatever zoom the browser counts in.
func (e *nodeEditor) measure(ctx context.Context, stage *h.ElRef) editorDrawing {
	scale := 100 / float64(max(1, e.zoom.Peek()))
	frame := stage.BoundingRect()
	d := editorDrawing{width: frame.Width * scale, height: frame.Height * scale, gap: ds.Pixels(nodeEditorGap), touch: ds.Pixels("--fw-touch-target"), rtl: rtl(ctx), boxes: map[string]editorBox{}}
	for _, el := range stage.FindAll("[data-node]") {
		r := el.BoundingRect()
		left, top := (r.Left-frame.Left)*scale, (r.Top-frame.Top)*scale
		d.boxes[el.Data("node")] = editorBox{left, top, left + r.Width*scale, top + r.Height*scale}
	}
	return d
}
