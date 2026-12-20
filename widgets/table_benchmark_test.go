//go:build !js || !wasm

package widgets

import (
	"strconv"
	"testing"
)

// BenchmarkDataTableSelection measures headless interaction with a sorted,
// searched page. Count comparisons and value reads separately from DOM work.
func BenchmarkDataTableSelection(b *testing.B) {
	for _, n := range []int{1000, 10000} {
		b.Run(strconv.Itoa(n), func(b *testing.B) {
			var comparisons, reads int
			dom := mountSortedTable(b, n, &comparisons, &reads)
			dom.ByLabel("Search").Input("1")
			all := dom.QueryAll("thead input")[0]
			initial := comparisons
			comparisons, reads = 0, 0
			b.ReportAllocs()
			for b.Loop() {
				all.Click()
			}
			b.ReportMetric(float64(initial), "setup-comparisons")
			b.ReportMetric(float64(comparisons)/float64(b.N), "comparisons/op")
			b.ReportMetric(float64(reads)/float64(b.N), "reads/op")
		})
	}
}

// BenchmarkTableSelectPage exercises the linear selection merge separately
// from mounting rows. Half the page already belongs to the selection.
func BenchmarkTableSelectPage(b *testing.B) {
	for _, n := range []int{1000, 10000} {
		b.Run(strconv.Itoa(n), func(b *testing.B) {
			selected := make([]string, n)
			shown := make([]tableRecord[int], n)
			for i := range selected {
				selected[i] = strconv.Itoa(i)
				shown[i].key = strconv.Itoa(i + n/2)
			}
			b.ReportAllocs()
			for b.Loop() {
				if got, want := len(selectTablePage(selected, shown, true)), n+n/2; got != want {
					b.Fatalf("got %d selected keys, want %d", got, want)
				}
			}
		})
	}
}
