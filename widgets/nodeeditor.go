package widgets

import (
	"context"
	"slices"
	"strconv"
	"strings"

	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// NodePort describes a typed input or output on a graph node.
type NodePort struct {
	ID        string
	Label     kit.Text
	Type      string
	Direction PortDirection
	Multiple  bool
}

// PortDirection identifies which way values flow through a port.
type PortDirection uint8

const (
	// PortInput receives a connection.
	PortInput PortDirection = iota
	// PortOutput provides a connection.
	PortOutput
)

// EditorNode is a controlled node with stable ID, position and typed ports.
type EditorNode struct {
	ID    string
	Label kit.Text
	// Detail is a quiet second line under the label, such as "only spending". It
	// also describes the button that selects the node.
	Detail          kit.Text
	X, Y            int
	Inputs, Outputs []NodePort
	Details         func(context.Context) h.Node
}

// EditorEdge is a directed connection between output and input port IDs.
type EditorEdge struct {
	ID, FromNode, FromPort, ToNode, ToPort string
}

// EditorSnapshot is a detached copy of a graph that can be persisted and restored.
type EditorSnapshot struct {
	Nodes []EditorNode
	Edges []EditorEdge
}

// NodeEditorOpts configures the controlled graph, accessible inspector and
// non-drag editing actions. The host owns persistence and graph evaluation.
//
// ReadOnly shows the graph without letting anyone change it. Panning, zooming,
// focus and selecting a node still work, and the editing controls are not
// rendered. Move, Connect, Remove, Undo and Redo on the Ref are refused too. Restore
// still works, so the host can load another graph. A connection that is being made
// when ReadOnly turns on is dropped. Without ReadOnly nothing changes.
type NodeEditorOpts struct {
	kit.Common
	Label    kit.Text
	Nodes    []EditorNode
	Edges    []EditorEdge
	Selected *rx.Signal[string]
	// Lines draws the connections behind the nodes with EditorLinesDrawn. The
	// zero value lists them in the inspector only.
	Lines EditorLines
	// Compact shows the nodes in one column while it is true, each after the nodes
	// that lead into it, with ports and moves on the selected node only. Use it where
	// the editor is narrow. Nil is never compact.
	Compact          rx.Getter[bool]
	CanConnect       func(EditorNode, NodePort, EditorNode, NodePort) bool
	OnChange         func([]EditorNode, []EditorEdge)
	OnConnect        func(EditorEdge)
	OnDisconnect     func(EditorEdge)
	MinZoom, MaxZoom int
	ReadOnly         rx.Getter[bool]
	Ref              *NodeEditorRef
}

// NodeEditorRef exposes graph operations for toolbars, keyboard alternatives
// and hosts that restore or persist snapshots.
type NodeEditorRef struct {
	editor *nodeEditor
	bound  *rx.Signal[uint64] // changes when editor does; nil until someone tracks it
}

type nodeEditor struct {
	NodeEditorOpts
	nodes       *rx.Signal[[]EditorNode]
	edges       *rx.Signal[[]EditorEdge]
	undo, redo  *rx.Signal[[]nodeEditorSnapshot]
	zoom        *rx.Signal[int]
	panX, panY  *rx.Signal[int]
	connectFrom *rx.Signal[nodeEditorPortKey]
	status      *rx.Signal[string]
	restored    *rx.Signal[uint64]
	nodeRows    *rx.KeyedList[string, EditorNode]
	edgeRows    *rx.KeyedList[string, EditorEdge]
}

type nodeEditorSnapshot struct {
	nodes []EditorNode
	edges []EditorEdge
}

type nodeEditorPortKey struct{ node, port string }

var nodeEditorStyle = ds.Lazy{Build: func() css.Sheet {
	return css.Style(css.Decls("display: grid; grid-template-columns: minmax(0, 2fr) minmax(0, 1fr); gap: var(--fw-space-md); min-width: 0; color: var(--fw-fg)"),
		css.Media(ds.BelowMD, css.Decls("grid-template-columns: minmax(0, 1fr)")))
}}
var nodeEditorCanvas = ds.Lazy{Build: func() css.Sheet {
	return css.Style(css.Decls("display: grid; grid-template-columns: minmax(0, 1fr); gap: var(--fw-space-sm); align-content: start; min-width: 0; overflow: auto; padding: var(--fw-space-sm); border: var(--fw-line-default); border-radius: var(--fw-radius-md); background: var(--fw-surface)"))
}}
var nodeEditorNode = ds.Lazy{Build: func() css.Sheet {
	return css.Style(css.Decls("display: grid; grid-column: var(--w-ne-col); grid-row: var(--w-ne-row); gap: var(--fw-space-xs); min-width: 0; contain: inline-size; padding: var(--fw-space-sm); border: var(--fw-line-subtle); border-radius: var(--fw-radius-sm); background: var(--fw-bg); overflow-wrap: anywhere"), motion(css.Transition("var(--fw-transition-fill)")),
		css.AttrSel(`[data-selected="true"]`, css.Decls("border-color: var(--fw-focus); background: linear-gradient(var(--fw-accent-tint), var(--fw-accent-tint)) var(--fw-bg)")), ds.FocusRing)
}}

// Every column is at least one node wide, so a graph wider than its box scrolls. A
// node takes its width from the column and never the other way round.
var nodeEditorNodeList = ds.Lazy{Build: func() css.Sheet {
	return css.Style(css.Decls("display: grid; margin: 0; padding: 0; list-style: none; grid-template-columns: repeat(4, minmax(var(--fw-size-editor-node), 1fr)); grid-auto-columns: minmax(var(--fw-size-editor-node), 1fr); grid-auto-rows: minmax(var(--fw-touch-target), auto); align-items: start; gap: var(--fw-space-sm); min-width: 0"),
		css.AttrSel(`[data-lines="true"]`, css.Decls("position: relative; gap: var(--fw-space-lg)")),
		css.Media(ds.BelowMD, css.Decls("grid-template-columns: repeat(2, minmax(var(--fw-size-editor-node), 1fr))")),
		css.AttrSel(`[data-compact="true"]`, css.Decls("grid-template-columns: minmax(0, 1fr)")))
}}
var nodeEditorView = ds.Lazy{Build: func() css.Sheet {
	return css.Style(css.Decls("zoom: var(--w-ne-zoom, 100%); translate: var(--w-ne-pan-x, 0px) var(--w-ne-pan-y, 0px)"))
}}
var nodeEditorControls = ds.Lazy{Build: func() css.Sheet {
	return css.Style(css.Decls("display: flex; flex-wrap: wrap; align-items: center; gap: var(--fw-space-2xs)"))
}}
var nodeEditorEdges = ds.Lazy{Build: func() css.Sheet {
	return css.Style(css.Decls("display: grid; gap: var(--fw-space-xs); margin: 0; padding: 0; list-style: none; overflow-wrap: anywhere"))
}}

// The second line starts where the label in the button above it does.
var nodeEditorDetail = ds.Lazy{Build: func() css.Sheet {
	return css.Style(css.Decls("margin: 0; padding-inline: var(--fw-control-px-md); font-size: var(--fw-text-md); color: var(--fw-muted)"))
}}
var nodeEditorPanel = ds.Lazy{Build: func() css.Sheet {
	return css.Style(css.Decls("display: grid; align-content: start; gap: var(--fw-space-sm); min-width: 0; padding: var(--fw-space-sm); border: var(--fw-line-default); border-radius: var(--fw-radius-md); background: var(--fw-surface)"))
}}

// nodeEditorPanStep is how far one press of a pan button moves the canvas, in pixels.
func nodeEditorPanStep() int { return int(ds.Pixels("--fw-touch-target")) }

// NodeEditor renders a graph as a structured, keyboard and touch operable
// editor. Connections are selected from port buttons and can be removed in
// the inspector, so dragging is never required.
func NodeEditor(ctx context.Context, o NodeEditorOpts) h.Node {
	if ds.Dev {
		warn("NodeEditor", o.Common, o.problems())
	}
	if o.Label.Zero() {
		o.Label = nodeEditorText("label")
	}
	if o.MinZoom <= 0 {
		o.MinZoom = 50
	}
	if o.MaxZoom <= 0 {
		o.MaxZoom = 200
	}
	if o.MaxZoom < o.MinZoom {
		o.MaxZoom = o.MinZoom
	}
	o.Nodes = normalizeEditorNodes(o.Nodes)
	o.Edges = normalizeEditorEdges(o.Edges)
	if o.Selected == nil {
		o.Selected = rx.New("")
	}
	nodeRows := rx.NewKeyedListEqual(cloneEditorNodes(o.Nodes), func(n EditorNode) string { return n.ID }, nil)
	edgeRows := rx.NewKeyedList(cloneEditorEdges(o.Edges), func(edge EditorEdge) string { return edge.ID })
	e := &nodeEditor{NodeEditorOpts: o, nodes: rx.NewEqual(cloneEditorNodes(o.Nodes), nil), edges: rx.NewEqual(cloneEditorEdges(o.Edges), nil), undo: rx.NewEqual([]nodeEditorSnapshot{}, nil), redo: rx.NewEqual([]nodeEditorSnapshot{}, nil), zoom: rx.New(100), panX: rx.New(0), panY: rx.New(0), connectFrom: rx.New(nodeEditorPortKey{}), status: rx.New("select"), restored: rx.New(uint64(0)), nodeRows: nodeRows, edgeRows: edgeRows}
	if o.Ref != nil {
		o.Ref.bind(e)
	}
	id := o.ElementID(ctx, "node-editor")
	// Restored snapshots can reuse IDs with different ports, labels and detail
	// builders. Invalidate the structural bindings only when restoring a graph.
	return h.Key(e.restored.Get, func(ctx context.Context, _ uint64) h.Node { return e.render(ctx, id) })
}

// editable is the reactive "not read-only" test. A nil ReadOnly is always editable.
func (e *nodeEditor) editable(t *rx.Track) bool { return !e.readOnly(t) }

func (e *nodeEditor) readOnly(t *rx.Track) bool { return e.ReadOnly != nil && e.ReadOnly(t) }

// locked reports whether a mutation must refuse to change anything. Each
// mutation checks it before it touches the graph, the undo history or a callback.
func (e *nodeEditor) locked() bool { return e.readOnly(rx.Untracked()) }

// editOnly renders a control that changes the graph only while it is editable.
// Without ReadOnly it is always rendered.
func (e *nodeEditor) editOnly(ctx context.Context, then func(context.Context) h.Node) h.Node {
	if e.ReadOnly == nil {
		return then(ctx)
	}
	return h.If(e.editable, then)
}

// dropOpenEdit cancels a connection that was started before ReadOnly turned on.
func (e *nodeEditor) dropOpenEdit() {
	if e.connectFrom.Peek() == (nodeEditorPortKey{}) {
		return
	}
	e.connectFrom.Set(nodeEditorPortKey{})
	e.status.Set("select")
}

func (e *nodeEditor) render(ctx context.Context, id string) h.Node {
	o := e.NodeEditorOpts
	ref := &NodeEditorRef{editor: e}
	if o.ReadOnly != nil {
		rx.WatchSync(ctx, func(t *rx.Track) {
			if e.readOnly(t) {
				e.dropOpenEdit()
			}
		})
	}
	// The description is wired here, not by box, so it can name read-only too.
	common := o.Common
	common.Description = kit.Text{}
	root := box(ctx, common, id, nodeEditorStyle.Sheet())
	describedBy := ""
	if !o.Description.Zero() {
		describedBy = id + "-desc"
	}
	if o.ReadOnly != nil {
		describedBy = strings.TrimSpace(describedBy + " " + id + "-readonly")
		root = append(root, h.BindAttr("data-read-only", flag(o.ReadOnly)),
			h.Span(ds.SrOnly, h.ID(id+"-readonly"), h.Text(func(t *rx.Track) string {
				if e.readOnly(t) {
					return nodeEditorText("readOnly").Getter(ctx)(t)
				}
				return ""
			})))
	}
	if describedBy != "" {
		root = append(root, h.Aria("describedby", describedBy))
	}
	if o.Compact != nil {
		rx.WatchSync(ctx, func(t *rx.Track) {
			o.Compact(t)
			e.showNodes()
		})
	}
	root = append(root, h.Role("region"), o.Label.Attr(ctx, "aria-label"))
	root = append(root, h.Section(nodeEditorCanvas.Sheet(), nodeEditorText("canvas").Attr(ctx, "aria-label"),
		h.Div(nodeEditorControls.Sheet(),
			kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{Disabled: o.Disabled}, Label: nodeEditorText("zoomOut"), Variant: kit.Secondary, OnClick: func() { e.changeZoom(-10) }}),
			h.Text(func(t *rx.Track) string { return strconv.Itoa(e.zoom.Get(t)) + "%" }),
			kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{Disabled: o.Disabled}, Label: nodeEditorText("zoomIn"), Variant: kit.Secondary, OnClick: func() { e.changeZoom(10) }}),
			kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{Disabled: o.Disabled}, Label: nodeEditorText("fit"), Variant: kit.Secondary, OnClick: func() { ref.Fit() }}),
			kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{Disabled: o.Disabled}, Label: nodeEditorText("panLeft"), Variant: kit.Secondary, OnClick: func() { ref.Pan(-nodeEditorPanStep(), 0) }}),
			kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{Disabled: o.Disabled}, Label: nodeEditorText("panRight"), Variant: kit.Secondary, OnClick: func() { ref.Pan(nodeEditorPanStep(), 0) }}),
			kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{Disabled: o.Disabled}, Label: nodeEditorText("panUp"), Variant: kit.Secondary, OnClick: func() { ref.Pan(0, -nodeEditorPanStep()) }}),
			kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{Disabled: o.Disabled}, Label: nodeEditorText("panDown"), Variant: kit.Secondary, OnClick: func() { ref.Pan(0, nodeEditorPanStep()) }}),
			e.editOnly(ctx, func(ctx context.Context) h.Node { return e.historyButton(ctx, "undo", ref.CanUndo, ref.Undo) }),
			e.editOnly(ctx, func(ctx context.Context) h.Node { return e.historyButton(ctx, "redo", ref.CanRedo, ref.Redo) })),
		e.graph(ctx, ref)))
	root = append(root, h.Section(nodeEditorPanel.Sheet(), nodeEditorText("inspector").Attr(ctx, "aria-label"), h.H3(nodeEditorText("connections").Node(ctx)),
		h.Ul(nodeEditorEdges.Sheet(), h.For(e.edgeRows, func(ctx context.Context, row rx.Read[EditorEdge], _ rx.Read[int]) h.Node {
			edge := row.Peek()
			return h.Li(nodeEditorControls.Sheet(), h.Data("edge", edge.ID), h.Text(e.edgeText(ctx, "edge", edge)), e.editOnly(ctx, func(ctx context.Context) h.Node {
				return kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{Disabled: o.Disabled, AriaLabel: kit.Fn(e.removeText(ctx, edge))}, Label: nodeEditorText("remove"), Variant: kit.Danger, OnClick: func() { ref.Remove(edge.ID) }})
			}))
		})),
		h.Key(e.selected().Get, func(ctx context.Context, id string) h.Node {
			n, ok := editorNode(e.nodes.Peek(), id)
			if !ok {
				return h.Fragment()
			}
			if n.Details != nil {
				return n.Details(ctx)
			}
			return e.editOnly(ctx, func(ctx context.Context) h.Node { return h.P(nodeEditorText("help").Node(ctx)) })
		}),
		h.P(h.Attr("role", "status"), h.Attr("aria-live", "polite"), h.Text(func(t *rx.Track) string {
			// Every status is about editing.
			if e.readOnly(t) {
				return ""
			}
			return nodeEditorText(e.status.Get(t)).Getter(ctx)(t)
		}))))
	return o.Themed(h.Div(root...), true)
}

