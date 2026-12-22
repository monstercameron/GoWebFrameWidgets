package widgets

import (
	"math"
	"slices"
	"strconv"
)

// This file works out where the lines between the nodes run. It knows no DOM: it
// takes the boxes of the nodes as they were laid out and returns path data.

// editorBox is where a node is, in pixels from the top left of the drawing.
type editorBox struct{ left, top, right, bottom float64 }

type editorPoint struct{ x, y float64 }

// editorDrawing is a laid out graph. Gap is the room between two nodes and
// touch the height of a control. In a right-to-left page (rtl) the boxes are
// mirrored: a node further on is further left.
type editorDrawing struct {
	width, height, gap, touch float64
	rtl                       bool
	boxes                     map[string]editorBox
}

// editorLanes is how many lines from different ports run beside each other in
// the room between two nodes before they share a lane.
const editorLanes = 3

// lines returns the path data, by edge ID, of every edge whose two nodes are laid
// out: the line and its arrowhead. Lines run in the room
// between the nodes, so a node never hides where one leads.
func (d editorDrawing) lines(edges []EditorEdge) map[string]string {
	if d.width <= 0 || d.height <= 0 {
		return nil
	}
	boxes := d.boxes
	if d.rtl {
		boxes = make(map[string]editorBox, len(d.boxes))
		for id, b := range d.boxes {
			boxes[id] = editorBox{d.width - b.right, b.top, d.width - b.left, b.bottom}
		}
	}
	all := make([]editorBox, 0, len(boxes))
	for _, b := range boxes {
		all = append(all, b)
	}
	// Map order is random, and two gaps can be equally near.
	slices.SortFunc(all, func(a, b editorBox) int {
		if a.top != b.top {
			return int(math.Copysign(1, a.top-b.top))
		}
		return int(math.Copysign(1, a.left-b.left))
	})
	// The lines of one port share a point and a lane. Each port of a node has its
	// own point, and ports that follow each other have different lanes.
	type port struct{ node, port string }
	outs, ins, sources := map[string][]port{}, map[string][]port{}, []port{}
	place := func(list []port, p port) ([]port, int) {
		if i := slices.Index(list, p); i >= 0 {
			return list, i
		}
		return append(list, p), len(list)
	}
	out := make(map[string]string, len(edges))
	for _, edge := range edges {
		from, okFrom := boxes[edge.FromNode]
		to, okTo := boxes[edge.ToNode]
		if !okFrom || !okTo {
			continue
		}
		var start, end, lane int
		source := port{edge.FromNode, edge.FromPort}
		outs[edge.FromNode], start = place(outs[edge.FromNode], source)
		ins[edge.ToNode], end = place(ins[edge.ToNode], port{edge.ToNode, edge.ToPort})
		sources, lane = place(sources, source)
		points := d.route(from, to, d.anchor(from, start), d.anchor(to, end), float64(lane%editorLanes-editorLanes/2)*d.gap/5, all)
		if d.rtl {
			for i := range points {
				points[i].x = d.width - points[i].x
			}
		}
		out[edge.ID] = d.path(points)
	}
	return out
}

// anchor is the height at which the line of the nth port of a side meets the
// node: level with its name, so nodes in one row are joined by a straight line.
func (d editorDrawing) anchor(b editorBox, n int) float64 {
	height := b.bottom - b.top
	return b.top + min(d.touch*2/3+float64(n)*d.gap/2, height-min(height/2, d.gap/3))
}

// route returns the corners of a line from the end side of one node to the start
// side of another, at heights y1 and y2. Lane moves the line off the middle of the
// room between the nodes.
func (d editorDrawing) route(from, to editorBox, y1, y2, lane float64, all []editorBox) []editorPoint {
	half := d.gap / 2
	if to.left < from.right && from.left < to.right {
		// One column: straight down to a node below, or round the end side.
		x := (max(from.left, to.left)+min(from.right, to.right))/2 + lane
		if to.top >= from.bottom && clearDown(all, x, from.bottom, to.top) {
			return []editorPoint{{x, from.bottom}, {x, to.top}}
		}
		// Nothing leads on from here, so the lanes keep further from the arrowhead.
		x = max(from.right, to.right) + half + lane + d.gap/5
		return []editorPoint{{from.right, y1}, {x, y1}, {x, y2}, {to.right, y2}}
	}
	out, in := from.right+half+lane, to.left-half+lane
	if from.right <= to.left {
		if to.left-from.right < 2*half {
			in = (from.right + to.left) / 2
			out = in
		}
		if clearAcross(all, y1, from.right, in) {
			return []editorPoint{{from.right, y1}, {in, y1}, {in, y2}, {to.left, y2}}
		}
		if clearAcross(all, y2, out, to.left) {
			return []editorPoint{{from.right, y1}, {out, y1}, {out, y2}, {to.left, y2}}
		}
	}
	// Something is in the way, or the line goes back: run between two rows, in the
	// gap that takes the shortest way round.
	best, found := 0.0, math.Inf(1)
	for _, b := range all {
		for _, y := range [2]float64{b.top - half + lane, b.bottom + half + lane} {
			if way := math.Abs(y-y1) + math.Abs(y-y2); way < found && clearAcross(all, y, min(out, in), max(out, in)) {
				best, found = y, way
			}
		}
	}
	return []editorPoint{{from.right, y1}, {out, y1}, {out, best}, {in, best}, {in, y2}, {to.left, y2}}
}

func clearAcross(all []editorBox, y, x1, x2 float64) bool {
	return !slices.ContainsFunc(all, func(b editorBox) bool { return b.top < y && y < b.bottom && b.left < x2 && x1 < b.right })
}

func clearDown(all []editorBox, x, y1, y2 float64) bool {
	return !slices.ContainsFunc(all, func(b editorBox) bool { return b.left < x && x < b.right && b.top < y2 && y1 < b.bottom })
}

// path draws a line through the points with rounded corners and an arrowhead at
// the last one.
func (d editorDrawing) path(points []editorPoint) string {
	points = slices.Compact(points)
	var b []byte
	op := func(name string, ps ...editorPoint) {
		b = append(b, name...)
		for _, p := range ps {
			b = append(strconv.AppendFloat(append(b, ' '), p.x, 'f', 1, 64), ' ')
			b = strconv.AppendFloat(b, p.y, 'f', 1, 64)
		}
	}
	op("M", points[0])
	for i := 1; i < len(points)-1; i++ {
		at := points[i]
		r := min(d.gap/4, distance(points[i-1], at)/2, distance(at, points[i+1])/2)
		op("L", toward(at, points[i-1], r))
		op("Q", at, toward(at, points[i+1], r))
	}
	tip := points[len(points)-1]
	op("L", tip)
	if len(points) > 1 {
		// The arrowhead is two strokes back from the tip, at right angles to each other.
		size := d.gap / 4
		back := toward(tip, points[len(points)-2], size)
		dx, dy := back.x-tip.x, back.y-tip.y
		op("M", editorPoint{back.x - dy, back.y + dx})
		op("L", tip, editorPoint{back.x + dy, back.y - dx})
	}
	return string(b)
}

func distance(a, b editorPoint) float64 { return math.Abs(a.x-b.x) + math.Abs(a.y-b.y) }

// toward returns the point r away from a on the way to b, along a row or a column.
func toward(a, b editorPoint, r float64) editorPoint {
	length := distance(a, b)
	if length == 0 {
		return a
	}
	return editorPoint{a.x + (b.x-a.x)*r/length, a.y + (b.y-a.y)*r/length}
}
