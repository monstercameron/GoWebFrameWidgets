package charts

import (
	"math"
	"slices"
	"testing"
)

func TestSharePercents(t *testing.T) {
	tests := []struct {
		name   string
		values []float64
		want   []int
	}{
		{"three equal parts", []float64{1, 1, 1}, []int{34, 33, 33}},
		{"two equal parts", []float64{5, 5}, []int{50, 50}},
		{"exact parts", []float64{10, 20, 30, 40}, []int{10, 20, 30, 40}},
		{"remainders decide the spare point", []float64{2, 1}, []int{67, 33}},
		{"zeros", []float64{0, 0}, []int{0, 0}},
		{"one share", []float64{5}, []int{100}},
		{"zero beside one share", []float64{0, 7, 0}, []int{0, 100, 0}},
		{"tiny share next to a large one", []float64{1000, 1, 0}, []int{100, 0, 0}},
		{"tiny shares among equal ones", []float64{1, 1, 1e-9, 1}, []int{34, 33, 0, 33}},
		{"empty", nil, []int{}},
		{"all zero", []float64{0, 0, 0}, []int{0, 0, 0}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := sharePercents(tc.values)
			if !slices.Equal(got, tc.want) {
				t.Errorf("sharePercents(%v) = %v, want %v", tc.values, got, tc.want)
			}
		})
	}
}

func TestSharePercentsAddToOneHundred(t *testing.T) {
	for _, values := range [][]float64{{1, 2, 4}, {3, 3, 3, 3, 3, 3, 3}, {0.1, 0.2, 0.7}, {9, 1e-6, 4, 0.5}} {
		sum := 0
		for _, p := range sharePercents(values) {
			sum += p
		}
		if sum != 100 {
			t.Errorf("sharePercents(%v) sums to %d, want 100", values, sum)
		}
	}
}

func TestShareValueCountsBadNumbersAsZero(t *testing.T) {
	tests := []struct {
		name string
		v    float64
		want float64
	}{
		{"positive", 2.5, 2.5},
		{"zero", 0, 0},
		{"negative", -3, 0},
		{"NaN", math.NaN(), 0},
		{"positive infinity", math.Inf(1), 0},
		{"negative infinity", math.Inf(-1), 0},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := shareValue(tc.v); got != tc.want {
				t.Errorf("shareValue(%v) = %v, want %v", tc.v, got, tc.want)
			}
		})
	}
}

func TestKeyedSharesKeepTheirSlots(t *testing.T) {
	var s slotter
	steps := []struct {
		keys []string
		want []int
	}{
		{[]string{"rent", "food"}, []int{0, 1}},
		{[]string{"food", "rent"}, []int{1, 0}},
		{[]string{"fun", "food", "rent"}, []int{2, 1, 0}},
	}
	for i, st := range steps {
		if got := s.assign(st.keys, nil); !slices.Equal(got, st.want) {
			t.Errorf("step %d: assign(%v) = %v, want %v", i, st.keys, got, st.want)
		}
	}
}
