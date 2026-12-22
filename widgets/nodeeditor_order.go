package widgets

import (
	"slices"

	"github.com/monstercameron/GoWebFrameWerks/rx"
)

// compact reports whether the nodes are one column in the order of the connections.
func (e *nodeEditor) compact(t *rx.Track) bool { return e.Compact != nil && e.Compact(t) }

// toolsShown reports whether a node shows its ports and moves: always, or only
// while it is selected in the compact form.
func (e *nodeEditor) toolsShown(id string) rx.Getter[bool] {
	return func(t *rx.Track) bool { return e.editable(t) && (!e.compact(t) || e.selected().Get(t) == id) }
}

// showNodes puts the nodes on the page, in the order of the present form. The
// order is that of the document, so the keyboard and a screen reader follow it.
func (e *nodeEditor) showNodes() {
	nodes := e.nodes.Peek()
	if e.compact(rx.Untracked()) {
		nodes = connectionOrder(nodes, e.edges.Peek())
	}
	e.nodeRows.SetAll(nodes)
}

// connectionOrder returns the nodes so that each one comes after the nodes that
// lead into it, and what follows from a node stays together under it. Where the
// connections leave a choice, the higher node goes first, then the one nearer the
// start, then the one listed first.
//
// A cycle has no first node, so it starts where the nodes before lead into it, or at
// its highest node. Its nodes stay together, and every node is placed once, so the
// order ends on any graph.
func connectionOrder(nodes []EditorNode, edges []EditorEdge) []EditorNode {
	// Nodes are named by their rank from here: 0 goes first where there is a choice.
	ranked := slices.Clone(nodes)
	slices.SortStableFunc(ranked, func(a, b EditorNode) int {
		if a.Y != b.Y {
			return a.Y - b.Y
		}
		return a.X - b.X
	})
	rank := make(map[string]int, len(ranked))
	for i, n := range ranked {
		rank[n.ID] = i
	}
	next, before := make([][]int, len(ranked)), make([][]int, len(ranked))
	for _, edge := range edges {
		from, okFrom := rank[edge.FromNode]
		to, okTo := rank[edge.ToNode]
		if okFrom && okTo && from != to {
			next[from] = append(next[from], to)
			before[to] = append(before[to], from)
		}
	}
	for _, after := range next {
		slices.Sort(after)
	}

	// Every graph is a depth-first walk away from its first nodes: those that nothing
	// leads into, and one for each cycle that nothing leads into.
	var first []int
	seen := make([]bool, len(ranked))
	reach := func(at int) { walkDeep(next, seen, at, func(int) {}) }
	for i := range ranked {
		if len(before[i]) == 0 {
			first = append(first, i)
			reach(i)
		}
	}
	for i := range ranked {
		for !seen[i] {
			start := cycleStart(before, i)
			first = append(first, start)
			reach(start)
		}
	}
	// A walk leaves a node after everything that follows from it, so the order is the
	// walk backwards, and the last choice is walked first.
	slices.Sort(first)
	out := make([]EditorNode, 0, len(ranked))
	clear(seen)
	for _, at := range slices.Backward(first) {
		walkDeep(next, seen, at, func(i int) { out = append(out, ranked[i]) })
	}
	slices.Reverse(out)
	return out
}

// walkDeep visits every node that follows from at and was not seen before, the last
// choice first, and calls leave once for each when all that follows from it is done.
func walkDeep(next [][]int, seen []bool, at int, leave func(int)) {
	if seen[at] {
		return
	}
	seen[at] = true
	for _, i := range slices.Backward(next[at]) {
		walkDeep(next, seen, i, leave)
	}
	leave(at)
}

// cycleStart goes back from a node that no first node leads to until it has been
// round a cycle, and returns the highest node of the cycle.
func cycleStart(before [][]int, at int) int {
	var path []int
	for !slices.Contains(path, at) {
		path = append(path, at)
		at = before[at][0]
	}
	return slices.Min(path[slices.Index(path, at):])
}
