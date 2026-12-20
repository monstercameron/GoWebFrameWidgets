package charts

import (
	"math"
	"slices"
	"testing"
)

func TestSummarizeQuartileRulesAndOutliers(t *testing.T) {
	tests := []struct {
		name string
		rule QuartileRule
		want FiveNumberSummary
	}{
		{"exclusive odd sample", QuartileExclusive, FiveNumberSummary{Min: 1, Q1: 2, Median: 4, Q3: 6, Max: 7}},
		{"inclusive odd sample", QuartileInclusive, FiveNumberSummary{Min: 1, Q1: 2.5, Median: 4, Q3: 5.5, Max: 7}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := summarize([]float64{7, 1, 5, 3, 4, 2, 6}, test.rule)
			if got.Min != test.want.Min || got.Q1 != test.want.Q1 || got.Median != test.want.Median || got.Q3 != test.want.Q3 || got.Max != test.want.Max || len(got.Outliers) != 0 {
				t.Fatalf("got %+v, want %+v", got, test.want)
			}
		})
	}
	got := summarize([]float64{1, 2, 3, 4, 5, 6, 100}, QuartileExclusive)
	if got.Min != 1 || got.Max != 6 || !slices.Equal(got.Outliers, []float64{100}) {
		t.Fatalf("got %+v, want whiskers 1..6 and outlier 100", got)
	}
}

func TestSummarizeTiesAndNonFiniteValues(t *testing.T) {
	got := summarize([]float64{math.NaN(), 5, 5, math.Inf(1), 5}, QuartileExclusive)
	want := FiveNumberSummary{Min: 5, Q1: 5, Median: 5, Q3: 5, Max: 5}
	if got.Min != want.Min || got.Q1 != want.Q1 || got.Median != want.Median || got.Q3 != want.Q3 || got.Max != want.Max || len(got.Outliers) != 0 {
		t.Fatalf("got %+v, want %+v", got, want)
	}
	if validSummary(FiveNumberSummary{Min: 2, Q1: 4, Median: 3, Q3: 5, Max: 6}) {
		t.Fatal("unordered summary accepted")
	}
	if validSummary(FiveNumberSummary{Min: 1, Q1: math.NaN(), Median: 3, Q3: 4, Max: 5}) {
		t.Fatal("non-finite summary accepted")
	}
}

func TestSummarizeEmptyAndSingleton(t *testing.T) {
	if got := summarize([]float64{math.NaN()}, QuartileExclusive); got.Min != 0 || got.Q1 != 0 || got.Median != 0 || got.Q3 != 0 || got.Max != 0 || len(got.Outliers) != 0 {
		t.Fatalf("got %+v, want empty summary", got)
	}
	want := FiveNumberSummary{Min: 8, Q1: 8, Median: 8, Q3: 8, Max: 8}
	if got := summarize([]float64{8}, QuartileExclusive); got.Min != want.Min || got.Q1 != want.Q1 || got.Median != want.Median || got.Q3 != want.Q3 || got.Max != want.Max {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}

func TestHasFiniteSample(t *testing.T) {
	if hasFiniteSample([]float64{math.NaN(), math.Inf(-1)}) {
		t.Fatal("non-finite sample marked present")
	}
	if !hasFiniteSample([]float64{math.NaN(), 0}) {
		t.Fatal("zero-valued measurement marked absent")
	}
}
