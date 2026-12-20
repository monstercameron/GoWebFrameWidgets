package consumer

import (
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/charts"
	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
	"github.com/monstercameron/GoWebFrameWidgets/widgets"
)

// TestPublicSurfaceCompile keeps a representative downstream use of each
// public package compiling as release APIs evolve.
func TestPublicSurfaceCompile(t *testing.T) {
	button := kit.ButtonOpts{Label: kit.Lit("Save"), Common: kit.Common{ID: "save"}}
	if button.ID != "save" {
		t.Fatalf("got %q, want save", button.ID)
	}
	sheet := kit.SizedSheet(css.DisplayFlex(), css.Decls("font-size: var(--c-text)"))
	if sheet.ClassName() == "" {
		t.Fatal("sized control sheet returned an empty class name")
	}
	config := ds.Config{Density: ds.DensityCompact}
	if len(config.Globals()) == 0 {
		t.Fatal("configured design system returned no global rules")
	}
	series := []charts.Series{{Key: "balance", Name: kit.Lit("Balance"), Points: []charts.Point{{X: 1, Y: 2}}}}
	if len(series[0].Points) != 1 {
		t.Fatalf("got %d points, want 1", len(series[0].Points))
	}
	rows := []widgets.TableSortState{{Column: "date"}}
	indexed := map[widgets.TableSortState]struct{}{rows[0]: {}}
	if _, ok := indexed[rows[0]]; !ok {
		t.Fatal("comparable table state was not usable as a map key")
	}
}

// TestSharedMotionAPI compiles the same configuration across the three
// public packages, including a live update without wiring replay to input.
func TestSharedMotionAPI(t *testing.T) {
	replay := rx.New(0)
	common := kit.Common{Motion: kit.Motion{Preset: kit.MotionRise, Speed: kit.MotionSlow, Replay: replay.Get}}
	amount := rx.New(kit.Amount{Minor: 125, Scale: 2, Currency: "USD"})
	money := kit.MoneyOpts{Common: common, ValueFn: amount.Get}
	disclosure := kit.DisclosureOpts{Common: common, State: rx.New(false)}
	tabs := widgets.TabsOpts{Common: common}
	gauge := charts.GaugeOpts{Common: common}
	replay.Set(1)
	for _, motion := range []kit.Motion{money.Motion, disclosure.Motion, tabs.Motion, gauge.Motion} {
		if motion.Preset != kit.MotionRise || motion.Speed != kit.MotionSlow || motion.Replay(rx.Untracked()) != 1 {
			t.Fatalf("motion options did not round-trip: %+v", motion)
		}
	}
}
