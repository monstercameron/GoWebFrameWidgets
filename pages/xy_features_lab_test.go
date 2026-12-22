package pages

import (
	"slices"
	"testing"

	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

func TestXYFeatureLabDataFollowsTimeScaleAndWeights(t *testing.T) {
	linear := seriesPreset("weekly", false)
	timed := seriesPreset("weekly", true)
	if len(linear) == 0 || len(timed) == 0 {
		t.Fatal("weekly preset is empty")
	}
	if got := timed[0].Points[0].X; got != timeBase {
		t.Errorf("got first time X %v, want Unix second %v", got, timeBase)
	}
	if got := timed[0].Points[1].X - timed[0].Points[0].X; got != 3*3600 {
		t.Errorf("got time step %v seconds, want 10800", got)
	}
	weights := scatterWeights(scatterPreset("single", false))
	if len(weights) != 1 || len(weights[0]) != 40 {
		t.Fatalf("got weight dimensions %v, want 1 by 40", len(weights))
	}
	if weights[0][0] != 1 || weights[0][3] != 4 {
		t.Errorf("got first bubble weights %v, want 1 and 4", weights[0][:4])
	}
}

func TestXYLabsOfferFullTimeFormat(t *testing.T) {
	for id, l := range map[string]*lab{"line": lineLab(), "area": areaLab(), "scatter": scatterLab()} {
		if l.byKey["formatXFull"] == nil {
			t.Errorf("%s lab has no FormatXFull parameter", id)
		}
		if !containsOption(chartRef[id], "FormatXFull") {
			t.Errorf("%s reference has no FormatXFull row", id)
		}
	}
	for _, p := range seriesPreset("monthly", true)[0].Points {
		if int64(p.X)%86400 != 0 {
			t.Errorf("monthly time point %v is not at midnight UTC", p.X)
		}
	}
}

func TestXYLabsOfferInlineLegendForLineAndAreaOnly(t *testing.T) {
	inline := func(l *lab) bool {
		return slices.ContainsFunc(l.byKey["legend"].opts, func(o kit.Option) bool { return o.Value == "inline" })
	}
	if !inline(lineLab()) || !inline(areaLab()) {
		t.Error("the line and area labs lack the inline legend choice")
	}
	if inline(scatterLab()) {
		t.Error("the scatter lab offers an inline legend, which Scatter does not draw")
	}
}
