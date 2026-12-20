package charts

import (
	"math"
	"time"
)

// linear maps a domain onto a range.
type linear struct{ d0, d1, r0, r1 float64 }

// at maps a value; a flat domain maps to the middle of the range.
func (s linear) at(v float64) float64 {
	if s.d1 == s.d0 {
		return (s.r0 + s.r1) / 2
	}
	return s.r0 + (v-s.d0)/(s.d1-s.d0)*(s.r1-s.r0)
}

// invert maps a position back to a value.
func (s linear) invert(p float64) float64 {
	if s.r1 == s.r0 {
		return s.d0
	}
	return s.d0 + (p-s.r0)/(s.r1-s.r0)*(s.d1-s.d0)
}

// band places n categories along a range, with room between and around them.
type band struct {
	n        int
	r0, r1   float64
	inner    float64 // fraction of a step left empty between bands
	outer    float64 // steps left empty at each end
	stepSize float64
}

// newBand builds a band scale; inner and outer are fractions of a step.
func newBand(n int, r0, r1, inner, outer float64) band {
	b := band{n: n, r0: r0, r1: r1, inner: inner, outer: outer}
	if n > 0 {
		b.stepSize = (r1 - r0) / (float64(n) - inner + 2*outer)
	}
	return b
}

func (b band) step() float64  { return b.stepSize }
func (b band) width() float64 { return b.stepSize * (1 - b.inner) }

// start is the low edge of band i.
func (b band) start(i int) float64 { return b.r0 + b.stepSize*b.outer + b.stepSize*float64(i) }

// center is the middle of band i.
func (b band) center(i int) float64 { return b.start(i) + b.width()/2 }

// niceStep returns a step of 1, 2 or 5 times a power of ten, chosen so that
// about count steps cover span.
func niceStep(span float64, count int) float64 {
	if span <= 0 || math.IsNaN(span) || math.IsInf(span, 0) || count < 1 {
		return 1
	}
	raw := span / float64(count)
	mag := math.Pow(10, math.Floor(math.Log10(raw)))
	switch f := raw / mag; {
	case f <= 1.5:
		return mag
	case f <= 3:
		return 2 * mag
	case f <= 7:
		return 5 * mag
	}
	return 10 * mag
}

// clean removes the binary noise that multiplying a step leaves behind.
func clean(v, step float64) float64 {
	places := 0
	if step < 1 {
		places = int(math.Ceil(-math.Log10(step))) + 1
	}
	p := math.Pow(10, float64(places))
	return math.Round(v*p) / p
}

// niceExtent widens [lo, hi] to whole steps and returns the ticks on it, so
// the first and last tick sit on the edges of the axis.
func niceExtent(lo, hi float64, count int) (ticks []float64, nlo, nhi, step float64) {
	if hi < lo {
		lo, hi = hi, lo
	}
	if hi == lo {
		pad := math.Max(math.Abs(lo)*0.1, 1)
		lo, hi = lo-pad, hi+pad
	}
	step = niceStep(hi-lo, count)
	if !finite(hi-lo) || !finite(step) || step <= 0 {
		return []float64{lo, hi}, lo, hi, 1
	}
	nlo = clean(math.Floor(lo/step)*step, step)
	nhi = clean(math.Ceil(hi/step)*step, step)
	if !finite(nlo) || !finite(nhi) {
		return []float64{lo, hi}, lo, hi, step
	}
	// The step can be smaller than the distance between adjacent floats at
	// this offset. Do not keep appending the same tick in that case.
	for v := nlo; finite(v) && v <= nhi+step/2; v += step {
		ticks = append(ticks, clean(v, step))
		if v+step <= v {
			break
		}
	}
	return ticks, nlo, nhi, step
}

// ticksWithin returns the nice ticks that fall inside [lo, hi].
func ticksWithin(lo, hi float64, count int) (ticks []float64, step float64) {
	if hi < lo {
		lo, hi = hi, lo
	}
	if hi == lo {
		return []float64{lo}, 1
	}
	step = niceStep(hi-lo, count)
	if !finite(hi-lo) || !finite(step) || step <= 0 {
		return []float64{lo, hi}, 1
	}
	for v := math.Ceil(lo/step) * step; finite(v) && v <= hi+step/1e6; v += step {
		ticks = append(ticks, clean(v, step))
		if v+step <= v {
			break
		}
	}
	return ticks, step
}

// decimals is how many fraction digits a tick step needs.
func decimals(step float64) int {
	if step <= 0 || step >= 1 {
		return 0
	}
	return int(math.Ceil(-math.Log10(step) - 1e-9))
}

// Seconds in the time steps. Months and years are calendar steps.
const (
	minute = 60.0
	hour   = 3600.0
	day    = 86400.0
)

var timeSteps = []float64{1, 5, 15, 30, minute, 5 * minute, 15 * minute, 30 * minute, hour, 3 * hour, 6 * hour, 12 * hour, day, 2 * day, 7 * day}

// timeTicks returns about count ticks on [lo, hi] (seconds since the epoch) on
// round times: whole seconds to days in UTC, then months and years on the
// calendar. step is the spacing in seconds (a month counts as 30 days).
func timeTicks(lo, hi float64, count int) (ticks []float64, step float64) {
	if hi < lo {
		lo, hi = hi, lo
	}
	if hi == lo || count < 1 {
		return []float64{lo}, day
	}
	want := (hi - lo) / float64(count)
	for _, s := range timeSteps {
		if s >= want {
			for v := math.Ceil(lo/s) * s; v <= hi; v += s {
				ticks = append(ticks, v)
				if v+s <= v {
					break
				}
			}
			return ticks, s
		}
	}
	months := []int{1, 3, 6, 12, 24, 60, 120, 240, 600}
	for _, m := range months {
		if float64(m)*30*day < want {
			continue
		}
		t := time.Unix(int64(lo), 0).UTC()
		first := time.Date(t.Year(), time.Month(1+(int(t.Month())-1)/m*m), 1, 0, 0, 0, 0, time.UTC)
		if m >= 12 {
			first = time.Date(t.Year()/(m/12)*(m/12), 1, 1, 0, 0, 0, 0, time.UTC)
		}
		c := first
		for range count + 3 {
			if float64(c.Unix()) > hi {
				break
			}
			if v := float64(c.Unix()); v >= lo {
				ticks = append(ticks, v)
			}
			c = c.AddDate(0, m, 0)
		}
		return ticks, float64(m) * 30 * day
	}
	return []float64{lo, hi}, hi - lo
}
