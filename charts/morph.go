package charts

import (
	"bytes"
	"slices"
	"strconv"
	"strings"
)

// shape is path data that can be drawn part of the way to another shape.
type shape interface {
	path() string
	// toward is the shape a fraction of the way to another one, or nil when no
	// sensible shape lies between the two.
	toward(to shape, by float64) shape
}

func lerp(a, b, by float64) float64 { return a + (b-a)*by }

// pathShape is path data taken apart: its commands and their numbers. Two paths
// with the same commands and as many numbers for each move number by number, which
// for a line of points moves each point.
type pathShape struct {
	ops  []byte
	args []int // how many numbers follow each command
	nums []float64
}

// parsePath takes path data apart. The data is this package's own, so anything
// unexpected only means that the path cannot move.
func parsePath(d string) (*pathShape, bool) {
	p := &pathShape{}
	for i := 0; i < len(d); {
		c := d[i]
		switch {
		case c == ' ' || c == ',':
			i++
		case c >= 'A' && c <= 'Z' || c >= 'a' && c <= 'z':
			p.ops, p.args = append(p.ops, c), append(p.args, 0)
			i++
		default:
			end := i + 1
			for end < len(d) && (d[end] >= '0' && d[end] <= '9' || d[end] == '.') {
				end++
			}
			v, err := strconv.ParseFloat(d[i:end], 64)
			if err != nil || len(p.ops) == 0 {
				return nil, false
			}
			p.nums = append(p.nums, v)
			p.args[len(p.args)-1]++
			i = end
		}
	}
	return p, len(p.ops) > 0
}

func (p *pathShape) path() string {
	var b strings.Builder
	b.Grow(len(p.ops) + 7*len(p.nums))
	i := 0
	for k, op := range p.ops {
		cmd(&b, op, p.nums[i:i+p.args[k]]...)
		i += p.args[k]
	}
	return b.String()
}

func (p *pathShape) toward(to shape, by float64) shape {
	q, ok := to.(*pathShape)
	// The ends of an absolute arc leave its circle on a straight way between two
	// places; arcShape is for those.
	if !ok || !bytes.Equal(p.ops, q.ops) || !slices.Equal(p.args, q.args) || bytes.IndexByte(p.ops, 'A') >= 0 {
		return nil
	}
	out := &pathShape{ops: p.ops, args: p.args, nums: make([]float64, len(p.nums))}
	for i, v := range p.nums {
		out.nums[i] = lerp(v, q.nums[i], by)
	}
	return out
}

// arcShape is a slice of a ring, which turns and widens by its angles.
type arcShape struct{ cx, cy, r0, r1, a0, a1 float64 }

func (a arcShape) path() string { return arcPath(a.cx, a.cy, a.r0, a.r1, a.a0, a.a1) }

func (a arcShape) toward(to shape, by float64) shape {
	b, ok := to.(arcShape)
	if !ok {
		return nil
	}
	return arcShape{lerp(a.cx, b.cx, by), lerp(a.cy, b.cy, by), lerp(a.r0, b.r0, by), lerp(a.r1, b.r1, by), lerp(a.a0, b.a0, by), lerp(a.a1, b.a1, by)}
}

// placeShape is a place that a mark is moved to.
type placeShape struct{ pt }

func (p placeShape) path() string { return "translate(" + num(p.x) + " " + num(p.y) + ")" }

func (p placeShape) toward(to shape, by float64) shape {
	q, ok := to.(placeShape)
	if !ok {
		return nil
	}
	return placeShape{pt{lerp(p.x, q.x, by), lerp(p.y, q.y, by)}}
}

// movable reports whether there are values between the attribute and another one.
func (a attr) movable(to attr) bool {
	if a.num && to.num {
		return true
	}
	return a.shape != nil && to.shape != nil && a.shape.toward(to.shape, 0) != nil
}

// toward is the attribute a fraction of the way to another value of it, and
// whether there is such a value.
func (a attr) toward(to attr, by float64) (attr, bool) {
	switch {
	case a.num && to.num:
		return atf(a.name, lerp(a.n, to.n, by)), true
	case a.value != "" && to.value != "":
		from, target := a.shaped(), to.shaped()
		if from == nil || target == nil {
			return a, false
		}
		if s := from.toward(target, by); s != nil {
			return attr{name: a.name, value: s.path(), shape: s}, true
		}
	}
	return a, false
}

// shaped is the attribute's path taken apart, or nil.
func (a attr) shaped() shape {
	if a.shape != nil {
		return a.shape
	}
	if a.name != "d" {
		return nil
	}
	if p, ok := parsePath(a.value); ok {
		return p
	}
	return nil
}
