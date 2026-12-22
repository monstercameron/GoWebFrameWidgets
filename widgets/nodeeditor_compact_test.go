//go:build !js || !wasm

package widgets

import (
	"context"
	"strings"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/testkit"

	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

func stepNode(id string, detail kit.Text) EditorNode {
	return EditorNode{ID: id, Label: kit.Lit("Step " + id), Detail: detail,
		Inputs:  []NodePort{{ID: "in", Label: kit.Lit("Rows"), Type: "n", Multiple: true}, {ID: "in2", Label: kit.Lit("More"), Type: "n"}},
		Outputs: []NodePort{{ID: "out", Label: kit.Lit("Result"), Type: "n", Direction: PortOutput}}}
}

func stepEdge(id, from, to, port string) EditorEdge {
	return EditorEdge{ID: id, FromNode: from, FromPort: "out", ToNode: to, ToPort: port}
}

func nodeIDs(dom *testkit.TestDOM) string {
	var out []string
	for _, el := range dom.QueryAll("[data-node]") {
		id, _ := el.Attr("data-node")
		out = append(out, id)
	}
	return strings.Join(out, " ")
}

func TestNodeEditorCompact(t *testing.T) {
	compact := rx.New(false)
	ref := &NodeEditorRef{}
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return NodeEditor(ctx, NodeEditorOpts{Ref: ref, Compact: compact.Get, Nodes: []EditorNode{stepNode("c", kit.Text{}), stepNode("b", kit.Text{}), stepNode("a", kit.Text{})},
			Edges: []EditorEdge{stepEdge("1", "a", "b", "in"), stepEdge("2", "b", "c", "in")}})
	})
	ports := func() int { return len(dom.QueryAll("[data-port]")) }
	if got := nodeIDs(dom); got != "c b a" || ports() != 9 {
		t.Fatalf("got nodes %q with %d ports, want the order given and every port", got, ports())
	}
	compact.Set(true)
	dom.Flush()
	if got := nodeIDs(dom); got != "a b c" || ports() != 0 {
		t.Errorf("compact: got nodes %q with %d ports, want the order of the connections and no ports", got, ports())
	}
	dom.ByRole("button", "Step b").Click()
	if got := ports(); got != 3 {
		t.Errorf("got %d ports with a node selected, want its 3", got)
	}
	if !buttonTexts(dom)["Move Step b up"] || buttonTexts(dom)["Move Step a up"] {
		t.Error("want the moves of the selected node only")
	}
	ref.Remove("1")
	ref.Connect("c", "out", "a", "in")
	dom.Flush()
	if got := nodeIDs(dom); got != "b c a" {
		t.Errorf("got nodes %q after a new connection, want b c a", got)
	}
	compact.Set(false)
	dom.Flush()
	if got := nodeIDs(dom); got != "c b a" || ports() != 9 {
		t.Errorf("got nodes %q with %d ports after compact, want the order given and every port", got, ports())
	}
}

func TestNodeEditorNamesConnectionsByTheirNodes(t *testing.T) {
	ref := &NodeEditorRef{}
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return NodeEditor(ctx, NodeEditorOpts{Ref: ref, Nodes: []EditorNode{stepNode("a", kit.Lit("only spending")), stepNode("b", kit.Text{})},
			Edges: []EditorEdge{stepEdge("e3", "a", "b", "in")}})
	})
	if dom.ByRole("button", "Remove connection from Step a to Step b") == nil {
		t.Error("the button does not name the two nodes")
	}
	if got := dom.QueryAll("[data-edge]")[0].Text(); !strings.Contains(got, "Step a · Result → Step b · Rows") || strings.Contains(got, "e3") {
		t.Errorf("got connection %q, want the names of the nodes and ports", got)
	}
	ref.Connect("a", "out", "b", "in2")
	dom.Flush()
	for _, name := range []string{"Remove connection from Step a (Result) to Step b (Rows)", "Remove connection from Step a (Result) to Step b (More)"} {
		if dom.ByRole("button", name) == nil {
			t.Errorf("no button named %q", name)
		}
	}
	by, _ := dom.ByRole("button", "Step a").Attr("aria-describedby")
	found := false
	for _, p := range dom.QueryAll("p") {
		if id, _ := p.Attr("id"); id != "" && id == by {
			found = p.Text() == "only spending"
		}
	}
	if !found {
		t.Errorf("the second line does not describe the button (aria-describedby %q)", by)
	}
}

// A toolbar of the host comes before the editor, so it asks before there is one.
func TestNodeEditorHistoryIsReactiveBeforeTheEditor(t *testing.T) {
	ref := &NodeEditorRef{}
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		state := func(can rx.Getter[bool]) h.Node {
			return h.Output(h.Text(func(t *rx.Track) string {
				if can(t) {
					return "yes"
				}
				return "no"
			}))
		}
		return h.Div(state(ref.CanUndo), state(ref.CanRedo), NodeEditor(ctx, NodeEditorOpts{Ref: ref, Nodes: []EditorNode{{ID: "a"}}}))
	})
	want := func(undo, redo string) {
		t.Helper()
		dom.Flush()
		out := dom.QueryAll("output")
		if out[0].Text() != undo || out[1].Text() != redo {
			t.Errorf("got undo %s and redo %s, want %s and %s", out[0].Text(), out[1].Text(), undo, redo)
		}
	}
	want("no", "no")
	ref.Move("a", 1, 0)
	want("yes", "no")
	dom.ByRole("button", "Undo graph change").Click()
	want("no", "yes")
	dom.ByRole("button", "Redo graph change").Click()
	want("yes", "no")
}

func TestNodeEditorLinesAreForTheEye(t *testing.T) {
	for _, lines := range []EditorLines{EditorLinesNone, EditorLinesDrawn} {
		dom := testkit.Mount(t, func(ctx context.Context) h.Node {
			return NodeEditor(ctx, NodeEditorOpts{Lines: lines, Nodes: []EditorNode{stepNode("a", kit.Text{})}})
		})
		svgs := dom.QueryAll("svg")
		if got, want := len(svgs), len(lines); (got > 0) != (want > 0) {
			t.Fatalf("Lines %q: got %d drawings", lines, got)
		}
		for _, svg := range svgs {
			if v, _ := svg.Attr("aria-hidden"); v != "true" {
				t.Error("the drawing is not hidden from screen readers")
			}
		}
	}
}
