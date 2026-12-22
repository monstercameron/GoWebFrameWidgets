//go:build !js || !wasm

package kit

import (
	"context"
	"strings"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/testkit"
)

// An empty reactive badge is hidden on the element that already exists, so a
// count can come and go without rebuilding the button.
func TestButtonEmptyBadgeHidesAndReturns(t *testing.T) {
	picked := rx.New("")
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return Button(ctx, ButtonOpts{Label: Lit("Add to gallery"),
			Badge: Fn(func(t *rx.Track) string { return picked.Get(t) })})
	})
	badgeClass := btnBadge.Sheet().ClassName()
	badge := func() *testkit.TestEl {
		t.Helper()
		for _, el := range dom.QueryAll("span") {
			if el.HasClass(badgeClass) {
				return el
			}
		}
		t.Fatal("got no badge span, want one that stays mounted while empty")
		return nil
	}
	if _, hidden := badge().Attr("hidden"); !hidden {
		t.Error("got a visible empty badge, want it hidden")
	}

	picked.Set("2")
	if _, hidden := badge().Attr("hidden"); hidden {
		t.Error("got a hidden badge with text 2, want it shown")
	}
	if got := badge().Text(); got != "2" {
		t.Errorf("got badge text %q, want 2", got)
	}

	picked.Set("")
	if _, hidden := badge().Attr("hidden"); !hidden {
		t.Error("got a visible badge after it emptied, want it hidden again")
	}
}

// The hidden attribute must win over the badge's own display rules.
func TestButtonBadgeSheetKeepsHiddenBadgeHidden(t *testing.T) {
	rules := ""
	for _, entry := range btnBadge.Sheet().StyleEntries() {
		rules += entry.CSS
	}
	if !strings.Contains(rules, "[hidden]") || !strings.Contains(rules, "display:none") {
		t.Errorf("got badge rules %s, want a [hidden] rule with display:none", rules)
	}
}
