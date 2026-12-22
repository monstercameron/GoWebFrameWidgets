//go:build !js || !wasm

package widgets

import (
	"context"
	"slices"
	"strings"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/testkit"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

func flowTiles(spans ...DashboardSpan) []DashboardFlowTile {
	out := make([]DashboardFlowTile, len(spans))
	for i, s := range spans {
		out[i] = DashboardFlowTile{ID: string(rune('a' + i)), Span: s}
	}
	return out
}

func TestDashboardFlowPackFillsTheLastTileOfEachRow(t *testing.T) {
	const q, hf, f = DashboardQuarter, DashboardHalf, DashboardFull
	tests := []struct {
		name           string
		spans          []DashboardSpan
		fill           bool
		wide, mid, sum string
	}{
		{"no fill keeps the spans", []DashboardSpan{q, hf, q}, false, "1 2 1", "2 2 2", ""},
		{"quarters fill the row", []DashboardSpan{q, q, q, q}, true, "1 1 1 1", "2 2 2 2", ""},
		{"a lone quarter takes the whole last row", []DashboardSpan{q, q, q, q, q}, true, "1 1 1 1 4", "2 2 2 2 4", ""},
		{"three quarters stretch the third", []DashboardSpan{q, q, q}, true, "1 1 2", "2 2 4", ""},
		{"a half that does not fit ends the row before it", []DashboardSpan{q, hf, hf}, true, "1 3 4", "2 2 4", ""},
		{"a full row stays alone", []DashboardSpan{hf, f, q}, true, "4 4 4", "4 4 4", ""},
		{"halves", []DashboardSpan{hf, hf, hf}, true, "2 2 4", "2 2 4", ""},
		{"a quarter then a full row", []DashboardSpan{q, f}, true, "4 4", "4 4", ""},
		{"mixed", []DashboardSpan{q, hf, q, hf, hf, q}, true, "1 2 1 2 2 4", "2 2 2 2 2 2", ""},
		{"no tiles", nil, true, "", "", ""},
	}
	join := func(n []int) string {
		var s []string
		for _, v := range n {
			s = append(s, string(rune('0'+v)))
		}
		return strings.Join(s, " ")
	}
	for _, tt := range tests {
		tiles := flowTiles(tt.spans...)
		if got := join(dashboardFlowPack(tiles, tt.fill, 1)); got != tt.wide {
			t.Errorf("%s: wide got %q, want %q", tt.name, got, tt.wide)
		}
		if got := join(dashboardFlowPack(tiles, tt.fill, 2)); got != tt.mid {
			t.Errorf("%s: mid got %q, want %q", tt.name, got, tt.mid)
		}
	}
}

func TestDistinctTilesDropsMissingAndRepeatedIDs(t *testing.T) {
	in := []DashboardFlowTile{{ID: "a"}, {ID: ""}, {ID: "b"}, {ID: "a", Span: DashboardHalf}}
	if got, want := distinctTiles(in), []DashboardFlowTile{{ID: "a"}, {ID: "b"}}; !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

// attr reads an attribute of an element, "" when it has none.
func attr(e *testkit.TestEl, name string) string {
	v, _ := e.Attr(name)
	return v
}

func flowFixture(tiles rx.Getter[[]DashboardFlowTile], fill bool, drawn *[]string) func(context.Context) h.Node {
	return func(ctx context.Context) h.Node {
		return DashboardFlow(ctx, DashboardFlowOpts{Common: kit.Common{ID: "flow"}, Label: kit.Lit("Money"), Tiles: tiles, Fill: fill,
			Tile: func(_ context.Context, id string) PanelOpts {
				if drawn != nil {
					*drawn = append(*drawn, id)
				}
				return PanelOpts{Title: kit.Lit("Tile " + id), Body: func(context.Context) h.Node { return h.P(h.T("Body " + id)) }}
			}})
	}
}

func TestDashboardFlowDrawsLabelledTilesWithHeadingsInTheGivenOrder(t *testing.T) {
	tiles := rx.NewEqual(flowTiles(DashboardQuarter, DashboardHalf, DashboardFull), slices.Equal[[]DashboardFlowTile])
	dom := testkit.Mount(t, flowFixture(tiles.Get, true, nil))
	if dom.ByRole("region", "Money") == nil {
		t.Fatalf("grid is not a region named by its label: %s", dom.HTML())
	}
	if dom.ByRole("heading", "Tile b") == nil {
		t.Errorf("a tile's title is not a heading: %s", dom.HTML())
	}
	sections := dom.QueryAll("section[data-tile-id]")
	if len(sections) != 3 {
		t.Fatalf("got %d tiles , want 3: %s", len(sections), dom.HTML())
	}
	for i, id := range []string{"a", "b", "c"} {
		s := sections[i]
		if got := attr(s, "data-tile-id"); got != id {
			t.Errorf("tile %d is %q, want %q", i, got, id)
		}
		title := dom.QueryAll("#" + attr(s, "aria-labelledby"))
		if len(title) == 0 || !strings.Contains(title[0].Text(), "Tile "+id) {
			t.Errorf("tile %q is not labelled by its title: %s", id, dom.HTML())
		}
	}
	for i, want := range []string{"quarter", "half", ""} {
		if got := attr(sections[i], "data-span"); got != want {
			t.Errorf("tile %d data-span %q, want %q", i, got, want)
		}
	}
	// A quarter and a half leave a quarter of the row on a wide screen, which Fill gives to the half.
	if wide, _ := sections[1].CSSVar("--w-df-wide"); wide != "3" {
		t.Errorf("half tile --w-df-wide %q, want 3", wide)
	}
	if mid, _ := sections[1].CSSVar("--w-df-mid"); mid != "2" {
		t.Errorf("half tile --w-df-mid %q, want 2: a quarter is a half there, so the row is full", mid)
	}
}

func TestDashboardFlowReordersWithoutDrawingATileAgain(t *testing.T) {
	tiles := rx.NewEqual(flowTiles(DashboardQuarter, DashboardQuarter, DashboardHalf), slices.Equal[[]DashboardFlowTile])
	var drawn []string
	dom := testkit.Mount(t, flowFixture(tiles.Get, false, &drawn))
	order := func() string {
		var ids []string
		for _, s := range dom.QueryAll("section[data-tile-id]") {
			ids = append(ids, attr(s, "data-tile-id"))
		}
		return strings.Join(ids, "")
	}
	if got := order(); got != "abc" {
		t.Fatalf("order %q, want abc", got)
	}
	n := len(drawn)
	tiles.Set([]DashboardFlowTile{{ID: "c", Span: DashboardHalf}, {ID: "a", Span: DashboardHalf}, {ID: "b", Span: DashboardQuarter}})
	if got := order(); got != "cab" {
		t.Errorf("after a move got %q, want cab", got)
	}
	if len(drawn) != n {
		t.Errorf("a move and a Span change drew tiles again: %v", drawn[n:])
	}
	if got := attr(dom.QueryAll(`[data-tile-id="a"]`)[0], "data-span"); got != "half" {
		t.Errorf("tile a data-span %q after its Span changed, want half", got)
	}
	tiles.Set([]DashboardFlowTile{{ID: "c"}, {ID: "d"}})
	if got := order(); got != "cd" {
		t.Errorf("after hiding and adding got %q, want cd", got)
	}
	if got, want := drawn[n:], []string{"d"}; !slices.Equal(got, want) {
		t.Errorf("drew %v after hiding a, b and adding d, want only %v", got, want)
	}
}

func TestDashboardFlowWarnsAboutATileWithoutATitleAndRepeatedIDs(t *testing.T) {
	var warnings []string
	defer ds.SetWarnSink(func(s string) { warnings = append(warnings, s) })()
	testkit.Mount(t, func(ctx context.Context) h.Node {
		return DashboardFlow(ctx, DashboardFlowOpts{Tiles: rx.Const([]DashboardFlowTile{{ID: "x"}, {ID: "x"}, {ID: "y", Span: "wide"}}),
			Tile: func(context.Context, string) PanelOpts { return PanelOpts{} }})
	})
	if !ds.Dev {
		return
	}
	joined := strings.Join(warnings, "\n")
	for _, want := range []string{`tile "x" has no Title`, "every tile needs its own ID", `"wide" is not one of`} {
		if !strings.Contains(joined, want) {
			t.Errorf("warnings %q lack %q", joined, want)
		}
	}
}
