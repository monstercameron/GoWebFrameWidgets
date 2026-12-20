//go:build !js || !wasm

package charts

import (
	"context"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/testkit"

	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

func selectedShapeCount(dom *testkit.TestDOM, selector string) int {
	count := 0
	for _, el := range dom.QueryAll(selector) {
		if value, ok := el.Attr("data-selected"); ok && value == "true" {
			count++
		}
	}
	return count
}

func TestBarStableKeysSelectionAndActivation(t *testing.T) {
	type snapshot struct {
		labels []kit.Text
		keys   []string
		values []Values
	}
	data := rx.New(&snapshot{
		labels: kit.Lits("Rent", "Food"), keys: []string{"rent", "food"},
		values: []Values{{Key: "actuals", Name: kit.Lit("Spend"), Values: []float64{40, 25}}},
	})
	selected := rx.New(&[]string{"food"})
	var active, activated []Active
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return Bar(ctx, BarOpts{
			Common: kit.Common{ID: "spend"}, Title: kit.Lit("Spend by category"),
			Labels:       func(t *rx.Track) []kit.Text { return data.Get(t).labels },
			Keys:         func(t *rx.Track) []string { return data.Get(t).keys },
			Series:       func(t *rx.Track) []Values { return data.Get(t).values },
			SelectedKeys: func(t *rx.Track) []string { return *selected.Get(t) },
			OnActive:     func(a Active) { active = append(active, a) },
			OnActivate:   func(a Active) { activated = append(activated, a) },
		})
	})
	plot := one(t, dom, "#spend-plot")
	plot.KeyDown("Home")
	if len(active) == 0 || len(activated) != 0 {
		t.Fatalf("inspection got %d active and %d activated callbacks, want active and no activation", len(active), len(activated))
	}
	plot.KeyDown("Enter")
	if len(activated) != 1 || activated[0].Key != "rent" || activated[0].SeriesKey != "actuals" {
		t.Fatalf("got activations %+v, want one rent/actuals activation", activated)
	}
	if got := selectedShapeCount(dom, "#spend-plot rect"); got != 1 {
		t.Fatalf("got %d selected bars, want 1", got)
	}

	data.Set(&snapshot{
		labels: kit.Lits("Food", "Rent"), keys: []string{"food", "rent"},
		values: []Values{{Key: "actuals", Name: kit.Lit("Spend"), Values: []float64{27, 42}}},
	})
	dom.Flush()
	if got := selectedShapeCount(dom, "#spend-plot rect"); got != 1 {
		t.Fatalf("after reorder got %d selected bars, want 1", got)
	}
	var selectedButton *testkit.TestEl
	for _, button := range dom.QueryAll("#spend-table button") {
		if value, ok := button.Attr("aria-pressed"); ok && value == "true" {
			selectedButton = button
		}
	}
	if selectedButton == nil {
		t.Fatal("selected table action is missing")
	}
	selectedButton.Click()
	if len(activated) != 2 || activated[1].Key != "food" || activated[1].SeriesKey != "actuals" {
		t.Fatalf("table activation got %+v, want stable food/actuals key", activated)
	}
}

func TestPieClickAndKeyboardActivateStableSlice(t *testing.T) {
	labels := rx.New(&[]string{"Search", "Direct", "Social"})
	keys := rx.New(&[]string{"search", "direct", "social"})
	values := rx.New(&[]float64{40, 30, 20})
	selected := rx.New(&[]string{"social"})
	var activated []Active
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return Pie(ctx, PieOpts{
			Common: kit.Common{ID: "traffic"}, Title: kit.Lit("Traffic"),
			Labels:       func(t *rx.Track) []kit.Text { return kit.Lits((*labels.Get(t))...) },
			Keys:         func(t *rx.Track) []string { return *keys.Get(t) },
			Values:       func(t *rx.Track) []float64 { return *values.Get(t) },
			SelectedKeys: func(t *rx.Track) []string { return *selected.Get(t) },
			OnActivate:   func(a Active) { activated = append(activated, a) },
		})
	})
	plot := one(t, dom, "#traffic-plot")
	plot.KeyDown("End")
	plot.KeyDown("Enter")
	if len(activated) != 1 || activated[0].Key != "social" || activated[0].Index != 2 {
		t.Fatalf("got keyboard activations %+v, want social at source index 2", activated)
	}
	if got := selectedShapeCount(dom, "#traffic-plot path"); got != 1 {
		t.Fatalf("got %d selected slices, want 1", got)
	}
	groups := dom.QueryAll("#traffic-plot g[data-s]")
	if len(groups) != 3 {
		t.Fatalf("got %d slice groups, want 3", len(groups))
	}
	socialColor, _ := groups[2].Attr("data-s")

	labels.Set(&[]string{"Social", "Search", "Direct"})
	keys.Set(&[]string{"social", "search", "direct"})
	values.Set(&[]float64{22, 42, 28})
	dom.Flush()
	if got := selectedShapeCount(dom, "#traffic-plot path"); got != 1 {
		t.Fatalf("after reorder got %d selected slices, want 1", got)
	}
	groups = dom.QueryAll("#traffic-plot g[data-s]")
	if len(groups) != 3 {
		t.Fatalf("after reorder got %d slice groups, want 3", len(groups))
	}
	if got, _ := groups[0].Attr("data-s"); got != socialColor {
		t.Fatalf("social palette slot changed from %q to %q", socialColor, got)
	}
	plot.Click()
	if len(activated) != 2 || activated[1].Key != "direct" {
		t.Fatalf("got pointer activations %+v, want one activation at the test event coordinates", activated)
	}
}

func TestSankeyLiveFlowActivation(t *testing.T) {
	links := rx.New(&[]SankeyLink{{"a", "b", 75}, {"a", "c", 25}})
	var activated []SankeyLink
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return Sankey(ctx, SankeyOpts{
			Common: kit.Common{ID: "flows"}, Title: kit.Lit("Flows"),
			Nodes:      rx.Const([]SankeyNode{{ID: "a"}, {ID: "b"}, {ID: "c"}}),
			Links:      func(t *rx.Track) []SankeyLink { return *links.Get(t) },
			OnActivate: func(link SankeyLink) { activated = append(activated, link) },
		})
	})
	plot := one(t, dom, "#flows-plot")
	plot.KeyDown("End")
	if len(activated) != 0 {
		t.Fatal("inspection fired an activation")
	}
	plot.KeyDown("Enter")
	if len(activated) != 1 || activated[0].Target != "c" {
		t.Fatalf("got %v, want one activation of c", activated)
	}
	links.Set(&[]SankeyLink{{"a", "b", 11}})
	dom.Flush()
	if got := len(dom.QueryAll("#flows-table tbody tr")); got != 1 {
		t.Fatalf("got %d updated rows, want 1", got)
	}
	one(t, dom, "#flows-activate-0-2").Click()
	if len(activated) != 2 || activated[1].Value != 11 {
		t.Fatalf("got %v, want updated table activation of 11", activated)
	}
}
