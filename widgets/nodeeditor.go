package widgets

import (
	"context"
	"slices"
	"strconv"
	"strings"

	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/i18n"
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
	ID              string
	Label           kit.Text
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
// rendered. Move, Connect, Remove and Undo on the Ref are refused too. Restore
// still works, so the host can load another graph. A connection that is being made
// when ReadOnly turns on is dropped. Without ReadOnly nothing changes.
type NodeEditorOpts struct {
	kit.Common
	Label            kit.Text
	Nodes            []EditorNode
	Edges            []EditorEdge
	Selected         *rx.Signal[string]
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
type NodeEditorRef struct{ editor *nodeEditor }

type nodeEditor struct {
	NodeEditorOpts
	nodes       *rx.Signal[[]EditorNode]
	edges       *rx.Signal[[]EditorEdge]
	undo        *rx.Signal[[]nodeEditorSnapshot]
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
	return css.Style(css.Decls("display: grid; gap: var(--fw-space-sm); align-content: start; min-width: 0; overflow: auto; padding: var(--fw-space-sm); border: var(--fw-line-default); border-radius: var(--fw-radius-md); background: var(--fw-surface)"))
}}
var nodeEditorNode = ds.Lazy{Build: func() css.Sheet {
	return css.Style(css.Decls("display: grid; grid-column: var(--w-ne-col); grid-row: var(--w-ne-row); gap: var(--fw-space-xs); min-width: 0; padding: var(--fw-space-sm); border: var(--fw-line-subtle); border-radius: var(--fw-radius-sm); background: var(--fw-bg); overflow-wrap: anywhere"), motion(css.Transition("var(--fw-transition-fill)")),
		css.AttrSel(`[data-selected="true"]`, css.Decls("border-color: var(--fw-focus); background: var(--fw-accent-tint)")), ds.FocusRing)
}}
var nodeEditorNodeList = ds.Lazy{Build: func() css.Sheet {
	return css.Style(css.Decls("display: grid; grid-template-columns: repeat(4, minmax(0, 1fr)); grid-auto-rows: minmax(var(--fw-touch-target), auto); align-items: start; gap: var(--fw-space-sm); min-width: 0; zoom: var(--w-ne-zoom, 100%); translate: var(--w-ne-pan-x, 0px) var(--w-ne-pan-y, 0px)"),
		css.Media(ds.BelowMD, css.Decls("grid-template-columns: repeat(2, minmax(0, 1fr))")))
}}
var nodeEditorControls = ds.Lazy{Build: func() css.Sheet {
	return css.Style(css.Decls("display: flex; flex-wrap: wrap; align-items: center; gap: var(--fw-space-2xs)"))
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
	e := &nodeEditor{NodeEditorOpts: o, nodes: rx.NewEqual(cloneEditorNodes(o.Nodes), nil), edges: rx.NewEqual(cloneEditorEdges(o.Edges), nil), undo: rx.NewEqual([]nodeEditorSnapshot{}, nil), zoom: rx.New(100), panX: rx.New(0), panY: rx.New(0), connectFrom: rx.New(nodeEditorPortKey{}), status: rx.New("select"), restored: rx.New(uint64(0)), nodeRows: nodeRows, edgeRows: edgeRows}
	if o.Ref != nil {
		o.Ref.editor = e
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
			e.editOnly(ctx, func(ctx context.Context) h.Node {
				return kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{Disabled: func(t *rx.Track) bool { return o.IsDisabled(t) || len(e.undo.Get(t)) == 0 }}, Label: nodeEditorText("undo"), Variant: kit.Secondary, OnClick: func() { ref.Undo() }})
			})),
		h.Ul(nodeEditorNodeList.Sheet(), nodeEditorText("nodes").Attr(ctx, "aria-label"),
			css.BindProp("--w-ne-zoom", func(t *rx.Track) string { return strconv.Itoa(e.zoom.Get(t)) + "%" }),
			css.BindProp("--w-ne-pan-x", func(t *rx.Track) string { return strconv.Itoa(e.panX.Get(t)) + "px" }),
			css.BindProp("--w-ne-pan-y", func(t *rx.Track) string { return strconv.Itoa(e.panY.Get(t)) + "px" }),
			h.For(e.nodeRows, func(ctx context.Context, row rx.Read[EditorNode], _ rx.Read[int]) h.Node {
				n := row.Peek()

				return h.Li(nodeEditorNode.Sheet(), h.Data("node", n.ID),
					css.BindProp("--w-ne-col", func(t *rx.Track) string {
						node := row.Get(t)
						return strconv.Itoa(max(1, node.X+1))
					}),
					css.BindProp("--w-ne-row", func(t *rx.Track) string {
						node := row.Get(t)
						return strconv.Itoa(max(1, node.Y+1))
					}),
					h.BindAttr("data-selected", func(t *rx.Track) string { return strconv.FormatBool(e.selected().Get(t) == n.ID) }),
					kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{Disabled: o.Disabled, Attrs: []h.Item{h.BindAttr("aria-pressed", func(t *rx.Track) string { return strconv.FormatBool(e.selected().Get(t) == n.ID) })}}, Label: editorNodeLabel(n), Variant: kit.Ghost, OnClick: func() { e.selected().Set(n.ID) }}),
					e.editOnly(ctx, func(ctx context.Context) h.Node {
						return h.Div(nodeEditorControls.Sheet(), nodeEditorPorts(ctx, e, n, n.Inputs), nodeEditorPorts(ctx, e, n, n.Outputs))
					}),
					e.editOnly(ctx, func(ctx context.Context) h.Node {
						return h.Div(nodeEditorControls.Sheet(),
							kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{Disabled: o.Disabled}, Label: editorAction(ctx, "moveLeft", n), Variant: kit.Secondary, OnClick: func() { ref.Move(n.ID, -1, 0) }}),
							kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{Disabled: o.Disabled}, Label: editorAction(ctx, "moveRight", n), Variant: kit.Secondary, OnClick: func() { ref.Move(n.ID, 1, 0) }}),
							kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{Disabled: o.Disabled}, Label: editorAction(ctx, "moveUp", n), Variant: kit.Secondary, OnClick: func() { ref.Move(n.ID, 0, -1) }}),
							kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{Disabled: o.Disabled}, Label: editorAction(ctx, "moveDown", n), Variant: kit.Secondary, OnClick: func() { ref.Move(n.ID, 0, 1) }}))
					}),
				)
			}))))
	root = append(root, h.Section(nodeEditorPanel.Sheet(), nodeEditorText("inspector").Attr(ctx, "aria-label"), h.H3(nodeEditorText("connections").Node(ctx)),
		h.Ul(h.For(e.edgeRows, func(ctx context.Context, row rx.Read[EditorEdge], _ rx.Read[int]) h.Node {
			edge := row.Peek()
			return h.Li(h.Data("edge", edge.ID), h.Text(func(t *rx.Track) string { i18n.Locale(ctx)(t); return editorEdgeName(ctx, e.nodes.Peek(), edge) }), e.editOnly(ctx, func(ctx context.Context) h.Node {
				return kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{Disabled: o.Disabled}, Label: kit.Fn(func(t *rx.Track) string { return nodeEditorText("remove").Getter(ctx)(t) + " " + edge.ID }), Variant: kit.Danger, OnClick: func() { ref.Remove(edge.ID) }})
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
		label := p.Label
		if label.Zero() {
			label = kit.Lit(p.ID)
		}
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
	fp, ok := editorPort(fn, from.port)
	if !ok || !e.connect(fn, fp, n, p) {
		e.status.Set("connectRejected")
		return
	}
	e.connectFrom.Set(nodeEditorPortKey{})
	e.status.Set("connected")
}

// Move changes a node's integer canvas position and records one undo step.
func (r *NodeEditorRef) Move(id string, dx, dy int) bool {
	if r == nil || r.editor == nil || r.editor.locked() {
		return false
	}
	e := r.editor
	nodes := cloneEditorNodes(e.nodes.Peek())
	i := slices.IndexFunc(nodes, func(n EditorNode) bool { return n.ID == id })
	if i < 0 {
		return false
	}
	e.pushUndo()
	nodes[i].X += dx
	nodes[i].Y += dy
	e.commit(nodes, e.edges.Peek())
	return true
}

// Pan moves the canvas by token-independent logical pixels. It does not alter
// node coordinates, so the host snapshot remains stable.
func (r *NodeEditorRef) Pan(dx, dy int) bool {
	if r == nil || r.editor == nil {
		return false
	}
	r.editor.panX.Set(r.editor.panX.Peek() + dx)
	r.editor.panY.Set(r.editor.panY.Peek() + dy)
	return true
}

// Zoom changes the canvas zoom by percentage points, clamped to configured bounds.
func (r *NodeEditorRef) Zoom(delta int) bool {
	if r == nil || r.editor == nil {
		return false
	}
	r.editor.changeZoom(delta)
	return true
}

// Fit takes panning back to the start of the graph and returns to 100% zoom (clamped by MinZoom and MaxZoom).
func (r *NodeEditorRef) Fit() bool {
	if r == nil || r.editor == nil {
		return false
	}
	e := r.editor
	e.panX.Set(0)
	e.panY.Set(0)
	e.zoom.Set(max(e.MinZoom, min(e.MaxZoom, 100)))
	return true
}

// Select makes a node the active inspector item.
func (r *NodeEditorRef) Select(id string) bool {
	if r == nil || r.editor == nil {
		return false
	}
	_, ok := editorNode(r.editor.nodes.Peek(), id)
	if !ok {
		return false
	}
	r.editor.selected().Set(id)
	return true
}

// Selected returns the currently selected node ID.
func (r *NodeEditorRef) Selected() string {
	if r == nil || r.editor == nil {
		return ""
	}
	return r.editor.selected().Peek()
}

// Connect adds a compatible output-to-input edge unless the host vetoes it.
func (r *NodeEditorRef) Connect(fromNode, fromPort, toNode, toPort string) bool {
	if r == nil || r.editor == nil || r.editor.locked() {
		return false
	}
	a, ok := editorNode(r.editor.nodes.Peek(), fromNode)
	if !ok {
		return false
	}
	b, ok := editorNode(r.editor.nodes.Peek(), toNode)
	if !ok {
		return false
	}
	p, ok := editorPort(a, fromPort)
	if !ok {
		return false
	}
	q, ok := editorPort(b, toPort)
	if !ok {
		return false
	}
	return r.editor.connect(a, p, b, q)
}

// Remove removes an edge by ID, including edges restored from a snapshot.
func (r *NodeEditorRef) Remove(id string) bool {
	if r == nil || r.editor == nil || r.editor.locked() {
		return false
	}
	e := r.editor
	edges := cloneEditorEdges(e.edges.Peek())
	i := slices.IndexFunc(edges, func(x EditorEdge) bool { return x.ID == id })
	if i < 0 {
		return false
	}
	removed := edges[i]
	e.pushUndo()
	edges = slices.Delete(edges, i, i+1)
	e.commit(e.nodes.Peek(), edges)
	if e.OnDisconnect != nil {
		e.OnDisconnect(removed)
	}
	return true
}

// Undo restores the previous graph snapshot.
func (r *NodeEditorRef) Undo() bool {
	if r == nil || r.editor == nil || r.editor.locked() {
		return false
	}
	e := r.editor
	stack := e.undo.Peek()
	if len(stack) == 0 {
		return false
	}
	last := stack[len(stack)-1]
	e.undo.Set(slices.Clone(stack[:len(stack)-1]))
	e.nodes.Set(cloneEditorNodes(last.nodes))
	e.edges.Set(cloneEditorEdges(last.edges))
	e.nodeRows.SetAll(last.nodes)
	e.edgeRows.SetAll(last.edges)
	if e.OnChange != nil {
		e.OnChange(cloneEditorNodes(e.nodes.Peek()), cloneEditorEdges(e.edges.Peek()))
	}
	return true
}

// Nodes returns a copy of the current nodes.
func (r *NodeEditorRef) Nodes() []EditorNode {
	if r == nil || r.editor == nil {
		return nil
	}
	return cloneEditorNodes(r.editor.nodes.Peek())
}

// Edges returns a copy of current edges.
func (r *NodeEditorRef) Edges() []EditorEdge {
	if r == nil || r.editor == nil {
		return nil
	}
	return cloneEditorEdges(r.editor.edges.Peek())
}

// Snapshot returns a detached graph copy suitable for host persistence.
func (r *NodeEditorRef) Snapshot() EditorSnapshot {
	if r == nil || r.editor == nil {
		return EditorSnapshot{}
	}
	return EditorSnapshot{Nodes: r.Nodes(), Edges: r.Edges()}
}

// Restore replaces the graph from a snapshot and clears undo history. It is how
// the host loads a graph, so it works while ReadOnly is on.
func (r *NodeEditorRef) Restore(snapshot EditorSnapshot) {
	if r == nil || r.editor == nil {
		return
	}
	nodes := normalizeEditorNodes(snapshot.Nodes)
	edges := normalizeEditorEdges(snapshot.Edges)
	r.editor.nodes.Set(cloneEditorNodes(nodes))
	r.editor.edges.Set(cloneEditorEdges(edges))
	r.editor.nodeRows.SetAll(nodes)
	r.editor.edgeRows.SetAll(edges)
	r.editor.undo.Set(nil)
	r.editor.connectFrom.Set(nodeEditorPortKey{})
	r.editor.status.Set("select")
	if _, ok := editorNode(nodes, r.Selected()); !ok {
		r.editor.selected().Set("")
	}
	r.editor.restored.Update(func(n uint64) uint64 { return n + 1 })
	if r.editor.OnChange != nil {
		r.editor.OnChange(cloneEditorNodes(nodes), cloneEditorEdges(edges))
	}
}

func (e *nodeEditor) connect(a EditorNode, p NodePort, b EditorNode, q NodePort) bool {
	if e.locked() {
		return false
	}
	if p.Direction != PortOutput || q.Direction != PortInput || p.Type == "" || p.Type != q.Type || a.ID == b.ID {
		return false
	}
	if e.CanConnect != nil && !e.CanConnect(a, p, b, q) {
		return false
	}
	for _, x := range e.edges.Peek() {
		if x.FromNode == a.ID && x.FromPort == p.ID && x.ToNode == b.ID && x.ToPort == q.ID {
			return false
		}
		if !q.Multiple && x.ToNode == b.ID && x.ToPort == q.ID {
			return false
		}
	}
	edge := EditorEdge{ID: a.ID + "/" + p.ID + "->" + b.ID + "/" + q.ID, FromNode: a.ID, FromPort: p.ID, ToNode: b.ID, ToPort: q.ID}
	e.pushUndo()
	e.commit(e.nodes.Peek(), append(cloneEditorEdges(e.edges.Peek()), edge))
	e.selected().Set(b.ID)
	if e.OnConnect != nil {
		e.OnConnect(edge)
	}
	return true
}
func (e *nodeEditor) pushUndo() {
	// Retain a bounded history even during a long editing session.
	const maxUndo = 100
	previous := e.undo.Peek()
	if len(previous) >= maxUndo {
		previous = previous[len(previous)-maxUndo+1:]
	}
	s := append(slices.Clone(previous), nodeEditorSnapshot{cloneEditorNodes(e.nodes.Peek()), cloneEditorEdges(e.edges.Peek())})
	e.undo.Set(s)
}
func (e *nodeEditor) commit(nodes []EditorNode, edges []EditorEdge) {
	nodes = cloneEditorNodes(nodes)
	edges = cloneEditorEdges(edges)
	e.nodes.Set(nodes)
	e.edges.Set(edges)
	e.nodeRows.SetAll(nodes)
	e.edgeRows.SetAll(edges)
	if e.OnChange != nil {
		e.OnChange(cloneEditorNodes(e.nodes.Peek()), cloneEditorEdges(e.edges.Peek()))
	}
}
func cloneEditorNodes(in []EditorNode) []EditorNode {
	out := slices.Clone(in)
	for i := range out {
		out[i].Inputs = slices.Clone(in[i].Inputs)
		out[i].Outputs = slices.Clone(in[i].Outputs)
	}
	return out
}
func cloneEditorEdges(in []EditorEdge) []EditorEdge { return slices.Clone(in) }
func normalizeEditorNodes(in []EditorNode) []EditorNode {
	out := cloneEditorNodes(in)
	seen := make(map[string]bool, len(out))
	for i := range out {
		if out[i].ID == "" || seen[out[i].ID] {
			base := "node-" + strconv.Itoa(i+1)
			out[i].ID = base
			for suffix := 2; seen[out[i].ID]; suffix++ {
				out[i].ID = base + "-" + strconv.Itoa(suffix)
			}
		}
		seen[out[i].ID] = true
	}
	return out
}
func normalizeEditorEdges(in []EditorEdge) []EditorEdge {
	out := cloneEditorEdges(in)
	seen := make(map[string]bool, len(out))
	for i := range out {
		if out[i].ID == "" || seen[out[i].ID] {
			base := "edge-" + strconv.Itoa(i+1)
			out[i].ID = base
			for suffix := 2; seen[out[i].ID]; suffix++ {
				out[i].ID = base + "-" + strconv.Itoa(suffix)
			}
		}
		seen[out[i].ID] = true
	}
	return out
}
func editorNode(nodes []EditorNode, id string) (EditorNode, bool) {
	i := slices.IndexFunc(nodes, func(n EditorNode) bool { return n.ID == id })
	if i < 0 {
		return EditorNode{}, false
	}
	return nodes[i], true
}
func editorPort(n EditorNode, id string) (NodePort, bool) {
	for _, p := range n.Inputs {
		if p.ID == id && p.Direction == PortInput {
			return p, true
		}
	}
	for _, p := range n.Outputs {
		if p.ID == id && p.Direction == PortOutput {
			return p, true
		}
	}
	return NodePort{}, false
}
func editorNodeName(ctx context.Context, n EditorNode) string {
	if n.Label.Zero() {
		return n.ID
	}
	return n.Label.Resolve(ctx)
}
func editorNodeLabel(n EditorNode) kit.Text {
	if n.Label.Zero() {
		return kit.Lit(n.ID)
	}
	return n.Label
}
func editorEdgeName(ctx context.Context, nodes []EditorNode, e EditorEdge) string {
	a, _ := editorNode(nodes, e.FromNode)
	b, _ := editorNode(nodes, e.ToNode)
	return editorNodeName(ctx, a) + " · " + e.FromPort + " → " + editorNodeName(ctx, b) + " · " + e.ToPort
}
