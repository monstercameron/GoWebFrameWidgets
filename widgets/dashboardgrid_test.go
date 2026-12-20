//go:build !js || !wasm

package widgets

import (
	"context"
	"strconv"
	"strings"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/testkit"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

func dashboardFixtures() []DashboardTile {
	note := rx.New("")
	return []DashboardTile{
		{ID: "balance", Row: 1, Column: 1, RowSpan: 2, ColumnSpan: 2, MinRows: 1, MinColumns: 1, MaxRows: 3, MaxColumns: 3, Label: kit.Lit("Balance"), Body: func(ctx context.Context) h.Node {
			return kit.TextField(ctx, kit.TextFieldOpts{Label: kit.Lit("Account note"), Value: note})
		}},
		{ID: "activity", Row: 1, Column: 3, RowSpan: 1, ColumnSpan: 2, Label: kit.Lit("Recent activity"), Body: func(context.Context) h.Node { return h.T("3 entries") }},
	}
}

func TestDashboardGridProposalCancelAndCommit(t *testing.T) {
	var saved []DashboardTile
	ref := &DashboardGridRef{}
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return DashboardGrid(ctx, DashboardGridOpts{Ref: ref, Columns: 4, Tiles: dashboardFixtures(), OnLayoutChange: func(tiles []DashboardTile) { saved = tiles }})
	})
	if !ref.Move("balance", 0, 2) {
		t.Fatal("Move returned false for available placement")
	}
	if got := ref.Layout()[0].Column; got != 3 {
		t.Fatalf("proposed column = %d, want 3", got)
	}
	dom.QueryAll("input")[0].Input("keep this note")
	if !ref.Move("balance", 0, -1) || dom.QueryAll("input")[0].Value() != "keep this note" {
		t.Fatalf("tile input state was lost across a layout edit: %q", dom.QueryAll("input")[0].Value())
	}
	if !ref.Cancel() {
		t.Fatal("Cancel returned false for pending proposal")
	}
	if got := ref.Layout()[0].Column; got != 1 {
		t.Fatalf("cancelled column = %d, want 1", got)
	}
	if !ref.Move("balance", 2, 0) || !ref.Commit() {
		t.Fatal("Move/Commit failed")
	}
	if len(saved) != 2 || saved[0].Row != 3 {
		t.Fatalf("saved layout = %#v, want committed row 3", saved)
	}
	if html := dom.HTML(); !strings.Contains(html, `data-tile-id="balance"`) || !strings.Contains(html, `aria-label="Dashboard"`) {
		t.Fatalf("SSR markup missing grid semantics: %s", html)
	}
}

func TestDashboardGridResizeConstraintsAndConflictResolution(t *testing.T) {
	ref := &DashboardGridRef{}
	_ = testkit.Mount(t, func(ctx context.Context) h.Node {
		return DashboardGrid(ctx, DashboardGridOpts{Ref: ref, Columns: 4, Tiles: dashboardFixtures()})
	})
	if !ref.Resize("balance", 0, 9) {
		t.Fatal("Resize returned false")
	}
	if got := ref.Layout()[0].ColumnSpan; got != 3 {
		t.Fatalf("column span = %d, want max 3", got)
	}
	if dashboardHasOverlap(ref.Layout()) {
		t.Fatalf("resolved layout overlaps: %#v", ref.Layout())
	}
	if ref.Move("missing", 1, 0) {
		t.Fatal("Move accepted unknown tile")
	}
}

func TestDashboardLayoutKeyRoundTripSnapshot(t *testing.T) {
	got := DashboardLayoutKey(dashboardFixtures())
	if got != "balance:1,1,2,2;activity:1,3,1,2" {
		t.Fatalf("DashboardLayoutKey() = %q", got)
	}
}

func TestDashboardGridInitialOverlapAndLocaleCatalogues(t *testing.T) {
	fixtures := dashboardFixtures()
	fixtures[1].Column = 2
	ref := &DashboardGridRef{}
	_ = testkit.Mount(t, func(ctx context.Context) h.Node {
		return DashboardGrid(ctx, DashboardGridOpts{Ref: ref, Columns: 4, Tiles: fixtures, ReadOnly: true})
	})
	if dashboardHasOverlap(ref.Layout()) {
		t.Fatalf("initial layout still overlaps: %#v", ref.Layout())
	}
	for _, locale := range []string{"en", "es", "ar"} {
		if got := DashboardGridCatalog(locale)["wg.dashboard.save"]; got == "" {
			t.Errorf("%s save label is empty", locale)
		}
	}
}

func TestDashboardGridKeyboardAndPointerCommands(t *testing.T) {
	ref := &DashboardGridRef{}
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return DashboardGrid(ctx, DashboardGridOpts{Ref: ref, Columns: 4, Tiles: dashboardFixtures()})
	})
	dom.ByRole("button", "Edit Balance").KeyDown("ArrowRight")
	if got := ref.Layout()[0].Column; got != 2 {
		t.Fatalf("keyboard move column = %d, want 2", got)
	}
	dom.ByRole("button", "Edit Balance").Click()
	dom.ByRole("button", "Move right").Click()
	if got := ref.Layout()[0].Column; got != 3 {
		t.Fatalf("pointer control move column = %d, want 3", got)
	}
}

func BenchmarkDashboardGridOverlap20(b *testing.B) {
	tiles := make([]DashboardTile, 20)
	for i := range tiles {
		tiles[i] = DashboardTile{ID: "tile", Row: i + 1, Column: 1, RowSpan: 1, ColumnSpan: 1}
	}
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		_ = dashboardHasOverlap(tiles)
	}
}

func BenchmarkDashboardGridResolve20(b *testing.B) {
	tiles := make([]DashboardTile, 20)
	for i := range tiles {
		tiles[i] = DashboardTile{ID: "tile-" + strconv.Itoa(i), Row: i + 1, Column: 1, RowSpan: 1, ColumnSpan: 1}
	}
	tiles[0].ColumnSpan = 2
	tiles[1].Row, tiles[1].Column = 1, 2
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		layout := cloneDashboardTiles(tiles)
		resolveDashboardCollisions(layout, 0, 4)
	}
}
