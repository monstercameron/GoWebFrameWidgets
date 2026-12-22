//go:build !js || !wasm

package widgets

import (
	"context"
	"reflect"
	"strings"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/testkit"

	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// readOnlyGraph is an editor with one wire and one undoable move. It is
// editable until the test sets the returned signal, so the history exists
// before any read-only check runs.
type readOnlyGraph struct {
	ref                            *NodeEditorRef
	locked                         *rx.Signal[bool]
	changes, connects, disconnects int
}

func newReadOnlyGraph(t *testing.T, ctx context.Context) *readOnlyGraph {
	t.Helper()
	g := &readOnlyGraph{ref: &NodeEditorRef{}, locked: rx.New(false)}
	nodes := []EditorNode{
		{ID: "source", Label: kit.Lit("Source"), Outputs: []NodePort{{ID: "value", Type: "number", Direction: PortOutput}}},
		{ID: "output", Label: kit.Lit("Output"), Inputs: []NodePort{{ID: "value", Type: "number", Direction: PortInput}}},
		{ID: "second", Label: kit.Lit("Second"), Inputs: []NodePort{{ID: "value", Type: "number", Direction: PortInput}}},
	}
	NodeEditor(ctx, NodeEditorOpts{
		Nodes:     nodes,
		Edges:     []EditorEdge{{ID: "wire", FromNode: "source", FromPort: "value", ToNode: "output", ToPort: "value"}},
		ReadOnly:  g.locked.Get,
		Ref:       g.ref,
		OnChange:  func([]EditorNode, []EditorEdge) { g.changes++ },
		OnConnect: func(EditorEdge) { g.connects++ },
		OnDisconnect: func(EditorEdge) {
			g.disconnects++
		},
	})
	if !g.ref.Move("source", 1, 0) {
		t.Fatal("setup move was rejected while the graph was editable")
	}
	g.changes, g.connects, g.disconnects = 0, 0, 0
	g.locked.Set(true)
	return g
}

func TestNodeEditorReadOnlyRefRoutesChangeNothing(t *testing.T) {
	routes := []struct {
		name string
		run  func(*NodeEditorRef) bool
	}{
		{"move", func(r *NodeEditorRef) bool { return r.Move("source", 0, 1) }},
		{"connect", func(r *NodeEditorRef) bool { return r.Connect("source", "value", "second", "value") }},
		{"remove", func(r *NodeEditorRef) bool { return r.Remove("wire") }},
		{"undo", func(r *NodeEditorRef) bool { return r.Undo() }},
	}
	for _, route := range routes {
		t.Run(route.name, func(t *testing.T) {
			g := newReadOnlyGraph(t, context.Background())
			before := g.ref.Snapshot()
			historyBefore := len(g.ref.editor.undo.Peek())
			selectedBefore := g.ref.Selected()
			if route.run(g.ref) {
				t.Errorf("%s was accepted while read-only", route.name)
			}
			if got := g.ref.Snapshot(); !reflect.DeepEqual(got, before) {
				t.Errorf("%s changed the graph: got %+v, want %+v", route.name, got, before)
			}
			if got := len(g.ref.editor.undo.Peek()); got != historyBefore {
				t.Errorf("%s changed the undo history: got %d steps, want %d", route.name, got, historyBefore)
			}
			if got := g.ref.Selected(); got != selectedBefore {
				t.Errorf("%s changed the selection to %q", route.name, got)
			}
			if g.changes+g.connects+g.disconnects != 0 {
				t.Errorf("%s ran a callback: %d change, %d connect, %d disconnect", route.name, g.changes, g.connects, g.disconnects)
			}
		})
	}
}

func TestNodeEditorReadOnlyKeepsViewAndSelection(t *testing.T) {
	g := newReadOnlyGraph(t, context.Background())
	if !g.ref.Select("output") || g.ref.Selected() != "output" {
		t.Fatal("selection was refused while read-only")
	}
	if !g.ref.Pan(12, -8) || !g.ref.Zoom(10) {
		t.Fatal("pan or zoom was refused while read-only")
	}
	if g.changes+g.connects+g.disconnects != 0 {
		t.Fatalf("view changes ran %d graph callbacks", g.changes+g.connects+g.disconnects)
	}
}

// Restore is how a host loads a graph, so read-only does not refuse it.
func TestNodeEditorReadOnlyStillLoadsAGraph(t *testing.T) {
	g := newReadOnlyGraph(t, context.Background())
	g.ref.Restore(EditorSnapshot{Nodes: []EditorNode{{ID: "lone"}}})
	if got := g.ref.Snapshot().Nodes; len(got) != 1 || got[0].ID != "lone" {
		t.Errorf("nodes after Restore = %+v, want the one loaded", got)
	}
}

// buttonTexts returns the visible text of every button in the editor.
func buttonTexts(dom *testkit.TestDOM) map[string]bool {
	out := map[string]bool{}
	for _, b := range dom.QueryAll("button") {
		out[b.Text()] = true
	}
	return out
}

// editingButtons are the labels of every control that changes the graph in
// the test graph below: undo, move, connect, and remove.
var editingButtons = []string{"Undo graph change", "Move Source left", "Move Output up", "Value", "Remove connection wire"}

func TestNodeEditorReadOnlyRendersNoEditingControls(t *testing.T) {
	locked := rx.New(false)
	var ref NodeEditorRef
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return NodeEditor(ctx, NodeEditorOpts{
			Common:   kit.Common{ID: "graph"},
			Label:    kit.Lit("Graph"),
			ReadOnly: locked.Get,
			Ref:      &ref,
			Nodes: []EditorNode{
				{ID: "source", Label: kit.Lit("Source"), Outputs: []NodePort{{ID: "value", Label: kit.Lit("Value"), Type: "number", Direction: PortOutput}}},
				{ID: "output", Label: kit.Lit("Output"), Inputs: []NodePort{{ID: "value", Label: kit.Lit("Value"), Type: "number", Direction: PortInput}}, Details: func(context.Context) h.Node { return h.Output(h.T("Output details")) }},
			},
			Edges: []EditorEdge{{ID: "wire", FromNode: "source", FromPort: "value", ToNode: "output", ToPort: "value"}},
		})
	})
	// The same graph shows every editing control while editable, so the
	// absence checks below are not vacuous.
	buttons := buttonTexts(dom)
	for _, label := range editingButtons {
		if !buttons[label] {
			t.Fatalf("editable graph has no %q button; buttons: %v", label, buttons)
		}
	}
	region := dom.ByRole("region", "Graph")
	if got, _ := region.Attr("data-read-only"); got != "false" {
		t.Fatalf("got data-read-only %q, want false", got)
	}

	locked.Set(true)
	dom.Flush()
	region = dom.ByRole("region", "Graph")
	if got, _ := region.Attr("data-read-only"); got != "true" {
		t.Fatalf("got data-read-only %q, want true", got)
	}
	if got, _ := region.Attr("aria-describedby"); got != "graph-readonly" {
		t.Fatalf("got aria-describedby %q, want graph-readonly", got)
	}
	if !strings.Contains(dom.HTML(), "Read-only. You can pan, zoom and select, but not change the graph.") {
		t.Fatal("read-only description text is missing")
	}
	buttons = buttonTexts(dom)
	for _, label := range editingButtons {
		if buttons[label] {
			t.Errorf("read-only graph renders the %q button", label)
		}
	}
	dom.ByRole("button", "Output").Click()
	if got := dom.Text(); !strings.Contains(got, "Output details") {
		t.Fatalf("selecting a node did not show its details: %q", got)
	}
	dom.ByRole("button", "Zoom in").Click()
	if got := dom.Text(); !strings.Contains(got, "110%") {
		t.Fatalf("zoom in did not work while read-only: %q", got)
	}
	if got := ref.Edges(); len(got) != 1 {
		t.Fatalf("got %d edges, want the wire", len(got))
	}
}

