package charts

import (
	"reflect"
	"testing"
)

// columnLabels is the issue's 29-column heatmap: a label on every step-th
// column, the rest empty.
func columnLabels(cols, step int) []string {
	out := make([]string, cols)
	for x := 0; x < cols; x += step {
		out[x] = "Jun"
		if x/step%2 == 1 {
			out[x] = "Jul"
		}
	}
	return out
}

// centresAt puts column x's centre at 10 px and the columns cw px apart.
func centresAt(n int, cw float64) []float64 {
	out := make([]float64, n)
	for x := range out {
		out[x] = 10 + cw*(float64(x)+0.5)
	}
	return out
}

func drawnColumns(got []axisLabel, centres []float64) []int {
	var out []int
	for _, a := range got {
		for x, c := range centres {
			if c == a.x {
				out = append(out, x)
			}
		}
	}
	return out
}

func TestThinLabelsShowsEveryLabelThatFits(t *testing.T) {
	// A 3-letter label is about 21 px at the tick size, so with 10 px columns
	// labels 4 or 5 columns apart clear one another, and all of them show.
	const cw = 10
	tests := []struct {
		name  string
		cols  int
		step  int
		width float64
		want  []int
	}{
		{"every 4th column on 29 columns", 29, 4, cw*29 + 2*cw, []int{0, 4, 8, 12, 16, 20, 24, 28}},
		{"every 5th column on 29 columns", 29, 5, cw*29 + 2*cw, []int{0, 5, 10, 15, 20, 25}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			centres := centresAt(tt.cols, cw)
			got := thinLabels(columnLabels(tt.cols, tt.step), centres, mt.tick, mt.gap, 0, tt.width)
			if idx := drawnColumns(got, centres); !reflect.DeepEqual(idx, tt.want) {
				t.Fatalf("got labels on columns %v, want %v", idx, tt.want)
			}
		})
	}
}

func TestThinLabelsThinsDenseLabelsWithoutOverlap(t *testing.T) {
	const cw = 10
	labels := make([]string, 29)
	for x := range labels {
		labels[x] = "Jun"
	}
	centres := centresAt(len(labels), cw)
	got := thinLabels(labels, centres, mt.tick, mt.gap, 0, cw*29+2*cw)
	// Labels one column apart are too close: the first and every k-th after it
	// are drawn, where k is the number of columns one label needs.
	k := 1
	for float64(k)*cw < textW(labels[0], mt.tick)+mt.gap {
		k++
	}
	var want []int
	for x := 0; x < 29; x += k {
		want = append(want, x)
	}
	if idx := drawnColumns(got, centres); !reflect.DeepEqual(idx, want) {
		t.Fatalf("got labels on columns %v, want %v (every %d)", idx, want, k)
	}
	for i := 1; i < len(got); i++ {
		prev, cur := got[i-1], got[i]
		if cur.x-textW(cur.text, mt.tick)/2 < prev.x+textW(prev.text, mt.tick)/2+mt.gap {
			t.Errorf("labels %q and %q overlap or sit closer than the gap", prev.text, cur.text)
		}
	}
}

func TestThinLabelsSkipsEmptyAndKeepsFirstWhenOthersDoNotFit(t *testing.T) {
	centres := centresAt(3, 1)
	got := thinLabels([]string{"", "Jun", "Jul"}, centres, mt.tick, mt.gap, 0, 100)
	if len(got) != 1 || got[0].text != "Jun" {
		t.Fatalf("got %v, want only the first non-empty label", got)
	}
}

func TestThinLabelsShortensAtTheEdge(t *testing.T) {
	// A long label centred 12 px from the left edge has 24 px either side of
	// its centre, so it is shortened to fit inside that.
	const room = 24
	got := thinLabels([]string{"Junuary"}, []float64{room / 2}, mt.tick, mt.gap, 0, 300)
	if len(got) != 1 || got[0].text == "Junuary" || textW(got[0].text, mt.tick) > room {
		t.Fatalf("got %v, want the label shortened to fit %d px", got, room)
	}
	if got := thinLabels([]string{"Junuary"}, []float64{0.5}, mt.tick, mt.gap, 0, 300); len(got) != 0 {
		t.Fatalf("got %v, want no label when nothing fits", got)
	}
}

func TestHeatKeyLayout(t *testing.T) {
	const font, gap = 10.0, 4.0
	tests := []struct {
		name              string
		lowRoom, highRoom float64
		width             float64
		low, high         string
		wantStacked       bool
		wantLow, wantHigh string
	}{
		{"both ends fit beside the ramp", 100, 100, 300, "Low 0", "400 High", false, "Low 0", "400 High"},
		{"the high end does not fit beside the ramp", 100, 10, 300, "Low 0", "400 commits High", true, "Low 0", "400 commits High"},
		{"both stack and shorten to half the row", 10, 10, 60, "Low 0 commits", "400 commits High", true, "", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := heatKeyLayout(tt.lowRoom, tt.highRoom, tt.width, tt.low, tt.high, font, gap)
			if got.stacked != tt.wantStacked {
				t.Fatalf("got stacked %v, want %v", got.stacked, tt.wantStacked)
			}
			if tt.wantLow != "" && (got.low != tt.wantLow || got.high != tt.wantHigh) {
				t.Fatalf("got %q and %q, want %q and %q", got.low, got.high, tt.wantLow, tt.wantHigh)
			}
			half := (tt.width - gap) / 2
			if textW(got.low, font) > half || textW(got.high, font) > half {
				t.Fatalf("got %q and %q, which do not fit the %g px half row", got.low, got.high, half)
			}
		})
	}
}

func TestThinLabelsRunsRightToLeft(t *testing.T) {
	// In a right-to-left chart column 0 is on the right, so the centres fall.
	const cw = 10
	const cols = 29
	centres := make([]float64, cols)
	for x := range centres {
		centres[x] = cw*cols + 10 - cw*(float64(x)+0.5)
	}
	labels := columnLabels(cols, 4)
	got := thinLabels(labels, centres, mt.tick, mt.gap, 0, cw*cols+20)
	var want []int
	for x := 0; x < cols; x += 4 {
		want = append(want, x)
	}
	if idx := drawnColumns(got, centres); !reflect.DeepEqual(idx, want) {
		t.Fatalf("got labels on columns %v, want %v", idx, want)
	}
}
