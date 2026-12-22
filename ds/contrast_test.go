package ds

import (
	"math"
	"strconv"
	"testing"
)

// luminance is the WCAG relative luminance of a #RRGGBB colour.
func luminance(t *testing.T, hex string) float64 {
	t.Helper()
	if len(hex) != 7 || hex[0] != '#' {
		t.Fatalf("%q is not #RRGGBB", hex)
	}
	var l float64
	for i, w := range []float64{0.2126, 0.7152, 0.0722} {
		v, err := strconv.ParseUint(hex[1+2*i:3+2*i], 16, 8)
		if err != nil {
			t.Fatal(err)
		}
		c := float64(v) / 255
		if c <= 0.03928 {
			c /= 12.92
		} else {
			c = math.Pow((c+0.055)/1.055, 2.4)
		}
		l += w * c
	}
	return l
}

// contrastRatio is the WCAG contrast ratio of two #RRGGBB colours.
func contrastRatio(t *testing.T, a, b string) float64 {
	la, lb := luminance(t, a), luminance(t, b)
	return (math.Max(la, lb) + 0.05) / (math.Min(la, lb) + 0.05)
}

// TestYellowInkReadsOnYellow keeps the text on the yellow fill at WCAG AA body
// text contrast in every mode. Yellow itself is a fill in light mode: as text
// on the light page it is too faint, so it only ever sits behind --fw-yellow-ink.
func TestYellowInkReadsOnYellow(t *testing.T) {
	yellow, ink := stock("--fw-yellow"), stock("--fw-yellow-ink")
	if yellow == nil || ink == nil {
		t.Fatal("--fw-yellow or --fw-yellow-ink is not a token")
	}
	for _, mode := range []string{"light", "dark", "contrast"} {
		if got := contrastRatio(t, pick(*yellow, mode), pick(*ink, mode)); got < 4.5 {
			t.Errorf("--fw-yellow-ink on --fw-yellow in %s is %.2f:1, want at least 4.5:1", mode, got)
		}
	}
}
