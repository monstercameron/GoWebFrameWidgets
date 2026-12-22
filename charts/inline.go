package charts

import (
	"math"
	"slices"
)

// inlineMax is the most series that are labelled at the end of their lines;
// beyond it the labels crowd each other and the chart uses LegendTop.
const inlineMax = 4

// endLabel is one series' label at the inline end of its line.
type endLabel struct {
	text string  // the name and the formatted last value
	y    float64 // where the line ends, in plot px
	key  markKey
}

// endLabels is the label of each shown series: its name and the value of its
// last point that is not missing, at the height where its line ends.
func endLabels(legend []legendItem, all [][]indexedPoint, visible []int, yAt func(i, j int) float64, format func(float64) string, sy linear) []endLabel {
	out := make([]endLabel, 0, len(visible))
	for _, i := range visible {
		j := len(all[i]) - 1
		for j >= 0 && all[i][j].index < 0 {
			j--
		}
		if j >= 0 {
			out = append(out, endLabel{text: legend[i].name + " " + format(all[i][j].Y), y: sy.at(yAt(i, j)), key: indexKey("end", i)})
		}
	}
	return out
}

// inlineNodes draws the labels beside the plot's end, moved apart where they
// would overlap and kept inside the plot. The end is on the left in
// right-to-left locales, where the plot is mirrored.
func inlineNodes(c *cart, labels []endLabel) []*mark {
	want := make([]float64, len(labels))
	for i, l := range labels {
		want[i] = l.y
	}
	ys := spreadLabels(want, endLabelGap(), c.t+mt.tick/2, c.b-mt.tick/2)
	x, anchor := c.r+mt.gap, "start"
	if c.e.rtl {
		x, anchor = c.l-mt.gap, "end"
	}
	out := make([]*mark, len(labels))
	for i, l := range labels {
		out[i] = txt(st(chEndTx.Sheet()), x, ys[i], anchor, l.text, l.key, moving)
	}
	return out
}

// inlineRoom is the width the labels need beside the plot, and whether they
// fit: the labels may take a quarter of the chart's width, and the plot must
// be tall enough to stack them one under another.
func inlineRoom(labels []endLabel, width, height float64) (float64, bool) {
	if len(labels) == 0 || len(labels) > inlineMax {
		return 0, false
	}
	usual, widest := 0.0, 0.0
	for _, l := range labels {
		usual, widest = math.Max(usual, textW(l.text, mt.tick)), math.Max(widest, textMax(l.text, mt.tick))
	}
	room := usual + mt.gap
	// In a wide font the labels may also use the padding at the chart's edge.
	return math.Max(room, widest+mt.gap-mt.pad), room*4 <= width && float64(len(labels))*endLabelGap() <= height
}

// endLabelGap is the least distance between the centres of two labels.
func endLabelGap() float64 { return mt.tick + mt.tight }

// spreadLabels moves label centres apart until each is gap from the next, as
// near their wanted places as that allows, and keeps them within lo and hi. The
// order of the wanted places is kept. It is the least-squares answer: labels
// that crowd each other form a block that is centred on what its members want.
func spreadLabels(want []float64, gap, lo, hi float64) []float64 {
	n := len(want)
	order := make([]int, n)
	for i := range order {
		order[i] = i
	}
	slices.SortStableFunc(order, func(a, b int) int {
		switch {
		case want[a] < want[b]:
			return -1
		case want[a] > want[b]:
			return 1
		}
		return 0
	})
	// With the k-th label shifted up by k*gap, "gap apart" becomes "not above
	// the next", which pooling equal-level neighbours solves.
	type block struct {
		sum   float64
		count int
	}
	var blocks []block
	for k, i := range order {
		blocks = append(blocks, block{want[i] - float64(k)*gap, 1})
		for len(blocks) > 1 {
			a, b := blocks[len(blocks)-2], blocks[len(blocks)-1]
			if a.sum/float64(a.count) <= b.sum/float64(b.count) {
				break
			}
			blocks = append(blocks[:len(blocks)-2], block{a.sum + b.sum, a.count + b.count})
		}
	}
	out := make([]float64, n)
	top := math.Max(lo, hi-float64(n-1)*gap)
	k := 0
	for _, b := range blocks {
		level := math.Min(math.Max(b.sum/float64(b.count), lo), top)
		for range b.count {
			out[order[k]] = level + float64(k)*gap
			k++
		}
	}
	return out
}
