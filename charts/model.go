package charts

import (
	"math"
	"strconv"
	"strings"

	"github.com/monstercameron/GoWebFrameWerks/h"
)

// cell is one value a reader can land on: a point, a bar, a slice. The grid of
// cells is what the arrow keys and the pointer move through.
type cell struct {
	x, y      float64 // where its marker and tooltip anchor, in plot px
	hl        string  // outline path for bars, slices and heat cells; empty draws a dot
	head      string  // tooltip heading: the x value or category
	line      string  // tooltip body: the series and its value
	say       string  // what a screen reader announces
	series    int     // the legend entry it belongs to
	index     int
	key       string
	seriesKey string
	selected  bool
	val       float64
	valid     bool
	xval      float64
	weight    float64
	hasWeight bool
}

// legendItem is one legend button.
type legendItem struct {
	name           string
	key            string
	stable         bool
	drawable       bool
	slot           int // the palette slot, 0 to 7, from the build's assignment
	lineStyle      LineStyle
	hasLineStyle   bool
	markerStyle    MarkerStyle
	hasMarkerStyle bool
}

// tableData is the accessible data table.
type tableData struct {
	corner string
	head   []string
	rows   [][]string
	cells  [][]cell
	key    string // changes whenever the content does
}

func (t *tableData) seal() {
	var b strings.Builder
	b.WriteString(t.corner)
	for _, s := range t.head {
		b.WriteByte(0)
		b.WriteString(s)
	}
	for _, r := range t.rows {
		b.WriteByte(1)
		for _, s := range r {
			b.WriteByte(0)
			b.WriteString(s)
		}
	}
	for _, row := range t.cells {
		for _, c := range row {
			b.WriteByte(2)
			b.WriteString(c.key)
			if c.selected {
				b.WriteByte(1)
			} else {
				b.WriteByte(0)
			}
		}
	}
	t.key = b.String()
}

// model is everything one render of a chart needs.
type model struct {
	w, h   float64
	body   []h.Item     // the svg's children: grid, axes, series
	grid   [][]cell     // rows of cells: a row for each visible series
	legend []legendItem // every series, shown or hidden
	table  tableData
	seq    int    // which build this is; the plot is remounted when it changes
	desc   string // the automatic description, read after the name
	empty  bool
	inline bool // the series are labelled at their line ends, so there is no legend

	cross  bool // a vertical crosshair follows the active cell
	flip   bool // the horizontal axis is mirrored (right to left)
	vkeys  bool // the categories run down the page, so Up and Down step through them
	near   byte // the pointer weighs this axis first: x, y, or 0 for the plain distance
	plot   [4]float64
	hatch  bool // the series fills use hatch overlays
	markOn bool // markers are always visible
}

// KeyString names this build for the keyed plot region.
func (m *model) KeyString() string { return strconv.Itoa(m.seq) }

// legendKey changes when the legend's buttons do.
func (m *model) legendKey() string {
	var b strings.Builder
	for _, it := range m.legend {
		if it.drawable {
			b.WriteByte(1)
		}
		b.WriteString(it.key)
		b.WriteByte(0)
		b.WriteString(it.name)
		b.WriteByte(0)
	}
	return b.String()
}

// at returns the cell at a position, if there is one.
func (m *model) at(p pos) (cell, bool) {
	if !p.on || p.s < 0 || p.s >= len(m.grid) || p.i < 0 || p.i >= len(m.grid[p.s]) {
		return cell{}, false
	}
	return m.grid[p.s][p.i], true
}

// nearest finds the cell closest to (x, y) for the pointer.
func (m *model) nearest(x, y float64) (pos, bool) {
	best, found := pos{}, false
	d := math.MaxFloat64
	for s, row := range m.grid {
		for i, c := range row {
			dx := c.x - x
			dy := c.y - y
			dist := dx*dx + dy*dy
			switch m.near {
			case 'x':
				dist = dx*dx*16 + dy*dy
			case 'y':
				dist = dx*dx + dy*dy*16
			}
			if dist < d {
				d, best, found = dist, pos{on: true, s: s, i: i}, true
			}
		}
	}
	return best, found
}

// pos is the active cell. kbd says the keyboard put it there, which is what
// makes the screen reader announce it.
type pos struct {
	on, kbd bool
	s, i    int
}

// move steps the active cell in a direction: dx along a row, dy between rows.
func (m *model) move(p pos, dx, dy int) pos {
	if len(m.grid) == 0 {
		return pos{}
	}
	if !p.on {
		return pos{on: true, kbd: true}
	}
	s := min(max(p.s+dy, 0), len(m.grid)-1)
	n := len(m.grid[s])
	if n == 0 {
		return p
	}
	return pos{on: true, kbd: true, s: s, i: min(max(p.i+dx, 0), n-1)}
}
