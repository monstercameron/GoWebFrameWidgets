//go:build !js || !wasm

package widgets

import (
	"context"
	"slices"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/testkit"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

func TestTreeControlledExpansionAndSelection(t *testing.T) {
	expanded := rx.NewEqual([]string{}, slices.Equal[[]string])
	selected := rx.NewEqual([]string{}, slices.Equal[[]string])
	selectCalls, toggleCalls := 0, 0
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		ctx = withWidgetMessages(ctx)
		return Tree(ctx, TreeOpts{Common: kit.Common{ID: "bench-tree"}, Label: kit.Lit("Bench"), Multi: true,
			Expanded: []string{"bench1"}, Selected: []string{"g10"}, ExpandedIDs: expanded, SelectedIDs: selected,
			Nodes:    []TreeItem{{ID: "bench1", Label: kit.Lit("Bench 1"), Children: []TreeItem{{ID: "gauges", Label: kit.Lit("Gauges"), Children: []TreeItem{{ID: "g10", Label: kit.Lit("10 mm")}, {ID: "g25", Label: kit.Lit("25 mm")}}}}}},
			OnSelect: func([]string) { selectCalls++ }, OnToggle: func(string, bool) { toggleCalls++ }})
	})
	expanded.Set([]string{"unknown", "gauges", "bench1"})
	selected.Set([]string{"g25", "g10", "unknown"})
	dom.Flush()
	if got := len(dom.QueryAll(`[role="treeitem"]`)); got != 4 {
		t.Fatalf("visible nodes %d, want 4", got)
	}
	if got := selected.Peek(); !slices.Equal(got, []string{"g10", "g25"}) {
		t.Fatalf("selected signal %v, want [g10 g25]", got)
	}
	if selectCalls != 0 || toggleCalls != 0 {
		t.Fatalf("external sync emitted callbacks %d/%d, want 0/0", selectCalls, toggleCalls)
	}
	if selectCalls != 0 {
		t.Fatalf("external sync emitted %d selection callbacks, want 0", selectCalls)
	}
	expanded.Set([]string{})
	dom.Flush()
	root := dom.QueryAll(`[role="treeitem"]`)[0]
	if got, _ := root.Attr("aria-expanded"); got != "false" {
		t.Fatalf("collapsed root aria-expanded %q, want false", got)
	}
	if got, _ := root.Attr("tabindex"); got != "0" {
		t.Fatalf("focused visible row tabindex %q, want 0", got)
	}
	if got := selected.Peek(); !slices.Equal(got, []string{"g10", "g25"}) {
		t.Fatalf("selection after collapse %v, want [g10 g25]", got)
	}
}
