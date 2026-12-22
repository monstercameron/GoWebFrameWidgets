package widgets

import (
	"context"
	"math"
	"strconv"
	"strings"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// chain turns "a>b b>c" into edges.
func chain(spec string) []EditorEdge {
	var out []EditorEdge
	for _, pair := range strings.Fields(spec) {
		from, to, _ := strings.Cut(pair, ">")
		out = append(out, EditorEdge{ID: pair, FromNode: from, ToNode: to})
	}
	return out
}

func TestConnectionOrder(t *testing.T) {
	for _, tc := range []struct{ name, nodes, edges, want string }{
		{"empty", "", "", ""},
		{"no connections keeps the order given", "b a c", "", "b a c"},
		{"chain listed backwards", "c b a", "a>b b>c", "a b c"},
		{"two chains stay together", "a x b y c", "a>b b>c x>y", "a b c x y"},
		{"diamond", "d c b a", "a>b a>c b>d c>d", "a c b d"},
		{"cycle of two", "a b", "a>b b>a", "a b"},
		{"cycle is entered from outside", "c b a in", "in>b b>c c>a a>b", "in b c a"},
		{"node after a cycle comes after it", "after a b", "a>b b>a b>after", "a b after"},
		{"everything in one cycle", "a b c d", "a>b b>c c>d d>a", "a b c d"},
		{"two cycles joined", "c d a b", "a>b b>a b>c c>d d>c", "a b c d"},
		{"cycle after a node goes before a node on its own", "in lone a b end", "in>a a>b b>a b>end in>end", "in a b end lone"},
		{"cycle with a way out", "x a b c", "x>a a>b b>c c>a b>x", "x a b c"},
		{"self edge, repeated edge and unknown nodes", "b a", "a>a a>b a>b ghost>a b>ghost", "a b"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var nodes []EditorNode
			for _, id := range strings.Fields(tc.nodes) {
				nodes = append(nodes, EditorNode{ID: id})
			}
			var got []string
			for _, n := range connectionOrder(nodes, chain(tc.edges)) {
				got = append(got, n.ID)
			}
			if s := strings.Join(got, " "); s != tc.want {
				t.Errorf("got %q, want %q", s, tc.want)
			}
		})
	}
	placed := connectionOrder([]EditorNode{{ID: "low", Y: 1}, {ID: "right", X: 2}, {ID: "left", X: 1}}, nil)
	if placed[0].ID != "left" || placed[1].ID != "right" || placed[2].ID != "low" {
		t.Errorf("got %q %q %q, want the free nodes by row and then by column", placed[0].ID, placed[1].ID, placed[2].ID)
	}
}

// pathPoints reads the corners of the line, without its arrowhead.
func pathPoints(t *testing.T, path string) []editorPoint {
	t.Helper()
	line, _, ok := strings.Cut(path[1:], "M")
	if !ok {
		t.Fatalf("path %q has no arrowhead", path)
	}
	f := strings.Fields(strings.NewReplacer("L", " ", "Q", " ").Replace(line))
	var out []editorPoint
	for i := 0; i+1 < len(f); i += 2 {
		x, errX := strconv.ParseFloat(f[i], 64)
		y, errY := strconv.ParseFloat(f[i+1], 64)
		if errX != nil || errY != nil {
			t.Fatalf("path %q does not parse", path)
		}
		out = append(out, editorPoint{x, y})
	}
	return out
}

func TestEditorLinesKeepClearOfTheNodes(t *testing.T) {
	// Three columns and three rows of nodes 100 by 60 with 24 between them.
	cell := func(col, row float64) editorBox {
		return editorBox{24 + col*124, 24 + row*84, 124 + col*124, 84 + row*84}
	}
	boxes := map[string]editorBox{"a": cell(0, 0), "b": cell(1, 0), "c": cell(2, 0), "d": cell(0, 1), "e": cell(1, 1), "f": cell(2, 1), "g": cell(0, 2)}
	for _, rtl := range []bool{false, true} {
		d := editorDrawing{width: 396, height: 276, gap: 24, touch: 44, rtl: rtl, boxes: map[string]editorBox{}}
		for id, b := range boxes {
			if rtl {
				b.left, b.right = d.width-b.right, d.width-b.left
			}
			d.boxes[id] = b
		}
		for from := range boxes {
			for to := range boxes {
				if from == to {
					continue
				}
				t.Run(from+to+strconv.FormatBool(rtl), func(t *testing.T) {
					lines := d.lines(chain(from + ">" + to))
					if len(lines) != 1 {
						t.Fatalf("got %d lines, want 1", len(lines))
					}
					points := pathPoints(t, lines[from+">"+to])
					on := func(p editorPoint, b editorBox) bool {
						return (p.x == b.left || p.x == b.right) && b.top <= p.y && p.y <= b.bottom || (p.y == b.top || p.y == b.bottom) && b.left <= p.x && p.x <= b.right
					}
					if !on(points[0], d.boxes[from]) || !on(points[len(points)-1], d.boxes[to]) {
						t.Errorf("line %v does not join the edges of %v and %v", points, d.boxes[from], d.boxes[to])
					}
					for i := 1; i < len(points); i++ {
						a, b := points[i-1], points[i]
						for id, box := range d.boxes {
							if math.Min(a.x, b.x) < box.right && box.left < math.Max(a.x, b.x) && math.Min(a.y, b.y) < box.bottom && box.top < math.Max(a.y, b.y) {
								t.Errorf("line %v crosses node %s", points, id)
							}
							if a.y == b.y && box.top < a.y && a.y < box.bottom && math.Min(a.x, b.x) < box.right && box.left < math.Max(a.x, b.x) {
								t.Errorf("line %v runs through node %s", points, id)
							}
						}
					}
				})
			}
		}
	}
}

