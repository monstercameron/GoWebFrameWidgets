package widgets

import (
	"context"
	"slices"
	"strconv"
	"strings"

	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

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

func (e *nodeEditor) commit(nodes []EditorNode, edges []EditorEdge) {
	nodes = cloneEditorNodes(nodes)
	edges = cloneEditorEdges(edges)
	e.nodes.Set(nodes)
	e.edges.Set(edges)
	e.showNodes()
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

// editorPort finds a port of one direction: an input and an output of a node may
// have the same ID.
func editorPort(n EditorNode, id string, direction PortDirection) (NodePort, bool) {
	ports := n.Inputs
	if direction == PortOutput {
		ports = n.Outputs
	}
	i := slices.IndexFunc(ports, func(p NodePort) bool { return p.ID == id && p.Direction == direction })
	if i < 0 {
		return NodePort{}, false
	}
	return ports[i], true
}

func editorNodeLabel(n EditorNode) kit.Text {
	if n.Label.Zero() {
		return kit.Lit(n.ID)
	}
	return n.Label
}

func editorPortLabel(p NodePort) kit.Text {
	if p.Label.Zero() {
		return kit.Lit(p.ID)
	}
	return p.Label
}

// edgeText fills the names of an edge's nodes and ports into the message under
// key. A node or port that is not in the graph keeps its ID.
func (e *nodeEditor) edgeText(ctx context.Context, key string, edge EditorEdge) rx.Getter[string] {
	node := func(id string) (EditorNode, rx.Getter[string]) {
		n, ok := editorNode(e.nodes.Peek(), id)
		if !ok {
			n = EditorNode{ID: id}
		}
		return n, editorNodeLabel(n).Getter(ctx)
	}
	port := func(n EditorNode, id string, direction PortDirection) rx.Getter[string] {
		p, ok := editorPort(n, id, direction)
		if !ok {
			p = NodePort{ID: id}
		}
		return editorPortLabel(p).Getter(ctx)
	}
	a, from := node(edge.FromNode)
	b, to := node(edge.ToNode)
	output, input := port(a, edge.FromPort, PortOutput), port(b, edge.ToPort, PortInput)
	message := nodeEditorText(key).Getter(ctx)
	return func(t *rx.Track) string {
		return strings.NewReplacer("{from}", from(t), "{output}", output(t), "{to}", to(t), "{input}", input(t)).Replace(message(t))
	}
}

// removeText names the button that removes an edge by its two nodes, and by the
// ports too while another edge joins the same nodes.
func (e *nodeEditor) removeText(ctx context.Context, edge EditorEdge) rx.Getter[string] {
	nodes, ports := e.edgeText(ctx, "removeEdge", edge), e.edgeText(ctx, "removePort", edge)
	return func(t *rx.Track) string {
		if slices.ContainsFunc(e.edges.Get(t), func(x EditorEdge) bool {
			return x.ID != edge.ID && x.FromNode == edge.FromNode && x.ToNode == edge.ToNode
		}) {
			return ports(t)
		}
		return nodes(t)
	}
}