func (e *nodeEditor) historyButton(ctx context.Context, key string, can rx.Getter[bool], step func() bool) h.Node {
	return kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{Disabled: func(t *rx.Track) bool { return e.IsDisabled(t) || !can(t) }}, Label: nodeEditorText(key), Variant: kit.Secondary, OnClick: func() { step() }})
}

// graph renders the nodes, with the lines behind them when they are drawn.
func (e *nodeEditor) graph(ctx context.Context, ref *NodeEditorRef) h.Node {
	view := []h.Item{nodeEditorView.Sheet(),
		css.BindProp("--w-ne-zoom", func(t *rx.Track) string { return strconv.Itoa(e.zoom.Get(t)) + "%" }),
		css.BindProp("--w-ne-pan-x", func(t *rx.Track) string { return strconv.Itoa(e.panX.Get(t)) + "px" }),
		css.BindProp("--w-ne-pan-y", func(t *rx.Track) string { return strconv.Itoa(e.panY.Get(t)) + "px" })}
	list := []h.Item{nodeEditorNodeList.Sheet(), nodeEditorText("nodes").Attr(ctx, "aria-label")}
	if e.Compact != nil {
		root := &h.ElRef{}
		keepFocus(ctx, root, e.nodeRows.Keys)
		list = append(list, h.Ref(root), h.BindAttr("data-compact", flag(e.Compact)))
	}
	rows := h.For(e.nodeRows, func(ctx context.Context, row rx.Read[EditorNode], _ rx.Read[int]) h.Node {
		return e.node(ctx, ref, row)
	})
	if e.Lines != EditorLinesDrawn {
		return h.Ul(append(append(list, view...), rows)...)
	}
	return e.drawn(ctx, view, h.Ul(append(list, h.Data("lines", "true"), rows)...))
}

