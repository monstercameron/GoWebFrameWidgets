package widgets

import (
	"context"
	"testing"

	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

func TestNodeEditorConnectMoveUndoAndRestore(t *testing.T) {
	nodes := []EditorNode{
		{ID: "source", Label: kit.Lit("Source"), Outputs: []NodePort{{ID: "value", Type: "number", Direction: PortOutput}}},
		{ID: "output", Label: kit.Lit("Output"), Inputs: []NodePort{{ID: "value", Type: "number", Direction: PortInput}}},
		{ID: "output-2", Label: kit.Lit("Second output"), Inputs: []NodePort{{ID: "value", Type: "number", Direction: PortInput}}},
		{ID: "text", Inputs: []NodePort{{ID: "value", Type: "text", Direction: PortInput}}},
	}
	ref := &NodeEditorRef{}
	NodeEditor(context.Background(), NodeEditorOpts{Nodes: nodes, Ref: ref})
	if !ref.Connect("source", "value", "output", "value") {
		t.Fatal("compatible connection was rejected")
	}
	if !ref.Connect("source", "value", "output-2", "value") {
		t.Fatal("second compatible connection was rejected")
	}
	if ref.Connect("source", "value", "text", "value") {
		t.Fatal("incompatible connection was accepted")
	}
	if !ref.Move("source", 2, -1) {
		t.Fatal("node move was rejected")
	}
	if got := ref.Nodes()[0]; got.X != 2 || got.Y != -1 {
		t.Fatalf("got position (%d, %d), want (2, -1)", got.X, got.Y)
	}
	if !ref.Select("output") {
		t.Fatal("output node could not be selected")
	}
	if got := ref.Selected(); got != "output" {
		t.Fatalf("got selected node %q, want output", got)
	}
	if !ref.Undo() {
		t.Fatal("undo did not restore the previous snapshot")
	}
	if got := ref.Nodes()[0]; got.X != 0 || got.Y != 0 {
		t.Fatalf("got restored position (%d, %d), want (0, 0)", got.X, got.Y)
	}

	snapshot := ref.Snapshot()
	reopened := &NodeEditorRef{}
	var restoredNodes []EditorNode
	var restoredEdges []EditorEdge
	NodeEditor(context.Background(), NodeEditorOpts{Ref: reopened, OnChange: func(nodes []EditorNode, edges []EditorEdge) {
		restoredNodes, restoredEdges = nodes, edges
	}})
	reopened.Restore(snapshot)
	if got := reopened.Edges(); len(got) != 2 || got[0].ID == "" || got[1].ID == "" {
		t.Fatalf("got restored edges %#v, want two inspectable edges", got)
	}
	if len(restoredNodes) != len(reopened.Nodes()) || len(restoredEdges) != len(reopened.Edges()) {
		t.Fatalf("restore callback got %d nodes and %d edges, want restored snapshot", len(restoredNodes), len(restoredEdges))
	}
	restoredNodes[0].ID = "mutated callback copy"
	if got := reopened.Nodes()[0].ID; got == "mutated callback copy" {
		t.Fatal("restore callback received mutable editor state")
	}
	for _, edge := range reopened.Edges() {
		if !reopened.Remove(edge.ID) {
			t.Fatalf("restored edge %q could not be removed without dragging", edge.ID)
		}
	}
	if got := reopened.Edges(); len(got) != 0 {
		t.Fatalf("got %d edges after removal, want 0", len(got))
	}
}

func TestNodeEditorRejectsHostDisallowedAndOccupiedInput(t *testing.T) {
	nodes := []EditorNode{
		{ID: "a", Outputs: []NodePort{{ID: "out", Type: "number", Direction: PortOutput}}},
		{ID: "b", Inputs: []NodePort{{ID: "in", Type: "number", Direction: PortInput}}},
		{ID: "c", Outputs: []NodePort{{ID: "out", Type: "number", Direction: PortOutput}}},
	}
	ref := &NodeEditorRef{}
	NodeEditor(context.Background(), NodeEditorOpts{Nodes: nodes, CanConnect: func(a EditorNode, _ NodePort, _ EditorNode, _ NodePort) bool { return a.ID != "c" }, Ref: ref})
	if !ref.Connect("a", "out", "b", "in") {
		t.Fatal("allowed edge was rejected")
	}
	if ref.Connect("c", "out", "b", "in") {
		t.Fatal("host-disallowed edge was accepted")
	}
	if ref.Connect("a", "out", "b", "in") {
		t.Fatal("duplicate or occupied edge was accepted")
	}
}

func TestNodeEditorCatalogHasThreeLocales(t *testing.T) {
	for _, locale := range []string{"en", "es", "ar"} {
		catalog := NodeEditorCatalog(locale)
		for _, key := range []string{"wg.nodeeditor.label", "wg.nodeeditor.connections", "wg.nodeeditor.moveLeft", "wg.nodeeditor.panLeft"} {
			if catalog[key] == "" {
				t.Errorf("locale %q has no %q string", locale, key)
			}
		}
	}
}

func TestNodeEditorPanAndZoomClamp(t *testing.T) {
	ref := &NodeEditorRef{}
	NodeEditor(context.Background(), NodeEditorOpts{MinZoom: 80, MaxZoom: 120, Ref: ref})
	if !ref.Zoom(1000) || ref.editor.zoom.Peek() != 120 {
		t.Fatalf("got zoom %d, want 120", ref.editor.zoom.Peek())
	}
	if !ref.Zoom(-1000) || ref.editor.zoom.Peek() != 80 {
		t.Fatalf("got zoom %d, want 80", ref.editor.zoom.Peek())
	}
	if !ref.Pan(12, -8) || ref.editor.panX.Peek() != 12 || ref.editor.panY.Peek() != -8 {
		t.Fatal("pan did not update both canvas offsets")
	}
}
