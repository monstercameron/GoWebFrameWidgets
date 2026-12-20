package consumer

import (
	"testing"

	"github.com/monstercameron/GoWebFrameWidgets/charts"
	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
	"github.com/monstercameron/GoWebFrameWidgets/widgets"
)

func TestRestaurantPinnedAPI(t *testing.T) {
	button := kit.ButtonOpts{Label: kit.Lit("Save"), Common: kit.Common{ID: "save"}}
	if button.ID != "save" {
		t.Fatalf("got %q, want save", button.ID)
	}
	if len((ds.Config{Density: ds.DensityCompact}).Globals()) == 0 {
		t.Fatal("configured globals are empty")
	}
	series := charts.Series{Name: kit.Lit("Balance"), Points: []charts.Point{{X: 1, Y: 2}}}
	if len(series.Points) != 1 {
		t.Fatalf("got %d points, want 1", len(series.Points))
	}
	var options widgets.TableOpts[string]
	if options.PageSize != 0 {
		t.Fatalf("got page size %d, want zero value", options.PageSize)
	}
	if _, ok := map[charts.Point]bool{{X: 1, Y: 2}: true}[charts.Point{X: 1, Y: 2}]; !ok {
		t.Fatal("chart point is not comparable")
	}
}