// node renders one node: the button that selects it, its second line, and the
// ports and moves while they are shown.
func (e *nodeEditor) node(ctx context.Context, ref *NodeEditorRef, row rx.Read[EditorNode]) h.Node {
	n := row.Peek()
	selected := flag(func(t *rx.Track) bool { return e.selected().Get(t) == n.ID })
	// One column places the nodes by their order in the document.
	track := func(at func(EditorNode) int) rx.Getter[string] {
		return func(t *rx.Track) string {
			if e.compact(t) {
				return "auto"
			}
			return strconv.Itoa(max(1, at(row.Get(t))+1))
		}
	}
	attrs, detail := []h.Item{h.BindAttr("aria-pressed", selected)}, h.Node(h.Fragment())
	if !n.Detail.Zero() {
		id := (kit.Common{}).ElementID(ctx, "node-detail")
		attrs = append(attrs, h.Aria("describedby", id))
		detail = h.P(nodeEditorDetail.Sheet(), h.ID(id), n.Detail.Node(ctx))
	}
	tools := func(ctx context.Context) h.Node {
		move := func(key string, dx, dy int) h.Node {
			return kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{Disabled: e.Disabled}, Label: editorAction(ctx, key, n), Variant: kit.Secondary, OnClick: func() { ref.Move(n.ID, dx, dy) }})
		}
		return h.Fragment(
			h.Div(nodeEditorControls.Sheet(), nodeEditorPorts(ctx, e, n, n.Inputs), nodeEditorPorts(ctx, e, n, n.Outputs)),
			h.Div(nodeEditorControls.Sheet(), move("moveLeft", -1, 0), move("moveRight", 1, 0), move("moveUp", 0, -1), move("moveDown", 0, 1)))
	}
	var shown h.Node
	if e.ReadOnly == nil && e.Compact == nil {
		shown = tools(ctx)
	} else {
		shown = h.If(e.toolsShown(n.ID), tools)
	}
	return h.Li(nodeEditorNode.Sheet(), h.Data("node", n.ID),
		css.BindProp("--w-ne-col", track(func(n EditorNode) int { return n.X })),
		css.BindProp("--w-ne-row", track(func(n EditorNode) int { return n.Y })),
		h.BindAttr("data-selected", selected),
		kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{Disabled: e.Disabled, Attrs: attrs}, Label: editorNodeLabel(n), Variant: kit.Ghost, OnClick: func() { e.selected().Set(n.ID) }}),
		detail, shown)
}