func TestEditorLinesWithoutALayout(t *testing.T) {
	if got := (editorDrawing{}).lines(chain("a>b")); got != nil {
		t.Errorf("got %v before layout, want no lines", got)
	}
	d := editorDrawing{width: 10, height: 10, gap: 4, touch: 4, boxes: map[string]editorBox{"a": {0, 0, 4, 4}}}
	if got := d.lines(chain("a>ghost ghost>a")); len(got) != 0 {
		t.Errorf("got %v for edges with a missing node, want no lines", got)
	}
	if got := d.lines(chain("a>a")); len(got) != 1 {
		t.Errorf("got %d lines for an edge of a node to itself, want 1", len(got))
	}
}

func TestNodeEditorRedo(t *testing.T) {
	ref, locked, changes := &NodeEditorRef{}, rx.New(false), 0
	if ref.CanUndo(rx.Untracked()) || ref.CanRedo(rx.Untracked()) || ref.Redo() {
		t.Error("a handle without an editor can step through a history")
	}
	NodeEditor(context.Background(), NodeEditorOpts{Ref: ref, ReadOnly: locked.Get, Nodes: []EditorNode{{ID: "a"}}, OnChange: func([]EditorNode, []EditorEdge) { changes++ }})
	check := func(when string, x int, undo, redo bool) {
		t.Helper()
		if got := ref.Nodes()[0].X; got != x {
			t.Errorf("%s: got X %d, want %d", when, got, x)
		}
		if got := ref.CanUndo(rx.Untracked()); got != undo {
			t.Errorf("%s: got CanUndo %v, want %v", when, got, undo)
		}
		if got := ref.CanRedo(rx.Untracked()); got != redo {
			t.Errorf("%s: got CanRedo %v, want %v", when, got, redo)
		}
	}
	check("at first", 0, false, false)
	ref.Move("a", 1, 0)
	ref.Move("a", 1, 0)
	check("after two moves", 2, true, false)
	ref.Undo()
	ref.Undo()
	check("after two undos", 0, false, true)
	ref.Redo()
	check("after a redo", 1, true, true)
	if changes != 5 {
		t.Errorf("got %d OnChange calls, want 5", changes)
	}
	locked.Set(true)
	check("read-only", 1, false, false)
	if ref.Redo() {
		t.Error("redo was accepted while read-only")
	}
	locked.Set(false)
	ref.Move("a", 5, 0)
	check("a new edit drops what was taken back", 6, true, false)
	ref.Undo()
	ref.Restore(ref.Snapshot())
	check("after Restore", 1, false, false)
	for range nodeEditorMaxHistory + 5 {
		ref.Move("a", 1, 0)
	}
	if got := len(ref.editor.undo.Peek()); got != nodeEditorMaxHistory {
		t.Errorf("got %d graphs in the history, want %d", got, nodeEditorMaxHistory)
	}
}

func TestNodeEditorConnectsPortsThatShareAnID(t *testing.T) {
	both := func(id string) EditorNode {
		return EditorNode{ID: id, Inputs: []NodePort{{ID: "value", Type: "n"}}, Outputs: []NodePort{{ID: "value", Type: "n", Direction: PortOutput}}}
	}
	ref := &NodeEditorRef{}
	NodeEditor(context.Background(), NodeEditorOpts{Ref: ref, Nodes: []EditorNode{both("a"), both("b")}})
	if !ref.Connect("a", "value", "b", "value") {
		t.Error("the output was not found beside an input with the same ID")
	}
}

func TestNodeEditorProblems(t *testing.T) {
	a := EditorNode{ID: "a", Label: kit.Lit("A"), Outputs: []NodePort{{ID: "out", Direction: PortOutput}}}
	b := EditorNode{ID: "b", Label: kit.Lit("B"), Inputs: []NodePort{{ID: "in"}}}
	good := EditorEdge{ID: "e", FromNode: "a", FromPort: "out", ToNode: "b", ToPort: "in"}
	lost := EditorEdge{ID: "e", FromNode: "a", FromPort: "in", ToNode: "c", ToPort: "in"}
	for _, tc := range []struct {
		name string
		o    NodeEditorOpts
		want []string
	}{
		{"correct", NodeEditorOpts{Nodes: []EditorNode{a, b}, Edges: []EditorEdge{good}, Lines: EditorLinesDrawn}, nil},
		{"unknown lines", NodeEditorOpts{Lines: "curved"}, []string{`Lines "curved" is not one of`}},
		{"edge without its ends", NodeEditorOpts{Nodes: []EditorNode{a, b}, Edges: []EditorEdge{lost}}, []string{`starts at output "in" of node "a"`, `ends at input "in" of node "c"`}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := tc.o.problems()
			if len(got) != len(tc.want) {
				t.Fatalf("got %q, want %d problems", got, len(tc.want))
			}
			for i, want := range tc.want {
				if !strings.Contains(got[i], want) {
					t.Errorf("got %q, want it to contain %q", got[i], want)
				}
			}
		})
	}
}
