//go:build !js || !wasm

package charts

import (
	"context"
	"strings"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/testkit"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

func TestTreemapRendersTotalsAndZeroWeightNodes(t *testing.T) {
	nodes := []TreemapNode{{ID: "group", Label: kit.Lit("Group"), Children: []TreemapNode{{ID: "large", Label: kit.Lit("Large"), Weight: 7}}}, {ID: "zero", Label: kit.Lit("Zero"), Weight: 0}}
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return Treemap(ctx, TreemapOpts{Common: kit.Common{ID: "parts"}, Title: kit.Lit("Parts"), Nodes: rx.Const(nodes)})
	})
	html := dom.HTML()
	for _, want := range []string{"<figure", "<svg", "<table", "Group", "Zero", ">7<", "100%"} {
		if !strings.Contains(html, want) {
			t.Errorf("output lacks %q", want)
		}
	}
}

func TestTreemapKeyboardDrillsIntoAndBackOut(t *testing.T) {
	var paths [][]string
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return Treemap(ctx, TreemapOpts{Common: kit.Common{ID: "budget"}, Title: kit.Lit("Budget"),
			Nodes:       rx.Const([]TreemapNode{{ID: "housing", Label: kit.Lit("Housing"), Children: []TreemapNode{{ID: "rent", Label: kit.Lit("Rent"), Weight: 12}}}}),
			OnDrilldown: func(path []string) { paths = append(paths, slicesClone(path)) }})
	})
	plots := dom.QueryAll("#budget-plot")
	if len(plots) != 1 {
		t.Fatal("the treemap has no keyboard region")
	}
	plot := plots[0]
	plot.KeyDown("Home")
	plot.KeyDown("Enter")
	dom.Flush()
	if got := dom.HTML(); !strings.Contains(got, "Rent") || !strings.Contains(got, TreemapCatalog("en")["ch.treemap.parent"]) {
		t.Fatalf("drilldown did not render the child and parent row: %s", got)
	}
	plot.KeyDown("Home")
	plot.KeyDown("Enter")
	dom.Flush()
	if got := dom.HTML(); !strings.Contains(got, "Housing") || strings.Contains(got, "Rent") {
		t.Fatalf("drill-up did not restore the root level: %s", got)
	}
	if len(paths) != 2 || len(paths[0]) != 1 || paths[0][0] != "housing" || len(paths[1]) != 0 {
		t.Fatalf("got drill paths %v, want [[housing] []]", paths)
	}
}

func TestTreemapLayoutUsesWeightProportionsAndStableIDs(t *testing.T) {
	items := []treemapEntry{{key: "a", total: 1}, {key: "b", total: 3}}
	got := treemapLayout(items, 0, 0, 400, 100)
	if got["a"].w != 100 || got["b"].w != 300 || got["a"].x != 0 || got["b"].x != 100 {
		t.Errorf("got boxes %#v, want stable 1:3 weighted regions", got)
	}
	if total := treemapTotal([]TreemapNode{{ID: "parent", Weight: 999, Children: []TreemapNode{{ID: "child", Weight: 4}}}, {ID: "zero", Weight: 0}}); total != 4 {
		t.Errorf("got parent total %v, want 4", total)
	}
}

func TestTreemapCatalogCoversEveryLocale(t *testing.T) {
	for _, locale := range []string{"en", "es", "ar"} {
		got := TreemapCatalog(locale)
		for _, key := range []string{"ch.kind.treemap", "ch.treemap.parent", "ch.treemap.share", "ch.treemap.summary"} {
			if got[key] == "" {
				t.Errorf("locale %q lacks %q", locale, key)
			}
		}
	}
}