func nodeEditorPorts(ctx context.Context, e *nodeEditor, n EditorNode, ports []NodePort) h.Node {
	if len(ports) == 0 {
		return h.Fragment()
	}
	dir := "Inputs"
	if len(ports) > 0 && ports[0].Direction == PortOutput {
		dir = "Outputs"
	}
	items := []h.Item{h.Strong(nodeEditorText(strings.ToLower(dir)).Node(ctx))}
	for _, p := range ports {
		p := p
		label := editorPortLabel(p)
		verb := "chooseInput"
		if p.Direction == PortOutput {
			verb = "chooseOutput"
		}
		action, title, port := nodeEditorText(verb).Getter(ctx), editorNodeLabel(n).Getter(ctx), label.Getter(ctx)
		accessible := kit.Fn(func(t *rx.Track) string { return action(t) + " " + title(t) + " \u00b7 " + port(t) })
		items = append(items, kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{Disabled: e.Disabled, AriaLabel: accessible, Attrs: []h.Item{h.Data("port", n.ID+"/"+p.ID), h.Data("direction", verb)}}, Label: label, Variant: kit.Outline, OnClick: func() { e.activatePort(n, p) }}))
	}
	return h.Div(append([]h.Item{nodeEditorControls.Sheet()}, items...)...)
}

