package pages

import "testing"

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
