//go:build !js || !wasm

package pages

import "testing"

func TestLabSum(t *testing.T) {
	for _, tc := range []struct {
		in      string
		decimal string
		want    int64
		ok      bool
	}{
		{"12+8.50", ".", 2050, true},
		{"10-2.5+0.05", ".", 755, true},
		{"3+4", ".", 700, true},
		{"12+8,50", ",", 2050, true},
		{"12+8.5", ",", 0, false},
		{"12+", ".", 0, false},
		{"+12", ".", 0, false},
		{"12", ".", 0, false},
		{"1.234+1", ".", 0, false},
		{"1.2.3+1", ".", 0, false},
		{"9223372036854775807+1", ".", 0, false},
	} {
		got, ok := labSum(tc.in, 2, tc.decimal)
		if got != tc.want || ok != tc.ok {
			t.Errorf("labSum(%q, %q) = %d, %v; want %d, %v", tc.in, tc.decimal, got, ok, tc.want, tc.ok)
		}
	}
}