func TestNodeEditorReadOnlySwitchDropsOpenConnection(t *testing.T) {
	locked := rx.New(false)
	var connected int
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return NodeEditor(ctx, NodeEditorOpts{
			Common:    kit.Common{ID: "graph"},
			Label:     kit.Lit("Graph"),
			ReadOnly:  locked.Get,
			OnConnect: func(EditorEdge) { connected++ },
			Nodes: []EditorNode{
				{ID: "source", Label: kit.Lit("Source"), Outputs: []NodePort{{ID: "value", Label: kit.Lit("Value"), Type: "number", Direction: PortOutput}}},
				{ID: "output", Label: kit.Lit("Output"), Inputs: []NodePort{{ID: "value", Label: kit.Lit("Value"), Type: "number", Direction: PortInput}}},
			},
		})
	})
	dom.ByRole("button", "Choose an output port. Source · Value").Click()
	if got := dom.Text(); !strings.Contains(got, "Choose a compatible input port.") {
		t.Fatalf("output port did not start a connection: %q", got)
	}
	locked.Set(true)
	dom.Flush()
	if got := dom.Text(); strings.Contains(got, "Choose a compatible input port.") {
		t.Fatalf("open connection survived the switch to read-only: %q", got)
	}
	locked.Set(false)
	dom.Flush()
	dom.ByRole("button", "Choose a compatible input port. Output · Value").Click()
	if connected != 0 {
		t.Fatalf("a dropped connection was completed, got %d connections", connected)
	}
}

func TestNodeEditorPanButtonsAndFitMoveTheView(t *testing.T) {
	ref := &NodeEditorRef{}
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return NodeEditor(ctx, NodeEditorOpts{Ref: ref, Nodes: []EditorNode{{ID: "a", X: 2, Y: 1}}})
	})
	press := func(label string) {
		t.Helper()
		for _, b := range dom.QueryAll("button") {
			if b.Text() == label {
				b.Click()
				return
			}
		}
		t.Fatalf("no button %q", label)
	}
	press("Pan right")
	press("Pan up")
	if x, y := ref.editor.panX.Peek(), ref.editor.panY.Peek(); x <= 0 || y >= 0 {
		t.Errorf("after Pan right and Pan up got offsets %d, %d, want right and up", x, y)
	}
	press("Zoom in")
	press("Fit graph")
	if x, y, zoom := ref.editor.panX.Peek(), ref.editor.panY.Peek(), ref.editor.zoom.Peek(); x != 0 || y != 0 || zoom != 100 {
		t.Errorf("after Fit graph got offsets %d, %d at %d%%, want 0, 0 at 100%%", x, y, zoom)
	}
}
