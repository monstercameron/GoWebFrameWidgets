package charts

import (
	"context"
	"math"
	"slices"
	"strings"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

func TestSpokeFractionUsesPerAxisDomain(t *testing.T) {
	for _, tc := range []struct {
		value  float64
		domain Domain
		want   float64
	}{
		{0, Domain{Min: -10, Max: 10}, .5},
		{250, Domain{Min: 0, Max: 500}, .5},
		{-20, Domain{Min: -10, Max: 10}, 0},
		{600, Domain{Min: 0, Max: 500}, 1},
		{1, Domain{}, 0},
		{math.NaN(), Domain{Min: 0, Max: 10}, 0},
	} {
		if got := spokeFraction(tc.value, tc.domain); got != tc.want {
			t.Errorf("spokeFraction(%v, %+v) = %v, want %v", tc.value, tc.domain, got, tc.want)
		}
	}
}

func TestRadarLabelLinesAndFunnelMetrics(t *testing.T) {
	lines := radarLabelLines("long localized stage label", 45, 10)
	if len(lines) < 2 || slices.Contains(lines, "") {
		t.Errorf("wrapped lines = %v, want multiple non-empty lines", lines)
	}
	e := &env{ctx: context.Background(), t: rx.Untracked()}
	vals := []float64{100, 60, 30}
	if got := funnelMetricValue(e, vals, 2, FunnelShareOfFirst); got != "30%" {
		t.Errorf("share of first = %q, want 30%%", got)
	}
	if got := funnelMetricValue(e, vals, 2, FunnelConversionFromPrevious); got != "50%" {
		t.Errorf("conversion = %q, want 50%%", got)
	}
	if got := funnelMetricValue(e, vals, 2, FunnelDropOffFromPrevious); got != "50%" {
		t.Errorf("drop-off = %q, want 50%%", got)
	}
	if got := funnelMetricValue(e, []float64{100, 0, 5}, 2, FunnelConversionFromPrevious); got != e.msg("ch.funnel.unavailable") {
		t.Errorf("conversion after zero = %q, want unavailable", got)
	}
	if got := funnelMetricValue(e, vals, 0, FunnelConversionFromPrevious); got != e.msg("ch.funnel.unavailable") {
		t.Errorf("first-stage conversion = %q, want unavailable", got)
	}
	problems := (RadarOpts{Axes: rx.Const([]kit.Text{kit.Lit("a"), kit.Lit("b"), kit.Lit("c")}), Series: rx.Const([]Values{{Values: []float64{1, 2, 3}}}), Scales: []SpokeScale{{Domain: Domain{Min: 4, Max: 4}}}}).problems()
	if !slices.ContainsFunc(problems, func(problem string) bool { return strings.Contains(problem, "Scales[0].Domain") }) {
		t.Errorf("invalid spoke diagnostic = %v, want Scales[0].Domain warning", problems)
	}
}
