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

func TestTreeSelectKeepsSelectionDuringSearchAndRejectsDuplicateCreate(t *testing.T) {
	selected := rx.NewEqual([]string{"other"}, func(a, b []string) bool { return slices.Equal(a, b) })
	created := 0
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return TreeSelect(ctx, TreeSelectOpts{Common: kit.Common{ID: "category"}, Label: kit.Lit("Category"), Placeholder: kit.Lit("Choose"), Multiple: true, SelectedIDs: selected, CreateLabel: kit.Lit("Create category"), Nodes: []TreeItem{{ID: "tools", Label: kit.Lit("Tools"), Children: []TreeItem{{ID: "calipers", Label: kit.Lit("Calipers")}}}, {ID: "other", Label: kit.Lit("Other")}}, OnCreate: func(string) string { created++; return "new-id" }})
	})
	dom.QueryAll("button")[0].Click()
	search := dom.QueryAll(`[role="searchbox"]`)[0]
	search.Input("Calipers")
	if got := selected.Peek(); !slices.Equal(got, []string{"other"}) {
		t.Fatalf("selection during search %v, want [other]", got)
	}
	create := func() {
		for _, button := range dom.QueryAll("button") {
			if button.Text() == "Create category" {
				button.Click()
				return
			}
		}
		t.Fatal("create button not found")
	}
	create()
	if created != 0 {
		t.Fatalf("duplicate create calls %d, want 0", created)
	}
	search.Input("New branch")
	create()
	if created != 1 {
		t.Fatalf("create calls %d, want 1", created)
	}
	if !slices.Contains(selected.Peek(), "new-id") {
		t.Fatalf("selection %v does not contain new-id", selected.Peek())
	}
}

func TestTreeSelectKeepsAncestorPathsForDuplicateLeafNamesAndMarksMixedBranch(t *testing.T) {
	selected := rx.NewEqual([]string{"leaf-a"}, func(a, b []string) bool { return slices.Equal(a, b) })
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return TreeSelect(ctx, TreeSelectOpts{Label: kit.Lit("Category"), SelectedIDs: selected, ExpandedIDs: rx.NewEqual([]string{"branch-a", "branch-b"}, func(a, b []string) bool { return slices.Equal(a, b) }), Nodes: []TreeItem{
			{ID: "branch-a", Label: kit.Lit("A"), Children: []TreeItem{{ID: "leaf-a", Label: kit.Lit("Leaf")}, {ID: "other-a", Label: kit.Lit("Other")}}},
			{ID: "branch-b", Label: kit.Lit("B"), Children: []TreeItem{{ID: "leaf-b", Label: kit.Lit("Leaf")}}},
		}})
	})
	dom.QueryAll("button")[0].Click()
	search := dom.QueryAll(`[role="searchbox"]`)[0]
	search.Input("Leaf")
	rows := dom.QueryAll(`[role="treeitem"]`)
	if len(rows) != 4 {
		t.Fatalf("matching rows %d, want 4 including ancestor context", len(rows))
	}
	if got := rows[1].Text(); got != "A / Leaf" {
		t.Fatalf("first duplicate path %q, want A / Leaf", got)
	}
	if got := rows[3].Text(); got != "B / Leaf" {
		t.Fatalf("second duplicate path %q, want B / Leaf", got)
	}
	search.Input("")
	if got, _ := dom.QueryAll(`[role="treeitem"]`)[0].Attr("aria-checked"); got != "mixed" {
		t.Fatalf("branch checked state %q, want mixed", got)
	}
}

func TestTreeSelectLoadsLazyBranchOnExpansion(t *testing.T) {
	loads := 0
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return TreeSelect(ctx, TreeSelectOpts{Label: kit.Lit("Category"), Nodes: []TreeItem{{ID: "calibration", Label: kit.Lit("Calibration")}}, LazyIDs: []string{"calibration"}, LoadChildren: func(id string) []TreeItem {
			loads++
			return []TreeItem{{ID: "reference", Label: kit.Lit("Reference gauge")}}
		}})
	})
	dom.QueryAll("button")[0].Click()
	for _, button := range dom.QueryAll(`button[aria-label="Calibration"]`) {
		button.Click()
	}
	if loads != 1 {
		t.Fatalf("loads %d, want 1", loads)
	}
	if got := len(dom.QueryAll(`[role="treeitem"]`)); got != 2 {
		t.Fatalf("visible tree items %d, want 2", got)
	}
}
