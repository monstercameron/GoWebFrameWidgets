package widgets

import "slices"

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
	p, ok := editorPort(a, fromPort, PortOutput)
	if !ok {
		return false
	}
	q, ok := editorPort(b, toPort, PortInput)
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
	r.editor.showNodes()
	r.editor.edgeRows.SetAll(edges)
	r.editor.undo.Set(nil)
	r.editor.redo.Set(nil)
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