func (e *nodeEditor) selected() *rx.Signal[string] { return e.NodeEditorOpts.Selected }
func (e *nodeEditor) changeZoom(delta int) {
	v := e.zoom.Peek() + delta
	e.zoom.Set(max(e.MinZoom, min(e.MaxZoom, v)))
}
func (e *nodeEditor) activatePort(n EditorNode, p NodePort) {
	if e.locked() {
		return
	}
	if p.Direction == PortOutput {
		if e.connectFrom.Peek() == (nodeEditorPortKey{node: n.ID, port: p.ID}) {
			e.connectFrom.Set(nodeEditorPortKey{})
			e.status.Set("select")
			return
		}
		e.connectFrom.Set(nodeEditorPortKey{node: n.ID, port: p.ID})
		e.selected().Set(n.ID)
		e.status.Set("chooseInput")
		return
	}
	from := e.connectFrom.Peek()
	if from.node == "" {
		e.selected().Set(n.ID)
		e.status.Set("select")
		return
	}
	fi := slices.IndexFunc(e.nodes.Peek(), func(x EditorNode) bool { return x.ID == from.node })
	fn, ok := editorNode(e.nodes.Peek(), from.node)
	if !ok || fi < 0 {
		e.status.Set("connectRejected")
		return
	}
	fp, ok := editorPort(fn, from.port, PortOutput)
	if !ok || !e.connect(fn, fp, n, p) {
		e.status.Set("connectRejected")
		return
	}
	e.connectFrom.Set(nodeEditorPortKey{})
	e.status.Set("connected")
}
